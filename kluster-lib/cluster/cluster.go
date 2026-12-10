package cluster

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/bytepunx/kluster-lib/addon"
	"github.com/bytepunx/kluster-lib/profile"
	"github.com/bytepunx/kluster-lib/provider"
	"github.com/bytepunx/kluster-lib/versions"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/rest"
)

// statusTimeout bounds how long Status spends on one cluster.
const statusTimeout = 5 * time.Second

type Cluster struct {
	provider provider.Provider
	addons   map[string]addon.Addon
	profiles map[string]profile.Profile

	// connect builds the handle to a cluster; nil means addon.NewClusterHandle.
	connect func(*rest.Config, provider.ClusterConfig) (addon.ClusterHandle, error)
}

// NewDefault constructs a Cluster populated with every globally-registered addon
// and profile. Registration happens automatically via init() functions in each
// addon and profile package file when those packages are first imported.
func NewDefault(p provider.Provider) *Cluster {
	return New(p, addon.All(), profile.All())
}

func New(p provider.Provider, addons []addon.Addon, profiles []profile.Profile) *Cluster {
	c := &Cluster{
		provider: p,
		addons:   make(map[string]addon.Addon, len(addons)),
		profiles: make(map[string]profile.Profile, len(profiles)),
	}
	for _, a := range addons {
		c.addons[a.Name()] = a
	}
	for _, pr := range profiles {
		c.profiles[pr.Name()] = pr
	}
	return c
}

// Up creates the cluster and installs what cfg asks for, recording its progress
// in the cluster. When the cluster exists and is incomplete, it finishes it.
func (c *Cluster) Up(ctx context.Context, cfg provider.ClusterConfig, progress ProgressFunc) error {
	emit := func(e ProgressEvent) {
		if progress != nil {
			progress(e)
		}
	}

	// ── resolve profiles/addons ──────────────────────────────────────────────────
	// Pure validation against the static registries — no cluster access needed,
	// so it happens before anything is created. An unknown profile/addon name or
	// a cyclic dependency fails fast instead of leaving a half-built cluster
	// behind.
	profileOrder, err := c.resolveProfiles(cfg.Profiles)
	if err != nil {
		return fmt.Errorf("resolve profiles: %w", err)
	}

	// Each profile fills the settings its caller left unset, in profile
	// order; then a setting kluster cannot act on fails before anything is
	// created.
	for _, name := range profileOrder {
		if d, ok := c.profiles[name].(profile.ConfigDefaulter); ok {
			cfg = d.ApplyDefaults(cfg)
		}
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("validate cluster config: %w", err)
	}

	addonNames := c.collectAddons(profileOrder, cfg.Addons)
	sortedAddons, err := c.topoSort(addonNames)
	if err != nil {
		return fmt.Errorf("resolve addon order: %w", err)
	}

	state := newState(cfg, sortedAddons, profileOrder)

	// ── existing cluster ────────────────────────────────────────────────────────
	// An incomplete cluster is finished; any other refuses before anything changes.
	unlock, err := lockUp(cfg.Name)
	if err != nil {
		return err
	}
	defer unlock()

	handle, resuming, err := c.findIncomplete(ctx, cfg, state)
	if err != nil {
		return err
	}

	// ── chart versions ──────────────────────────────────────────────────────────
	emit(ProgressEvent{Kind: EventStarted, Phase: PhaseSetup,
		Name: "chart versions", Label: "resolving chart versions"})
	t := time.Now()
	if _, err := versions.Ensure(ctx); err != nil {
		emit(ProgressEvent{Kind: EventFailed, Phase: PhaseSetup,
			Name: "chart versions", Elapsed: time.Since(t), Err: err})
		return fmt.Errorf("resolve chart versions: %w", err)
	}
	emit(ProgressEvent{Kind: EventDone, Phase: PhaseSetup,
		Name: "chart versions", Elapsed: time.Since(t)})

	// ── cluster ─────────────────────────────────────────────────────────────────
	// From here on, a failure leaves a real cluster behind, so every error
	// below points the user at how to recover.
	guidance := fmt.Sprintf("cluster %q was created but is not complete: run 'kluster up' again with the same settings to finish it, or 'kluster down --name %s' to delete it", cfg.Name, cfg.Name)

	if resuming {
		if err := c.prepareResume(ctx, handle, cfg.Name, emit); err != nil {
			return fmt.Errorf("%w\n%s", err, guidance)
		}
	} else {
		if handle, err = c.create(ctx, cfg, state, emit); err != nil {
			return err
		}
	}
	save := func() error { return WriteState(ctx, handle.K8sClient, state) }

	// ── addons ──────────────────────────────────────────────────────────────────
	for i := range state.Addons {
		st := &state.Addons[i]
		if st.Installed && st.Ready {
			continue
		}
		if err := c.bringUpAddon(ctx, handle, st, save, emit); err != nil {
			return fmt.Errorf("%w\n%s", err, guidance)
		}
	}

	// ── profiles ────────────────────────────────────────────────────────────────
	for i := range state.Profiles {
		st := &state.Profiles[i]
		if st.Configured {
			continue
		}
		if err := c.configureProfile(ctx, handle, cfg, st, save, emit); err != nil {
			return fmt.Errorf("%w\n%s", err, guidance)
		}
	}

	return nil
}

// create creates the cluster and writes its first state marker.
func (c *Cluster) create(ctx context.Context, cfg provider.ClusterConfig, state *State, emit ProgressFunc) (addon.ClusterHandle, error) {
	label := fmt.Sprintf("cluster %q", cfg.Name)
	emit(ProgressEvent{Kind: EventStarted, Phase: PhaseSetup,
		Name: label, Label: "creating " + label})
	t := time.Now()
	if err := c.provider.Create(ctx, cfg); err != nil {
		emit(ProgressEvent{Kind: EventFailed, Phase: PhaseSetup,
			Name: label, Elapsed: time.Since(t), Err: err})
		return addon.ClusterHandle{}, fmt.Errorf("create cluster: %w", err)
	}

	handle, err := c.handle(ctx, cfg)
	if err == nil {
		err = writeFirstState(ctx, handle, state)
	}
	if err != nil {
		// With no marker there is nothing to resume from.
		emit(ProgressEvent{Kind: EventFailed, Phase: PhaseSetup,
			Name: label, Elapsed: time.Since(t), Err: err})
		return addon.ClusterHandle{}, fmt.Errorf("%w\ncluster %q was created but nothing is installed in it: run 'kluster down --name %s' and retry", err, cfg.Name, cfg.Name)
	}
	emit(ProgressEvent{Kind: EventDone, Phase: PhaseSetup,
		Name: label, Elapsed: time.Since(t)})
	return handle, nil
}

// writeFirstState writes the marker of a cluster just created, whose API
// server may not have made the marker's namespace yet.
func writeFirstState(ctx context.Context, h addon.ClusterHandle, state *State) error {
	var lastErr error
	err := wait.PollUntilContextTimeout(ctx, time.Second, 30*time.Second, true,
		func(ctx context.Context) (bool, error) {
			lastErr = WriteState(ctx, h.K8sClient, state)
			return lastErr == nil, nil
		},
	)
	if err != nil && lastErr != nil {
		return lastErr
	}
	return err
}

// findIncomplete looks for a cluster of cfg's name. When there is one that cfg
// can finish, it returns the cluster's handle and true, with the progress made
// on it copied into state. It returns false when there is no such cluster, and
// an error when there is one that cfg cannot finish.
func (c *Cluster) findIncomplete(ctx context.Context, cfg provider.ClusterConfig, state *State) (addon.ClusterHandle, bool, error) {
	none := addon.ClusterHandle{}
	clusters, err := c.provider.List(ctx)
	if err != nil {
		return none, false, err
	}
	i := slices.IndexFunc(clusters, func(ci provider.ClusterInfo) bool { return ci.Name == cfg.Name })
	if i < 0 {
		return none, false, nil
	}
	if !clusters[i].Running {
		return none, false, fmt.Errorf("cluster %q already exists and is not running: start it, or run 'kluster down --name %s'", cfg.Name, cfg.Name)
	}

	handle, err := c.handle(ctx, cfg)
	if err != nil {
		return none, false, fmt.Errorf("cluster %q already exists: %w", cfg.Name, err)
	}
	recorded, err := ReadState(ctx, handle.K8sClient)
	if errors.Is(err, ErrNoState) {
		return none, false, fmt.Errorf("cluster %q already exists, and has no record of how far it got: to replace it, run 'kluster down --name %s'", cfg.Name, cfg.Name)
	}
	if err != nil {
		return none, false, fmt.Errorf("cluster %q already exists: %w", cfg.Name, err)
	}
	if recorded.Complete() {
		return none, false, fmt.Errorf("cluster %q already exists", cfg.Name)
	}
	if !recorded.Config.equal(state.Config) {
		return none, false, fmt.Errorf("cluster %q already exists, is incomplete, and was made with other settings: to finish it, run '%s'; to replace it, run 'kluster down --name %s'",
			cfg.Name, recorded.Config.upCommand(cfg.Name), cfg.Name)
	}
	state.carry(recorded)
	return handle, true, nil
}

// prepareResume makes a cluster an earlier run left incomplete ready to go on with.
func (c *Cluster) prepareResume(ctx context.Context, h addon.ClusterHandle, name string, emit ProgressFunc) error {
	step := fmt.Sprintf("cluster %q (incomplete)", name)
	emit(ProgressEvent{Kind: EventStarted, Phase: PhaseSetup,
		Name: step, Label: fmt.Sprintf("finishing cluster %q", name)})
	t := time.Now()
	if _, err := addon.ClearPendingReleases(ctx, h); err != nil {
		emit(ProgressEvent{Kind: EventFailed, Phase: PhaseSetup,
			Name: step, Elapsed: time.Since(t), Err: err})
		return err
	}
	emit(ProgressEvent{Kind: EventDone, Phase: PhaseSetup,
		Name: step, Elapsed: time.Since(t)})
	return nil
}

// bringUpAddon installs an addon unless st says an earlier run did, waits
// until it is Ready, and records each step.
func (c *Cluster) bringUpAddon(ctx context.Context, h addon.ClusterHandle, st *AddonState, save func() error, emit ProgressFunc) (err error) {
	name, a := st.Name, c.addons[st.Name]
	t := time.Now()
	defer func() {
		if err != nil {
			emit(ProgressEvent{Kind: EventFailed, Phase: PhaseAddon,
				Name: name, Elapsed: time.Since(t), Err: err})
		}
	}()

	if st.Installed {
		emit(ProgressEvent{Kind: EventStarted, Phase: PhaseAddon,
			Name: name, Label: name + ": waiting for ready"})
	} else {
		emit(ProgressEvent{Kind: EventStarted, Phase: PhaseAddon,
			Name: name, Label: name + ": installing"})
		if err := a.Install(ctx, h); err != nil {
			return fmt.Errorf("install %s: %w", name, err)
		}
		st.Installed = true
		if err := save(); err != nil {
			return err
		}
		emit(ProgressEvent{Kind: EventProgress, Phase: PhaseAddon,
			Name: name, Label: name + ": waiting for ready"})
	}

	if err := a.Ready(ctx, h); err != nil {
		return fmt.Errorf("wait for %s: %w", name, err)
	}
	st.Ready = true
	if err := save(); err != nil {
		return err
	}
	emit(ProgressEvent{Kind: EventDone, Phase: PhaseAddon,
		Name: name, Elapsed: time.Since(t)})
	return nil
}

// configureProfile runs a profile's Configure and records it.
func (c *Cluster) configureProfile(ctx context.Context, h addon.ClusterHandle, cfg provider.ClusterConfig, st *ProfileState, save func() error, emit ProgressFunc) (err error) {
	name := st.Name
	t := time.Now()
	defer func() {
		if err != nil {
			emit(ProgressEvent{Kind: EventFailed, Phase: PhaseProfile,
				Name: name, Elapsed: time.Since(t), Err: err})
		}
	}()

	emit(ProgressEvent{Kind: EventStarted, Phase: PhaseProfile,
		Name: name, Label: name + ": configuring"})
	if err := c.profiles[name].Configure(ctx, h, cfg); err != nil {
		return fmt.Errorf("configure profile %s: %w", name, err)
	}
	st.Configured = true
	if err := save(); err != nil {
		return err
	}
	emit(ProgressEvent{Kind: EventDone, Phase: PhaseProfile,
		Name: name, Elapsed: time.Since(t)})
	return nil
}

// handle connects to the running cluster cfg names.
func (c *Cluster) handle(ctx context.Context, cfg provider.ClusterConfig) (addon.ClusterHandle, error) {
	rc, err := c.provider.RESTConfig(ctx, cfg.Name)
	if err != nil {
		return addon.ClusterHandle{}, fmt.Errorf("get REST config: %w", err)
	}
	connect := c.connect
	if connect == nil {
		connect = addon.NewClusterHandle
	}
	h, err := connect(rc, cfg)
	if err != nil {
		return addon.ClusterHandle{}, fmt.Errorf("build cluster handle: %w", err)
	}
	return h, nil
}

func (c *Cluster) Down(ctx context.Context, name string) error {
	return c.provider.Delete(ctx, name)
}

// Completeness says whether a cluster holds everything its Up was to install.
type Completeness string

const (
	Complete   Completeness = "complete"
	Incomplete Completeness = "incomplete"
	// Unknown is a cluster that is not running, cannot be reached, or holds no
	// state marker.
	Unknown Completeness = "unknown"
)

// ClusterStatus describes one cluster and how far its Up got.
type ClusterStatus struct {
	provider.ClusterInfo
	Completeness Completeness
	// MissingAddons names the addons not installed and Ready, in install order.
	MissingAddons []string
	// UnconfiguredProfiles names the profiles whose Configure has not run.
	UnconfiguredProfiles []string
}

// Status describes every cluster of the provider. One that cannot be read is
// Unknown.
func (c *Cluster) Status(ctx context.Context) ([]ClusterStatus, error) {
	clusters, err := c.provider.List(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]ClusterStatus, len(clusters))
	var wg sync.WaitGroup
	for i, info := range clusters {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, statusTimeout)
			defer cancel()
			result[i] = c.status(ctx, info)
		})
	}
	wg.Wait()
	return result, nil
}

func (c *Cluster) status(ctx context.Context, info provider.ClusterInfo) ClusterStatus {
	st := ClusterStatus{ClusterInfo: info, Completeness: Unknown}
	if !info.Running {
		return st
	}
	h, err := c.handle(ctx, provider.ClusterConfig{Name: info.Name})
	if err != nil {
		return st
	}
	state, err := ReadState(ctx, h.K8sClient)
	if err != nil {
		return st
	}
	// An addon its Up installed but did not see Ready may be Ready by now.
	for i := range state.Addons {
		if s := &state.Addons[i]; s.Installed && !s.Ready {
			if a, ok := c.addons[s.Name]; ok {
				s.Ready = a.Ready(ctx, h) == nil
			}
		}
	}
	st.MissingAddons = state.MissingAddons()
	st.UnconfiguredProfiles = state.UnconfiguredProfiles()
	st.Completeness = Incomplete
	if state.Complete() {
		st.Completeness = Complete
	}
	return st
}

func (c *Cluster) Kubeconfig(ctx context.Context, name string) ([]byte, error) {
	return c.provider.Kubeconfig(ctx, name)
}

// resolveProfiles returns profile names in dependency order (dependencies first).
func (c *Cluster) resolveProfiles(names []string) ([]string, error) {
	visited := make(map[string]bool)
	inStack := make(map[string]bool)
	var order []string

	var visit func(name string) error
	visit = func(name string) error {
		if inStack[name] {
			return fmt.Errorf("cyclic profile dependency at %q", name)
		}
		if visited[name] {
			return nil
		}
		inStack[name] = true
		defer func() { inStack[name] = false }()

		p, ok := c.profiles[name]
		if !ok {
			return fmt.Errorf("unknown profile %q", name)
		}
		for _, dep := range p.RequiresProfiles() {
			if err := visit(dep); err != nil {
				return err
			}
		}
		visited[name] = true
		order = append(order, name)
		return nil
	}

	for _, name := range names {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	return order, nil
}

// collectAddons gathers the deduplicated list of addon names from resolved
// profiles (in profile order) followed by any explicitly requested extras.
// An extra name that isn't a real addon but matches a known profile (e.g.
// "observability") expands to that profile's addons — the documented --addon
// usage relies on this for addon-group profiles like observability/tracing,
// not just single addons like argocd.
//
// The addon registry is checked BEFORE the profile registry for extras:
// several addons intentionally share a name with their owning profile
// ("spire" and "signet" each name both). Checking profiles first would
// reinterpret e.g. "--addon spire" as the spire *profile* and expand it —
// which recurses right back into an addon named "spire", already marked
// seen from the outer call, so it's silently dropped instead of installed.
func (c *Cluster) collectAddons(profileOrder []string, extra []string) []string {
	seen := make(map[string]bool)
	var names []string
	add := func(name string) {
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	for _, profileName := range profileOrder {
		p, ok := c.profiles[profileName]
		if !ok {
			continue
		}
		for _, a := range p.Addons() {
			add(a)
		}
	}

	var addExtra func(name string)
	addExtra = func(name string) {
		if seen[name] {
			return
		}
		if _, isAddon := c.addons[name]; !isAddon {
			if p, ok := c.profiles[name]; ok {
				seen[name] = true
				for _, a := range p.Addons() {
					addExtra(a)
				}
				return
			}
		}
		add(name)
	}
	for _, name := range extra {
		addExtra(name)
	}
	return names
}

// topoSort returns addon names in dependency-resolved installation order.
// Returns an error if an unknown addon is referenced or a cycle is detected.
func (c *Cluster) topoSort(addonNames []string) ([]string, error) {
	visited := make(map[string]bool)
	inStack := make(map[string]bool)
	var order []string

	var visit func(name string) error
	visit = func(name string) error {
		if inStack[name] {
			return fmt.Errorf("cyclic addon dependency at %q", name)
		}
		if visited[name] {
			return nil
		}
		inStack[name] = true
		defer func() { inStack[name] = false }()

		a, ok := c.addons[name]
		if !ok {
			return fmt.Errorf("unknown addon %q", name)
		}
		for _, dep := range a.Requires() {
			if err := visit(dep); err != nil {
				return err
			}
		}
		visited[name] = true
		order = append(order, name)
		return nil
	}

	for _, name := range addonNames {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	return order, nil
}

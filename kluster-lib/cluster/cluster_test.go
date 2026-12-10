package cluster

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/kluster-lib/addon"
	"github.com/bytepunx/kluster-lib/profile"
	"github.com/bytepunx/kluster-lib/provider"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/rest"
)

// ── test doubles ────────────────────────────────────────────────────────────

type fakeAddon struct {
	name     string
	requires []string

	installErr, readyErr error
	log                  *[]string // what ran, in order, when set
}

func (f *fakeAddon) Name() string                                             { return f.name }
func (f *fakeAddon) Requires() []string                                       { return f.requires }
func (f *fakeAddon) Uninstall(_ context.Context, _ addon.ClusterHandle) error { return nil }
func (f *fakeAddon) Install(_ context.Context, _ addon.ClusterHandle) error {
	record(f.log, "install "+f.name)
	return f.installErr
}
func (f *fakeAddon) Ready(_ context.Context, _ addon.ClusterHandle) error {
	record(f.log, "ready "+f.name)
	return f.readyErr
}

func record(log *[]string, entry string) {
	if log != nil {
		*log = append(*log, entry)
	}
}

type fakeProfile struct {
	name     string
	requires []string
	addons   []string

	configureErr error
	log          *[]string
}

func (f *fakeProfile) Name() string               { return f.name }
func (f *fakeProfile) RequiresProfiles() []string { return f.requires }
func (f *fakeProfile) Addons() []string           { return f.addons }
func (f *fakeProfile) Configure(_ context.Context, _ addon.ClusterHandle, _ provider.ClusterConfig) error {
	record(f.log, "configure "+f.name)
	return f.configureErr
}

func clusterWithAddons(addons ...*fakeAddon) *Cluster {
	c := &Cluster{
		addons:   make(map[string]addon.Addon),
		profiles: make(map[string]profile.Profile),
	}
	for _, a := range addons {
		c.addons[a.name] = a
	}
	return c
}

func clusterWithProfiles(profiles ...*fakeProfile) *Cluster {
	c := &Cluster{
		addons:   make(map[string]addon.Addon),
		profiles: make(map[string]profile.Profile),
	}
	for _, p := range profiles {
		c.profiles[p.name] = p
	}
	return c
}

// fakeProvider records whether Create was called, so tests can assert that
// validation failures short-circuit before any cluster is actually created.
type fakeProvider struct {
	created  bool
	clusters []provider.ClusterInfo
}

func (f *fakeProvider) Create(_ context.Context, cfg provider.ClusterConfig) error {
	f.created = true
	f.clusters = append(f.clusters, provider.ClusterInfo{Name: cfg.Name, Running: true})
	return nil
}
func (f *fakeProvider) Delete(_ context.Context, _ string) error { return nil }
func (f *fakeProvider) List(_ context.Context) ([]provider.ClusterInfo, error) {
	return f.clusters, nil
}
func (f *fakeProvider) Kubeconfig(_ context.Context, _ string) ([]byte, error) {
	return nil, nil
}
func (f *fakeProvider) RESTConfig(_ context.Context, _ string) (*rest.Config, error) {
	return nil, nil
}

// ── topoSort ────────────────────────────────────────────────────────────────

func TestTopoSort_LinearChain(t *testing.T) {
	// a requires b requires c → order must be c, b, a
	c := clusterWithAddons(
		&fakeAddon{name: "a", requires: []string{"b"}},
		&fakeAddon{name: "b", requires: []string{"c"}},
		&fakeAddon{name: "c"},
	)
	order, err := c.topoSort([]string{"a"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"c", "b", "a"}
	for i, got := range order {
		if got != want[i] {
			t.Errorf("[%d] got %q, want %q", i, got, want[i])
		}
	}
}

func TestTopoSort_DiamondDedup(t *testing.T) {
	// a → {b, c}; b → d; c → d  →  d must appear exactly once and before b, c, a
	c := clusterWithAddons(
		&fakeAddon{name: "a", requires: []string{"b", "c"}},
		&fakeAddon{name: "b", requires: []string{"d"}},
		&fakeAddon{name: "c", requires: []string{"d"}},
		&fakeAddon{name: "d"},
	)
	order, err := c.topoSort([]string{"a"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pos := func(name string) int {
		for i, n := range order {
			if n == name {
				return i
			}
		}
		return -1
	}
	if pos("d") >= pos("b") || pos("d") >= pos("c") {
		t.Errorf("d must precede b and c; order=%v", order)
	}
	if pos("b") >= pos("a") || pos("c") >= pos("a") {
		t.Errorf("b and c must precede a; order=%v", order)
	}
	count := 0
	for _, n := range order {
		if n == "d" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("d appears %d times, want 1; order=%v", count, order)
	}
}

func TestTopoSort_CycleDetected(t *testing.T) {
	c := clusterWithAddons(
		&fakeAddon{name: "a", requires: []string{"b"}},
		&fakeAddon{name: "b", requires: []string{"a"}},
	)
	_, err := c.topoSort([]string{"a"})
	if err == nil {
		t.Fatal("expected cycle error, got nil")
	}
}

func TestTopoSort_UnknownAddon(t *testing.T) {
	c := clusterWithAddons(
		&fakeAddon{name: "a", requires: []string{"missing"}},
	)
	_, err := c.topoSort([]string{"a"})
	if err == nil {
		t.Fatal("expected unknown addon error, got nil")
	}
}

// ── resolveProfiles ─────────────────────────────────────────────────────────

func TestResolveProfiles_DependencyOrder(t *testing.T) {
	// authstar requires spire → spire must come first
	c := clusterWithProfiles(
		&fakeProfile{name: "spire"},
		&fakeProfile{name: "authstar", requires: []string{"spire"}},
	)
	order, err := c.resolveProfiles([]string{"authstar"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(order) != 2 || order[0] != "spire" || order[1] != "authstar" {
		t.Errorf("unexpected order %v", order)
	}
}

func TestResolveProfiles_CycleDetected(t *testing.T) {
	c := clusterWithProfiles(
		&fakeProfile{name: "a", requires: []string{"b"}},
		&fakeProfile{name: "b", requires: []string{"a"}},
	)
	_, err := c.resolveProfiles([]string{"a"})
	if err == nil {
		t.Fatal("expected cycle error, got nil")
	}
}

// ── collectAddons ───────────────────────────────────────────────────────────

func TestCollectAddons_Deduplication(t *testing.T) {
	// spire: [cert-manager, spire]
	// authstar: [rabbitmq]  (cert-manager already pulled in by spire)
	c := clusterWithProfiles(
		&fakeProfile{name: "spire", addons: []string{"cert-manager", "spire"}},
		&fakeProfile{name: "authstar", addons: []string{"rabbitmq"}},
	)
	names := c.collectAddons([]string{"spire", "authstar"}, []string{"cert-manager"})
	want := []string{"cert-manager", "spire", "rabbitmq"}
	if len(names) != len(want) {
		t.Fatalf("got %v, want %v", names, want)
	}
	for i, n := range names {
		if n != want[i] {
			t.Errorf("[%d] got %q, want %q", i, n, want[i])
		}
	}
}

func TestCollectAddons_ExtraProfileNameExpandsToItsAddons(t *testing.T) {
	// --addon observability is documented usage, but "observability" is a
	// profile (prometheus + grafana), not an addon — it must expand rather
	// than be passed through to topoSort verbatim (which would then fail
	// with "unknown addon").
	c := clusterWithProfiles(
		&fakeProfile{name: "spire", addons: []string{"cert-manager"}},
		&fakeProfile{name: "observability", addons: []string{"prometheus", "grafana"}},
	)
	names := c.collectAddons([]string{"spire"}, []string{"observability", "argocd"})
	want := []string{"cert-manager", "prometheus", "grafana", "argocd"}
	if len(names) != len(want) {
		t.Fatalf("got %v, want %v", names, want)
	}
	for i, n := range names {
		if n != want[i] {
			t.Errorf("[%d] got %q, want %q", i, n, want[i])
		}
	}
}

func TestCollectAddons_ExtraAddonNameSharedWithProfileNamePrefersAddon(t *testing.T) {
	// Both "spire" and "signet" name an addon AND their owning profile in
	// production. An extra name that is a real addon must resolve as that
	// addon, not get reinterpreted as the same-named profile — which would
	// expand right back into an addon already marked seen, silently
	// dropping it instead of installing it.
	c := &Cluster{
		addons: map[string]addon.Addon{
			"spire": &fakeAddon{name: "spire"},
		},
		profiles: map[string]profile.Profile{
			"spire": &fakeProfile{name: "spire", addons: []string{"spire"}},
		},
	}
	names := c.collectAddons(nil, []string{"spire"})
	want := []string{"spire"}
	if len(names) != len(want) || names[0] != "spire" {
		t.Fatalf("got %v, want %v", names, want)
	}
}

// ── Up ──────────────────────────────────────────────────────────────────────

func TestUp_UnknownAddonFailsBeforeClusterCreate(t *testing.T) {
	fp := &fakeProvider{}
	c := &Cluster{
		provider: fp,
		addons:   make(map[string]addon.Addon),
		profiles: make(map[string]profile.Profile),
	}
	c.profiles["spire"] = &fakeProfile{name: "spire", addons: []string{"missing-addon"}}

	err := c.Up(context.Background(), provider.ClusterConfig{Name: "t1", Profiles: []string{"spire"}}, nil)
	if err == nil {
		t.Fatal("expected error for unknown addon, got nil")
	}
	if fp.created {
		t.Error("provider.Create was called despite unresolvable addon list — validation should happen first")
	}
}

// presetProfile is a fakeProfile that defaults the Postgres preset.
type presetProfile struct {
	fakeProfile
	preset string
}

func (p *presetProfile) ApplyDefaults(cfg provider.ClusterConfig) provider.ClusterConfig {
	if cfg.PostgresResourcesPreset == "" {
		cfg.PostgresResourcesPreset = p.preset
	}
	return cfg
}

func TestUp_InvalidPostgresPresetFailsBeforeClusterCreate(t *testing.T) {
	fp := &fakeProvider{}
	c := &Cluster{provider: fp, addons: make(map[string]addon.Addon), profiles: make(map[string]profile.Profile)}
	c.profiles["spire"] = &fakeProfile{name: "spire"}

	err := c.Up(context.Background(), provider.ClusterConfig{Name: "t1", Profiles: []string{"spire"}, PostgresResourcesPreset: "huge"}, nil)
	if err == nil {
		t.Fatal("expected error for invalid postgres preset, got nil")
	}
	if fp.created {
		t.Error("provider.Create was called despite an invalid postgres preset")
	}
}

func TestUp_ProfileDefaultsAreAppliedBeforeValidation(t *testing.T) {
	// A profile's default goes through the same validation as the caller's
	// value: an invalid default must fail before anything is created.
	fp := &fakeProvider{}
	c := &Cluster{provider: fp, addons: make(map[string]addon.Addon), profiles: make(map[string]profile.Profile)}
	c.profiles["p"] = &presetProfile{fakeProfile: fakeProfile{name: "p"}, preset: "huge"}

	err := c.Up(context.Background(), provider.ClusterConfig{Name: "t1", Profiles: []string{"p"}}, nil)
	if err == nil {
		t.Fatal("expected the profile's invalid default to fail validation, got nil")
	}
	if fp.created {
		t.Error("provider.Create was called despite an invalid profile default")
	}
}

// ── Up and Status over an incomplete cluster ────────────────────────────────

// fixture is a Cluster over fakes: profile p with addons a and b, b requiring
// a, and one fake API server.
type fixture struct {
	*Cluster
	provider *fakeProvider
	client   *fake.Clientset
	a, b     *fakeAddon
	p        *fakeProfile
	log      []string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	pins := filepath.Join(configDir, "kluster", "chart-versions.yaml")
	if err := os.MkdirAll(filepath.Dir(pins), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pins, []byte("charts: {spire: 99.0.0, spire-crds: 99.0.0}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	f := &fixture{provider: &fakeProvider{}, client: fake.NewClientset()}
	f.a = &fakeAddon{name: "a", log: &f.log}
	f.b = &fakeAddon{name: "b", requires: []string{"a"}, log: &f.log}
	f.p = &fakeProfile{name: "p", addons: []string{"b", "a"}, log: &f.log}
	f.Cluster = New(f.provider, []addon.Addon{f.a, f.b, &fakeAddon{name: "extra", log: &f.log}},
		[]profile.Profile{f.p, &fakeProfile{name: "other", log: &f.log}})
	f.connect = func(_ *rest.Config, cfg provider.ClusterConfig) (addon.ClusterHandle, error) {
		return addon.ClusterHandle{K8sClient: f.client, Config: cfg}, nil
	}
	return f
}

var fixtureConfig = provider.ClusterConfig{Name: "t1", Profiles: []string{"p"}}

func (f *fixture) up(cfg provider.ClusterConfig) error {
	return f.Up(context.Background(), cfg, nil)
}

// ran returns what ran since the last call.
func (f *fixture) ran() []string {
	log := f.log
	f.log = nil
	return log
}

func (f *fixture) wantStatus(t *testing.T, want Completeness, missing, unconfigured []string) {
	t.Helper()
	all, err := f.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("status lists %d clusters, want 1", len(all))
	}
	got := all[0]
	if got.Completeness != want || !slices.Equal(got.MissingAddons, missing) || !slices.Equal(got.UnconfiguredProfiles, unconfigured) {
		t.Errorf("status = %+v, want %s, missing %v, unconfigured %v", got, want, missing, unconfigured)
	}
	f.ran() // Status may ask an addon whether it is Ready
}

func wantRan(t *testing.T, f *fixture, want ...string) {
	t.Helper()
	if got := f.ran(); !slices.Equal(got, want) {
		t.Errorf("ran %v, want %v", got, want)
	}
}

func TestUp_FailedAddonLeavesAnIncompleteClusterThatUpFinishes(t *testing.T) {
	f := newFixture(t)
	boom := errors.New("boom")
	f.b.installErr = boom

	err := f.up(fixtureConfig)
	if !errors.Is(err, boom) {
		t.Fatalf("up: %v, want it to wrap the addon's error", err)
	}
	for _, way := range []string{"'kluster up' again", "kluster down --name t1"} {
		if !strings.Contains(err.Error(), way) {
			t.Errorf("error does not name %q:\n%v", way, err)
		}
	}
	wantRan(t, f, "install a", "ready a", "install b")
	f.wantStatus(t, Incomplete, []string{"b"}, []string{"p"})

	f.b.installErr = nil
	if err := f.up(fixtureConfig); err != nil {
		t.Fatalf("resumed up: %v", err)
	}
	wantRan(t, f, "install b", "ready b", "configure p")
	f.wantStatus(t, Complete, nil, nil)
	if len(f.provider.clusters) != 1 {
		t.Errorf("provider made %d clusters, want 1", len(f.provider.clusters))
	}
}

func TestUp_KilledPartwayIsIncompleteAndUpFinishesIt(t *testing.T) {
	f := newFixture(t)
	s := newState(fixtureConfig, []string{"a", "b"}, []string{"p"})
	s.Addons[0].Installed, s.Addons[0].Ready = true, true
	f.provider.clusters = []provider.ClusterInfo{{Name: "t1", Running: true}}
	if err := WriteState(context.Background(), f.client, s); err != nil {
		t.Fatal(err)
	}
	f.wantStatus(t, Incomplete, []string{"b"}, []string{"p"})

	if err := f.up(fixtureConfig); err != nil {
		t.Fatalf("resumed up: %v", err)
	}
	wantRan(t, f, "install b", "ready b", "configure p")
	f.wantStatus(t, Complete, nil, nil)
}

func TestUp_AddonNotReadyIsOnlyWaitedForOnResume(t *testing.T) {
	f := newFixture(t)
	f.a.readyErr = errors.New("not ready")
	if err := f.up(fixtureConfig); err == nil {
		t.Fatal("expected the addon's error, got nil")
	}
	f.wantStatus(t, Incomplete, []string{"a", "b"}, []string{"p"})

	f.a.readyErr = nil
	f.wantStatus(t, Incomplete, []string{"b"}, []string{"p"}) // it became Ready since
	if err := f.up(fixtureConfig); err != nil {
		t.Fatalf("resumed up: %v", err)
	}
	wantRan(t, f, "ready a", "install b", "ready b", "configure p")
}

func TestUp_OnlyConfigureFailed(t *testing.T) {
	f := newFixture(t)
	f.p.configureErr = errors.New("boom")
	if err := f.up(fixtureConfig); err == nil {
		t.Fatal("expected the profile's error, got nil")
	}
	f.wantStatus(t, Incomplete, nil, []string{"p"})

	f.p.configureErr = nil
	if err := f.up(fixtureConfig); err != nil {
		t.Fatalf("resumed up: %v", err)
	}
	wantRan(t, f, "configure p")
	f.wantStatus(t, Complete, nil, nil)
}

func TestUp_RefusesAnExistingClusterItCannotFinish(t *testing.T) {
	incomplete := newState(fixtureConfig, []string{"a", "b"}, []string{"p"})
	complete := newState(fixtureConfig, nil, nil)
	with := func(change func(*provider.ClusterConfig)) provider.ClusterConfig {
		cfg := fixtureConfig
		change(&cfg)
		return cfg
	}
	recordedCommand := "'kluster up --name t1 --profile p'"
	for _, tc := range []struct {
		name    string
		state   *State
		stopped bool
		cfg     provider.ClusterConfig
		want    string
		status  Completeness
	}{
		{"complete", complete, false, fixtureConfig, "already exists", Complete},
		{"no marker", nil, false, fixtureConfig, "already exists", Unknown},
		{"not running", incomplete, true, fixtureConfig, "not running", Unknown},
		{"other profile", incomplete, false, with(func(c *provider.ClusterConfig) { c.Profiles = []string{"other"} }), recordedCommand, Incomplete},
		{"other addons", incomplete, false, with(func(c *provider.ClusterConfig) { c.Addons = []string{"extra"} }), recordedCommand, Incomplete},
		{"other trust domain", incomplete, false, with(func(c *provider.ClusterConfig) { c.TrustDomain = "x" }), recordedCommand, Incomplete},
		{"other preset", incomplete, false, with(func(c *provider.ClusterConfig) { c.PostgresResourcesPreset = "small" }), recordedCommand, Incomplete},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.provider.clusters = []provider.ClusterInfo{{Name: "t1", Running: !tc.stopped}}
			if tc.state != nil {
				if err := WriteState(context.Background(), f.client, tc.state); err != nil {
					t.Fatal(err)
				}
			}
			f.client.ClearActions()

			err := f.up(tc.cfg)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("up: %v, want an error naming %q", err, tc.want)
			}
			if f.provider.created {
				t.Error("provider.Create was called")
			}
			for _, a := range f.client.Actions() {
				if a.GetVerb() != "get" && a.GetVerb() != "list" {
					t.Errorf("up changed the cluster: %s %s", a.GetVerb(), a.GetResource().Resource)
				}
			}
			wantRan(t, f)
			all, err := f.Status(context.Background())
			if err != nil || all[0].Completeness != tc.status {
				t.Errorf("status = %+v, %v, want %s", all, err, tc.status)
			}
		})
	}
}

func TestUp_ResumeClearsPendingReleases(t *testing.T) {
	f := newFixture(t)
	f.b.installErr = errors.New("boom")
	if err := f.up(fixtureConfig); err == nil {
		t.Fatal("expected the addon's error, got nil")
	}
	ctx := context.Background()
	pending := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
		Name: "sh.helm.release.v1.b.v1", Namespace: "b",
		Labels: map[string]string{"owner": "helm", "name": "b", "status": "pending-install"},
	}}
	if _, err := f.client.CoreV1().Secrets("b").Create(ctx, pending, metav1.CreateOptions{}); err != nil {
		t.Fatal(err)
	}

	f.b.installErr = nil
	if err := f.up(fixtureConfig); err != nil {
		t.Fatalf("resumed up: %v", err)
	}
	if _, err := f.client.CoreV1().Secrets("b").Get(ctx, pending.Name, metav1.GetOptions{}); !apierrors.IsNotFound(err) {
		t.Errorf("pending release record still there: %v", err)
	}
}

func TestUp_RefusesWhileAnotherUpWorksOnTheCluster(t *testing.T) {
	f := newFixture(t)
	unlock, err := lockUp("t1")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.up(fixtureConfig); err == nil || !strings.Contains(err.Error(), "another 'kluster up'") {
		t.Errorf("up: %v, want a refusal", err)
	}
	unlock()
	if err := f.up(fixtureConfig); err != nil {
		t.Errorf("up after the other ended: %v", err)
	}
}

func TestStatus_UnreachableClusterIsUnknown(t *testing.T) {
	f := newFixture(t)
	f.provider.clusters = []provider.ClusterInfo{{Name: "t1", Running: true}}
	f.connect = func(*rest.Config, provider.ClusterConfig) (addon.ClusterHandle, error) {
		return addon.ClusterHandle{}, errors.New("unreachable")
	}
	f.wantStatus(t, Unknown, nil, nil)
}

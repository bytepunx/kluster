package cluster

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/bytepunx/kluster-lib/provider"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

const (
	// StateNamespace and StateConfigMap locate the cluster's state marker.
	StateNamespace = "kube-system"
	StateConfigMap = "kluster-state"

	stateKey     = "state.json"
	stateVersion = 1
)

// ErrNoState is returned by ReadState for a cluster that holds no state marker:
// one kluster did not make, or made before it wrote markers.
var ErrNoState = errors.New("cluster has no kluster state marker")

// State records how far Up got with a cluster. It is kept in the cluster itself.
type State struct {
	Version  int            `json:"version"`
	Config   StateConfig    `json:"config"`
	Addons   []AddonState   `json:"addons"`
	Profiles []ProfileState `json:"profiles"`
}

// StateConfig is the part of a ClusterConfig that shapes what Up installs, with
// profile defaults applied.
type StateConfig struct {
	Profiles                []string `json:"profiles"`
	Addons                  []string `json:"addons"`
	TrustDomain             string   `json:"trustDomain"`
	PostgresResourcesPreset string   `json:"postgresResourcesPreset"`
	// Dex is omitted from markers of clusters made with no Dex settings, and
	// is absent from markers written before kluster recorded it.
	Dex *StateDex `json:"dex,omitempty"`
}

// StateDex records the Dex settings a cluster was made with, as kluster.yaml
// gave them: a password is kept as written, not hashed, because each hash
// takes a new salt and would never compare equal on the next run.
type StateDex struct {
	RedirectURIs []string       `json:"redirectURIs,omitempty"`
	StaticUsers  []StateDexUser `json:"staticUsers,omitempty"`
}

// StateDexUser records one configured Dex static user.
type StateDexUser struct {
	Email    string `json:"email"`
	Hash     string `json:"hash,omitempty"`
	Password string `json:"password,omitempty"`
	Username string `json:"username,omitempty"`
	UserID   string `json:"userID,omitempty"`
}

// newStateDex returns the record of d, or nil when d sets nothing.
func newStateDex(d provider.DexConfig) *StateDex {
	if len(d.RedirectURIs) == 0 && len(d.StaticUsers) == 0 {
		return nil
	}
	s := &StateDex{RedirectURIs: slices.Clone(d.RedirectURIs)}
	for _, u := range d.StaticUsers {
		s.StaticUsers = append(s.StaticUsers, StateDexUser(u))
	}
	return s
}

// equal reports whether d and other record the same Dex settings, an absent
// record and an empty one alike.
func (d *StateDex) equal(other *StateDex) bool {
	var a, b StateDex
	if d != nil {
		a = *d
	}
	if other != nil {
		b = *other
	}
	return slices.Equal(a.RedirectURIs, b.RedirectURIs) && slices.Equal(a.StaticUsers, b.StaticUsers)
}

// AddonState records one addon's progress. Installed and Ready are kept apart
// because an addon's Ready can pass before its Install has finished.
type AddonState struct {
	Name      string `json:"name"`
	Installed bool   `json:"installed"`
	Ready     bool   `json:"ready"`
}

// ProfileState records whether one profile's Configure ran to its end.
type ProfileState struct {
	Name       string `json:"name"`
	Configured bool   `json:"configured"`
}

// newState returns the state of a cluster just created for cfg: addons in
// install order and profiles in configure order, none of them done.
func newState(cfg provider.ClusterConfig, addons, profiles []string) *State {
	s := &State{
		Version: stateVersion,
		Config: StateConfig{
			Profiles:                cfg.Profiles,
			Addons:                  cfg.Addons,
			TrustDomain:             cfg.TrustDomainOrDefault(),
			PostgresResourcesPreset: cfg.PostgresResourcesPreset,
			Dex:                     newStateDex(cfg.Dex),
		},
	}
	for _, name := range addons {
		s.Addons = append(s.Addons, AddonState{Name: name})
	}
	for _, name := range profiles {
		s.Profiles = append(s.Profiles, ProfileState{Name: name})
	}
	return s
}

// carry copies into s the progress recorded for the addons and profiles it names.
func (s *State) carry(recorded *State) {
	for i := range s.Addons {
		for _, r := range recorded.Addons {
			if r.Name == s.Addons[i].Name {
				s.Addons[i] = r
			}
		}
	}
	for i := range s.Profiles {
		for _, r := range recorded.Profiles {
			if r.Name == s.Profiles[i].Name {
				s.Profiles[i] = r
			}
		}
	}
}

// equal reports whether c and other install the same things.
func (c StateConfig) equal(other StateConfig) bool {
	return slices.Equal(c.Profiles, other.Profiles) &&
		slices.Equal(c.Addons, other.Addons) &&
		c.TrustDomain == other.TrustDomain &&
		c.PostgresResourcesPreset == other.PostgresResourcesPreset &&
		c.Dex.equal(other.Dex)
}

// upCommand returns the kluster up command line that asks for c. No flag
// carries the Dex settings, so when c has any it ends in a shell comment
// saying they come from the dex block of kluster.yaml.
func (c StateConfig) upCommand(name string) string {
	var b strings.Builder
	b.WriteString("kluster up --name " + name)
	for _, p := range c.Profiles {
		b.WriteString(" --profile " + p)
	}
	for _, a := range c.Addons {
		b.WriteString(" --addon " + a)
	}
	if c.TrustDomain != provider.DefaultTrustDomain {
		b.WriteString(" --trust-domain " + c.TrustDomain)
	}
	if c.PostgresResourcesPreset != "" {
		b.WriteString(" --postgres-preset " + c.PostgresResourcesPreset)
	}
	if !c.Dex.equal(nil) {
		b.WriteString(" # with the dex block of kluster.yaml the cluster was made with")
	}
	return b.String()
}

// Complete reports whether every addon is installed and Ready and every
// profile configured.
func (s *State) Complete() bool {
	return len(s.MissingAddons()) == 0 && len(s.UnconfiguredProfiles()) == 0
}

// MissingAddons names the addons not both installed and Ready, in install order.
func (s *State) MissingAddons() []string {
	var names []string
	for _, a := range s.Addons {
		if !a.Installed || !a.Ready {
			names = append(names, a.Name)
		}
	}
	return names
}

// UnconfiguredProfiles names the profiles whose Configure has not run to its
// end, in configure order.
func (s *State) UnconfiguredProfiles() []string {
	var names []string
	for _, p := range s.Profiles {
		if !p.Configured {
			names = append(names, p.Name)
		}
	}
	return names
}

// ReadState reads the cluster's state marker. The error wraps ErrNoState when
// the cluster has none.
func ReadState(ctx context.Context, client kubernetes.Interface) (*State, error) {
	cm, err := client.CoreV1().ConfigMaps(StateNamespace).Get(ctx, StateConfigMap, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return nil, ErrNoState
	}
	if err != nil {
		return nil, fmt.Errorf("read state marker %s/%s: %w", StateNamespace, StateConfigMap, err)
	}
	var s State
	if err := json.Unmarshal([]byte(cm.Data[stateKey]), &s); err != nil {
		return nil, fmt.Errorf("parse state marker %s/%s: %w", StateNamespace, StateConfigMap, err)
	}
	if s.Version != stateVersion {
		return nil, fmt.Errorf("state marker %s/%s has version %d, and this kluster reads version %d: use the kluster that made the cluster",
			StateNamespace, StateConfigMap, s.Version, stateVersion)
	}
	return &s, nil
}

// WriteState creates or replaces the cluster's state marker.
func WriteState(ctx context.Context, client kubernetes.Interface, s *State) error {
	data, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("encode state marker: %w", err)
	}
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Name: StateConfigMap, Namespace: StateNamespace},
		Data:       map[string]string{stateKey: string(data)},
	}
	configMaps := client.CoreV1().ConfigMaps(StateNamespace)
	_, err = configMaps.Update(ctx, cm, metav1.UpdateOptions{})
	if apierrors.IsNotFound(err) {
		_, err = configMaps.Create(ctx, cm, metav1.CreateOptions{})
	}
	if err != nil {
		return fmt.Errorf("write state marker %s/%s: %w", StateNamespace, StateConfigMap, err)
	}
	return nil
}

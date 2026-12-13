package cluster

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/kluster-lib/provider"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func testState() *State {
	return newState(provider.ClusterConfig{
		Name:                    "t1",
		Profiles:                []string{"p"},
		Addons:                  []string{"extra"},
		PostgresResourcesPreset: "small",
	}, []string{"a", "extra"}, []string{"p"})
}

func TestState_RoundTrip(t *testing.T) {
	ctx := context.Background()
	client := fake.NewClientset()
	s := testState()
	if err := WriteState(ctx, client, s); err != nil {
		t.Fatalf("create: %v", err)
	}
	s.Addons[0].Installed = true
	if err := WriteState(ctx, client, s); err != nil {
		t.Fatalf("update: %v", err)
	}
	got, err := ReadState(ctx, client)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !reflect.DeepEqual(got, s) {
		t.Errorf("got %+v, want %+v", got, s)
	}
	if got.Config.TrustDomain != provider.DefaultTrustDomain {
		t.Errorf("trust domain = %q, want the default", got.Config.TrustDomain)
	}
}

func TestReadState_AbsentMarker(t *testing.T) {
	_, err := ReadState(context.Background(), fake.NewClientset())
	if !errors.Is(err, ErrNoState) {
		t.Errorf("got %v, want ErrNoState", err)
	}
}

func TestReadState_FailedReadIsNotAnAbsentMarker(t *testing.T) {
	client := fake.NewClientset()
	boom := errors.New("unreachable")
	client.PrependReactor("get", "configmaps", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, boom
	})
	_, err := ReadState(context.Background(), client)
	if !errors.Is(err, boom) || errors.Is(err, ErrNoState) {
		t.Errorf("got %v, want the read's own error", err)
	}
}

func TestReadState_UnreadableMarker(t *testing.T) {
	for name, data := range map[string]string{
		"not JSON":      "nope",
		"empty":         "",
		"other version": `{"version":99}`,
	} {
		client := fake.NewClientset(&corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: StateConfigMap, Namespace: StateNamespace},
			Data:       map[string]string{stateKey: data},
		})
		_, err := ReadState(context.Background(), client)
		if err == nil || errors.Is(err, ErrNoState) {
			t.Errorf("%s: got %v, want a parse or version error", name, err)
		}
	}
}

func TestState_Completeness(t *testing.T) {
	cases := []struct {
		name         string
		extra        AddonState
		configured   bool
		missing      []string
		unconfigured []string
	}{
		{"complete", AddonState{Installed: true, Ready: true}, true, nil, nil},
		{"addon missing", AddonState{}, true, []string{"extra"}, nil},
		{"addon installed but not ready", AddonState{Installed: true}, true, []string{"extra"}, nil},
		{"profile not configured", AddonState{Installed: true, Ready: true}, false, nil, []string{"p"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := testState()
			s.Addons[0].Installed, s.Addons[0].Ready = true, true
			s.Addons[1].Installed, s.Addons[1].Ready = tc.extra.Installed, tc.extra.Ready
			s.Profiles[0].Configured = tc.configured
			if got := s.MissingAddons(); !reflect.DeepEqual(got, tc.missing) {
				t.Errorf("missing = %v, want %v", got, tc.missing)
			}
			if got := s.UnconfiguredProfiles(); !reflect.DeepEqual(got, tc.unconfigured) {
				t.Errorf("unconfigured = %v, want %v", got, tc.unconfigured)
			}
			if got, want := s.Complete(), tc.missing == nil && tc.unconfigured == nil; got != want {
				t.Errorf("complete = %v, want %v", got, want)
			}
		})
	}
}

func dexConfig() provider.ClusterConfig {
	return provider.ClusterConfig{
		Name:     "t1",
		Profiles: []string{"p"},
		Dex: provider.DexConfig{
			RedirectURIs: []string{"https://app.example.test/callback"},
			StaticUsers: []provider.DexStaticUser{
				{Email: "smoke@example.test", Password: "smoke"},
			},
		},
	}
}

func TestStateConfig_DexEquality(t *testing.T) {
	recorded := newState(dexConfig(), nil, nil).Config
	cases := []struct {
		name   string
		change func(*provider.ClusterConfig)
		equal  bool
	}{
		{"same settings", func(*provider.ClusterConfig) {}, true},
		{"changed redirect URI", func(c *provider.ClusterConfig) {
			c.Dex.RedirectURIs = []string{"https://other.example.test/callback"}
		}, false},
		{"changed user password", func(c *provider.ClusterConfig) {
			c.Dex.StaticUsers = []provider.DexStaticUser{{Email: "smoke@example.test", Password: "other"}}
		}, false},
		{"added user", func(c *provider.ClusterConfig) {
			c.Dex.StaticUsers = append(c.Dex.StaticUsers, provider.DexStaticUser{Email: "b@example.test", Password: "b"})
		}, false},
		{"no dex settings", func(c *provider.ClusterConfig) { c.Dex = provider.DexConfig{} }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := dexConfig()
			tc.change(&cfg)
			if got := recorded.equal(newState(cfg, nil, nil).Config); got != tc.equal {
				t.Errorf("equal = %v, want %v", got, tc.equal)
			}
		})
	}
}

func TestState_DexRoundTripKeepsPasswordAsGiven(t *testing.T) {
	ctx := context.Background()
	client := fake.NewClientset()
	s := newState(dexConfig(), []string{"dex"}, []string{"p"})
	if err := WriteState(ctx, client, s); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := ReadState(ctx, client)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !got.Config.equal(newState(dexConfig(), nil, nil).Config) {
		t.Errorf("read %+v, want it equal to the config it was written from", got.Config.Dex)
	}
	if u := got.Config.Dex.StaticUsers[0]; u.Password != "smoke" || u.Hash != "" {
		t.Errorf("user = %+v, want the password as given and no hash", u)
	}
}

func TestReadState_MarkerWithoutDexMatchesNoDexSettings(t *testing.T) {
	old := `{"version":1,"config":{"profiles":["p"],"addons":null,"trustDomain":"dev.cluster.local","postgresResourcesPreset":""},` +
		`"addons":[{"name":"a","installed":true,"ready":false}],"profiles":[{"name":"p","configured":false}]}`
	client := fake.NewClientset(&corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Name: StateConfigMap, Namespace: StateNamespace},
		Data:       map[string]string{stateKey: old},
	})
	got, err := ReadState(context.Background(), client)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	want := newState(provider.ClusterConfig{Name: "t1", Profiles: []string{"p"}}, nil, nil).Config
	if !got.Config.equal(want) {
		t.Errorf("recorded %+v, want it equal to a config with no Dex settings", got.Config)
	}
	want.Dex = &StateDex{}
	if !got.Config.equal(want) {
		t.Error("an empty Dex record should equal an absent one")
	}
}

func TestStateConfig_UpCommandNamesKlusterYAMLForDex(t *testing.T) {
	if got := newState(dexConfig(), nil, nil).Config.upCommand("t1"); !strings.Contains(got, "dex block of kluster.yaml") {
		t.Errorf("upCommand = %q, want it to name the dex block of kluster.yaml", got)
	}
	if got := testState().Config.upCommand("t1"); strings.Contains(got, "dex") {
		t.Errorf("upCommand = %q, want no mention of dex without Dex settings", got)
	}
}

package cluster

import (
	"context"
	"errors"
	"reflect"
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

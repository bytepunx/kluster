package profile

import (
	"slices"
	"testing"

	"github.com/bytepunx/kluster-lib/provider"
)

func TestAuthStarApplyDefaults(t *testing.T) {
	tests := []struct {
		name   string
		preset string
		want   string
	}{
		{name: "unset becomes small", preset: "", want: "small"},
		{name: "explicit medium is kept", preset: "medium", want: "medium"},
		{name: "explicit none is kept", preset: "none", want: "none"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := provider.ClusterConfig{
				Name:                    "dev-authstar",
				K3sVersion:              "v1.33.1-k3s1",
				TrustDomain:             "example.test",
				Profiles:                []string{"authstar"},
				Addons:                  []string{"observability"},
				PostgresResourcesPreset: tt.preset,
			}
			got := (&AuthStarProfile{}).ApplyDefaults(in)
			if got.PostgresResourcesPreset != tt.want {
				t.Errorf("PostgresResourcesPreset = %q, want %q", got.PostgresResourcesPreset, tt.want)
			}
			if got.Name != in.Name || got.K3sVersion != in.K3sVersion || got.TrustDomain != in.TrustDomain ||
				!slices.Equal(got.Profiles, in.Profiles) || !slices.Equal(got.Addons, in.Addons) {
				t.Errorf("other fields changed: got %+v, from %+v", got, in)
			}
			if err := got.Validate(); err != nil {
				t.Errorf("defaulted config does not validate: %v", err)
			}
		})
	}
}

func TestOnlyAuthStarDefaultsThePostgresPreset(t *testing.T) {
	for _, p := range []Profile{&SpireProfile{}, &SignetProfile{}, &ObservabilityProfile{}, &TracingProfile{}} {
		if _, ok := p.(ConfigDefaulter); ok {
			t.Errorf("profile %q implements ConfigDefaulter; only authstar should", p.Name())
		}
	}
}

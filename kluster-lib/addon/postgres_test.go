package addon

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/bytepunx/kluster-lib/provider"
)

func TestPostgresValuesYAML(t *testing.T) {
	tests := []struct {
		name   string
		preset string
		want   string
	}{
		{name: "unset keeps the chart default", preset: "", want: ""},
		{name: "small", preset: "small", want: "small"},
		{name: "2xlarge", preset: "2xlarge", want: "2xlarge"},
		{name: "none", preset: "none", want: "none"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := postgresValuesYAML(tt.preset)
			var v struct {
				Architecture string `yaml:"architecture"`
				Primary      struct {
					ResourcesPreset string `yaml:"resourcesPreset"`
					Persistence     struct {
						Enabled bool `yaml:"enabled"`
					} `yaml:"persistence"`
				} `yaml:"primary"`
			}
			if err := yaml.Unmarshal([]byte(out), &v); err != nil {
				t.Fatalf("values do not parse: %v\n%s", err, out)
			}
			if v.Primary.ResourcesPreset != tt.want {
				t.Errorf("primary.resourcesPreset = %q, want %q", v.Primary.ResourcesPreset, tt.want)
			}
			if v.Architecture != "standalone" || v.Primary.Persistence.Enabled {
				t.Errorf("other values changed:\n%s", out)
			}
		})
	}
	if postgresValuesYAML("") != postgresValues {
		t.Error("an unset preset must render the values unchanged")
	}
}

func TestClusterConfigValidatePostgresResourcesPreset(t *testing.T) {
	for _, p := range append([]string{""}, provider.PostgresResourcesPresets...) {
		if err := (provider.ClusterConfig{PostgresResourcesPreset: p}).Validate(); err != nil {
			t.Errorf("preset %q: unexpected error: %v", p, err)
		}
	}
	err := (provider.ClusterConfig{PostgresResourcesPreset: "huge"}).Validate()
	if err == nil {
		t.Fatal("preset \"huge\": want an error")
	}
	for _, want := range []string{`"huge"`, "nano", "2xlarge", "none"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}
}

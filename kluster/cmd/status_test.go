package cmd

import (
	"testing"

	"github.com/bytepunx/kluster-lib/cluster"
)

func TestMissingText(t *testing.T) {
	for _, tc := range []struct {
		status cluster.Status
		want   string
	}{
		{cluster.Status{Completeness: cluster.Complete}, "-"},
		{cluster.Status{Completeness: cluster.Unknown}, "-"},
		{cluster.Status{MissingAddons: []string{"postgres", "clickhouse"}, UnconfiguredProfiles: []string{"authstar"}},
			"addons: postgres, clickhouse; configure: authstar"},
		{cluster.Status{UnconfiguredProfiles: []string{"spire"}}, "configure: spire"},
	} {
		if got := missingText(tc.status); got != tc.want {
			t.Errorf("missingText(%+v) = %q, want %q", tc.status, got, tc.want)
		}
	}
}

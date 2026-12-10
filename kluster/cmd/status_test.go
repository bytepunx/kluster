package cmd

import (
	"testing"

	"github.com/bytepunx/kluster-lib/cluster"
)

func TestMissingText(t *testing.T) {
	for _, tc := range []struct {
		status cluster.ClusterStatus
		want   string
	}{
		{cluster.ClusterStatus{Completeness: cluster.Complete}, "-"},
		{cluster.ClusterStatus{Completeness: cluster.Unknown}, "-"},
		{cluster.ClusterStatus{MissingAddons: []string{"postgres", "clickhouse"}, UnconfiguredProfiles: []string{"authstar"}},
			"addons: postgres, clickhouse; configure: authstar"},
		{cluster.ClusterStatus{UnconfiguredProfiles: []string{"spire"}}, "configure: spire"},
	} {
		if got := missingText(tc.status); got != tc.want {
			t.Errorf("missingText(%+v) = %q, want %q", tc.status, got, tc.want)
		}
	}
}

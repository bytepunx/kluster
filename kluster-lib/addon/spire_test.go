package addon

import (
	"testing"

	"gopkg.in/yaml.v3"
)

// dig walks a parsed YAML document by keys and returns the value found, or
// nil when any key is missing.
func dig(doc map[string]any, keys ...string) any {
	var cur any = doc
	for _, k := range keys {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[k]
	}
	return cur
}

// TestSpireValuesMatchHardenedChart pins spireValues to the keys the hardened
// spire chart (0.31.1) reads, so a rename in a future rewrite fails here
// rather than silently falling back to the chart's example.org defaults.
func TestSpireValuesMatchHardenedChart(t *testing.T) {
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(spireValues("test.example", "dev-spire")), &doc); err != nil {
		t.Fatalf("spireValues is not valid YAML: %v", err)
	}

	cases := []struct {
		keys []string
		want any
	}{
		{[]string{"global", "spire", "trustDomain"}, "test.example"},
		{[]string{"global", "spire", "clusterName"}, "dev-spire"},
		{[]string{"global", "installAndUpgradeHooks", "enabled"}, false},
		{[]string{"global", "deleteHooks", "enabled"}, false},
		{[]string{"spire-server", "controllerManager", "enabled"}, true},
		{[]string{"spire-server", "controllerManager", "watchClassless"}, true},
		{[]string{"spire-server", "controllerManager", "identities", "clusterSPIFFEIDs", "default", "enabled"}, false},
		{[]string{"spire-server", "controllerManager", "identities", "clusterSPIFFEIDs", "oidc-discovery-provider", "enabled"}, false},
		{[]string{"spire-server", "controllerManager", "identities", "clusterSPIFFEIDs", "test-keys", "enabled"}, false},
		{[]string{"spiffe-csi-driver", "enabled"}, true},
		{[]string{"spiffe-oidc-discovery-provider", "enabled"}, false},
	}
	for _, c := range cases {
		if got := dig(doc, c.keys...); got != c.want {
			t.Errorf("%v = %v, want %v", c.keys, got, c.want)
		}
	}

	// The old spiffe/spire chart read these; the hardened chart does not.
	for _, stale := range [][]string{
		{"spire-controller-manager"},
		{"spire-server", "trustDomain"},
	} {
		if got := dig(doc, stale...); got != nil {
			t.Errorf("%v is set but the hardened chart ignores it", stale)
		}
	}
}

func TestSpireClusterNameFor(t *testing.T) {
	if got := spireClusterNameFor(""); got != spireClusterName {
		t.Errorf("empty name: got %q, want %q", got, spireClusterName)
	}
	if got := spireClusterNameFor("dev-spire"); got != "dev-spire" {
		t.Errorf("got %q, want dev-spire", got)
	}
}

// TestKlusterWorkloadManifest pins the ClusterSPIFFEID the spire addon applies:
// the service account comes from PodSpec (PodMeta has none), and signet and
// rabbitmq stay registered so their workloads get SVIDs.
func TestKlusterWorkloadManifest(t *testing.T) {
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(klusterWorkloadManifest("test.example")), &doc); err != nil {
		t.Fatalf("klusterWorkloadManifest is not valid YAML: %v", err)
	}
	if got := dig(doc, "kind"); got != "ClusterSPIFFEID" {
		t.Errorf("kind = %v, want ClusterSPIFFEID", got)
	}
	want := "spiffe://test.example/ns/{{ .PodMeta.Namespace }}/sa/{{ .PodSpec.ServiceAccountName }}"
	if got := dig(doc, "spec", "spiffeIDTemplate"); got != want {
		t.Errorf("spiffeIDTemplate = %v, want %v", got, want)
	}
	if got := dig(doc, "spec", "className"); got != nil {
		t.Errorf("className = %v; kluster-workload is classless (watchClassless)", got)
	}
	exprs, _ := dig(doc, "spec", "namespaceSelector", "matchExpressions").([]any)
	if len(exprs) != 1 {
		t.Fatalf("namespaceSelector.matchExpressions = %v, want one NotIn expression", exprs)
	}
	values, _ := exprs[0].(map[string]any)["values"].([]any)
	for _, v := range values {
		if v == "signet" || v == "rabbitmq" {
			t.Errorf("namespace %v is excluded but needs SVIDs", v)
		}
	}
}

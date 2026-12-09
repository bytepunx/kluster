package addon

import (
	"context"
	"fmt"
	"net/http"
	"time"

	helmclient "github.com/mittwald/go-helm-client"
	helmaction "helm.sh/helm/v4/pkg/action"
	helmrepo "helm.sh/helm/v4/pkg/repo/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/rest"

	"github.com/bytepunx/kluster-lib/versions"
)

const (
	spireNamespace    = "spire-system"
	spireRelease      = "spire"
	spireChart        = "spiffe-hardened/spire"
	spireCRDsRelease  = "spire-crds"
	spireCRDsChart    = "spiffe-hardened/spire-crds"
	spireRepoName     = "spiffe-hardened"
	spireRepoURL      = "https://spiffe.github.io/helm-charts-hardened/"
	spireClusterName  = "kluster"
	spireAgentHealthz = 9982
)

type SpireAddon struct{}

var _ Addon = (*SpireAddon)(nil)

func init() { Register(&SpireAddon{}) }

func (*SpireAddon) Name() string       { return "spire" }
func (*SpireAddon) Requires() []string { return []string{"cert-manager"} }

func (*SpireAddon) Install(ctx context.Context, h ClusterHandle) error {
	hc, err := h.HelmClientFor(spireNamespace)
	if err != nil {
		return fmt.Errorf("spire: helm client: %w", err)
	}

	if err := hc.AddOrUpdateChartRepo(helmrepo.Entry{
		Name: spireRepoName,
		URL:  spireRepoURL,
	}); err != nil {
		return fmt.Errorf("spire: add repo: %w", err)
	}

	// The hardened charts keep the SPIRE CRDs in their own chart, which must be
	// installed before the spire chart's Controller Manager and its webhook.
	charts := []struct{ release, chart, version, values string }{
		{spireCRDsRelease, spireCRDsChart, versions.For("spire-crds"), ""},
		{spireRelease, spireChart, versions.For("spire"),
			spireValues(h.Config.TrustDomainOrDefault(), spireClusterNameFor(h.Config.Name))},
	}
	for _, c := range charts {
		if _, err := hc.InstallOrUpgradeChart(ctx, &helmclient.ChartSpec{
			ReleaseName:     c.release,
			ChartName:       c.chart,
			Namespace:       spireNamespace,
			Version:         c.version,
			CreateNamespace: true,
			ValuesYaml:      c.values,
			WaitStrategy:    "legacy",
			DryRunStrategy:  helmaction.DryRunNone,
		}, nil); err != nil {
			return fmt.Errorf("spire: helm install %s: %w", c.release, err)
		}
	}

	if err := applyKlusterWorkload(ctx, h, h.Config.TrustDomainOrDefault()); err != nil {
		return fmt.Errorf("spire: apply ClusterSPIFFEID kluster-workload: %w", err)
	}

	return nil
}

// applyKlusterWorkload applies the kluster-workload ClusterSPIFFEID. It is
// applied here, not in the spire profile's Configure, because every addon's
// Install and Ready run before any profile's Configure: signet's Ready waits
// on signetd, which needs its SVID first.
//
// The Controller Manager's validating webhook can lack endpoints for a moment
// after the release reports ready, so the apply is retried for a bounded time
// and the last error is returned if it never succeeds.
func applyKlusterWorkload(ctx context.Context, h ClusterHandle, trustDomain string) error {
	var lastErr error
	err := wait.PollUntilContextTimeout(ctx, 5*time.Second, 2*time.Minute, true,
		func(ctx context.Context) (bool, error) {
			lastErr = ApplyManifest(ctx, h, klusterWorkloadManifest(trustDomain))
			return lastErr == nil, nil
		},
	)
	if err != nil && lastErr != nil {
		return lastErr
	}
	return err
}

// klusterWorkloadManifest renders the kluster-workload ClusterSPIFFEID, which
// issues every workload outside kluster's own infrastructure namespaces the ID
//
//	spiffe://<trustDomain>/ns/<namespace>/sa/<serviceAccount>
//
// This is a dev convenience, not a production pattern: no real trust domain
// hands out identities to arbitrary workloads by default. It exists so a
// workload deployed into a test namespace gets an SVID with zero extra
// registration. The exclusion list only trims addon-installed infrastructure
// that has no use for a SPIFFE identity (cert-manager, the observability and
// tracing stack, ArgoCD, Dex); it must NOT include "signet", which dials the
// SPIRE Workload API for its own identity, nor "rabbitmq", where the authstar
// profile's provisioning Job needs an SVID to reach Signet (ADR-0009).
//
// The service account comes from PodSpec: the Controller Manager's template
// data exposes it there, not on PodMeta.
func klusterWorkloadManifest(trustDomain string) string {
	return fmt.Sprintf(`
apiVersion: spire.spiffe.io/v1alpha1
kind: ClusterSPIFFEID
metadata:
  name: kluster-workload
spec:
  spiffeIDTemplate: "spiffe://%s/ns/{{ .PodMeta.Namespace }}/sa/{{ .PodSpec.ServiceAccountName }}"
  podSelector: {}
  namespaceSelector:
    matchExpressions:
      - key: kubernetes.io/metadata.name
        operator: NotIn
        values:
          - kube-system
          - spire-system
          - cert-manager
          - monitoring
          - argocd
          - dex
`, trustDomain)
}

func (*SpireAddon) Ready(ctx context.Context, h ClusterHandle) error {
	// SPIRE Server — StatefulSet
	if err := wait.PollUntilContextTimeout(ctx, 5*time.Second, 10*time.Minute, true,
		func(ctx context.Context) (bool, error) {
			ss, err := h.K8sClient.AppsV1().StatefulSets(spireNamespace).Get(ctx, "spire-server", metav1.GetOptions{})
			if err != nil {
				return false, nil
			}
			return ss.Status.ReadyReplicas >= 1, nil
		},
	); err != nil {
		return fmt.Errorf("spire: waiting for spire-server statefulset: %w", err)
	}

	// SPIRE Agent — DaemonSet
	if err := wait.PollUntilContextTimeout(ctx, 5*time.Second, 10*time.Minute, true,
		func(ctx context.Context) (bool, error) {
			ds, err := h.K8sClient.AppsV1().DaemonSets(spireNamespace).Get(ctx, "spire-agent", metav1.GetOptions{})
			if err != nil {
				return false, nil
			}
			return ds.Status.NumberReady >= 1, nil
		},
	); err != nil {
		return fmt.Errorf("spire: waiting for spire-agent daemonset: %w", err)
	}

	// SPIRE Server health endpoint — confirms control plane is serving
	if err := spireProxyHealth(ctx, h, "spire-server-0", 8080, "/ready", "server"); err != nil {
		return fmt.Errorf("spire: server health endpoint: %w", err)
	}

	// SPIRE Agent health endpoint — find DaemonSet pod then probe liveness
	agentPods, err := h.K8sClient.CoreV1().Pods(spireNamespace).List(ctx, metav1.ListOptions{
		LabelSelector: "app.kubernetes.io/name=agent,app.kubernetes.io/instance=spire",
	})
	if err != nil || len(agentPods.Items) == 0 {
		return fmt.Errorf("spire: no agent pods found")
	}
	if err := spireProxyHealth(ctx, h, agentPods.Items[0].Name, spireAgentHealthz, "/live", "agent"); err != nil {
		return fmt.Errorf("spire: agent health endpoint: %w", err)
	}

	return nil
}

// spireProxyHealth polls the Kubernetes API server proxy to reach a named pod's
// HTTP health endpoint without requiring a port-forward or cluster ingress.
func spireProxyHealth(ctx context.Context, h ClusterHandle, pod string, port int, path, component string) error {
	transport, err := rest.TransportFor(h.RESTConfig)
	if err != nil {
		return fmt.Errorf("build transport: %w", err)
	}
	httpClient := &http.Client{Transport: transport}
	url := fmt.Sprintf("%s/api/v1/namespaces/%s/pods/%s:%d/proxy%s",
		h.RESTConfig.Host, spireNamespace, pod, port, path)

	return wait.PollUntilContextTimeout(ctx, 5*time.Second, 2*time.Minute, true,
		func(ctx context.Context) (bool, error) {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
			if err != nil {
				return false, nil
			}
			resp, err := httpClient.Do(req)
			if err != nil {
				return false, nil
			}
			_ = resp.Body.Close()
			return resp.StatusCode == http.StatusOK, nil
		},
	)
}

func (*SpireAddon) Uninstall(_ context.Context, h ClusterHandle) error {
	hc, err := h.HelmClientFor(spireNamespace)
	if err != nil {
		return fmt.Errorf("spire: helm client: %w", err)
	}
	// spire before spire-crds: the CRDs outlive the release anyway (the chart
	// marks them helm.sh/resource-policy: keep), but removing the chart that
	// uses them first keeps the order the reverse of Install.
	for _, release := range []string{spireRelease, spireCRDsRelease} {
		if err := hc.UninstallReleaseByName(release); err != nil {
			return fmt.Errorf("spire: helm uninstall %s: %w", release, err)
		}
	}
	return nil
}

// spireClusterNameFor is the SPIRE cluster name for a kluster cluster: its
// own name, or "kluster" when the config leaves it empty.
func spireClusterNameFor(name string) string {
	if name == "" {
		return spireClusterName
	}
	return name
}

// spireValues renders the hardened spire chart's values. Every key is one the
// chart's values.yaml at 0.31.1 defines. Everything installs into the release
// namespace (global.spire.recommendations stays off, so its split-namespace
// layout does not apply). The Controller Manager watches classless
// ClusterSPIFFEIDs, so the spire profile's own kluster-workload resource is
// reconciled without a className, and the chart's catch-all default
// ClusterSPIFFEID, the one for the disabled OIDC discovery provider, and the
// one for the chart's helm-test pod are turned off, so kluster-workload is the
// only workload identity. That also keeps the release itself free of
// ClusterSPIFFEIDs: the Controller Manager's validating webhook has no
// endpoints until its pod is up, so one in the release fails the install.
func spireValues(trustDomain, clusterName string) string {
	return fmt.Sprintf(`
global:
  spire:
    trustDomain: %s
    clusterName: %s
  installAndUpgradeHooks:
    enabled: false
  deleteHooks:
    enabled: false

spire-server:
  controllerManager:
    enabled: true
    watchClassless: true
    identities:
      clusterSPIFFEIDs:
        default:
          enabled: false
        oidc-discovery-provider:
          enabled: false
        test-keys:
          enabled: false

spire-agent:
  logLevel: WARN

spiffe-csi-driver:
  enabled: true

spiffe-oidc-discovery-provider:
  enabled: false
`, trustDomain, clusterName)
}

package addon

import (
	"context"
	"fmt"

	helmclient "github.com/mittwald/go-helm-client"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// helmRecordSelector selects the Secrets Helm keeps its release records in.
	helmRecordSelector = "owner=helm"

	// pendingReleaseSelector selects the records of releases whose install,
	// upgrade, or rollback had not ended when the record was last written.
	pendingReleaseSelector = helmRecordSelector + ",status in (pending-install, pending-upgrade, pending-rollback)"

	// k3sChartLabel names, on a Job of k3s's own Helm controller, the release
	// the Job installs.
	k3sChartLabel = "helmcharts.helm.cattle.io/chart"
)

// ClearPendingReleases removes the Helm release records an interrupted run
// left pending, in every namespace, and returns the releases it cleared as
// namespace/name.
//
// Helm refuses to upgrade a release whose last record is pending. Without that
// record it installs again, adopting the resources it had labelled, or upgrades
// from the last revision that ended. Releases that k3s installs itself are left
// alone, since k3s may still be at work on them.
//
// The caller must know that no other kluster is working on the cluster: the
// record of an install in progress looks the same.
func ClearPendingReleases(ctx context.Context, h ClusterHandle) ([]string, error) {
	records, err := h.K8sClient.CoreV1().Secrets(metav1.NamespaceAll).List(ctx, metav1.ListOptions{
		LabelSelector: pendingReleaseSelector,
	})
	if err != nil {
		return nil, fmt.Errorf("list pending helm releases: %w", err)
	}

	var cleared []string
	for _, r := range records.Items {
		release := r.Labels["name"]
		k3s, err := installedByK3s(ctx, h, r.Namespace, release)
		if err != nil {
			return cleared, err
		}
		if k3s {
			continue
		}
		if err := h.K8sClient.CoreV1().Secrets(r.Namespace).Delete(ctx, r.Name, metav1.DeleteOptions{}); err != nil && !apierrors.IsNotFound(err) {
			return cleared, fmt.Errorf("remove pending helm release record %s/%s: %w", r.Namespace, r.Name, err)
		}
		cleared = append(cleared, r.Namespace+"/"+release)
	}
	return cleared, nil
}

// installedByK3s reports whether k3s's own Helm controller installs a release,
// such as the Traefik bundled with k3s.
func installedByK3s(ctx context.Context, h ClusterHandle, namespace, release string) (bool, error) {
	jobs, err := h.K8sClient.BatchV1().Jobs(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: k3sChartLabel + "=" + release,
	})
	if err != nil {
		return false, fmt.Errorf("list k3s helm jobs for %s/%s: %w", namespace, release, err)
	}
	return len(jobs.Items) > 0, nil
}

// releaseDeployed reports whether a Helm release has a deployed revision.
func releaseDeployed(ctx context.Context, h ClusterHandle, namespace, release string) (bool, error) {
	records, err := h.K8sClient.CoreV1().Secrets(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: helmRecordSelector + ",status=deployed,name=" + release,
	})
	if err != nil {
		return false, fmt.Errorf("list helm releases named %s/%s: %w", namespace, release, err)
	}
	return len(records.Items) > 0, nil
}

// installOrUpgradeChart installs the chart spec describes, or upgrades its
// release when an earlier run installed it. Every addon installs its charts
// through it.
//
// Helm refuses an upgrade that does not say whether to use server-side apply,
// and go-helm-client leaves that unsaid. "auto" keeps to what the release's
// last revision used, and changes nothing about a first install.
func installOrUpgradeChart(ctx context.Context, hc helmclient.Client, spec *helmclient.ChartSpec) error {
	spec.ServerSideApply = "auto"
	_, err := hc.InstallOrUpgradeChart(ctx, spec, nil)
	return err
}

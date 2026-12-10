package addon

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	helmclient "github.com/mittwald/go-helm-client"
	helmrelease "helm.sh/helm/v4/pkg/release/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func releaseRecord(namespace, release, version, status string) *corev1.Secret {
	return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
		Name:      "sh.helm.release.v1." + release + ".v" + version,
		Namespace: namespace,
		Labels:    map[string]string{"owner": "helm", "name": release, "version": version, "status": status},
	}}
}

func k3sHelmJob(namespace, release string) *batchv1.Job {
	return &batchv1.Job{ObjectMeta: metav1.ObjectMeta{
		Name: "helm-install-" + release, Namespace: namespace,
		Labels: map[string]string{k3sChartLabel: release},
	}}
}

func TestClearPendingReleases(t *testing.T) {
	notHelm := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
		Name: "other", Namespace: "spire-system", Labels: map[string]string{"status": "pending-install"},
	}}
	h := ClusterHandle{K8sClient: fake.NewClientset(
		releaseRecord("cert-manager", "cert-manager", "1", "deployed"),
		releaseRecord("rabbitmq", "rabbitmq", "1", "failed"),
		releaseRecord("spire-system", "spire", "1", "pending-install"),
		releaseRecord("dex", "dex", "1", "deployed"),
		releaseRecord("dex", "dex", "2", "pending-upgrade"),
		releaseRecord("postgres", "postgresql", "3", "pending-rollback"),
		releaseRecord("kube-system", "traefik", "1", "pending-install"),
		k3sHelmJob("kube-system", "traefik"),
		notHelm,
	)}

	cleared, err := ClearPendingReleases(context.Background(), h)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(cleared)
	if want := []string{"dex/dex", "postgres/postgresql", "spire-system/spire"}; !reflect.DeepEqual(cleared, want) {
		t.Errorf("cleared %v, want %v", cleared, want)
	}

	left, err := h.K8sClient.CoreV1().Secrets("").List(context.Background(), metav1.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range left.Items {
		names = append(names, s.Namespace+"/"+s.Name)
	}
	slices.Sort(names)
	want := []string{
		"cert-manager/sh.helm.release.v1.cert-manager.v1",
		"dex/sh.helm.release.v1.dex.v1",
		"kube-system/sh.helm.release.v1.traefik.v1",
		"rabbitmq/sh.helm.release.v1.rabbitmq.v1",
		"spire-system/other",
	}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("secrets left %v, want %v", names, want)
	}
}

func TestClearPendingReleases_ListError(t *testing.T) {
	client := fake.NewClientset()
	client.PrependReactor("list", "secrets", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("boom")
	})
	if _, err := ClearPendingReleases(context.Background(), ClusterHandle{K8sClient: client}); err == nil {
		t.Fatal("expected the list error, got nil")
	}
}

func TestTraefikPresent(t *testing.T) {
	gv := schema.GroupVersion{Group: "traefik.io", Version: "v1alpha1"}
	withCRD := apimeta.NewDefaultRESTMapper([]schema.GroupVersion{gv})
	withCRD.Add(gv.WithKind("TLSStore"), apimeta.RESTScopeNamespace)
	noCRD := apimeta.NewDefaultRESTMapper(nil)

	for _, tc := range []struct {
		name   string
		mapper apimeta.RESTMapper
		objs   []runtime.Object
		want   bool
	}{
		{"no CRD", noCRD, nil, false},
		{"k3s bundle still installing", withCRD, []runtime.Object{k3sHelmJob("kube-system", "traefik")}, true},
		{"finished helm install", withCRD, []runtime.Object{releaseRecord("kube-system", "traefik", "1", "deployed")}, true},
		{"CRD left by an interrupted install", withCRD, nil, false},
		{"failed helm install", withCRD, []runtime.Object{releaseRecord("kube-system", "traefik", "1", "failed")}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := traefikPresent(context.Background(), ClusterHandle{
				K8sClient: fake.NewClientset(tc.objs...), RESTMapper: tc.mapper,
			})
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRemoveProbePod_WaitsUntilTheLeftoverIsGone(t *testing.T) {
	leftover := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: svProbeName, Namespace: svProbeNamespace}}
	client := fake.NewClientset(leftover)
	// As a real cluster does, report the pod as terminating for one read.
	gets := 0
	client.PrependReactor("get", "pods", func(k8stesting.Action) (bool, runtime.Object, error) {
		gets++
		return gets == 1, leftover, nil
	})

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := removeProbePod(ctx, ClusterHandle{K8sClient: client}); err != nil {
		t.Fatal(err)
	}
	if gets != 2 {
		t.Errorf("read the pod %d times, want 2", gets)
	}
	_, err := client.CoreV1().Pods(svProbeNamespace).Get(ctx, svProbeName, metav1.GetOptions{})
	if !apierrors.IsNotFound(err) {
		t.Errorf("probe pod still there: %v", err)
	}
}

func TestRemoveProbePod_NoLeftover(t *testing.T) {
	if err := removeProbePod(context.Background(), ClusterHandle{K8sClient: fake.NewClientset()}); err != nil {
		t.Fatal(err)
	}
}

// fakeHelm keeps the chart spec it is asked to install.
type fakeHelm struct {
	helmclient.Client
	spec *helmclient.ChartSpec
}

func (f *fakeHelm) InstallOrUpgradeChart(_ context.Context, spec *helmclient.ChartSpec, _ *helmclient.GenericHelmOptions) (*helmrelease.Release, error) {
	f.spec = spec
	return nil, nil
}

// Helm fails an upgrade whose server-side apply setting is not one of these.
func TestInstallOrUpgradeChart_SaysHowToApplySoAnUpgradeIsAccepted(t *testing.T) {
	hc := &fakeHelm{}
	if err := installOrUpgradeChart(context.Background(), hc, &helmclient.ChartSpec{ReleaseName: "r"}); err != nil {
		t.Fatal(err)
	}
	if hc.spec.ReleaseName != "r" || hc.spec.ServerSideApply != "auto" {
		t.Errorf("installed %q with server-side apply %q, want r with auto", hc.spec.ReleaseName, hc.spec.ServerSideApply)
	}
}

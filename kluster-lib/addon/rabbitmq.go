package addon

import (
	"context"
	"fmt"
	"time"

	helmclient "github.com/mittwald/go-helm-client"
	helmaction "helm.sh/helm/v4/pkg/action"
	helmrepo "helm.sh/helm/v4/pkg/repo/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"

	"github.com/bytepunx/kluster-lib/versions"
)

const (
	rabbitmqNamespace = "rabbitmq"
	rabbitmqRelease   = "rabbitmq"
	rabbitmqChart     = "bitnami/rabbitmq"
	rabbitmqRepoName  = "bitnami"
	rabbitmqRepoURL   = "https://charts.bitnami.com/bitnami"

	// rabbitmqImageRepo/Tag pin the broker image. Broadcom's 2025
	// restructuring of Bitnami's Docker Hub distribution removed this tag
	// from the free "bitnami" organisation; the free, frozen
	// "bitnamilegacy" organisation still serves it.
	rabbitmqImageRepo = "bitnamilegacy/rabbitmq"
	rabbitmqImageTag  = "4.1.3-debian-12-r1"

	// rabbitmqAMQPPort and rabbitmqManagementPort are the Bitnami chart's
	// default AMQP and management-API ports.
	rabbitmqAMQPPort       = 5672
	rabbitmqManagementPort = 15672
)

// RabbitMQNamespace is the shared namespace the broker runs in.
const RabbitMQNamespace = rabbitmqNamespace

// RabbitMQConnectionSecretName is the Secret the rabbitmq-topology-operator
// addon creates for every rabbitmqClusterReference.connectionSecret.
const RabbitMQConnectionSecretName = "rabbitmq-topology-operator-connection"

// RabbitMQVhost is the vhost the authstar profile provisions.
const RabbitMQVhost = "authstar"

// RabbitMQCredentialsSecretName is the Secret in RabbitMQNamespace holding
// the broker's bootstrap credential, for other profiles and projects to read
// (ADR-0009).
const RabbitMQCredentialsSecretName = "rabbitmq-credentials"

// Keys of RabbitMQCredentialsSecretName.
const (
	// RabbitMQCredentialsUsernameKey holds the bootstrap username.
	RabbitMQCredentialsUsernameKey = "username"

	// RabbitMQCredentialsPasswordKey holds the bootstrap password.
	RabbitMQCredentialsPasswordKey = "password"

	// RabbitMQCredentialsHostKey holds the broker's in-cluster DNS name.
	RabbitMQCredentialsHostKey = "host"

	// RabbitMQCredentialsAMQPURIKey holds the amqp:// URI with the credential and no vhost.
	RabbitMQCredentialsAMQPURIKey = "amqp-uri"

	// RabbitMQCredentialsManagementURIKey holds the management API's http:// URI.
	RabbitMQCredentialsManagementURIKey = "management-uri"
)

// rabbitmqValues is a Go format string: %[1]s and %[2]s are the image
// repository and tag, %[3]s and %[4]s the bootstrap username and password.
//
// global.security.allowInsecureImages is required because the chart refuses
// to install an image outside its "recognized" list, which bitnamilegacy is
// not (https://github.com/bitnami/charts/issues/30850).
//
// auth.username is the generated username, not "guest": on a fresh data
// volume Bitnami's first-boot script runs `rabbitmqctl change_password
// "$RABBITMQ_USERNAME"`, never add_user, and RabbitMQ's own bootstrap creates
// exactly the user RABBITMQ_USERNAME names, so the account exists when the
// script changes its password.
//
// customReadinessProbe is the chart's own probe, but fails while the image's
// first-boot setup runs. Setup starts the broker to change that password, then
// stops it and starts it again for good: the chart's probe passes on the first
// start, so the pod counts as ready just before its broker goes down. While
// setup runs, the container's first process is the image's entrypoint.sh.
const rabbitmqValues = `
replicaCount: 1

global:
  security:
    allowInsecureImages: true

image:
  registry: docker.io
  repository: %[1]s
  tag: %[2]s

auth:
  username: %[3]s
  password: %[4]s

persistence:
  enabled: false

metrics:
  enabled: false

customReadinessProbe:
  initialDelaySeconds: 10
  timeoutSeconds: 20
  periodSeconds: 10
  failureThreshold: 3
  exec:
    command:
      - /bin/bash
      - -ec
      - |
        if grep -q entrypoint.sh /proc/1/cmdline; then
          echo "RabbitMQ's first-boot setup is running"
          exit 1
        fi
        curl -sSf --user "%[3]s:$(< "$RABBITMQ_PASSWORD_FILE")" http://127.0.0.1:15672/api/health/checks/local-alarms
`

// RabbitMQAddon installs a plain, shared RabbitMQ broker that calls nothing
// in Signet (ADR-0009).
type RabbitMQAddon struct{}

var _ Addon = (*RabbitMQAddon)(nil)

func init() { Register(&RabbitMQAddon{}) }

func (*RabbitMQAddon) Name() string       { return "rabbitmq" }
func (*RabbitMQAddon) Requires() []string { return nil }

func (*RabbitMQAddon) Install(ctx context.Context, h ClusterHandle) error {
	if err := ensureNamespace(ctx, h, rabbitmqNamespace); err != nil {
		return fmt.Errorf("rabbitmq: ensure namespace: %w", err)
	}

	username, password, err := generateRabbitMQBootstrapCredential()
	if err != nil {
		return fmt.Errorf("rabbitmq: generate bootstrap credential: %w", err)
	}

	if err := ensureRabbitMQCredentialsSecret(ctx, h, username, password); err != nil {
		return fmt.Errorf("rabbitmq: write %s/%s: %w", rabbitmqNamespace, RabbitMQCredentialsSecretName, err)
	}

	hc, err := h.HelmClientFor(rabbitmqNamespace)
	if err != nil {
		return fmt.Errorf("rabbitmq: helm client: %w", err)
	}

	if err := hc.AddOrUpdateChartRepo(helmrepo.Entry{
		Name: rabbitmqRepoName,
		URL:  rabbitmqRepoURL,
	}); err != nil {
		return fmt.Errorf("rabbitmq: add repo: %w", err)
	}

	values := fmt.Sprintf(rabbitmqValues, rabbitmqImageRepo, rabbitmqImageTag, username, password)

	err = installOrUpgradeChart(ctx, hc, &helmclient.ChartSpec{
		ReleaseName:     rabbitmqRelease,
		ChartName:       rabbitmqChart,
		Namespace:       rabbitmqNamespace,
		Version:         versions.For("rabbitmq"),
		CreateNamespace: true,
		ValuesYaml:      values,
		WaitStrategy:    "legacy",
		DryRunStrategy:  helmaction.DryRunNone,
	})
	if err != nil {
		return fmt.Errorf("rabbitmq: helm install: %w", err)
	}

	return nil
}

// generateRabbitMQBootstrapCredential makes a fresh random username and
// password. Every `kluster up` makes a new one, since every cluster is a
// fresh install.
func generateRabbitMQBootstrapCredential() (username, password string, err error) {
	usernameSuffix, err := randomHexKey(8)
	if err != nil {
		return "", "", fmt.Errorf("generate username: %w", err)
	}
	password, err = randomHexKey(20)
	if err != nil {
		return "", "", fmt.Errorf("generate password: %w", err)
	}
	return "rmq-" + usernameSuffix, password, nil
}

// rabbitmqCredentialsData returns the contents of RabbitMQCredentialsSecretName
// for a username and password.
func rabbitmqCredentialsData(username, password string) map[string]string {
	host := fmt.Sprintf("%s.%s.svc.cluster.local", rabbitmqRelease, rabbitmqNamespace)
	return map[string]string{
		RabbitMQCredentialsUsernameKey:      username,
		RabbitMQCredentialsPasswordKey:      password,
		RabbitMQCredentialsHostKey:          host,
		RabbitMQCredentialsAMQPURIKey:       fmt.Sprintf("amqp://%s:%s@%s:%d/", username, password, host, rabbitmqAMQPPort),
		RabbitMQCredentialsManagementURIKey: fmt.Sprintf("http://%s:%d", host, rabbitmqManagementPort),
	}
}

// ensureRabbitMQCredentialsSecret creates or updates RabbitMQCredentialsSecretName.
func ensureRabbitMQCredentialsSecret(ctx context.Context, h ClusterHandle, username, password string) error {
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      RabbitMQCredentialsSecretName,
			Namespace: rabbitmqNamespace,
		},
		StringData: rabbitmqCredentialsData(username, password),
	}
	_, err := h.K8sClient.CoreV1().Secrets(rabbitmqNamespace).Create(ctx, secret, metav1.CreateOptions{})
	if apierrors.IsAlreadyExists(err) {
		_, err = h.K8sClient.CoreV1().Secrets(rabbitmqNamespace).Update(ctx, secret, metav1.UpdateOptions{})
	}
	return err
}

func (*RabbitMQAddon) Ready(ctx context.Context, h ClusterHandle) error {
	return wait.PollUntilContextTimeout(ctx, 5*time.Second, 10*time.Minute, true,
		func(ctx context.Context) (bool, error) {
			ss, err := h.K8sClient.AppsV1().StatefulSets(rabbitmqNamespace).Get(ctx, rabbitmqRelease, metav1.GetOptions{})
			if err != nil {
				return false, nil
			}
			return ss.Status.ReadyReplicas >= 1, nil
		},
	)
}

func (*RabbitMQAddon) Uninstall(_ context.Context, h ClusterHandle) error {
	hc, err := h.HelmClientFor(rabbitmqNamespace)
	if err != nil {
		return fmt.Errorf("rabbitmq: helm client: %w", err)
	}
	if err := hc.UninstallReleaseByName(rabbitmqRelease); err != nil {
		return fmt.Errorf("rabbitmq: helm uninstall: %w", err)
	}
	return nil
}

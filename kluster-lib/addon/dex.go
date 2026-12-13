package addon

import (
	"context"
	"crypto/sha1"
	"fmt"
	"slices"
	"strings"
	"time"

	helmclient "github.com/mittwald/go-helm-client"
	"golang.org/x/crypto/bcrypt"
	"gopkg.in/yaml.v3"
	helmaction "helm.sh/helm/v4/pkg/action"
	helmrepo "helm.sh/helm/v4/pkg/repo/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"

	"github.com/bytepunx/kluster-lib/provider"
	"github.com/bytepunx/kluster-lib/versions"
)

const (
	dexNamespace = "dex"
	dexRelease   = "dex"
	dexChart     = "dex/dex"
	dexRepoName  = "dex"
	dexRepoURL   = "https://charts.dexidp.io"
)

const (
	// dexDefaultUserHash is bcrypt("password"), cost 10: the documented
	// password of the default static user.
	dexDefaultUserHash   = "$2a$10$YnpYmPjuDVtDqy1tJ9e2hOk7kF6kPss2wL6Ht6EZUtC/EeX8nsWzC"
	dexDefaultUsername   = "admin"
	dexDefaultUserID     = "08a8684b-db88-4b73-90a9-3cd1661f5466"
	dexStaticClientID    = "authstar"
	dexStaticClientName  = "AuthStar Dev Client"
	dexStaticClientToken = "authstar-dev-secret"
)

// dexDefaultRedirectURIs are the static client's redirect URIs before any the
// cluster's config adds.
var dexDefaultRedirectURIs = []string{
	"http://localhost:8080/auth/callback",
	"http://localhost:3000/callback",
}

type dexValues struct {
	Config  dexConfigValues  `yaml:"config"`
	Service dexServiceValues `yaml:"service"`
}

type dexConfigValues struct {
	Issuer           string            `yaml:"issuer"`
	Storage          dexStorage        `yaml:"storage"`
	Web              dexWeb            `yaml:"web"`
	OAuth2           dexOAuth2         `yaml:"oauth2"`
	StaticClients    []dexStaticClient `yaml:"staticClients"`
	EnablePasswordDB bool              `yaml:"enablePasswordDB"`
	StaticPasswords  []dexPassword     `yaml:"staticPasswords"`
}

type dexStorage struct {
	Type string `yaml:"type"`
}

type dexWeb struct {
	HTTP string `yaml:"http"`
}

type dexOAuth2 struct {
	SkipApprovalScreen bool `yaml:"skipApprovalScreen"`
}

type dexStaticClient struct {
	ID           string   `yaml:"id"`
	RedirectURIs []string `yaml:"redirectURIs"`
	Name         string   `yaml:"name"`
	Secret       string   `yaml:"secret"`
}

type dexPassword struct {
	Email    string `yaml:"email"`
	Hash     string `yaml:"hash"`
	Username string `yaml:"username"`
	UserID   string `yaml:"userID"`
}

type dexServiceValues struct {
	Type  string `yaml:"type"`
	Ports struct {
		HTTP struct {
			Port int `yaml:"port"`
		} `yaml:"http"`
	} `yaml:"ports"`
}

// dexValuesYAML builds the dex chart's values: in-memory storage, the static
// OIDC client authstar with the default redirect URIs and cfg's, and the
// default static user followed by cfg's. A user given a password is hashed
// with bcrypt here, so each render gives a fresh salt.
func dexValuesYAML(cfg provider.DexConfig) (string, error) {
	uris := slices.Clone(dexDefaultRedirectURIs)
	for _, u := range cfg.RedirectURIs {
		if !slices.Contains(uris, u) {
			uris = append(uris, u)
		}
	}

	users := []dexPassword{{
		Email:    provider.DexDefaultUserEmail,
		Hash:     dexDefaultUserHash,
		Username: dexDefaultUsername,
		UserID:   dexDefaultUserID,
	}}
	for _, u := range cfg.StaticUsers {
		hash := u.Hash
		if hash == "" {
			b, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
			if err != nil {
				return "", fmt.Errorf("dex: hash the password of static user %q: %w", u.Email, err)
			}
			hash = string(b)
		}
		username := u.Username
		if username == "" {
			username, _, _ = strings.Cut(u.Email, "@")
		}
		userID := u.UserID
		if userID == "" {
			userID = dexUserID(u.Email)
		}
		users = append(users, dexPassword{Email: u.Email, Hash: hash, Username: username, UserID: userID})
	}

	v := dexValues{
		Config: dexConfigValues{
			Issuer:  "http://dex.dex.svc.cluster.local:5556",
			Storage: dexStorage{Type: "memory"},
			Web:     dexWeb{HTTP: "0.0.0.0:5556"},
			OAuth2:  dexOAuth2{SkipApprovalScreen: true},
			StaticClients: []dexStaticClient{{
				ID:           dexStaticClientID,
				RedirectURIs: uris,
				Name:         dexStaticClientName,
				Secret:       dexStaticClientToken,
			}},
			EnablePasswordDB: true,
			StaticPasswords:  users,
		},
		Service: dexServiceValues{Type: "ClusterIP"},
	}
	v.Service.Ports.HTTP.Port = 5556

	out, err := yaml.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("dex: marshal values: %w", err)
	}
	return string(out), nil
}

// dexUserID derives a user ID from an email, the same on every run: the SHA-1
// of the lower-cased email laid out as a version 5 UUID.
func dexUserID(email string) string {
	sum := sha1.Sum([]byte(strings.ToLower(email)))
	sum[6] = (sum[6] & 0x0f) | 0x50
	sum[8] = (sum[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

type DexAddon struct{}

var _ Addon = (*DexAddon)(nil)

func init() { Register(&DexAddon{}) }

func (*DexAddon) Name() string       { return "dex" }
func (*DexAddon) Requires() []string { return []string{"traefik-tls"} }

func (*DexAddon) Install(ctx context.Context, h ClusterHandle) error {
	hc, err := h.HelmClientFor(dexNamespace)
	if err != nil {
		return fmt.Errorf("dex: helm client: %w", err)
	}

	if err := hc.AddOrUpdateChartRepo(helmrepo.Entry{
		Name: dexRepoName,
		URL:  dexRepoURL,
	}); err != nil {
		return fmt.Errorf("dex: add repo: %w", err)
	}

	values, err := dexValuesYAML(h.Config.Dex)
	if err != nil {
		return err
	}

	err = installOrUpgradeChart(ctx, hc, &helmclient.ChartSpec{
		ReleaseName:     dexRelease,
		ChartName:       dexChart,
		Namespace:       dexNamespace,
		Version:         versions.For("dex"),
		CreateNamespace: true,
		ValuesYaml:      values,
		WaitStrategy:    "legacy",
		DryRunStrategy:  helmaction.DryRunNone,
	})
	if err != nil {
		return fmt.Errorf("dex: helm install: %w", err)
	}

	return nil
}

func (*DexAddon) Ready(ctx context.Context, h ClusterHandle) error {
	return wait.PollUntilContextTimeout(ctx, 5*time.Second, 10*time.Minute, true,
		func(ctx context.Context) (bool, error) {
			d, err := h.K8sClient.AppsV1().Deployments(dexNamespace).Get(ctx, dexRelease, metav1.GetOptions{})
			if err != nil {
				return false, nil
			}
			return d.Status.ReadyReplicas >= 1, nil
		},
	)
}

func (*DexAddon) Uninstall(_ context.Context, h ClusterHandle) error {
	hc, err := h.HelmClientFor(dexNamespace)
	if err != nil {
		return fmt.Errorf("dex: helm client: %w", err)
	}
	if err := hc.UninstallReleaseByName(dexRelease); err != nil {
		return fmt.Errorf("dex: helm uninstall: %w", err)
	}
	return nil
}

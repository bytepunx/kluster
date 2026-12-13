package provider

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"k8s.io/client-go/rest"
)

type Provider interface {
	Create(ctx context.Context, cfg ClusterConfig) error
	Delete(ctx context.Context, name string) error
	List(ctx context.Context) ([]ClusterInfo, error)
	Kubeconfig(ctx context.Context, name string) ([]byte, error)
	RESTConfig(ctx context.Context, name string) (*rest.Config, error)
}

type ClusterConfig struct {
	Name        string
	K3sVersion  string
	TrustDomain string
	Profiles    []string
	Addons      []string
	// PostgresResourcesPreset sizes the postgres addon's primary through the
	// Bitnami chart's primary.resourcesPreset; empty keeps the chart's default.
	PostgresResourcesPreset string
	// Dex adds redirect URIs and static users to the dex addon's defaults.
	Dex DexConfig
}

// DexConfig holds what the dex addon adds to its defaults: redirect URIs for
// the static client authstar, and static users for its password database.
type DexConfig struct {
	RedirectURIs []string
	StaticUsers  []DexStaticUser
}

// DexStaticUser is one user of Dex's password database. Exactly one of Hash, a
// bcrypt hash, and Password, which the dex addon hashes at install, is set.
// Username and UserID are optional.
type DexStaticUser struct {
	Email    string
	Hash     string
	Password string
	Username string
	UserID   string
}

// DexDefaultUserEmail is the email of the static user the dex addon always
// creates; a configured user may not take it.
const DexDefaultUserEmail = "admin@example.com"

// PostgresResourcesPresets lists the values PostgresResourcesPreset accepts
// besides empty: the Bitnami chart's presets, smallest first, and none.
var PostgresResourcesPresets = []string{"nano", "micro", "small", "medium", "large", "xlarge", "2xlarge", "none"}

// Validate reports the first setting of c that kluster cannot act on.
func (c ClusterConfig) Validate() error {
	if c.PostgresResourcesPreset != "" && !slices.Contains(PostgresResourcesPresets, c.PostgresResourcesPreset) {
		return fmt.Errorf("postgres resources preset %q is not valid: use one of %s, or leave it unset for the chart's default",
			c.PostgresResourcesPreset, strings.Join(PostgresResourcesPresets, ", "))
	}
	return c.Dex.Validate()
}

// Validate reports the first Dex setting kluster cannot act on.
func (d DexConfig) Validate() error {
	for _, raw := range d.RedirectURIs {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return fmt.Errorf("dex redirect URI %q is not an absolute URL: fix dex.redirect-uris in kluster.yaml, such as https://app.example.test/callback", raw)
		}
	}
	seen := map[string]bool{strings.ToLower(DexDefaultUserEmail): true}
	for i, u := range d.StaticUsers {
		if strings.TrimSpace(u.Email) == "" {
			return fmt.Errorf("dex static user %d has no email: set email on each entry of dex.static-users in kluster.yaml", i+1)
		}
		key := strings.ToLower(u.Email)
		if seen[key] {
			if key == strings.ToLower(DexDefaultUserEmail) {
				return fmt.Errorf("dex static user %q is kluster's default user: give the entry in dex.static-users in kluster.yaml another email", u.Email)
			}
			return fmt.Errorf("dex static user %q is listed twice: remove one entry from dex.static-users in kluster.yaml", u.Email)
		}
		seen[key] = true
		switch {
		case u.Hash == "" && u.Password == "":
			return fmt.Errorf("dex static user %q has neither hash nor password: set one of them in dex.static-users in kluster.yaml", u.Email)
		case u.Hash != "" && u.Password != "":
			return fmt.Errorf("dex static user %q has both hash and password: keep one of them in dex.static-users in kluster.yaml", u.Email)
		case u.Hash != "":
			if _, err := bcrypt.Cost([]byte(u.Hash)); err != nil || len(u.Hash) != 60 {
				return fmt.Errorf("dex static user %q has a hash that is not a 60-character bcrypt hash: fix it in dex.static-users in kluster.yaml, or give password instead", u.Email)
			}
		}
	}
	return nil
}

// DefaultTrustDomain is used wherever a caller doesn't set
// ClusterConfig.TrustDomain. Defined once here — rather than re-hardcoded at
// each addon/profile call site — since addon and profile packages can't
// import kluster-lib/cluster (which imports them) to share a constant
// defined there instead.
const DefaultTrustDomain = "dev.cluster.local"

// TrustDomainOrDefault returns c.TrustDomain, falling back to
// DefaultTrustDomain when unset.
func (c ClusterConfig) TrustDomainOrDefault() string {
	if c.TrustDomain == "" {
		return DefaultTrustDomain
	}
	return c.TrustDomain
}

type ClusterInfo struct {
	Name    string
	Running bool
	Age     time.Duration
}

package profile

import (
	"context"
	"fmt"

	"github.com/bytepunx/kluster-lib/addon"
	"github.com/bytepunx/kluster-lib/provider"
)

// SpireProfile bootstraps SPIFFE/SPIRE workload identity plus the cert-manager
// and Traefik TLS plumbing built on top of it. It does not install Signet
// itself — see the separate "signet" profile, which depends on this one for
// workload identity.
type SpireProfile struct{}

var _ Profile = (*SpireProfile)(nil)

func init() { Register(&SpireProfile{}) }

func (*SpireProfile) Name() string               { return "spire" }
func (*SpireProfile) RequiresProfiles() []string { return nil }
func (*SpireProfile) Addons() []string {
	return []string{"cert-manager", "spire", "traefik-tls"}
}

// Configure proves SVID issuance end to end with a probe pod (ADR-0005). The
// kluster-workload ClusterSPIFFEID the probe relies on is applied by the spire
// addon's Install, so addons installed after spire, such as signet, get their
// SVIDs before their own Ready runs.
func (*SpireProfile) Configure(ctx context.Context, h addon.ClusterHandle, cfg provider.ClusterConfig) error {
	if err := addon.ProbeSVID(ctx, h, cfg.TrustDomainOrDefault()); err != nil {
		return fmt.Errorf("spire: SVID probe: %w", err)
	}
	return nil
}

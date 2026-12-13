package addon

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"gopkg.in/yaml.v3"

	"github.com/bytepunx/kluster-lib/provider"
)

// renderDex renders the dex values for cfg and parses them back.
func renderDex(t *testing.T, cfg provider.DexConfig) dexValues {
	t.Helper()
	out, err := dexValuesYAML(cfg)
	if err != nil {
		t.Fatalf("dexValuesYAML: %v", err)
	}
	var v dexValues
	if err := yaml.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("values do not parse: %v\n%s", err, out)
	}
	return v
}

func findDexUser(t *testing.T, v dexValues, email string) dexPassword {
	t.Helper()
	for _, u := range v.Config.StaticPasswords {
		if u.Email == email {
			return u
		}
	}
	t.Fatalf("no static user %q in %+v", email, v.Config.StaticPasswords)
	return dexPassword{}
}

func TestDexDefaultUserHashMatchesDocumentedPassword(t *testing.T) {
	if len(dexDefaultUserHash) != 60 {
		t.Fatalf("default hash is %d characters, want 60", len(dexDefaultUserHash))
	}
	if err := bcrypt.CompareHashAndPassword([]byte(dexDefaultUserHash), []byte("password")); err != nil {
		t.Fatalf("default hash does not match \"password\": %v", err)
	}
}

func TestDexValuesWithoutSettings(t *testing.T) {
	v := renderDex(t, provider.DexConfig{})

	if v.Config.Issuer != "http://dex.dex.svc.cluster.local:5556" {
		t.Errorf("issuer = %q", v.Config.Issuer)
	}
	if v.Config.Storage.Type != "memory" || v.Config.Web.HTTP != "0.0.0.0:5556" || !v.Config.OAuth2.SkipApprovalScreen || !v.Config.EnablePasswordDB {
		t.Errorf("config = %+v, want memory storage, web on 0.0.0.0:5556, approval skipped, password DB on", v.Config)
	}
	if v.Service.Type != "ClusterIP" || v.Service.Ports.HTTP.Port != 5556 {
		t.Errorf("service = %+v, want ClusterIP on 5556", v.Service)
	}

	if len(v.Config.StaticClients) != 1 {
		t.Fatalf("static clients = %+v, want one", v.Config.StaticClients)
	}
	c := v.Config.StaticClients[0]
	want := []string{"http://localhost:8080/auth/callback", "http://localhost:3000/callback"}
	if c.ID != "authstar" || c.Name != "AuthStar Dev Client" || c.Secret != "authstar-dev-secret" || !slices.Equal(c.RedirectURIs, want) {
		t.Errorf("static client = %+v, want authstar with %v", c, want)
	}

	if len(v.Config.StaticPasswords) != 1 {
		t.Fatalf("static users = %+v, want one", v.Config.StaticPasswords)
	}
	u := v.Config.StaticPasswords[0]
	if u.Email != "admin@example.com" || u.Username != "admin" || u.UserID != "08a8684b-db88-4b73-90a9-3cd1661f5466" {
		t.Errorf("default user = %+v", u)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte("password")); err != nil {
		t.Errorf("default user's rendered hash does not match \"password\": %v", err)
	}
}

func TestDexValuesAppendRedirectURIs(t *testing.T) {
	v := renderDex(t, provider.DexConfig{RedirectURIs: []string{
		"https://app.broadkeep.test/callback",
		"http://localhost:3000/callback",
		"http://localhost:9000/cb",
	}})
	want := []string{
		"http://localhost:8080/auth/callback",
		"http://localhost:3000/callback",
		"https://app.broadkeep.test/callback",
		"http://localhost:9000/cb",
	}
	if got := v.Config.StaticClients[0].RedirectURIs; !slices.Equal(got, want) {
		t.Errorf("redirect URIs = %v, want %v", got, want)
	}
}

func TestDexValuesUserByHashKeptVerbatim(t *testing.T) {
	hash := dexDefaultUserHash
	v := renderDex(t, provider.DexConfig{StaticUsers: []provider.DexStaticUser{{
		Email: "smoke@broadkeep.local", Hash: hash, Username: "smoke", UserID: "u-1",
	}}})
	if len(v.Config.StaticPasswords) != 2 || v.Config.StaticPasswords[0].Email != "admin@example.com" {
		t.Fatalf("static users = %+v, want the default first, then the configured one", v.Config.StaticPasswords)
	}
	u := findDexUser(t, v, "smoke@broadkeep.local")
	if u.Hash != hash || u.Username != "smoke" || u.UserID != "u-1" {
		t.Errorf("user = %+v, want the hash, username, and user ID as given", u)
	}
}

func TestDexValuesUserByPasswordIsHashed(t *testing.T) {
	v := renderDex(t, provider.DexConfig{StaticUsers: []provider.DexStaticUser{{
		Email: "Smoke@BroadKeep.local", Password: "s3cret",
	}}})
	u := findDexUser(t, v, "Smoke@BroadKeep.local")
	if strings.Contains(u.Hash, "s3cret") {
		t.Fatalf("hash holds the password in clear: %q", u.Hash)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte("s3cret")); err != nil {
		t.Errorf("hash does not match the password: %v", err)
	}
	if u.Username != "Smoke" {
		t.Errorf("username = %q, want the email's local part", u.Username)
	}
	if u.UserID != dexUserID("smoke@broadkeep.local") {
		t.Errorf("user ID = %q, want the one derived from the email", u.UserID)
	}
}

func TestDexUserIDIsDeterministicUUID(t *testing.T) {
	a := dexUserID("smoke@broadkeep.local")
	if a != dexUserID("smoke@broadkeep.local") || a != dexUserID("SMOKE@broadkeep.local") {
		t.Errorf("user ID differs between calls for one email: %q", a)
	}
	if a == dexUserID("other@broadkeep.local") {
		t.Errorf("two emails share user ID %q", a)
	}
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(a) {
		t.Errorf("user ID %q is not a version 5 UUID", a)
	}
}

func TestDexConfigValidate(t *testing.T) {
	valid := dexDefaultUserHash
	tests := []struct {
		name    string
		cfg     provider.DexConfig
		wantErr string
	}{
		{name: "empty", cfg: provider.DexConfig{}},
		{name: "valid", cfg: provider.DexConfig{
			RedirectURIs: []string{"https://app.example.test/callback"},
			StaticUsers: []provider.DexStaticUser{
				{Email: "a@example.test", Hash: valid},
				{Email: "b@example.test", Password: "pw"},
			},
		}},
		{name: "relative redirect URI", cfg: provider.DexConfig{RedirectURIs: []string{"/callback"}}, wantErr: "not an absolute URL"},
		{name: "no email", cfg: provider.DexConfig{StaticUsers: []provider.DexStaticUser{{Password: "pw"}}}, wantErr: "has no email"},
		{name: "neither hash nor password", cfg: provider.DexConfig{StaticUsers: []provider.DexStaticUser{{Email: "a@example.test"}}}, wantErr: "neither hash nor password"},
		{name: "both hash and password", cfg: provider.DexConfig{StaticUsers: []provider.DexStaticUser{{Email: "a@example.test", Hash: valid, Password: "pw"}}}, wantErr: "both hash and password"},
		{name: "59-character hash", cfg: provider.DexConfig{StaticUsers: []provider.DexStaticUser{{Email: "a@example.test", Hash: valid[:59]}}}, wantErr: "60-character bcrypt hash"},
		{name: "not bcrypt", cfg: provider.DexConfig{StaticUsers: []provider.DexStaticUser{{Email: "a@example.test", Hash: strings.Repeat("x", 60)}}}, wantErr: "60-character bcrypt hash"},
		{name: "duplicate email", cfg: provider.DexConfig{StaticUsers: []provider.DexStaticUser{
			{Email: "a@example.test", Password: "pw"}, {Email: "A@example.test", Password: "pw"},
		}}, wantErr: "listed twice"},
		{name: "default user's email", cfg: provider.DexConfig{StaticUsers: []provider.DexStaticUser{{Email: "admin@example.com", Password: "pw"}}}, wantErr: "default user"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := provider.ClusterConfig{Dex: tt.cfg}.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Validate() = %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

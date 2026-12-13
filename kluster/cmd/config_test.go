package cmd

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/kluster-lib/provider"
	"github.com/spf13/viper"
)

// loadConfig writes content to a kluster.yaml in a temporary folder and
// returns a Viper that has read it.
func loadConfig(t *testing.T, content string) *viper.Viper {
	t.Helper()
	path := filepath.Join(t.TempDir(), "kluster.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return v
}

func TestDexConfigWithBlock(t *testing.T) {
	v := loadConfig(t, `
name: dev
dex:
  redirect-uris:
    - https://app.example.test/callback
    - http://localhost:5173/auth/callback
  static-users:
    - email: Smoke@BroadKeep.local
      hash: "$2a$10$YnpYmPjuDVtDqy1tJ9e2hOk7kF6kPss2wL6Ht6EZUtC/EeX8nsWzC"
      username: smoke
      user-id: 1b4e28ba-2fa1-11d2-883f-0016d3cca427
    - email: dev@example.test
      password: s3cret
`)
	got, err := dexConfig(v)
	if err != nil {
		t.Fatalf("dexConfig: %v", err)
	}
	want := provider.DexConfig{
		RedirectURIs: []string{"https://app.example.test/callback", "http://localhost:5173/auth/callback"},
		StaticUsers: []provider.DexStaticUser{
			{
				Email:    "Smoke@BroadKeep.local",
				Hash:     "$2a$10$YnpYmPjuDVtDqy1tJ9e2hOk7kF6kPss2wL6Ht6EZUtC/EeX8nsWzC",
				Username: "smoke",
				UserID:   "1b4e28ba-2fa1-11d2-883f-0016d3cca427",
			},
			{Email: "dev@example.test", Password: "s3cret"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("dexConfig = %+v, want %+v", got, want)
	}
}

func TestDexConfigWithoutBlock(t *testing.T) {
	got, err := dexConfig(loadConfig(t, "name: dev\nprofile: authstar\n"))
	if err != nil {
		t.Fatalf("dexConfig: %v", err)
	}
	if !reflect.DeepEqual(got, provider.DexConfig{}) {
		t.Errorf("dexConfig = %+v, want no Dex settings", got)
	}
}

func TestDexConfigUnknownKey(t *testing.T) {
	for name, content := range map[string]string{
		"block": "dex:\n  redirect-uri: https://app.example.test/callback\n",
		"user":  "dex:\n  static-users:\n    - email: dev@example.test\n      passwd: s3cret\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := dexConfig(loadConfig(t, content))
			if err == nil {
				t.Fatal("dexConfig accepted an unknown key")
			}
			if !strings.Contains(err.Error(), "dex block of kluster.yaml") {
				t.Errorf("error %q does not name the dex block of kluster.yaml", err)
			}
		})
	}
}

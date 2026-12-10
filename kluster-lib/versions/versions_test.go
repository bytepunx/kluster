package versions

import (
	"context"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func catalogEntry(t *testing.T, addon string) (int, Entry) {
	t.Helper()
	for i, e := range Catalog {
		if e.Addon == addon {
			return i, e
		}
	}
	t.Fatalf("Catalog has no %q entry", addon)
	return -1, Entry{}
}

func TestCatalogPinsSpireAndSpireCRDsFromHardenedRepo(t *testing.T) {
	crdsIdx, crds := catalogEntry(t, "spire-crds")
	spireIdx, spire := catalogEntry(t, "spire")

	for _, e := range []Entry{crds, spire} {
		if e.Source != SourceHelm {
			t.Errorf("%s: Source = %v, want SourceHelm", e.Addon, e.Source)
		}
		if e.RepoURL != "https://spiffe.github.io/helm-charts-hardened" {
			t.Errorf("%s: RepoURL = %q, want the hardened repository", e.Addon, e.RepoURL)
		}
		if e.ChartName != e.Addon {
			t.Errorf("%s: ChartName = %q, want %q", e.Addon, e.ChartName, e.Addon)
		}
	}
	if crdsIdx > spireIdx {
		t.Errorf("spire-crds at %d is listed after spire at %d; it must come first", crdsIdx, spireIdx)
	}
}

const fixtureIndex = `
apiVersion: v1
entries:
  spire:
    - version: 0.30.4
    - version: 0.32.0-rc.1
    - version: 0.31.1
    - version: 0.9.0
  spire-crds:
    - version: 0.5.0
    - version: 0.6.1
`

func TestLatestStablePicksNewestStableChart(t *testing.T) {
	var idx repoIndex
	if err := yaml.Unmarshal([]byte(fixtureIndex), &idx); err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	for chart, want := range map[string]string{"spire": "0.31.1", "spire-crds": "0.6.1"} {
		got, err := latestStable(idx, chart)
		if err != nil {
			t.Fatalf("latestStable(%q): %v", chart, err)
		}
		if got != want {
			t.Errorf("latestStable(%q) = %q, want %q", chart, got, want)
		}
	}
	if _, err := latestStable(idx, "absent"); err == nil {
		t.Error("latestStable on an absent chart returned no error")
	}
}

// oldPinFile is a chart-versions.yaml written before spire moved to the
// hardened charts: it pins every other addon but has no spire-crds.
func oldPinFile() File {
	f := File{Charts: map[string]string{}}
	for _, e := range Catalog {
		f.Charts[e.Addon] = "1.0.0"
	}
	delete(f.Charts, "spire-crds")
	f.Charts["spire"] = "0.13.0"
	return f
}

func TestMissingNamesCatalogEntriesAbsentFromFile(t *testing.T) {
	if got := Missing(oldPinFile()); !slices.Equal(got, []string{"spire-crds"}) {
		t.Errorf("Missing = %v, want [spire-crds]", got)
	}
	full := oldPinFile()
	full.Charts["spire-crds"] = "0.6.1"
	if got := Missing(full); len(got) != 0 {
		t.Errorf("Missing on a complete file = %v, want none", got)
	}
}

func TestEnsureBringsStaleSpirePinsForward(t *testing.T) {
	for name, tc := range map[string]struct {
		spire, crds         string // pins in the file; empty is absent
		wantSpire, wantCRDs string
		wantStderr          []string
	}{
		"pin file from before the hardened charts": {
			"0.13.0", "", "0.31.1", "0.6.1",
			[]string{"spire 0.31.1 (was 0.13.0)", "spire-crds 0.6.1 (was unpinned)"},
		},
		"old spire with spire-crds present": {
			"0.13.0", "0.6.1", "0.31.1", "0.6.1",
			[]string{"spire 0.31.1 (was 0.13.0)"},
		},
		"spire just below the oldest supported": {
			"0.31.0", "0.6.1", "0.31.1", "0.6.1",
			[]string{"spire 0.31.1 (was 0.31.0)"},
		},
		"old spire-crds": {
			"0.31.1", "0.5.0", "0.31.1", "0.6.1",
			[]string{"spire-crds 0.6.1 (was 0.5.0)"},
		},
		"spire not a version": {
			"latest", "0.6.1", "0.31.1", "0.6.1",
			[]string{"spire 0.31.1 (was latest)"},
		},
		"newer spire without spire-crds keeps its spire": {
			"0.40.0", "", "0.40.0", "0.6.1",
			[]string{"spire-crds 0.6.1 (was unpinned)"},
		},
		"oldest supported":     {"0.31.1", "0.6.1", "0.31.1", "0.6.1", nil},
		"newer than supported": {"0.40.0", "0.10.0", "0.40.0", "0.10.0", nil},
	} {
		t.Run(name, func(t *testing.T) {
			f := oldPinFile()
			f.Charts["spire"] = tc.spire
			if tc.crds != "" {
				f.Charts["spire-crds"] = tc.crds
			}
			want := maps.Clone(f.Charts)
			want["spire"], want["spire-crds"] = tc.wantSpire, tc.wantCRDs

			stderr := ensureWith(t, f)

			saved, err := Load()
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if !maps.Equal(saved.Charts, want) {
				t.Errorf("saved pins = %v, want %v", saved.Charts, want)
			}
			for addon, v := range want {
				if got := For(addon); got != v {
					t.Errorf("For(%q) = %q, want %q", addon, got, v)
				}
			}
			if len(tc.wantStderr) == 0 && stderr != "" {
				t.Errorf("stderr = %q, want nothing", stderr)
			}
			if len(tc.wantStderr) > 0 && !strings.Contains(stderr, Path()) {
				t.Errorf("stderr = %q, want it to name %s", stderr, Path())
			}
			for _, w := range tc.wantStderr {
				if !strings.Contains(stderr, w) {
					t.Errorf("stderr = %q, want %q", stderr, w)
				}
			}
		})
	}
}

func TestEnsureFailsWhenBroughtForwardPinsCannotBeSaved(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file modes")
	}
	t.Setenv("HOME", t.TempDir())
	if err := Save(oldPinFile()); err != nil {
		t.Fatalf("save fixture pin file: %v", err)
	}
	if err := os.Chmod(Path(), 0o400); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	if _, err := Ensure(context.Background()); err == nil {
		t.Error("Ensure returned no error on a stale, read-only pin file")
	}
}

func TestEnsureWarnsWhenPinFileLacksCatalogEntry(t *testing.T) {
	f := oldPinFile()
	delete(f.Charts, "dex")

	stderr := ensureWith(t, f)

	if !strings.Contains(stderr, "pins no version for dex") || !strings.Contains(stderr, "kluster charts update") {
		t.Errorf("stderr = %q, want a warning naming dex and kluster charts update", stderr)
	}
}

// ensureWith runs Ensure against f as the pin file and returns its stderr.
func ensureWith(t *testing.T, f File) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	if err := Save(f); err != nil {
		t.Fatalf("save fixture pin file: %v", err)
	}
	return captureStderr(t, func() {
		fetched, err := Ensure(context.Background())
		if err != nil {
			t.Fatalf("Ensure: %v", err)
		}
		if fetched {
			t.Error("Ensure fetched although a pin file exists")
		}
	})
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	orig := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = orig }()
	fn()
	_ = w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read stderr: %v", err)
	}
	return string(out)
}

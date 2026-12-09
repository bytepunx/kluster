package versions

import (
	"context"
	"io"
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

func TestEnsureWarnsWhenPinFileLacksCatalogEntry(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := Save(oldPinFile()); err != nil {
		t.Fatalf("save fixture pin file: %v", err)
	}

	stderr := captureStderr(t, func() {
		fetched, err := Ensure(context.Background())
		if err != nil {
			t.Fatalf("Ensure: %v", err)
		}
		if fetched {
			t.Error("Ensure fetched although a pin file exists")
		}
	})

	if !strings.Contains(stderr, "spire-crds") || !strings.Contains(stderr, "kluster charts update") {
		t.Errorf("stderr = %q, want a warning naming spire-crds and kluster charts update", stderr)
	}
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

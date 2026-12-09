package addon

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
)

// crossAddonUse is one place an addon's code reaches into another addon.
type crossAddonUse struct {
	needs string // the addon that must be installed first
	via   string // the function, string, or identifier that shows it
}

// signetEntryPoints are the functions outside signet_admin.go's private
// helpers that talk to Signet. Every function declared in signet_admin.go
// counts too; the generic helpers in signet.go (ensureNamespace,
// randomHexKey) do not.
var signetEntryPoints = []string{"SeedSignetSecret", "SeedSignetAdminTokenSecret"}

// crossAddonUses reports, per addon type name, each use its methods make,
// directly or through package-level functions they call, of another addon:
// a Signet call or Signet's in-cluster address (needs "signet"), or the
// rabbitmq addon's credentials Secret (needs "rabbitmq").
func crossAddonUses(files map[string]*ast.File) map[string][]crossAddonUse {
	funcs := map[string]*ast.FuncDecl{}
	methods := map[string][]*ast.FuncDecl{}
	signetFuncs := map[string]bool{}
	for _, n := range signetEntryPoints {
		signetFuncs[n] = true
	}
	for name, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if fd.Recv == nil {
				funcs[fd.Name.Name] = fd
				if filepath.Base(name) == "signet_admin.go" {
					signetFuncs[fd.Name.Name] = true
				}
				continue
			}
			if t := receiverType(fd); t != "" {
				methods[t] = append(methods[t], fd)
			}
		}
	}

	out := map[string][]crossAddonUse{}
	for typ, ms := range methods {
		seen := map[string]bool{}
		var uses []crossAddonUse
		add := func(u crossAddonUse) {
			if !slices.Contains(uses, u) {
				uses = append(uses, u)
			}
		}
		var visit func(body ast.Node)
		visit = func(body ast.Node) {
			ast.Inspect(body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.Ident:
					switch {
					case signetFuncs[n.Name]:
						add(crossAddonUse{needs: "signet", via: n.Name})
					case n.Name == "RabbitMQCredentialsSecretName":
						add(crossAddonUse{needs: "rabbitmq", via: n.Name})
					case funcs[n.Name] != nil && !seen[n.Name]:
						seen[n.Name] = true
						visit(funcs[n.Name])
					}
				case *ast.BasicLit:
					if n.Kind == token.STRING && strings.Contains(n.Value, "signet.signet.svc") {
						add(crossAddonUse{needs: "signet", via: n.Value})
					}
				}
				return true
			})
		}
		for _, m := range ms {
			visit(m.Body)
		}
		if len(uses) > 0 {
			out[typ] = uses
		}
	}
	return out
}

// receiverType is the name of a method's receiver type, without the pointer.
func receiverType(fd *ast.FuncDecl) string {
	t := fd.Recv.List[0].Type
	if s, ok := t.(*ast.StarExpr); ok {
		t = s.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// missingRequires lists, as "<addon>: uses <needs> (<via>) but Requires() lacks it",
// each cross-addon use an addon does not declare. names maps an addon's type
// name to its registered name, and requires maps that name to its Requires().
// An addon's use of itself is never reported.
func missingRequires(uses map[string][]crossAddonUse, names map[string]string, requires map[string][]string) []string {
	var problems []string
	for typ, us := range uses {
		name, ok := names[typ]
		if !ok {
			continue
		}
		for _, u := range us {
			if u.needs == name || slices.Contains(requires[name], u.needs) {
				continue
			}
			problems = append(problems, name+": uses "+u.needs+" ("+u.via+") but Requires() lacks it")
		}
	}
	sort.Strings(problems)
	return problems
}

func parseSources(t *testing.T, sources map[string]string) map[string]*ast.File {
	t.Helper()
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for name, src := range sources {
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		files[name] = f
	}
	return files
}

// TestAddonsRequireWhatTheyCall fails when a registered addon calls into
// Signet, or reads the rabbitmq addon's credentials Secret, without naming
// that addon in Requires() (ADR-0009).
func TestAddonsRequireWhatTheyCall(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{}
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		sources[p] = string(b)
	}

	names := map[string]string{}
	requires := map[string][]string{}
	for _, a := range All() {
		names[reflect.TypeOf(a).Elem().Name()] = a.Name()
		requires[a.Name()] = a.Requires()
	}

	for _, p := range missingRequires(crossAddonUses(parseSources(t, sources)), names, requires) {
		t.Error(p)
	}
}

// TestMissingRequiresReportsAnUndeclaredSignetCall proves the check above
// bites: an addon that seeds a Signet secret without requiring signet, even
// through a helper, is reported, and one that requires it is not.
func TestMissingRequiresReportsAnUndeclaredSignetCall(t *testing.T) {
	files := parseSources(t, map[string]string{
		"signet_admin.go": `package addon
func pushSignetSecret() {}
func SeedSignetSecret() { pushSignetSecret() }`,
		"broker.go": `package addon
type Broker struct{}
func (*Broker) Install() { seed() }
func seed() { SeedSignetSecret() }`,
		"declared.go": `package addon
type Declared struct{}
func (*Declared) Install() { SeedSignetSecret() }`,
		"plain.go": `package addon
type Plain struct{}
func (*Plain) Install() { ensureNamespace() }
func ensureNamespace() {}`,
	})
	names := map[string]string{"Broker": "broker", "Declared": "declared", "Plain": "plain"}
	requires := map[string][]string{"declared": {"signet"}}

	got := missingRequires(crossAddonUses(files), names, requires)
	want := []string{"broker: uses signet (SeedSignetSecret) but Requires() lacks it"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("missingRequires = %q, want %q", got, want)
	}
}

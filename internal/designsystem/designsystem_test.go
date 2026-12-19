package designsystem

// Go translation of tests/unit/test_design_system.py (one test per Python test,
// same names in Go form), plus model conformance of Step.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/abakuc/design-system/internal/pyerr"
	"github.com/abakuc/design-system/internal/pyjson"
)

func repoRoot(t *testing.T) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../.."))
}

// raises runs f and returns the Python exception it raised, if any.
func raises(f func()) (exc *pyerr.Exception) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*pyerr.Exception)
			if !ok {
				panic(r)
			}
			exc = e
		}
	}()
	f()
	return nil
}

func copyInto(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// copyRoot is DesignSystemTests.copy: typography, tokens, package.json and LICENSE.
func copyRoot(t *testing.T) string {
	root := repoRoot(t)
	r := t.TempDir()
	for _, name := range []string{"typography", "tokens", "components"} {
		copyInto(t, filepath.Join(root, name), filepath.Join(r, name))
	}
	for _, name := range []string{"package.json", "LICENSE"} {
		copyInto(t, filepath.Join(root, name), filepath.Join(r, name))
	}
	return r
}

func firstAsset(t *testing.T, r string) string {
	matches, _ := filepath.Glob(filepath.Join(r, "typography/katagami/assets/*.woff2"))
	if len(matches) == 0 {
		t.Fatal("no assets")
	}
	return matches[0]
}

func expectClass(t *testing.T, exc *pyerr.Exception, class, contains string) {
	t.Helper()
	if exc == nil {
		t.Fatalf("expected %s, nothing raised", class)
	}
	if exc.Class != class || !strings.Contains(exc.Msg, contains) {
		t.Fatalf("expected %s containing %q, got %v", class, contains, exc)
	}
}

func writeLock(t *testing.T, r string, edit func(lock *pyjson.Object)) {
	p := filepath.Join(r, "typography/katagami/fonts.lock.json")
	d := readJSON(p).(*pyjson.Object)
	edit(d)
	if err := os.WriteFile(p, []byte(pyjson.Dumps(d, pyjson.Options{Indent: -1})), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAssetsAndRoles(t *testing.T) {
	root := repoRoot(t)
	if n := pyjson.Len(idx(Verify(root), "assets")); n != 8 {
		t.Fatalf("assets = %d", n)
	}
	tokens := idx(readJSON(filepath.Join(root, "tokens/typography.json")), "tokens")
	if !strings.Contains(Resolve(tokens, "font-financial", nil), "Katagami Mono") {
		t.Fatal("financial values must use Katagami Mono")
	}
	if Resolve(tokens, "font-code", nil) != Resolve(tokens, "font-terminal", nil) {
		t.Fatal("code and terminal differ")
	}
}

func TestCorruptFontFails(t *testing.T) {
	r := copyRoot(t)
	os.WriteFile(firstAsset(t, r), []byte("bad"), 0o644)
	expectClass(t, raises(func() { Verify(r) }), "ValueError", "digest")
}

func TestMissingLicenseFails(t *testing.T) {
	r := copyRoot(t)
	os.Remove(filepath.Join(r, "typography/katagami/OFL.txt"))
	expectClass(t, raises(func() { Verify(r) }), "FileNotFoundError", "")
}

func TestMissingAssetFails(t *testing.T) {
	r := copyRoot(t)
	os.Remove(firstAsset(t, r))
	expectClass(t, raises(func() { Verify(r) }), "FileNotFoundError", "")
}

func TestDuplicateFaceFails(t *testing.T) {
	r := copyRoot(t)
	writeLock(t, r, func(d *pyjson.Object) {
		assets := idx(d, "assets").([]any)
		assets[1] = assets[0]
	})
	expectClass(t, raises(func() { Verify(r) }), "ValueError", "duplicate")
}

func TestWrongWeightFails(t *testing.T) {
	r := copyRoot(t)
	writeLock(t, r, func(d *pyjson.Object) {
		asset := idx(d, "assets").([]any)[0].(*pyjson.Object)
		asset.Set("weight", []any{pyjson.Int(100), pyjson.Int(1000)})
	})
	expectClass(t, raises(func() { Verify(r) }), "ValueError", "")
}

func TestCSSDriftFails(t *testing.T) {
	r := copyRoot(t)
	os.WriteFile(filepath.Join(r, "typography/fonts.css"), nil, 0o644)
	expectClass(t, raises(func() { Verify(r) }), "ValueError", "stale")
}

func TestAliasCyclesAndMissingTokensFail(t *testing.T) {
	for _, doc := range []string{`{"a":"var(--b)","b":"var(--a)"}`, `{"a":"var(--missing)"}`} {
		tokens := pyjson.Loads(doc, false)
		expectClass(t, raises(func() { Resolve(tokens, "a", nil) }), "ValueError", "")
	}
}

func TestDuplicateJSONFails(t *testing.T) {
	r := copyRoot(t)
	p := filepath.Join(r, "tokens/typography.json")
	os.WriteFile(p, []byte(`{"schema_version":1,"schema_version":2}`), 0o644)
	expectClass(t, raises(func() { readJSON(p) }), "ValueError", "duplicate")
}

func TestDeterministicRelocatableBuild(t *testing.T) {
	r := copyRoot(t)
	a := Build(r, filepath.Join(r, "a"))
	b := Build(r, filepath.Join(r, "b"))
	if !pyjson.Equal(a, b) {
		t.Fatal("manifests differ")
	}
	css := readText(filepath.Join(r, "a/abakuc.css"))
	if strings.Contains(css, "https:") || !strings.Contains(css, "./fonts/") {
		t.Fatal("CSS must use relative font URLs")
	}
	if !bytes.Equal(readBytes(filepath.Join(r, "a/checksums.sha256")), readBytes(filepath.Join(r, "b/checksums.sha256"))) {
		t.Fatal("checksums differ")
	}
	if exists(filepath.Join(r, "a/index.html")) || exists(filepath.Join(r, "a/subset-origin.py")) {
		t.Fatal("specimen or transformation script leaked into dist")
	}
	var size int64
	filepath.WalkDir(filepath.Join(r, "a"), func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			info, _ := d.Info()
			size += info.Size()
		}
		return nil
	})
	if size >= 3*1024*1024 {
		t.Fatalf("dist is %d bytes", size)
	}
}

func TestPolicyRejectsWrongRoleAndUnboundRelease(t *testing.T) {
	original := map[string]string{"selected": "no", "role": "interface", "family": "sans", "pinned": "no"}
	got, accepted := Step("typography", original, "Select", map[string]string{"role": "machine", "family": "sans", "pinned": "yes"})
	if accepted || !sameMap(got, original) {
		t.Fatal("wrong role accepted")
	}
	state := map[string]string{"stage": "candidate", "current": "no", "verified": "no", "reviewed": "no"}
	got, accepted = Step("design-system", state, "Admit", map[string]string{"current": "yes", "verified": "yes", "reviewed": "no"})
	if accepted || !sameMap(got, state) {
		t.Fatal("unreviewed release admitted")
	}
}

var forbiddenImport = regexp.MustCompile(`(?:from|import) (?:vinculum|holodeck|alcove|starbase)\b|"[^"]*/(?:vinculum|holodeck|alcove|starbase)(?:/[^"]*)?"`)

func TestNoApplicationDependencies(t *testing.T) {
	root := repoRoot(t)
	p := readJSON(filepath.Join(root, "package.json"))
	if deps := pyjson.GetDefault(p, "dependencies", pyjson.NewObject()); pyjson.Len(deps) != 0 {
		t.Fatal("runtime dependencies present")
	}
	scripts := idx(p, "scripts").(*pyjson.Object)
	for _, name := range []string{"postinstall", "preinstall", "install"} {
		if scripts.Has(name) {
			t.Fatalf("install hook %s", name)
		}
	}
	var sources []string
	for _, pattern := range []string{"scripts/*.py", "cmd/*/*.go", "internal/*/*.go"} {
		m, _ := filepath.Glob(filepath.Join(root, pattern))
		sources = append(sources, m...)
	}
	if len(sources) == 0 {
		t.Fatal("no sources found")
	}
	for _, file := range sources {
		if forbiddenImport.Match(readBytes(file)) {
			t.Fatalf("%s imports an application", file)
		}
	}
}

func TestWrongSemanticAliasFails(t *testing.T) {
	r := copyRoot(t)
	p := filepath.Join(r, "tokens/typography.json")
	d := readJSON(p).(*pyjson.Object)
	idx(d, "tokens").(*pyjson.Object).Set("font-interface", "var(--font-mono)")
	os.WriteFile(p, []byte(pyjson.Dumps(d, pyjson.Options{Indent: -1})), 0o644)
	expectClass(t, raises(func() { TokenCSS(r) }), "ValueError", "unapproved semantic")
}

func sameMap(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

type modelIR struct {
	Inputs []struct {
		Name   string            `json:"name"`
		Values map[string]string `json:"values"`
	} `json:"inputs"`
	States      []map[string]string `json:"states"`
	Transitions []struct {
		Accepted bool `json:"accepted"`
		Event    int  `json:"event"`
		Next     int  `json:"next"`
		State    int  `json:"state"`
	} `json:"transitions"`
}

func mismatches(t *testing.T, model, path string) (rows, found int) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var ir modelIR
	if err := json.Unmarshal(data, &ir); err != nil {
		t.Fatal(err)
	}
	for _, row := range ir.Transitions {
		event := ir.Inputs[row.Event]
		next, accepted := Step(model, ir.States[row.State], event.Name, event.Values)
		if !sameMap(next, ir.States[row.Next]) || accepted != row.Accepted {
			found++
		}
	}
	return len(ir.Transitions), found
}

// TestStepConformsToModels is proofs/check.py's implementation-conformance step for
// the Go reducer: every transition of each model, compiled by the pinned docs
// checker and frozen in the comparison corpus, must agree with Step, and every
// guard-removal mutant must disagree somewhere.
func TestStepConformsToModels(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "comparison/design-system-build/corpus/models")
	for model, mutants := range map[string]int{"typography": 2, "design-system": 3} {
		rows, found := mismatches(t, model, filepath.Join(dir, model, "ir.json"))
		if found != 0 || rows == 0 {
			t.Fatalf("%s: %d of %d transitions differ", model, found, rows)
		}
		for i := 0; i < mutants; i++ {
			if _, found := mismatches(t, model, filepath.Join(dir, model+"-mutant-"+string(rune('0'+i)), "ir.json")); found == 0 {
				t.Fatalf("%s mutant %d survived", model, i)
			}
		}
	}
}

func TestCataloguePreservesSourceHTML(t *testing.T) {
	root := copyRoot(t)
	copyInto(t, filepath.Join(repoRoot(t), "specimens"), filepath.Join(root, "specimens"))
	BuildPreview(root)
	headers := readText(filepath.Join(root, "preview-dist", "_headers"))
	for _, route := range []string{"/", "/index.html"} {
		if !strings.Contains(headers, "\n"+route+"\n  Cache-Control: public, no-transform, max-age=0, must-revalidate\n") {
			t.Errorf("missing transformation protection for %s", route)
		}
	}
}

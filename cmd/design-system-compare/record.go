package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// candidateFiles are the Go sources of the candidate: go.mod and every file of
// cmd/design-system and internal/ (tests and test data included). The harness in
// cmd/design-system-compare and the corpus are not part of the candidate.
func candidateFiles(repo string) []string {
	files := []string{"go.mod"}
	if _, err := os.Stat(filepath.Join(repo, "go.sum")); err == nil {
		files = append(files, "go.sum")
	}
	for _, dir := range []string{"cmd/design-system", "internal"} {
		files = append(files, walk(repo, dir)...)
	}
	sort.Strings(files)
	return files
}

func walk(repo, dir string) []string {
	var out []string
	check(filepath.WalkDir(filepath.Join(repo, dir), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(repo, path)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	}))
	sort.Strings(out)
	return out
}

// digest is "sha256:" + SHA-256 of json.dumps({"files": {path: "sha256:"+hex}},
// sort_keys=True, separators=(",", ":")).
func digest(repo string, files []string) string {
	var b bytes.Buffer
	b.WriteString(`{"files":{`)
	for i, f := range files {
		data, err := os.ReadFile(filepath.Join(repo, f))
		check(err)
		if i > 0 {
			b.WriteByte(',')
		}
		key, _ := json.Marshal(f)
		fmt.Fprintf(&b, `%s:"sha256:%s"`, key, sum(data))
	}
	b.WriteString("}}")
	return "sha256:" + sum(b.Bytes())
}

type controlResult struct {
	ID     string   `json:"id"`
	Kind   string   `json:"kind"`
	Change string   `json:"change"`
	Cases  []string `json:"cases"`
	Caught bool     `json:"caught"`
	Found  int      `json:"differences_found"`
}

type sourceMutant struct {
	id, file, old, new string
	cases              []string
}

var sourceMutants = []sourceMutant{
	{"zip-level-9", "internal/archive/archive.go", "zdeflate.Deflate(e.Data, 6)", "zdeflate.Deflate(e.Data, 9)", []string{"state-python-ref"}},
	{"deflate-chain", "internal/zdeflate/deflate.go", "chainLength >>= 2", "chainLength >>= 3", []string{"seeded-large-readme"}},
	{"tar-mode", "internal/designsystem/pack.go", "Data: data, Mode: 0o644", "Data: data, Mode: 0o664", []string{"state-python-ref"}},
	{"manifest-self-entry", "internal/designsystem/build.go", "\tfiles.Set(\"manifest.json\", Sha(readBytes(manifestPath)))\n", "", []string{"state-python-ref"}},
	{"ensure-ascii", "internal/pyjson/pyjson.go", "case r >= ' ' && r <= '~':", "case r >= ' ' && r < 0x80 || r > 0x7f && r < 0x100:", []string{"package-unicode"}},
	{"float-repr", "internal/pyjson/pyjson.go", "if -4 < decpt && decpt <= 16 {", "if -4 < decpt && decpt <= 17 {", []string{"package-numbers"}},
	{"mono-weight", "internal/designsystem/fonts.go", "\t\t\ttop = 700\n", "\t\t\ttop = 900\n", []string{"state-python-ref"}},
	{"universal-newlines", "internal/designsystem/files.go", "\treturn strings.ReplaceAll(s, \"\\r\", \"\\n\")\n", "\treturn s\n", []string{"cr-only-source"}},
	{"family-role", "internal/designsystem/policy.go", "\"documentation\": \"text\"", "\"documentation\": \"sans\"", []string{"state-python-ref"}},
	{"checker-binding", "internal/designsystem/admit.go", "pyjson.Equal(get(proof, \"checker_sha256\"), digest(\"proofs/check.py\"))", "true", []string{"admit-checker-mismatch"}},
	{"required-order", "cmd/design-system/args.go", "for _, o := range options {\n\t\tif _, ok := values[o.dest]; !ok {", "for i := len(options) - 1; i >= 0; i-- {\n\t\to := options[i]\n\t\tif _, ok := values[o.dest]; !ok {", []string{"admit-args-none"}},
	{"accept-encoding", "internal/designsystem/checklive.go", "req.Header.Set(\"Accept-Encoding\", \"identity\")", "req.Header.Set(\"Accept-Encoding\", \"gzip\")", []string{"live-ok"}},
}

var observationControls = []struct {
	id, change string
	cases      []string
}{
	{"tamper-file", "flip the digest of one file in the Go tree snapshot", []string{"state-python-ref"}},
	{"tamper-stderr", "append a line to the last step's Go stderr", []string{"verify-unsupported-lock"}},
	{"tamper-exit", "change the last step's Go exit status", []string{"admit-denied-tag"}},
	{"tamper-requests", "drop the last request the Go run sent", []string{"live-ok"}},
}

func tamper(kind string, r *runResult) {
	last := len(r.Steps) - 1
	switch kind {
	case "tamper-file":
		keys := unionKeys(r.Tree, nil)
		for _, k := range keys {
			if strings.HasPrefix(r.Tree[k], "file ") {
				r.Tree[k] += "x"
				return
			}
		}
	case "tamper-stderr":
		r.Steps[last].Stderr += "extra\n"
	case "tamper-exit":
		r.Steps[last].Exit++
	case "tamper-requests":
		if len(r.Requests) > 0 {
			r.Requests = r.Requests[:len(r.Requests)-1]
		}
	}
}

func (h *harness) casesByID(ids []string) []caseSpec {
	var out []caseSpec
	for _, id := range ids {
		found := false
		for _, c := range h.corpus.Cases {
			if c.ID == id {
				out = append(out, c)
				found = true
			}
		}
		if !found {
			fail("control names unknown case %s", id)
		}
	}
	return out
}

func (h *harness) runControls() []controlResult {
	var results []controlResult
	for _, m := range sourceMutants {
		dir := filepath.Join(h.work, "mutants", m.id)
		os.RemoveAll(dir)
		for _, f := range candidateFiles(h.repo) {
			data, err := os.ReadFile(filepath.Join(h.repo, f))
			check(err)
			if f == m.file {
				if n := bytes.Count(data, []byte(m.old)); n != 1 {
					fail("mutant %s: %q occurs %d times in %s", m.id, m.old, n, f)
				}
				data = bytes.Replace(data, []byte(m.old), []byte(m.new), 1)
			}
			check(os.MkdirAll(filepath.Dir(filepath.Join(dir, f)), 0o755))
			check(os.WriteFile(filepath.Join(dir, f), data, 0o644))
		}
		bin := filepath.Join(dir, "design-system")
		cmd := exec.Command("go", "build", "-trimpath", "-o", bin, "./cmd/design-system")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			fail("mutant %s does not build: %v\n%s", m.id, err, out)
		}
		diffs := h.compareAll(h.casesByID(m.cases), bin)
		results = append(results, controlResult{ID: m.id, Kind: "candidate source mutant", Change: m.file + ": " + m.old + " -> " + m.new, Cases: m.cases, Caught: len(diffs) > 0, Found: len(diffs)})
		fmt.Printf("control %-22s caught=%v (%d differences)\n", m.id, len(diffs) > 0, len(diffs))
	}
	for _, o := range observationControls {
		h.tamper = o.id
		diffs := h.compareAll(h.casesByID(o.cases), h.binary)
		h.tamper = ""
		results = append(results, controlResult{ID: o.id, Kind: "observation channel", Change: o.change, Cases: o.cases, Caught: len(diffs) > 0, Found: len(diffs)})
		fmt.Printf("control %-22s caught=%v (%d differences)\n", o.id, len(diffs) > 0, len(diffs))
	}
	return results
}

func (h *harness) writeRecord(path string, cases []caseSpec, diffs []string, controls []controlResult) {
	cand := candidateFiles(h.repo)
	corpus := walk(h.repo, corpusDir)
	caught := 0
	for _, c := range controls {
		if c.Caught {
			caught++
		}
	}
	differed := map[string]bool{}
	for _, d := range diffs {
		differed[strings.SplitN(d, ":", 2)[0]] = true
	}
	var ids []string
	for _, c := range cases {
		ids = append(ids, c.ID)
	}
	head := strings.TrimSpace(output(exec.Command("git", "-C", h.repo, "rev-parse", "HEAD")))
	rec := map[string]any{
		"component":                "design-system-build",
		"python_ref":               h.corpus.PythonRef,
		"python_files":             pythonFiles,
		"candidate_digest":         digest(h.repo, cand),
		"candidate_files":          cand,
		"candidate_computed_at":    head,
		"corpus_digest":            digest(h.repo, corpus),
		"corpus_files":             corpus,
		"cases":                    len(cases),
		"case_ids":                 ids,
		"matched":                  len(cases) - len(differed),
		"differed":                 len(differed),
		"differences":              nonNil(diffs),
		"negative_controls":        controls,
		"negative_controls_caught": fmt.Sprintf("%d/%d", caught, len(controls)),
		"tools": map[string]string{
			"python": h.pyVer + " (" + h.python + ")",
			"go":     h.goVer,
		},
		"normalisations": []string{
			"A Python traceback is compared by its final line; the Go command prints only that line.",
			"json.decoder.JSONDecodeError and UnicodeDecodeError are compared by class: their messages differ between CPython versions and decoders.",
			"subprocess.CalledProcessError (check-package when pack fails) is compared by class: the message names the interpreter or binary.",
			"argparse errors are compared by their 'error:' line; the usage lines name the program (admit-release.py vs design-system admit-release). --help is compared from its options section.",
			"check-live requests are compared by method, host, target, Connection: close and the sorted header lines the origin received.",
		},
		"outside_domain": h.corpus.Outside,
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	check(err)
	check(os.WriteFile(path, append(data, '\n'), 0o644))
}

var pythonFiles = []string{
	"scripts/admit-release.py", "scripts/build-preview.py", "scripts/build.py", "scripts/check-live.py",
	"scripts/check-package.py", "scripts/design_system.py", "scripts/generate-tokens", "scripts/pack.py",
	"scripts/policy.py", "scripts/verify-fonts", "tests/unit/test_design_system.py",
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

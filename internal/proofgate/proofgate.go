// Package proofgate calls the abakuc/docs Go proof evaluator (the proofgate
// command built from the pinned docs checkout's proofs/go) in place of the docs
// Python modules that proofs/check.py imported: prepare.verify_tools,
// gate.compile_case and gate.proof. Each call is one proofgate process. A
// proofgate failure prints the Python exception line ("ValueError: ...") and
// exits 1; it is raised here as that same exception, so the checker ends as the
// Python checker did when the same exception escaped the imported function.
package proofgate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/abakuc/design-system/internal/pyerr"
	"github.com/abakuc/design-system/internal/pyjson"
)

// Locate is $PROOFGATE when set, else the proofgate binary next to the running
// executable (where cmd/proof-run and `make proof` build it).
func Locate() string {
	if v := os.Getenv("PROOFGATE"); v != "" {
		return v
	}
	exe, err := os.Executable()
	if err != nil {
		pyerr.Raise("RuntimeError", err.Error())
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	return filepath.Join(filepath.Dir(exe), "proofgate")
}

// Gate runs proofgate with --evaluator set to the docs proofs directory.
type Gate struct {
	Bin       string
	Evaluator string
}

func (g Gate) run(capture bool, args ...string) []byte {
	argv := append([]string{"--evaluator", g.Evaluator}, args...)
	cmd := exec.Command(g.Bin, argv...)
	var stdout, stderr bytes.Buffer
	if capture {
		cmd.Stdout = &stdout
	} else {
		cmd.Stdout = os.Stdout
	}
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.Bytes()
	}
	if _, ok := err.(*exec.ExitError); !ok {
		panic(pyerr.OS(unwrap(err), g.Bin))
	}
	panic(exception(stderr.String()))
}

func unwrap(err error) error {
	if e, ok := err.(*exec.Error); ok {
		return e.Err
	}
	if e, ok := err.(*os.PathError); ok {
		return e.Err
	}
	return err
}

// exception turns proofgate's final stderr line ("Class: message" or "Class")
// into the Python exception it reports.
func exception(stderr string) *pyerr.Exception {
	lines := strings.Split(strings.TrimRight(stderr, "\n"), "\n")
	line := lines[len(lines)-1]
	if class, msg, ok := strings.Cut(line, ": "); ok && !strings.ContainsAny(class, " \t") {
		return &pyerr.Exception{Class: class, Msg: msg}
	}
	if line != "" && !strings.ContainsAny(line, " \t") {
		return &pyerr.Exception{Class: line}
	}
	return &pyerr.Exception{Class: "RuntimeError", Msg: "proofgate failed: " + strings.TrimSpace(stderr)}
}

// Tools is prepare.verify_tools(tools, platform): the verified allium and bend paths.
type Tools struct {
	Root, Platform, Allium, Bend string
}

// VerifyTools is prepare.verify_tools(tools, platform).
func (g Gate) VerifyTools(tools, platform string) Tools {
	var paths struct{ Allium, Bend string }
	if err := json.Unmarshal(g.run(true, "verify-tools", "--tools", tools, "--platform", platform), &paths); err != nil {
		pyerr.Raise("RuntimeError", "proofgate verify-tools answer: "+err.Error())
	}
	return Tools{Root: tools, Platform: platform, Allium: paths.Allium, Bend: paths.Bend}
}

// CompileCase is gate.compile_case(tools, source, json.loads(initial), directory):
// it writes the case directory and returns the IR JSON document.
func (g Gate) CompileCase(tools Tools, source []byte, initial, directory string) []byte {
	file, err := os.CreateTemp("", "proof-source-*.allium")
	if err != nil {
		panic(pyerr.OS(unwrap(err), os.TempDir()))
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(source); err != nil {
		file.Close()
		panic(pyerr.OS(unwrap(err), file.Name()))
	}
	if err := file.Close(); err != nil {
		panic(pyerr.OS(unwrap(err), file.Name()))
	}
	return g.run(true, "compile-case", "--tools", tools.Root, "--platform", tools.Platform,
		"--source", file.Name(), "--initial", initial, "--output", directory)
}

// Proof is gate.proof(bend, path, directory, label, reject, kernel); an empty
// kernel is kernel=None and a nil reject is reject=None.
func (g Gate) Proof(bend, path, directory, label string, reject []string, kernel string) {
	args := []string{"proof", "--bend", bend, "--path", path, "--directory", directory, "--label", label}
	for _, marker := range reject {
		args = append(args, "--reject", marker)
	}
	if kernel != "" {
		args = append(args, "--kernel", kernel)
	}
	g.run(false, args...)
}

// IR is the part of the compiled IR the checker reads.
type IR struct {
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

// DecodeIR reads compile_case's IR.
func DecodeIR(data []byte) IR {
	var ir IR
	if err := json.Unmarshal(data, &ir); err != nil {
		pyerr.Raise("TypeError", "unsupported IR document: "+err.Error())
	}
	return ir
}

// CheckerFiles are the sources the proof checker is built from, relative to the
// repository root: go.mod and the non-test Go files of cmd/proof-check and of the
// module packages it imports (TestCheckerFilesAreTheBuildClosure holds this list
// to `go list -deps`).
var CheckerPackages = []string{
	"cmd/proof-check",
	"internal/archive",
	"internal/designsystem",
	"internal/difflib",
	"internal/proofgate",
	"internal/pyerr",
	"internal/pyjson",
	"internal/zdeflate",
}

// CheckerFiles lists the checker's source files under root, sorted.
func CheckerFiles(root string) []string {
	files := []string{"go.mod"}
	if _, err := os.Stat(filepath.Join(root, "go.sum")); err == nil {
		files = append(files, "go.sum")
	}
	for _, dir := range CheckerPackages {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			panic(pyerr.OS(unwrap(err), filepath.Join(root, dir)))
		}
		for _, e := range entries {
			name := e.Name()
			if e.Type().IsRegular() && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
				files = append(files, dir+"/"+name)
			}
		}
	}
	sort.Strings(files)
	return files
}

// CheckerDigest is the checker_sha256 the Go checker records and admit-release
// requires: "sha256:" + sha256 of json.dumps({"files": {path: "sha256:"+hex}},
// sort_keys=True, separators=(",", ":")) over CheckerFiles. It replaces the digest
// of proofs/check.py: it binds every source file the checker binary is built from,
// where the Python digest bound the one script (not scripts/policy.py it imported).
func CheckerDigest(root string) string {
	files := pyjson.NewObject()
	for _, rel := range CheckerFiles(root) {
		sum := sha256.Sum256(pyerr.ReadBytes(filepath.Join(root, rel)))
		files.Set(rel, "sha256:"+hex.EncodeToString(sum[:]))
	}
	doc := pyjson.NewObject()
	doc.Set("files", files)
	text := pyjson.Dumps(doc, pyjson.Options{SortKeys: true, Indent: -1})
	text = compact(text)
	sum := sha256.Sum256([]byte(text))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// compact rewrites json.dumps' default ", "/": " separators to ","/":" outside
// strings (the paths and digests contain neither).
func compact(s string) string {
	var b strings.Builder
	in := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		b.WriteByte(c)
		switch {
		case in && c == '\\':
			i++
			b.WriteByte(s[i])
		case c == '"':
			in = !in
		case !in && (c == ',' || c == ':') && i+1 < len(s) && s[i+1] == ' ':
			i++
		}
	}
	return b.String()
}

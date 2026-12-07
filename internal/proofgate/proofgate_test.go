package proofgate

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestCheckerFilesAreTheBuildClosure holds CheckerPackages to the module packages
// cmd/proof-check is actually built from, so checker_sha256 cannot silently stop
// binding a source file.
func TestCheckerFilesAreTheBuildClosure(t *testing.T) {
	root := repoRoot(t)
	cmd := exec.Command("go", "list", "-deps", "-f", "{{if .Module}}{{if .Module.Main}}{{.Dir}}{{end}}{{end}}", "./cmd/proof-check")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, dir := range strings.Fields(string(out)) {
		rel, err := filepath.Rel(root, dir)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, filepath.ToSlash(rel))
	}
	sort.Strings(got)
	if !reflect.DeepEqual(got, CheckerPackages) {
		t.Fatalf("CheckerPackages = %v, build closure = %v", CheckerPackages, got)
	}
}

// TestCheckerDigest checks the digest construction against a value computed with
// json.dumps({"files": ...}, sort_keys=True, separators=(",", ":")).
func TestCheckerDigest(t *testing.T) {
	root := t.TempDir()
	write := func(rel, text string) {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module m\n")
	for _, dir := range CheckerPackages {
		write(dir+"/a.go", "package a\n")
		write(dir+"/a_test.go", "package a\n")
		write(dir+"/notes.txt", "x\n")
	}
	files := CheckerFiles(root)
	if len(files) != 1+len(CheckerPackages) {
		t.Fatalf("files = %v", files)
	}
	// /usr/bin/python3 -c 'import hashlib,json;h=lambda b:"sha256:"+hashlib.sha256(b).hexdigest();
	// f={"go.mod":h(b"module m\n")};[f.__setitem__(d+"/a.go",h(b"package a\n")) for d in PACKAGES];
	// print(h(json.dumps({"files":f},sort_keys=True,separators=(",",":")).encode()))'
	if got, want := CheckerDigest(root), checkerDigestVector; got != want {
		t.Fatalf("CheckerDigest = %s, want %s", got, want)
	}
	write("cmd/proof-check/a.go", "package b\n")
	if CheckerDigest(root) == checkerDigestVector {
		t.Fatal("a changed checker source did not change the digest")
	}
}

func TestException(t *testing.T) {
	for line, want := range map[string]string{
		"ValueError: BendTT kernel digest mismatch\n":                        "ValueError: BendTT kernel digest mismatch",
		"KeyError: 'rules'\n":                                                "KeyError: 'rules'",
		"FileNotFoundError: [Errno 2] No such file or directory: 'x.json'\n": "FileNotFoundError: [Errno 2] No such file or directory: 'x.json'",
		"StopIteration\n":                                                    "StopIteration",
		"proofgate compile-case: -tools is required\n":                       "RuntimeError: proofgate failed: proofgate compile-case: -tools is required",
	} {
		if got := exception(line).Error(); got != want {
			t.Errorf("exception(%q) = %q, want %q", line, got, want)
		}
	}
}

const checkerDigestVector = "sha256:aad036c589a2c0e8bdb2bbcb3d3f2f9d2bef0537932cd3bd392eed6c82f0e7e5"

// Command design-system-compare runs the legacy Python scripts and the Go
// design-system command on the frozen corpus in comparison/design-system-build and
// compares stdout, stderr, exit status, every file left in the case tree and, for
// check-live, the HTTP requests each sent to the mocked origins.
//
// Each case starts from a repository state taken with git archive (the scripts
// always come from the Python reference commit), applies its seeded mutations and
// runs its steps once with each implementation at the same absolute path, so paths
// in messages agree without rewriting. Normalisations (all documented in the
// record's "normalisations"): a Python traceback is compared by its final line,
// classes whose message depends on the CPython version or the command line by class
// only, argparse errors by their "error:" line, --help by its option lines, and
// HTTP requests by method, target and sorted headers.
//
// Usage (from the repository root):
//
//	go run ./cmd/design-system-compare -python /usr/bin/python3 -work DIR [-record FILE] [-controls]
package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

type caseSpec struct {
	ID        string     `json:"id"`
	Note      string     `json:"note,omitempty"`
	Inputs    string     `json:"inputs,omitempty"`
	Mutations []mutation `json:"mutations,omitempty"`
	Steps     []step     `json:"steps"`
	Live      *liveSpec  `json:"live,omitempty"`
}

type step struct {
	Cmd  string   `json:"cmd"`
	Args []string `json:"args,omitempty"`
	Cwd  string   `json:"cwd,omitempty"`
	Help bool     `json:"help,omitempty"`
}

type corpusFile struct {
	PythonRef string     `json:"python_ref"`
	Cases     []caseSpec `json:"cases"`
	Outside   []string   `json:"outside_domain"`
}

var scripts = map[string]string{
	"build":           "scripts/build.py",
	"build-preview":   "scripts/build-preview.py",
	"verify-fonts":    "scripts/verify-fonts",
	"generate-tokens": "scripts/generate-tokens",
	"pack":            "scripts/pack.py",
	"check-package":   "scripts/check-package.py",
	"check-live":      "scripts/check-live.py",
	"admit-release":   "scripts/admit-release.py",
}

// classOnly are exception classes whose message is compared by class only: JSON
// decode messages differ between CPython versions, UnicodeDecodeError positions
// are reported differently, and CalledProcessError names the interpreter command.
var classOnly = map[string]bool{
	"json.decoder.JSONDecodeError":  true,
	"UnicodeDecodeError":            true,
	"subprocess.CalledProcessError": true,
}

type observation struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	Exit     int    `json:"exit"`
	Duration string `json:"-"`
}

type runResult struct {
	Steps    []observation
	Tree     map[string]string
	Requests []string
}

type harness struct {
	repo     string
	python   string
	binary   string
	work     string
	corpus   corpusFile
	baseMu   sync.Mutex
	bases    map[string]string
	tamper   string // observation-channel negative control
	goVer    string
	pyVer    string
	verbose  bool
	parallel int
	summary  map[string]string
	sumMu    sync.Mutex
}

func main() {
	python := flag.String("python", "/usr/bin/python3", "reference interpreter")
	work := flag.String("work", "", "scratch directory (created; must not be inside the repository)")
	record := flag.String("record", "", "write the comparison record here")
	controls := flag.Bool("controls", false, "also run the negative controls")
	only := flag.String("cases", "", "regexp selecting case ids")
	parallel := flag.Int("parallel", runtime.NumCPU(), "cases run at once")
	verbose := flag.Bool("v", false, "print each case")
	flag.Parse()
	if *work == "" {
		fail("-work is required")
	}
	repo, err := os.Getwd()
	check(err)
	h := &harness{repo: repo, python: *python, work: *work, bases: map[string]string{}, summary: map[string]string{}, verbose: *verbose, parallel: *parallel}
	check(os.MkdirAll(h.work, 0o755))
	data, err := os.ReadFile(filepath.Join(repo, corpusDir, "cases.json"))
	check(err)
	check(json.Unmarshal(data, &h.corpus))
	h.pyVer = strings.TrimSpace(output(exec.Command(h.python, "--version")))
	h.goVer = runtime.Version()
	h.binary = filepath.Join(h.work, "bin", "design-system")
	build(repo, h.binary)

	cases := h.corpus.Cases
	if *only != "" {
		re := regexp.MustCompile(*only)
		var sel []caseSpec
		for _, c := range cases {
			if re.MatchString(c.ID) {
				sel = append(sel, c)
			}
		}
		cases = sel
	}
	start := time.Now()
	diffs := h.compareAll(cases, h.binary)
	fmt.Printf("%d cases, %d matched, %d differed (%s)\n", len(cases), len(cases)-len(diffs), len(diffs), time.Since(start).Round(time.Second))
	for _, d := range diffs {
		fmt.Println("DIFFERENCE", d)
	}
	var controlsRun []controlResult
	if *controls {
		controlsRun = h.runControls()
	}
	if *record != "" {
		h.writeRecord(*record, cases, diffs, controlsRun)
	}
	caught := true
	for _, c := range controlsRun {
		caught = caught && c.Caught
	}
	if len(diffs) > 0 || !caught {
		os.Exit(1)
	}
}

const corpusDir = "comparison/design-system-build/corpus"

func build(repo, out string) {
	cmd := exec.Command("go", "build", "-trimpath", "-o", out, "./cmd/design-system")
	cmd.Dir = repo
	cmd.Env = append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0")
	if b, err := cmd.CombinedOutput(); err != nil {
		fail("go build: %v\n%s", err, b)
	}
}

func (h *harness) compareAll(cases []caseSpec, binary string) []string {
	var mu sync.Mutex
	var diffs []string
	sem := make(chan struct{}, h.parallel)
	var wg sync.WaitGroup
	for i := range cases {
		c := cases[i]
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			d := h.compareCase(c, binary)
			mu.Lock()
			defer mu.Unlock()
			if h.verbose {
				status := "match"
				if len(d) > 0 {
					status = "DIFFER"
				}
				fmt.Printf("%-44s %s %s\n", c.ID, status, h.summary[c.ID])
			}
			for _, x := range d {
				diffs = append(diffs, c.ID+": "+x)
			}
		}()
	}
	wg.Wait()
	sort.Strings(diffs)
	return diffs
}

func (h *harness) compareCase(c caseSpec, binary string) []string {
	root := filepath.Join(h.work, "cases", c.ID, "root")
	py, err := h.runCase(c, root, "python", binary)
	if err != nil {
		return []string{"python run: " + err.Error()}
	}
	check(os.Rename(root, root+".python"))
	if h.verbose {
		var parts []string
		for _, o := range py.Steps {
			parts = append(parts, fmt.Sprintf("[%d %s]", o.Exit, strings.TrimSpace(normaliseStderr(o.Stderr))))
		}
		h.sumMu.Lock()
		h.summary[c.ID] = strings.Join(parts, " ")
		h.sumMu.Unlock()
	}
	gor, err := h.runCase(c, root, "go", binary)
	if err != nil {
		return []string{"go run: " + err.Error()}
	}
	check(os.Rename(root, root+".go"))
	if h.tamper != "" {
		tamper(h.tamper, gor)
	}
	var diffs []string
	for i := range c.Steps {
		s := c.Steps[i]
		p, g := py.Steps[i], gor.Steps[i]
		if p.Exit != g.Exit {
			diffs = append(diffs, fmt.Sprintf("step %d %s: exit %d vs %d", i, s.Cmd, p.Exit, g.Exit))
		}
		ps, gs := normaliseStderr(p.Stderr), normaliseStderr(g.Stderr)
		if ps != gs {
			diffs = append(diffs, fmt.Sprintf("step %d %s: stderr %q vs %q", i, s.Cmd, ps, gs))
		}
		po, gout := p.Stdout, g.Stdout
		if s.Help {
			po, gout = optionLines(po), optionLines(gout)
		}
		if po != gout {
			diffs = append(diffs, fmt.Sprintf("step %d %s: stdout %q vs %q", i, s.Cmd, clip(po), clip(gout)))
		}
	}
	for _, k := range unionKeys(py.Tree, gor.Tree) {
		if py.Tree[k] != gor.Tree[k] {
			diffs = append(diffs, fmt.Sprintf("file %s: %q vs %q", k, py.Tree[k], gor.Tree[k]))
		}
	}
	if strings.Join(py.Requests, "\n") != strings.Join(gor.Requests, "\n") {
		diffs = append(diffs, fmt.Sprintf("requests differ: %d vs %d\n%s\n---\n%s", len(py.Requests), len(gor.Requests), clip(strings.Join(py.Requests, "\n")), clip(strings.Join(gor.Requests, "\n"))))
	}
	if len(diffs) == 0 {
		os.RemoveAll(root + ".python")
		os.RemoveAll(root + ".go")
	}
	return diffs
}

func clip(s string) string {
	if len(s) > 4000 {
		return s[:4000] + "..."
	}
	return s
}

func unionKeys(a, b map[string]string) []string {
	set := map[string]bool{}
	for k := range a {
		set[k] = true
	}
	for k := range b {
		set[k] = true
	}
	var keys []string
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

var excReLine = regexp.MustCompile(`^([A-Za-z_][\w.]*)(?::\s(.*))?$`)

// normaliseStderr keeps what both implementations promise to reproduce: the final
// line of a Python traceback (by class alone for classOnly), the "error:" line of
// an argparse failure without the program name, and any other text as is.
func normaliseStderr(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	last := lines[len(lines)-1]
	if strings.HasPrefix(s, "Traceback (most recent call last):") || (len(lines) == 1 && excReLine.MatchString(last) && strings.Contains(last, "Error")) {
		m := excReLine.FindStringSubmatch(last)
		if m != nil && classOnly[m[1]] {
			return "exception " + m[1]
		}
		return "exception " + last
	}
	if strings.HasPrefix(s, "usage: ") {
		if i := strings.Index(last, ": error: "); i >= 0 {
			return "argparse" + last[i:]
		}
	}
	return s
}

func optionLines(s string) string {
	if i := strings.Index(s, "\noptions:\n"); i >= 0 {
		return s[i:]
	}
	return s
}

func (h *harness) base(commit string) string {
	h.baseMu.Lock()
	defer h.baseMu.Unlock()
	if dir, ok := h.bases[commit]; ok {
		return dir
	}
	dir := filepath.Join(h.work, "base", commit)
	os.RemoveAll(dir)
	check(os.MkdirAll(dir, 0o755))
	extract(h.repo, commit, "", dir)
	if commit != h.corpus.PythonRef {
		check(os.RemoveAll(filepath.Join(dir, "scripts")))
		extract(h.repo, h.corpus.PythonRef, "scripts", dir)
	}
	// The Go command finds the root by its go.mod; the case tree is its root.
	goMod, err := os.ReadFile(filepath.Join(h.repo, "go.mod"))
	check(err)
	check(os.WriteFile(filepath.Join(dir, "go.mod"), goMod, 0o644))
	h.bases[commit] = dir
	return dir
}

// extract writes git archive output for commit (optionally one path) into dir.
func extract(repo, commit, path, dir string) {
	args := []string{"archive", "--format=tar", commit}
	if path != "" {
		args = append(args, path)
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = repo
	data, err := cmd.Output()
	if err != nil {
		fail("git archive %s %s: %v (fetch the Python reference commit)", commit, path, err)
	}
	tr := tar.NewReader(bytes.NewReader(data))
	for {
		hd, err := tr.Next()
		if err == io.EOF {
			break
		}
		check(err)
		target := filepath.Join(dir, filepath.FromSlash(hd.Name))
		switch hd.Typeflag {
		case tar.TypeDir:
			check(os.MkdirAll(target, 0o755))
		case tar.TypeReg:
			check(os.MkdirAll(filepath.Dir(target), 0o755))
			b, err := io.ReadAll(tr)
			check(err)
			check(os.WriteFile(target, b, os.FileMode(hd.Mode).Perm()))
			check(os.Chmod(target, os.FileMode(hd.Mode).Perm()))
		}
	}
}

func copyTree(src, dst string) {
	check(filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			return os.Chmod(target, info.Mode().Perm())
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(target, b, info.Mode().Perm()); err != nil {
			return err
		}
		return os.Chmod(target, info.Mode().Perm())
	}))
}

func (h *harness) runCase(c caseSpec, root, impl, binary string) (*runResult, error) {
	os.RemoveAll(root)
	os.RemoveAll(root + "." + impl)
	inputs := c.Inputs
	if inputs == "" {
		inputs = h.corpus.PythonRef
	}
	copyTree(h.base(inputs), root)
	for _, m := range c.Mutations {
		if err := apply(m, root); err != nil {
			return nil, fmt.Errorf("mutation %s %s: %v", m.Op, m.Path, err)
		}
	}
	env := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"HOME=" + filepath.Join(h.work, "home"),
		"LANG=C.UTF-8", "LC_ALL=C.UTF-8",
		"PYTHONDONTWRITEBYTECODE=1", "PYTHONHASHSEED=0", "NO_COLOR=1",
		"TMPDIR=" + os.TempDir(),
	}
	res := &runResult{}
	var live *liveServer
	if c.Live != nil {
		var err error
		live, err = startLive(c.Live, root, filepath.Join(h.work, "cases", c.ID))
		if err != nil {
			return nil, err
		}
		defer live.Close()
		env = append(env, live.Env()...)
	}
	for _, s := range c.Steps {
		args := make([]string, len(s.Args))
		for i, a := range s.Args {
			args[i] = expand(a, root)
		}
		var cmd *exec.Cmd
		if impl == "python" {
			cmd = exec.Command(h.python, append([]string{filepath.Join(root, scripts[s.Cmd])}, args...)...)
		} else {
			cmd = exec.Command(binary, append([]string{s.Cmd}, args...)...)
		}
		cmd.Dir = filepath.Join(root, s.Cwd)
		cmd.Env = env
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		start := time.Now()
		err := cmd.Run()
		exit := 0
		if err != nil {
			ee, ok := err.(*exec.ExitError)
			if !ok {
				return nil, err
			}
			exit = ee.ExitCode()
		}
		res.Steps = append(res.Steps, observation{Stdout: stdout.String(), Stderr: stderr.String(), Exit: exit, Duration: time.Since(start).String()})
	}
	if live != nil {
		res.Requests = live.Requests()
	}
	res.Tree = snapshot(root)
	return res, nil
}

// expand resolves {{sha:REL}} (hex SHA-256 of a file in the case tree) in a step
// argument at the moment the step runs.
func expand(arg, root string) string {
	return shaRef.ReplaceAllStringFunc(arg, func(m string) string {
		rel := shaRef.FindStringSubmatch(m)[1]
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			return "missing"
		}
		return sum(b)
	})
}

var shaRef = regexp.MustCompile(`\{\{sha:([^}]+)\}\}`)

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// snapshot maps every entry under root to its kind, permission bits and digest.
func snapshot(root string) map[string]string {
	tree := map[string]string{}
	check(filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, _ := os.Readlink(path)
			tree[rel] = "link " + target
		case info.IsDir():
			tree[rel] = fmt.Sprintf("dir %o", info.Mode().Perm())
		default:
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			tree[rel] = fmt.Sprintf("file %o %d %s", info.Mode().Perm(), len(b), sum(b))
		}
		return nil
	}))
	return tree
}

func output(cmd *exec.Cmd) string {
	b, err := cmd.Output()
	check(err)
	return string(b)
}

func check(err error) {
	if err != nil {
		fail("%v", err)
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "design-system-compare: "+format+"\n", args...)
	os.Exit(2)
}

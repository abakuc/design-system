// Command harness compares a repository's legacy Python proof consumer
// (proofs/check.py and proofs/run.py) with its Go replacement on the frozen
// corpus in ../corpus/cases.json, and writes the comparison record.
//
// Every case runs once per implementation in the same scratch layout (the
// repository subset copied to WORK/repo, the docs evaluator subset to WORK/docs,
// evidence under WORK/out), so absolute paths in outputs and errors coincide.
// Compared channels: exit status, stdout, stderr, every file the case leaves
// under WORK/out, and (for run cases) every docker invocation. Normalisations
// are listed in the record; nothing else is masked.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

type Edit struct {
	Path    string     `json:"path"`
	Replace *[2]string `json:"replace,omitempty"`
	Delete  bool       `json:"delete,omitempty"`
	Write   *string    `json:"write,omitempty"`
	Repin   string     `json:"repin,omitempty"`
	From    string     `json:"from,omitempty"`
}

type Case struct {
	ID        string            `json:"id"`
	Lane      string            `json:"lane"` // any | arm64 | docker
	Program   string            `json:"program"`
	Args      []string          `json:"args"`
	RepoEdits []Edit            `json:"repo_edits,omitempty"`
	DocsEdits []Edit            `json:"docs_edits,omitempty"`
	Setup     []string          `json:"setup,omitempty"`
	Docker    string            `json:"docker,omitempty"` // fake:<status> | real
	Env       map[string]string `json:"env,omitempty"`
	Note      string            `json:"note,omitempty"`
}

type Program struct {
	Python string `json:"python"`
	Go     string `json:"go"`
	Prog   string `json:"prog"`
	GoProg string `json:"go_prog"`
	// Bin is where the Go binary is placed, relative to the repository ("{host}" is
	// <goos>-<goarch>); default <go_module>/bin/{host}/<go_prog>.
	Bin string `json:"bin,omitempty"`
}

type Control struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"` // candidate | channel
	Path    string   `json:"path,omitempty"`
	Old     string   `json:"old,omitempty"`
	New     string   `json:"new,omitempty"`
	Channel string   `json:"channel,omitempty"`
	Cases   []string `json:"cases"`
}

type Corpus struct {
	Component        string             `json:"component"`
	PythonFiles      []string           `json:"python_files"`
	CandidateFiles   []string           `json:"candidate_files"`
	Copy             []string           `json:"copy"`
	GoModule         string             `json:"go_module"`
	Programs         map[string]Program `json:"programs"`
	DigestField      string             `json:"digest_field"`
	GoDigestPackages []string           `json:"go_digest_packages"`
	Mount            string             `json:"mount"`
	ContainerPython  []string           `json:"container_python"`
	ContainerGo      []string           `json:"container_go"`
	DocsCopy         []string           `json:"docs_copy"`
	Normalisations   []string           `json:"normalisations"`
	OutsideDomain    []string           `json:"outside_domain"`
	Cases            []Case             `json:"cases"`
	Controls         []Control          `json:"controls"`
}

type Observation struct {
	Exit   int
	Stdout string
	Stderr string
	Files  map[string]string
	Docker []string
}

var (
	repo      = flag.String("repo", "", "candidate repository checkout")
	docs      = flag.String("docs", "", "pinned docs checkout")
	python    = flag.String("python", "/usr/bin/python3", "reference interpreter")
	lanes     = flag.String("lanes", "any", "comma-separated lanes to run: any, arm64, docker")
	toolsX64  = flag.String("tools-x64", "", "prepared linux-x64 tool tree")
	toolsArm  = flag.String("tools-arm64", "", "prepared linux-arm64 tool tree")
	kernel    = flag.String("kernel", "", "BendTT kernel (arm64 lane)")
	work      = flag.String("work", "", "scratch directory (emptied)")
	record    = flag.String("record", "", "record.json to write")
	only      = flag.String("case", "", "run only this case id")
	noControl = flag.Bool("no-controls", false, "skip negative controls")
)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "harness:", err)
		os.Exit(2)
	}
}

func sha(data []byte) string {
	s := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(s[:])
}

func shaFile(path string) string {
	data, err := os.ReadFile(path)
	must(err)
	return sha(data)
}

// fileSetDigest is sha256 of json.dumps({"files": {path: sha}}, sort_keys=True, separators=(",",":")).
func fileSetDigest(root string, files []string) string {
	m := map[string]string{}
	for _, f := range files {
		m[f] = shaFile(filepath.Join(root, f))
	}
	doc, err := json.Marshal(map[string]any{"files": m}) // encoding/json sorts map keys
	must(err)
	return sha(doc)
}

func copyTree(src, dst string) {
	info, err := os.Lstat(src)
	if os.IsNotExist(err) {
		return
	}
	must(err)
	if !info.IsDir() {
		must(os.MkdirAll(filepath.Dir(dst), 0o755))
		data, err := os.ReadFile(src)
		must(err)
		must(os.WriteFile(dst, data, info.Mode().Perm()))
		return
	}
	must(filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if d.IsDir() && (d.Name() == "__pycache__" || d.Name() == ".git") {
			return filepath.SkipDir
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	}))
}

func applyEdits(root string, edits []Edit) {
	for _, e := range edits {
		path := filepath.Join(root, e.Path)
		switch {
		case e.Delete:
			must(os.RemoveAll(path))
		case e.From != "":
			data, err := os.ReadFile(filepath.Join(root, e.From))
			must(err)
			must(os.WriteFile(path, data, 0o644))
		case e.Write != nil:
			must(os.MkdirAll(filepath.Dir(path), 0o755))
			must(os.WriteFile(path, []byte(*e.Write), 0o644))
		case e.Replace != nil:
			data, err := os.ReadFile(path)
			must(err)
			if !bytes.Contains(data, []byte(e.Replace[0])) {
				must(fmt.Errorf("edit %s: %q not found", e.Path, e.Replace[0]))
			}
			must(os.WriteFile(path, bytes.Replace(data, []byte(e.Replace[0]), []byte(e.Replace[1]), 1), 0o644))
		case e.Repin != "":
			// Replace the pristine digest of e.Repin in e.Path with its edited digest.
			before := shaFile(filepath.Join(*repo, e.Repin))
			after := shaFile(filepath.Join(root, e.Repin))
			data, err := os.ReadFile(path)
			must(err)
			if !bytes.Contains(data, []byte(before)) {
				must(fmt.Errorf("repin %s: digest of %s not found", e.Path, e.Repin))
			}
			must(os.WriteFile(path, bytes.ReplaceAll(data, []byte(before), []byte(after)), 0o644))
		}
	}
}

func hostDir() string { return "bin/" + runtime.GOOS + "-" + goarchName() }

func goarchName() string { return runtime.GOARCH }

// build compiles pkg of the module under root into out, offline and static.
func build(moduleDir, pkg, out string, env ...string) error {
	cmd := exec.Command("go", "-C", moduleDir, "build", "-trimpath", "-o", out, pkg)
	cmd.Env = append(append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=readonly", "GOPROXY=off", "CGO_ENABLED=0"), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go build %s: %v: %s", pkg, err, stderr.String())
	}
	return nil
}

const fakeDocker = `#!/bin/sh
n=$(ls "$FAKE_DOCKER_LOG" | wc -l)
for a in "$@"; do printf '%s\n' "$a"; done > "$FAKE_DOCKER_LOG/$(printf %03d "$n")"
case "$1" in rm) exit 0;; esac
echo "fake docker container output"
exit "$FAKE_DOCKER_STATUS"
`

var (
	uuidRe        = regexp.MustCompile(`[0-9a-f]{32}`)
	tracebackHead = "Traceback (most recent call last):"
)

// normaliseStderr reduces a Python traceback to its final line and an argparse
// failure to its "error:" line with the program name replaced.
func normaliseStderr(s, prog string) string {
	if strings.Contains(s, tracebackHead) {
		lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
		before := s[:strings.Index(s, tracebackHead)]
		return before + lines[len(lines)-1] + "\n"
	}
	if strings.HasPrefix(s, "usage: ") {
		for _, line := range strings.Split(s, "\n") {
			if strings.HasPrefix(line, prog+": error: ") {
				return "PROG: error: " + strings.TrimPrefix(line, prog+": error: ") + "\n"
			}
		}
	}
	return s
}

func normaliseHelp(s, prog string) string {
	if !strings.HasPrefix(s, "usage: ") {
		return s
	}
	// --help: compare the options section only (the usage line names the program).
	if i := strings.Index(s, "\noptions:\n"); i >= 0 {
		return "HELP" + s[i:]
	}
	return s
}

// digestMask replaces the checker/evaluator digest field with a marker once it
// is confirmed to be the implementation's own expected value.
// Bend writes <dir>/.bend/check.json, its update-check file, with the wall-clock
// time "t" (as docs-proof-evaluator's comparison normalises it): "t" is replaced
// by 0, and a digest recorded for such a file (result.json artifacts) by a
// placeholder.
var (
	bendTimeRe   = regexp.MustCompile(`("t":\s*)\d+`)
	bendDigestRe = regexp.MustCompile(`("[^"]*\.bend/check\.json":\s*")sha256:[0-9a-f]{64}(")`)
)

func bendCheckMask(text string) string {
	return bendDigestRe.ReplaceAllString(text, `${1}sha256:<bend-check-time>${2}`)
}

func digestMask(text, field, expected string) (string, string) {
	re := regexp.MustCompile(`("` + regexp.QuoteMeta(field) + `": ")(sha256:[0-9a-f]{64})(")`)
	problem := ""
	out := re.ReplaceAllStringFunc(text, func(m string) string {
		sub := re.FindStringSubmatch(m)
		if sub[2] != expected {
			problem = fmt.Sprintf("%s is %s, expected %s", field, sub[2], expected)
			return m
		}
		return sub[1] + "<own-checker-digest>" + sub[3]
	})
	return out, problem
}

type runner struct {
	corpus  Corpus
	scratch string
	built   map[string]string // prebuilt Go binaries from the pristine candidate
}

func (r *runner) placeholders(c Case) map[string]string {
	return map[string]string{
		"{docs}":      filepath.Join(r.scratch, "docs"),
		"{x64}":       *toolsX64,
		"{arm64}":     *toolsArm,
		"{kernel}":    *kernel,
		"{badkernel}": filepath.Join(r.scratch, "badkernel"),
		"{out}":       filepath.Join(r.scratch, "out", "evidence"),
		"{work}":      r.scratch,
		"{repo}":      filepath.Join(r.scratch, "repo"),
	}
}

func (r *runner) prepare(c Case, candidateEdit *Control) error {
	must(os.RemoveAll(r.scratch))
	must(os.MkdirAll(filepath.Join(r.scratch, "out"), 0o755))
	must(os.MkdirAll(filepath.Join(r.scratch, "docker"), 0o755))
	for _, p := range r.corpus.Copy {
		copyTree(filepath.Join(*repo, p), filepath.Join(r.scratch, "repo", p))
	}
	for _, p := range r.corpus.DocsCopy {
		copyTree(filepath.Join(*docs, p), filepath.Join(r.scratch, "docs", p))
	}
	must(os.WriteFile(filepath.Join(r.scratch, "badkernel"), []byte("not the pinned kernel\n"), 0o755))
	applyEdits(filepath.Join(r.scratch, "repo"), c.RepoEdits)
	applyEdits(filepath.Join(r.scratch, "docs"), c.DocsEdits)
	if candidateEdit != nil {
		applyEdits(filepath.Join(r.scratch, "repo"), []Edit{{Path: candidateEdit.Path, Replace: &[2]string{candidateEdit.Old, candidateEdit.New}}})
	}
	for _, s := range c.Setup {
		switch s {
		case "output-exists":
			must(os.MkdirAll(filepath.Join(r.scratch, "out", "evidence"), 0o755))
		default:
			must(fmt.Errorf("unknown setup %s", s))
		}
	}
	return nil
}

func goEdited(c Case, candidateEdit *Control) bool {
	if candidateEdit != nil {
		return true
	}
	for _, e := range c.RepoEdits {
		if strings.HasSuffix(e.Path, ".go") || strings.HasSuffix(e.Path, "go.mod") {
			return true
		}
	}
	return false
}

func (r *runner) observe(c Case, impl string, candidateEdit *Control) (Observation, error) {
	r.prepare(c, candidateEdit)
	repoDir := filepath.Join(r.scratch, "repo")
	module := filepath.Join(repoDir, r.corpus.GoModule)
	prog := r.corpus.Programs[c.Program]
	ph := r.placeholders(c)
	var argv []string
	for _, a := range c.Args {
		for k, v := range ph {
			a = strings.ReplaceAll(a, k, v)
		}
		argv = append(argv, a)
	}
	var cmdArgv []string
	if impl == "python" {
		cmdArgv = append([]string{*python, filepath.Join(repoDir, prog.Python)}, argv...)
	} else {
		bin := filepath.Join(module, hostDir(), prog.GoProg)
		if prog.Bin != "" {
			bin = filepath.Join(repoDir, strings.ReplaceAll(prog.Bin, "{host}", strings.TrimPrefix(hostDir(), "bin/")))
		}
		if goEdited(c, candidateEdit) {
			if err := build(module, prog.Go, bin); err != nil {
				return Observation{}, err
			}
		} else {
			copyTree(r.built[c.Program], bin)
		}
		if c.Program == "check" {
			copyTree(r.built["proofgate"], filepath.Join(filepath.Dir(bin), "proofgate"))
		}
		cmdArgv = append([]string{bin}, argv...)
	}
	cmd := exec.Command(cmdArgv[0], cmdArgv[1:]...)
	cmd.Dir = repoDir
	env := os.Environ()
	if strings.HasPrefix(c.Docker, "fake:") {
		fake := filepath.Join(r.scratch, "fakebin")
		must(os.MkdirAll(fake, 0o755))
		must(os.WriteFile(filepath.Join(fake, "docker"), []byte(fakeDocker), 0o755))
		env = append(env, "PATH="+fake+":"+os.Getenv("PATH"), "FAKE_DOCKER_LOG="+filepath.Join(r.scratch, "docker"), "FAKE_DOCKER_STATUS="+strings.TrimPrefix(c.Docker, "fake:"))
	}
	// Any Python a Go command still starts (Starbase's release adapter) uses the
	// reference interpreter too.
	env = append(env, "STARBASE_PYTHON="+*python)
	for k, v := range c.Env {
		env = append(env, k+"="+v)
	}
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	o := Observation{Stdout: stdout.String(), Stderr: stderr.String(), Files: map[string]string{}}
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			return o, err
		}
		o.Exit = ee.ExitCode()
	}
	out := filepath.Join(r.scratch, "out")
	filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(out, path)
		data, _ := os.ReadFile(path)
		o.Files[rel] = string(data)
		return nil
	})
	entries, _ := os.ReadDir(filepath.Join(r.scratch, "docker"))
	for _, e := range entries {
		data, _ := os.ReadFile(filepath.Join(r.scratch, "docker", e.Name()))
		o.Docker = append(o.Docker, string(data))
	}
	return r.normalise(c, impl, o)
}

// normalise applies the documented normalisations and confirms each
// implementation's own checker digest.
func (r *runner) normalise(c Case, impl string, o Observation) (Observation, error) {
	prog := r.corpus.Programs[c.Program]
	name := prog.Prog
	if impl == "go" {
		name = prog.GoProg
	}
	o.Stderr = normaliseStderr(o.Stderr, name)
	o.Stdout = normaliseHelp(o.Stdout, name)
	var expected string
	repoDir := filepath.Join(r.scratch, "repo")
	if impl == "python" {
		// Every program's recorded digest is the checker's (run.py starts check.py
		// in the container).
		expected = shaFile(filepath.Join(repoDir, r.corpus.Programs["check"].Python))
	} else {
		expected = goDigest(filepath.Join(repoDir, r.corpus.GoModule), r.corpus.GoDigestPackages, r.corpus.GoModule)
	}
	var problems []string
	var p string
	o.Stdout, p = digestMask(o.Stdout, r.corpus.DigestField, expected)
	if p != "" {
		problems = append(problems, "stdout "+p)
	}
	o.Stdout = bendCheckMask(o.Stdout)
	for k, v := range o.Files {
		o.Files[k], p = digestMask(v, r.corpus.DigestField, expected)
		if p != "" {
			problems = append(problems, k+" "+p)
		}
		o.Files[k] = bendCheckMask(o.Files[k])
		if strings.HasSuffix(k, "/.bend/check.json") || k == ".bend/check.json" {
			o.Files[k] = bendTimeRe.ReplaceAllString(o.Files[k], `${1}0`)
		}
	}
	for i, call := range o.Docker {
		call = uuidRe.ReplaceAllString(call, "<uuid>")
		want := strings.Join(r.corpus.ContainerPython, "\n") + "\n"
		if impl == "go" {
			want = strings.Join(r.corpus.ContainerGo, "\n") + "\n"
		}
		call = strings.Replace(call, want, "<checker>\n", 1)
		o.Docker[i] = call
	}
	// The command list in a CalledProcessError names the (intentionally different)
	// container command and a random container name: compare the class and status.
	if m := regexp.MustCompile(`subprocess\.(CalledProcessError|TimeoutExpired): Command '\[.*\]' (returned non-zero exit status -?\d+\.|timed out after \d+ seconds)`).FindStringSubmatch(o.Stderr); m != nil {
		o.Stderr = strings.Replace(o.Stderr, m[0], "subprocess."+m[1]+": Command <argv> "+m[2], 1)
	}
	if len(problems) > 0 {
		return o, fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return o, nil
}

// goDigest is the candidate-digest construction over go.mod (go.sum) and the
// non-test Go files of packages, with paths relative to the module directory.
func goDigest(module string, packages []string, _ string) string {
	files := []string{"go.mod"}
	if _, err := os.Stat(filepath.Join(module, "go.sum")); err == nil {
		files = append(files, "go.sum")
	}
	for _, p := range packages {
		entries, err := os.ReadDir(filepath.Join(module, p))
		must(err)
		for _, e := range entries {
			if e.Type().IsRegular() && strings.HasSuffix(e.Name(), ".go") && !strings.HasSuffix(e.Name(), "_test.go") {
				files = append(files, p+"/"+e.Name())
			}
		}
	}
	return fileSetDigest(module, files)
}

func diff(a, b Observation) []string {
	var d []string
	if a.Exit != b.Exit {
		d = append(d, fmt.Sprintf("exit %d != %d", a.Exit, b.Exit))
	}
	if a.Stdout != b.Stdout {
		d = append(d, fmt.Sprintf("stdout %q != %q", clip(a.Stdout), clip(b.Stdout)))
	}
	if a.Stderr != b.Stderr {
		d = append(d, fmt.Sprintf("stderr %q != %q", clip(a.Stderr), clip(b.Stderr)))
	}
	keys := map[string]bool{}
	for k := range a.Files {
		keys[k] = true
	}
	for k := range b.Files {
		keys[k] = true
	}
	var sorted []string
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	for _, k := range sorted {
		x, okA := a.Files[k]
		y, okB := b.Files[k]
		if okA != okB || x != y {
			d = append(d, fmt.Sprintf("file %s differs (python %v, go %v)", k, okA, okB))
		}
	}
	if strings.Join(a.Docker, "\x00") != strings.Join(b.Docker, "\x00") {
		d = append(d, fmt.Sprintf("docker %q != %q", clip(strings.Join(a.Docker, "|")), clip(strings.Join(b.Docker, "|"))))
	}
	return d
}

func clip(s string) string {
	if len(s) > 600 {
		return s[:600] + "..."
	}
	return s
}

func tamper(o Observation, channel string) Observation {
	switch channel {
	case "stdout":
		o.Stdout += " "
	case "stderr":
		o.Stderr = strings.Replace(o.Stderr, "Error", "Errror", 1) + "x"
	case "exit":
		o.Exit ^= 1
	case "tree":
		for k := range o.Files {
			if strings.HasSuffix(k, ".bend") || strings.HasSuffix(k, ".json") {
				o.Files[k] += "\n"
				break
			}
		}
	case "docker":
		if len(o.Docker) > 0 {
			o.Docker[0] = strings.Replace(o.Docker[0], "--network\nnone\n", "--network\nbridge\n", 1)
		}
	}
	return o
}

func laneEnabled(l string) bool {
	for _, x := range strings.Split(*lanes, ",") {
		if x == l {
			return true
		}
	}
	return false
}

func main() {
	flag.Parse()
	here, err := os.Getwd()
	must(err)
	data, err := os.ReadFile(filepath.Join(here, "..", "corpus", "cases.json"))
	must(err)
	var corpus Corpus
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	must(dec.Decode(&corpus))
	*repo, _ = filepath.Abs(*repo)
	*docs, _ = filepath.Abs(*docs)
	*work, _ = filepath.Abs(*work)
	must(os.RemoveAll(*work))
	must(os.MkdirAll(*work, 0o755))
	r := &runner{corpus: corpus, scratch: filepath.Join(*work, "case"), built: map[string]string{}}
	binDir := filepath.Join(*work, "bin")
	module := filepath.Join(*repo, corpus.GoModule)
	for name, p := range corpus.Programs {
		r.built[name] = filepath.Join(binDir, p.GoProg)
		must(build(module, p.Go, r.built[name]))
	}
	r.built["proofgate"] = filepath.Join(binDir, "proofgate")
	must(build(filepath.Join(*docs, "proofs/go"), "./cmd/proofgate", r.built["proofgate"]))

	type caseResult struct {
		ID          string   `json:"id"`
		Lane        string   `json:"lane"`
		Program     string   `json:"program"`
		Exit        int      `json:"exit"`
		Matched     bool     `json:"matched"`
		Differences []string `json:"differences,omitempty"`
		Note        string   `json:"note,omitempty"`
	}
	var results []caseResult
	var differences []string
	pythonObs := map[string]Observation{}
	goObs := map[string]Observation{}
	var skipped []string
	for _, c := range corpus.Cases {
		if *only != "" && c.ID != *only {
			continue
		}
		if !laneEnabled(c.Lane) {
			skipped = append(skipped, c.ID)
			continue
		}
		start := time.Now()
		py, err := r.observe(c, "python", nil)
		if err != nil {
			differences = append(differences, c.ID+": python: "+err.Error())
		}
		g, err := r.observe(c, "go", nil)
		if err != nil {
			differences = append(differences, c.ID+": go: "+err.Error())
		}
		pythonObs[c.ID], goObs[c.ID] = py, g
		d := diff(py, g)
		for _, x := range d {
			differences = append(differences, c.ID+": "+x)
		}
		results = append(results, caseResult{ID: c.ID, Lane: c.Lane, Program: c.Program, Exit: py.Exit, Matched: len(d) == 0, Differences: d, Note: c.Note})
		fmt.Fprintf(os.Stderr, "%-40s exit=%d matched=%v (%s)\n", c.ID, py.Exit, len(d) == 0, time.Since(start).Round(time.Millisecond))
		for _, x := range d {
			fmt.Fprintln(os.Stderr, "   ", x)
		}
	}
	type controlResult struct {
		ID         string   `json:"id"`
		Kind       string   `json:"kind"`
		Change     string   `json:"change"`
		Cases      []string `json:"cases"`
		Caught     bool     `json:"caught"`
		Detections int      `json:"differences_found"`
	}
	var controls []controlResult
	if !*noControl && *only == "" {
		byID := map[string]Case{}
		for _, c := range corpus.Cases {
			byID[c.ID] = c
		}
		for _, ctl := range corpus.Controls {
			res := controlResult{ID: ctl.ID, Kind: ctl.Kind, Cases: ctl.Cases}
			ran := false
			for _, id := range ctl.Cases {
				c := byID[id]
				if !laneEnabled(c.Lane) {
					continue
				}
				ran = true
				var g Observation
				if ctl.Kind == "candidate" {
					res.Change = ctl.Path + ": " + ctl.Old + " -> " + ctl.New
					var err error
					g, err = r.observe(c, "go", &ctl)
					if err != nil {
						res.Detections++
						continue
					}
				} else {
					res.Change = "observed Go " + ctl.Channel + " tampered"
					g = tamper(goObs[id], ctl.Channel)
				}
				res.Detections += len(diff(pythonObs[id], g))
			}
			if !ran {
				continue
			}
			res.Caught = res.Detections > 0
			controls = append(controls, res)
			fmt.Fprintf(os.Stderr, "control %-30s caught=%v (%d)\n", ctl.ID, res.Caught, res.Detections)
		}
	}
	matched := 0
	for _, x := range results {
		if x.Matched {
			matched++
		}
	}
	caught := 0
	for _, c := range controls {
		if c.Caught {
			caught++
		}
	}
	goVersion, _ := exec.Command("go", "env", "GOVERSION").Output()
	pyVersion, _ := exec.Command(*python, "--version").Output()
	head, _ := exec.Command("git", "-C", *repo, "rev-parse", "HEAD").Output()
	docsHead, _ := exec.Command("git", "-C", *docs, "rev-parse", "HEAD").Output()
	ids := make([]string, 0, len(results))
	for _, x := range results {
		ids = append(ids, x.ID)
	}
	if differences == nil {
		differences = []string{}
	}
	corpusFiles := []string{}
	corpusRoot := filepath.Join(here, "..")
	filepath.WalkDir(filepath.Join(corpusRoot, "corpus"), func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(*repo, path)
			corpusFiles = append(corpusFiles, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(corpusFiles)
	rec := map[string]any{
		"component":                corpus.Component,
		"python_files":             corpus.PythonFiles,
		"python_ref":               strings.TrimSpace(string(head)),
		"candidate_files":          corpus.CandidateFiles,
		"candidate_digest":         fileSetDigest(*repo, corpus.CandidateFiles),
		"candidate_computed_at":    strings.TrimSpace(string(head)),
		"corpus_files":             corpusFiles,
		"corpus_digest":            fileSetDigest(*repo, corpusFiles),
		"docs":                     strings.TrimSpace(string(docsHead)),
		"lanes":                    strings.Split(*lanes, ","),
		"cases":                    results,
		"case_ids":                 ids,
		"cases_skipped_other_lane": skipped,
		"matched":                  matched,
		"differed":                 len(results) - matched,
		"differences":              differences,
		"negative_controls":        controls,
		"negative_controls_caught": fmt.Sprintf("%d/%d", caught, len(controls)),
		"normalisations":           corpus.Normalisations,
		"outside_domain":           corpus.OutsideDomain,
		"tools": map[string]string{
			"go":     strings.TrimSpace(string(goVersion)),
			"python": strings.TrimSpace(string(pyVersion)) + " (" + *python + ")",
			"host":   runtime.GOOS + "/" + runtime.GOARCH,
		},
	}
	if *record != "" {
		data, err := json.MarshalIndent(rec, "", "  ")
		must(err)
		must(os.WriteFile(*record, append(data, '\n'), 0o644))
	}
	fmt.Fprintf(os.Stderr, "%d cases, %d matched, %d differences; controls caught %d/%d\n", len(results), matched, len(differences), caught, len(controls))
	if len(differences) > 0 || caught != len(controls) {
		os.Exit(1)
	}
}

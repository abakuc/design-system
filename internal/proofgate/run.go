package proofgate

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/abakuc/design-system/internal/pyerr"
	"github.com/abakuc/design-system/internal/pyjson"
)

// Build builds the proof checker (./cmd/proof-check of the module at root) and
// proofgate (./cmd/proofgate of docs/proofs/go) for linux/arm64 into
// root/bin/linux-arm64, static, with -trimpath, offline and without a workspace.
// The pinned docs checkout is digest-bound by proofs/dependencies.lock.json,
// which the checker verifies before it runs proofgate.
func Build(root, docs string) string {
	out := filepath.Join(root, "bin", "linux-arm64")
	env := append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=readonly", "GOPROXY=off", "CGO_ENABLED=0", "GOOS=linux", "GOARCH=arm64")
	for _, b := range []struct{ dir, pkg, name string }{
		{root, "./cmd/proof-check", "proof-check"},
		{filepath.Join(docs, "proofs/go"), "./cmd/proofgate", "proofgate"},
	} {
		cmd := exec.Command("go", "-C", b.dir, "build", "-trimpath", "-o", filepath.Join(out, b.name), b.pkg)
		cmd.Env = env
		cmd.Stdout = os.Stderr
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			pyerr.Raise("RuntimeError", "go build "+b.pkg+" failed: "+err.Error())
		}
	}
	return out
}

func uuidHex() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		pyerr.Raise("OSError", err.Error())
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return hex.EncodeToString(b)
}

// RunOptions are run.py's arguments.
var RunOptions = []Option{{Flag: "--docs", Required: true}, {Flag: "--tools", Required: true}, {Flag: "--kernel", Required: true}, {Flag: "--output", Required: true}}

// Container runs proofs/run.py's docker command: the checker in a bounded,
// network-disabled Linux ARM64 container with the repository (mounted at
// /<mount>), docs, tools and kernel read-only and only the output's parent
// writable. The checker is the Go binary built into the repository's
// bin/linux-arm64; run.py started python3 -B /<mount>/proofs/check.py there.
func Container(prefix, mount, root string, args []string) error {
	values, err := Parse(args, RunOptions)
	if err != nil {
		return err
	}
	return containerRun(prefix, mount, root, values)
}

func containerRun(prefix, mount, root string, values map[string]string) (err error) {
	defer pyerr.Recover(&err)
	docs, tools, kernel, output := Resolve(values["docs"]), Resolve(values["tools"]), Resolve(values["kernel"]), Resolve(values["output"])
	if _, err := os.Stat(output); err == nil {
		pyerr.SystemExit("Evidence output must be new")
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o777); err != nil {
		panic(pyerr.OS(err, filepath.Dir(output)))
	}
	image := pyjson.Str(pyjson.Index(pyjson.Loads(string(pyerr.ReadBytes(filepath.Join(docs, "proofs/portable/kernel-build.lock.json"))), false), "image"))
	Build(root, docs)
	name := prefix + uuidHex()
	uid, gid := os.Getuid(), os.Getgid()
	command := []string{"docker", "run", "--rm", "--platform", "linux/arm64", "--name", name, "--network", "none", "--read-only",
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--user", fmt.Sprintf("%d:%d", uid, gid),
		"--cpus", "2", "--memory", "4g", "--pids-limit", "128",
		"--tmpfs", fmt.Sprintf("/tmp:rw,noexec,nosuid,size=64m,uid=%d,gid=%d,mode=0700", uid, gid),
		"--mount", "type=bind,src=" + root + ",dst=/" + mount + ",readonly",
		"--mount", "type=bind,src=" + docs + ",dst=/docs,readonly",
		"--mount", "type=bind,src=" + tools + ",dst=/tools,readonly",
		"--mount", "type=bind,src=" + kernel + ",dst=/kernel,readonly",
		"--mount", "type=bind,src=" + filepath.Dir(output) + ",dst=/output",
		image,
		"/" + mount + "/bin/linux-arm64/proof-check", "--docs", "/docs", "--tools", "/tools", "--kernel", "/kernel", "--output", "/output/" + filepath.Base(output)}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		exec.CommandContext(ctx, "docker", "rm", "--force", name).Run()
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 900*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	runErr := cmd.Run()
	if ctx.Err() != nil {
		pyerr.Raisef("subprocess.TimeoutExpired", "Command '%s' timed out after 900 seconds", listRepr(command))
	}
	if runErr != nil {
		var exit *exec.ExitError
		if errors.As(runErr, &exit) {
			pyerr.Raisef("subprocess.CalledProcessError", "Command '%s' returned non-zero exit status %d.", listRepr(command), exit.ExitCode())
		}
		var execErr *exec.Error
		if errors.As(runErr, &execErr) {
			panic(pyerr.OS(execErr.Err, "docker"))
		}
		pyerr.Raise("OSError", runErr.Error())
	}
	return nil
}

func listRepr(argv []string) string {
	parts := make([]string, len(argv))
	for i, a := range argv {
		parts[i] = pyerr.Repr(a)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// RootOfExecutable is the directory `up` levels above the running executable
// (symlinks resolved).
func RootOfExecutable(up int) string {
	exe, err := os.Executable()
	if err != nil {
		pyerr.Raise("RuntimeError", err.Error())
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	dir := filepath.Dir(exe)
	for i := 0; i < up; i++ {
		dir = filepath.Dir(dir)
	}
	return dir
}

// Resolve is Path.resolve(): absolute, with symlinks resolved as far as the path exists.
func Resolve(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		pyerr.Raise("OSError", err.Error())
	}
	if r, err := filepath.EvalSymlinks(abs); err == nil {
		return r
	}
	rest := ""
	dir := abs
	for {
		parent := filepath.Dir(dir)
		if rest == "" {
			rest = filepath.Base(dir)
		} else {
			rest = filepath.Join(filepath.Base(dir), rest)
		}
		if parent == dir {
			return abs
		}
		dir = parent
		if r, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(r, rest)
		}
	}
}

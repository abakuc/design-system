// Command design-system builds, packs, checks and admits the Abakuc design system.
// Each subcommand replaces the legacy Python script of the same name and keeps its
// arguments, output, files and exit status:
//
//	design-system build            scripts/build.py
//	design-system build-preview    scripts/build-preview.py
//	design-system verify-fonts     scripts/verify-fonts
//	design-system generate-tokens  scripts/generate-tokens
//	design-system pack             scripts/pack.py
//	design-system check-package    scripts/check-package.py
//	design-system check-live ORIGIN...                         scripts/check-live.py
//	design-system admit-release --reviewed-manifest D --tag T --proof P
//	                                                           scripts/admit-release.py
//
// Run it inside the repository: the root is the nearest directory whose go.mod
// declares github.com/abakuc/design-system. check-live reads ./preview-dist and
// admit-release resolves --proof against the working directory, as the scripts do.
// An uncaught Python exception becomes its final traceback line on stderr and
// exit status 1; SystemExit messages and argparse errors are reproduced as is.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	ds "github.com/abakuc/design-system/internal/designsystem"
	"github.com/abakuc/design-system/internal/pyerr"
	"github.com/abakuc/design-system/internal/pyjson"
)

var commands = []string{"build", "build-preview", "verify-fonts", "generate-tokens", "pack", "check-package", "check-live", "admit-release"}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) (status int) {
	if len(args) == 0 || !contains(commands, args[0]) {
		fmt.Fprintf(stderr, "usage: design-system {%s} [ARG...]\n", strings.Join(commands, ","))
		return 2
	}
	cmd, rest := args[0], args[1:]
	err := execute(cmd, rest, stdout)
	if err == nil {
		return 0
	}
	var exit *pyerr.Exit
	var exc *pyerr.Exception
	var perr *argparseError
	switch {
	case errors.As(err, &exit):
		if exit.Message != "" {
			fmt.Fprintln(stderr, exit.Message)
			return 1
		}
		return exit.Code
	case errors.As(err, &exc):
		fmt.Fprintln(stderr, exc.Error())
		return 1
	case errors.As(err, &perr):
		prog := "design-system " + cmd
		fmt.Fprint(stderr, usage(prog, admitOptions))
		fmt.Fprintf(stderr, "%s: error: %s\n", prog, perr.msg)
		return 2
	case errors.As(err, new(helpRequested)):
		fmt.Fprint(stdout, help("design-system "+cmd, admitOptions))
		return 0
	}
	fmt.Fprintln(stderr, err)
	return 1
}

var admitOptions = []argOption{
	{"--reviewed-manifest", "reviewed_manifest", "REVIEWED_MANIFEST"},
	{"--tag", "tag", "TAG"},
	{"--proof", "proof", "PROOF"},
}

func execute(cmd string, args []string, stdout io.Writer) (err error) {
	defer pyerr.Recover(&err)
	if cmd == "check-live" {
		ds.CheckLive(args, ds.DefaultLiveOptions(stdout))
		return nil
	}
	if cmd == "admit-release" {
		values, perr := parseArgs(args, admitOptions)
		if perr != nil {
			return perr
		}
		root, err := ds.Root()
		if err != nil {
			return err
		}
		ds.AdmitRelease(root, values["reviewed_manifest"], values["tag"], values["proof"])
		fmt.Fprintln(stdout, ds.AdmitMessage)
		return nil
	}
	root, err := ds.Root()
	if err != nil {
		return err
	}
	switch cmd {
	case "build":
		fmt.Fprintln(stdout, pyjson.Dumps(ds.Build(root, ""), pyjson.Options{SortKeys: true, Indent: -1}))
	case "build-preview":
		ds.BuildPreview(root)
	case "verify-fonts":
		lock := ds.Verify(root)
		fmt.Fprintln(stdout, "Verified", pyjson.Len(pyjson.Index(lock, "assets")), "font faces offline")
	case "generate-tokens":
		ds.GenerateTokens(root)
	case "pack":
		fmt.Fprint(stdout, ds.Pack(root))
	case "check-package":
		fmt.Fprintln(stdout, ds.CheckPackage(root, func() error { return packProcess(root) }))
	}
	return nil
}

// packProcess runs "design-system pack" as a child process with its output
// captured, as check-package.py runs scripts/pack.py; a failure is
// subprocess.CalledProcessError.
func packProcess(root string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.Command(self, "pack")
	c.Dir = root
	if _, err := c.Output(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			argv := []string{pyerr.Repr(self), pyerr.Repr("pack")}
			return &pyerr.Exception{Class: "subprocess.CalledProcessError",
				Msg: fmt.Sprintf("Command '[%s]' returned non-zero exit status %d.", strings.Join(argv, ", "), ee.ExitCode())}
		}
		return err
	}
	return nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

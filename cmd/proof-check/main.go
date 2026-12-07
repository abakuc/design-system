// Command proof-check is the pinned Abakuc finite checker of the design-system
// models (replaces proofs/check.py, with the same arguments, output, files and
// exit status). Enumeration is never reported as a kernel proof.
//
// It runs where proofs/check.py ran: in the network-disabled container that
// cmd/proof-run starts, or directly (make proof). The repository root is the
// directory above bin/<os>-<arch>/, where the binary is built, as check.py's
// root was the directory above proofs/. The docs evaluator is reached through
// the proofgate binary built from the pinned docs checkout (next to this binary,
// or $PROOFGATE), in place of the docs Python modules check.py imported; the
// implementation compared with every compiled transition is the Go reducer
// internal/designsystem.Step that the build and admit-release use.
//
// One intended difference: checker_sha256 is internal/proofgate.CheckerDigest,
// the digest of every source file this checker is built from, where check.py
// recorded the digest of check.py alone. admit-release requires the same value.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	ds "github.com/abakuc/design-system/internal/designsystem"
	"github.com/abakuc/design-system/internal/proofgate"
	"github.com/abakuc/design-system/internal/pyerr"
	"github.com/abakuc/design-system/internal/pyjson"
)

var options = []proofgate.Option{
	{Flag: "--docs", Required: true},
	{Flag: "--tools", Required: true},
	{Flag: "--kernel"},
	{Flag: "--output", Required: true},
	{Flag: "--conformance-only", Switch: true},
}

func main() {
	values, err := proofgate.Parse(os.Args[1:], options)
	if err != nil {
		os.Exit(proofgate.Fail("proof-check", "", options, err))
	}
	if err := run(values); err != nil {
		switch e := err.(type) {
		case *pyerr.Exit:
			fmt.Fprintln(os.Stderr, e.Message)
		default:
			fmt.Fprintln(os.Stderr, e.Error())
		}
		os.Exit(1)
	}
}

func sha(path string) string {
	sum := sha256.Sum256(pyerr.ReadBytes(path))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// rootDir is the repository root: bin/<os>-<arch>/proof-check -> root.
func rootDir() string { return proofgate.RootOfExecutable(2) }

func loadJSON(path string) any {
	return pyjson.Loads(string(pyerr.ReadBytes(path)), false)
}

// items is dict.items() of a decoded JSON object, in order.
func items(v any) ([]string, []any) {
	o, ok := v.(*pyjson.Object)
	if !ok {
		pyerr.Raisef("AttributeError", "'%s' object has no attribute 'items'", pyjson.TypeName(v))
	}
	var vs []any
	for _, k := range o.Keys {
		x, _ := o.Get(k)
		vs = append(vs, x)
	}
	return o.Keys, vs
}

func str(v any) string {
	s, ok := v.(string)
	if !ok {
		pyerr.Raisef("TypeError", "unsupported value: %s", pyjson.TypeName(v))
	}
	return s
}

func same(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

func run(values map[string]string) (err error) {
	defer pyerr.Recover(&err)
	root := rootDir()
	docs, tools, output := proofgate.Resolve(values["docs"]), proofgate.Resolve(values["tools"]), proofgate.Resolve(values["output"])
	kernel, hasKernel := values["kernel"]
	conformanceOnly := values["conformance_only"] == "true"
	if _, err := os.Stat(output); err == nil {
		pyerr.SystemExit("Evidence output must be new")
	}
	names, digests := items(pyjson.Index(loadJSON(filepath.Join(root, "proofs/dependencies.lock.json")), "files"))
	for i, name := range names {
		if !pyjson.Equal(sha(filepath.Join(docs, name)), digests[i]) {
			pyerr.Raise("ValueError", "shared checker pin mismatch: "+name)
		}
	}
	names, digests = items(pyjson.Index(loadJSON(filepath.Join(root, "contracts.lock.json")), "files"))
	for i, name := range names {
		if !pyjson.Equal(sha(filepath.Join(docs, name)), digests[i]) {
			pyerr.Raise("ValueError", "shared lifecycle pin mismatch: "+name)
		}
	}
	gate := proofgate.Gate{Bin: proofgate.Locate(), Evaluator: filepath.Join(docs, "proofs")}
	target := "linux-arm64"
	if conformanceOnly {
		target = "linux-x64"
	}
	verified := gate.VerifyTools(tools, target)
	if !conformanceOnly {
		if !hasKernel || kernel == "" || !isFile(kernel) {
			pyerr.Raise("ValueError", "pinned Linux ARM64 BendTT kernel is required")
		}
		expected := pyjson.Index(loadJSON(filepath.Join(docs, "proofs/portable/kernel-build.lock.json")), "binary_sha256")
		if !pyjson.Equal(sha(kernel), expected) {
			pyerr.Raise("ValueError", "BendTT kernel digest mismatch")
		}
	}
	if err := os.MkdirAll(output, 0o777); err != nil {
		panic(pyerr.OS(err, output))
	}
	summary := pyjson.NewObject()
	summary.Set("status", "failed")
	summary.Set("scope", "finite models only")
	models := pyjson.NewObject()
	summary.Set("models", models)
	defer func() {
		text := pyjson.Dumps(summary, pyjson.Options{Indent: 2}) + "\n"
		if werr := os.WriteFile(filepath.Join(output, "result.json"), []byte(text), 0o666); werr != nil && err == nil {
			err = pyerr.OS(werr, filepath.Join(output, "result.json"))
		}
		if err == nil {
			fmt.Println(pyjson.Dumps(summary, pyjson.Options{Indent: -1}))
		}
	}()
	err = func() (err error) {
		defer pyerr.Recover(&err)
		modelNames, records := items(loadJSON(filepath.Join(root, "proofs/manifest.json")))
		for i, model := range modelNames {
			record := records[i]
			source := filepath.Join(root, "specs", model+".allium")
			initial := filepath.Join(root, "specs", model+".initial.json")
			if !pyjson.Equal(sha(source), pyjson.Index(record, "source_sha256")) || !pyjson.Equal(sha(initial), pyjson.Index(record, "initial_sha256")) {
				pyerr.Raise("ValueError", "model input mismatch")
			}
			sourceBytes := pyerr.ReadBytes(source)
			ir := proofgate.DecodeIR(gate.CompileCase(verified, sourceBytes, initial, filepath.Join(output, model)))
			mismatches := func(ir proofgate.IR) int {
				found := 0
				for _, row := range ir.Transitions {
					event := ir.Inputs[row.Event]
					actual, accepted := ds.Step(model, ir.States[row.State], event.Name, event.Values)
					if !same(actual, ir.States[row.Next]) || accepted != row.Accepted {
						found++
					}
				}
				return found
			}
			if mismatches(ir) != 0 {
				pyerr.Raise("ValueError", "implementation differs from model")
			}
			if !conformanceOnly {
				dir := filepath.Join(output, model)
				gate.Proof(verified.Bend, filepath.Join(dir, "PROOF.bend"), dir, "invariants", nil, kernel)
				gate.Proof(verified.Bend, filepath.Join(dir, "REFERENCE.bend"), dir, "reference", nil, kernel)
			}
			mutations := pyjson.Iter(pyjson.Index(record, "mutations"))
			for m, mutation := range mutations {
				text := string(sourceBytes)
				remove := str(pyjson.Index(mutation, "remove"))
				if strings.Count(text, remove) != 1 {
					pyerr.Raise("ValueError", "ambiguous negative control")
				}
				dir := filepath.Join(output, fmt.Sprintf("%s-mutant-%d", model, m))
				changed := proofgate.DecodeIR(gate.CompileCase(verified, []byte(strings.Replace(text, remove, "", 1)), initial, dir))
				if mismatches(changed) == 0 {
					pyerr.Raise("ValueError", "negative control survived")
				}
				if !conformanceOnly {
					gate.Proof(verified.Bend, filepath.Join(dir, "PROOF.bend"), dir, "negative-control", []string{"- expected :", "- observed :"}, "")
				}
			}
			evidence := pyjson.NewObject()
			evidence.Set("rows", pyjson.Int(int64(len(ir.Transitions))))
			evidence.Set("negative_controls", pyjson.Int(int64(len(mutations))))
			evidence.Set("source_sha256", sha(source))
			evidence.Set("initial_sha256", sha(initial))
			models.Set(model, evidence)
		}
		if conformanceOnly {
			summary.Set("status", "conformance-only")
		} else {
			summary.Set("status", "checked")
		}
		summary.Set("checker_sha256", proofgate.CheckerDigest(root))
		summary.Set("dependencies_sha256", sha(filepath.Join(root, "proofs/dependencies.lock.json")))
		return nil
	}()
	return err
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

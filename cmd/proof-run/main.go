// Command proof-run runs the design-system proof checker in a bounded,
// network-disabled Linux ARM64 container (replaces proofs/run.py, with the same
// arguments, container bounds, mounts and exit status). It first builds
// bin/linux-arm64/proof-check from this repository and bin/linux-arm64/proofgate
// from the docs checkout given by --docs, and runs the checker binary in the
// container where run.py ran python3 -B proofs/check.py. Run it inside the
// repository (go run ./cmd/proof-run ...).
package main

import (
	"fmt"
	"os"

	ds "github.com/abakuc/design-system/internal/designsystem"
	"github.com/abakuc/design-system/internal/proofgate"
	"github.com/abakuc/design-system/internal/pyerr"
)

const description = "Run the proof consumer in a bounded, network-disabled Linux ARM64 container."

func main() {
	root, err := ds.Root()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	err = proofgate.Container("design-system-proof-", "design-system", root, os.Args[1:])
	switch e := err.(type) {
	case nil:
	case *proofgate.ArgError, proofgate.Help:
		os.Exit(proofgate.Fail("proof-run", description, proofgate.RunOptions, err))
	case *pyerr.Exit:
		fmt.Fprintln(os.Stderr, e.Message)
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, e.Error())
		os.Exit(1)
	}
}

// Command lslsize compiles an LSL script using lslcomp and reports CIL size
// metrics (CodeSize, BodySize, and the estimated RuntimeBytes that correspond
// to llGetUsedMemory() cost in Second Life).
//
// This is useful for quick A/B size comparisons of equivalent expressions,
// e.g. "x * 2" vs "x << 1", "x + x" vs "x * 2", list construction styles, etc.
//
// Usage:
//   go run ./cmd/lslsize script.lsl
//   go run ./cmd/lslsize - < script.lsl
//   go run ./cmd/lslsize script.lsl > sizes.txt
//
// The output shows per-method sizes plus a grand total of RuntimeBytes.
// .ctor is the globals initializer; event handlers are named edefaultXXX etc.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/quark-idlemind/lslcomp"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <file.lsl | ->  (use - for stdin)\n", os.Args[0])
		os.Exit(2)
	}

	arg := os.Args[1]
	var src []byte
	var err error

	if arg == "-" {
		src, err = io.ReadAll(os.Stdin)
	} else {
		src, err = os.ReadFile(arg)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "read error: %v\n", err)
		os.Exit(1)
	}

	cil, err := lslcomp.Compile(string(src), "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "compile error: %v\n", err)
		os.Exit(1)
	}

	sizes, err := lslcomp.CILSizes(cil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "CILSizes error: %v\n", err)
		os.Exit(1)
	}

	var totalCode, totalBody, totalRuntime int
	fmt.Printf("%-28s %8s %9s %12s\n", "Method", "CodeSize", "BodySize", "RuntimeBytes")
	fmt.Println("-------------------------------------------------------------")
	for _, m := range sizes {
		fmt.Printf("%-28s %8d %9d %12d\n",
			m.Name, m.CodeSize, m.BodySize, m.RuntimeBytes)
		totalCode += m.CodeSize
		totalBody += m.BodySize
		totalRuntime += m.RuntimeBytes
	}
	fmt.Println("-------------------------------------------------------------")
	fmt.Printf("%-28s %8d %9d %12d\n", "TOTAL", totalCode, totalBody, totalRuntime)
	fmt.Println()
	fmt.Printf("Grand total RuntimeBytes (llGetUsedMemory contrib): %d\n", totalRuntime)
}

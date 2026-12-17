// Command lslcomp compiles an LSL script with the Second Life (Linden Lab)
// compiler front end and writes its output beside it, like the original
// Linden command-line tool.
//
// Usage:
//
//	lslcomp BASE
//
// BASE is a path without extension; the script is read from BASE.lsl (an
// argument already ending in .lsl is accepted too).
//
// It writes, as the original tool did:
//
//	BASE.lsl.pp  the source re-printed from the parse tree; written whenever
//	             the script parses, even if a later pass finds errors
//	BASE.out     the resource pass's "Function Args:" / "Local List:" lines
//	             and the LSO assembly listing; empty if there are errors
//	BASE.cil     the Mono/CLR assembly; written only if there are no errors,
//	             and always last, so its presence means success
//
// Output files a run does not produce are removed, so none is left over from
// an earlier run.
//
// On success nothing is printed except any warnings ("(line, col) : WARNING :
// message", on stderr), and the exit status is 0.
//
// On failure every diagnostic is printed to stdout, one per line, errors as
// "(line, col) : ERROR : message", in the order the compiler found them, and
// the exit status is 1.  (The original tool exited 0 even on errors.)  Status
// 2 means the command line was wrong.
//
// The verdict is exactly the Linden front end's: no leniency, no extensions.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/quark-idlemind/lslcomp"
)

// className is the class name the original Linden lslcomp passed to the
// compiler; using it keeps the .cil output the same.
const className = "1f1f1f1f-1f1f-1f1f-1f1f-1f1f1f1f1f1f"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] == "" {
		fmt.Fprintln(stderr, "usage: lslcomp BASE    (reads BASE.lsl; writes BASE.lsl.pp, BASE.out, BASE.cil)")
		return 2
	}
	base := strings.TrimSuffix(args[0], ".lsl")
	src := base + ".lsl"
	ppPath := src + ".pp"
	outPath := base + ".out"
	cilPath := base + ".cil"

	text, err := os.ReadFile(src)
	if err != nil {
		fmt.Fprintf(stdout, "(0, 0) : ERROR : cannot read %s: %v\n", src, err)
		return 1
	}

	out, compileErr := lslcomp.CompileAll(string(text), className)

	// Write CIL last: a caller may take its presence alone as success.
	files := []struct {
		path, data string
		keep       bool
	}{
		{ppPath, out.Pretty, out.Pretty != ""},
		{outPath, out.Listing, true},
		{cilPath, out.CIL, compileErr == nil},
	}
	for _, f := range files {
		var err error
		if f.keep {
			err = writeAtomic(f.path, f.data)
		} else if err = os.Remove(f.path); os.IsNotExist(err) {
			err = nil
		}
		if err != nil {
			if compileErr != nil {
				fmt.Fprintln(stdout, compileErr)
			}
			fmt.Fprintf(stdout, "(0, 0) : ERROR : %v\n", err)
			os.Remove(cilPath) // a stale one would read as success
			return 1
		}
	}

	if compileErr != nil {
		fmt.Fprintln(stdout, compileErr)
		return 1
	}
	for _, w := range out.Warnings {
		fmt.Fprintln(stderr, w)
	}
	return 0
}

// writeAtomic writes data to path through a temporary file in the same
// directory, so a crash or a full disk never leaves a partial path behind
// for a caller to mistake for a successful compile.
func writeAtomic(path, data string) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.WriteString(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp, 0o644)
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

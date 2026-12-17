package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// result is what one run of the command did.
type result struct {
	status           int
	stdout, stderr   string
	cil, pp, listing string // file contents
	haveCIL, havePP  bool
	haveOut          bool
}

// compile writes src to DIR/probe.lsl, runs the command on arg (relative to
// DIR, as a caller working in DIR would pass it) and reports what it did.
func compile(t *testing.T, src, arg string) result {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "probe.lsl"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return runIn(t, dir, arg)
}

func runIn(t *testing.T, dir, arg string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	r := result{status: run([]string{filepath.Join(dir, arg)}, &out, &errOut)}
	r.stdout, r.stderr = out.String(), errOut.String()
	read := func(name string) (string, bool) {
		b, err := os.ReadFile(filepath.Join(dir, name))
		return string(b), err == nil
	}
	r.cil, r.haveCIL = read("probe.cil")
	r.pp, r.havePP = read("probe.lsl.pp")
	r.listing, r.haveOut = read("probe.out")
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		switch e.Name() {
		case "probe.lsl", "probe.cil", "probe.lsl.pp", "probe.out":
		default:
			t.Errorf("stray file left in %s: %s", dir, e.Name())
		}
	}
	return r
}

func TestAccepts(t *testing.T) {
	for _, src := range []string{
		`default{state_entry(){integer i = 1 + 2;}}`,
		`default{state_entry(){string s = (string)(1.0 + 2);}}`,
	} {
		for _, arg := range []string{"probe", "probe.lsl"} {
			r := compile(t, src, arg)
			if r.status != 0 || !r.haveCIL || r.stdout != "" || r.stderr != "" {
				t.Errorf("%s (arg %s): status %d, cil %v, stdout %q, stderr %q; want 0, true, silent",
					src, arg, r.status, r.haveCIL, r.stdout, r.stderr)
			}
			if !strings.Contains(r.pp, "state_entry()") {
				t.Errorf("%s: .lsl.pp %q; want the pretty-printed source", src, r.pp)
			}
			if !strings.Contains(r.listing, "STATES") {
				t.Errorf("%s: .out %q; want the assembly listing", src, r.listing)
			}
		}
	}
}

func TestRejects(t *testing.T) {
	for _, c := range []struct {
		src    string
		parses bool
	}{
		{`default{state_entry(){integer i = "a" * 2;}}`, true},
		{`default{state_entry(){list l = [1] - [1];}}`, true},
		{`default{state_entry(){integer i = 1}}`, false},
	} {
		r := compile(t, c.src, "probe")
		first, _, _ := strings.Cut(r.stdout, "\n")
		if r.status != 1 || r.haveCIL || !strings.Contains(first, " : ERROR : ") {
			t.Errorf("%s: status %d, cil %v, first line %q; want 1, false, an ERROR line",
				c.src, r.status, r.haveCIL, first)
		}
		// As the original tool: .out exists but is empty, and .lsl.pp exists
		// only if the script parsed.
		if !r.haveOut || r.listing != "" || r.havePP != c.parses {
			t.Errorf("%s: .out exists %v (%q), .lsl.pp exists %v; want true (empty), %v",
				c.src, r.haveOut, r.listing, r.havePP, c.parses)
		}
	}
}

// TestStaleOutputsRemoved checks that a failing run does not leave the
// previous run's files behind; a stale .cil would read as success.
func TestStaleOutputsRemoved(t *testing.T) {
	dir := t.TempDir()
	lsl := filepath.Join(dir, "probe.lsl")
	write := func(src string) {
		if err := os.WriteFile(lsl, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`default{state_entry(){integer i = 1;}}`)
	if r := runIn(t, dir, "probe"); !r.haveCIL || !r.havePP {
		t.Fatalf("first run: cil %v, pp %v; want both", r.haveCIL, r.havePP)
	}
	write(`default{state_entry(){integer i = 1}}`)
	if r := runIn(t, dir, "probe"); r.status != 1 || r.haveCIL || r.havePP || r.listing != "" {
		t.Errorf("syntax-error run: status %d, cil %v, pp %v, .out %q; want 1, false, false, empty",
			r.status, r.haveCIL, r.havePP, r.listing)
	}
}

func TestWarningStillCompiles(t *testing.T) {
	r := compile(t, `default{state_entry(){return; llOwnerSay("x");}}`, "probe")
	if r.status != 0 || !r.haveCIL || r.stdout != "" {
		t.Errorf("status %d, cil %v, stdout %q; want 0, true, empty", r.status, r.haveCIL, r.stdout)
	}
	if !strings.Contains(r.stderr, " : WARNING : ") || strings.Contains(r.stderr, "ERROR") {
		t.Errorf("stderr %q; want a WARNING line and no ERROR", r.stderr)
	}
}

func TestMissingFile(t *testing.T) {
	var out, errOut bytes.Buffer
	status := run([]string{filepath.Join(t.TempDir(), "nope")}, &out, &errOut)
	if status != 1 || !strings.Contains(out.String(), "ERROR") {
		t.Errorf("status %d, stdout %q; want 1 and an ERROR line", status, out.String())
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {""}, {"a", "b"}} {
		var out, errOut bytes.Buffer
		if status := run(args, &out, &errOut); status != 2 {
			t.Errorf("args %q: status %d, want 2", args, status)
		}
	}
}

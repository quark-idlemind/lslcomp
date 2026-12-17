package lslcomp_test

import (
	"strings"
	"testing"

	lslcomp "github.com/quark-idlemind/lslcomp"
)

// cleanScript is a syntactically and semantically correct LSL program.
const cleanScript = `integer add(integer a, integer b)
{
    return a + b;
}

default
{
    state_entry()
    {
        integer r = add(3, 4);
    }
}
`

// typeErrScript has a semantic error: string literal assigned to integer.
const typeErrScript = `default
{
    state_entry()
    {
        integer x = "wrong type";
    }
}
`

// syntaxErrScript has a syntax error: missing semicolon.
const syntaxErrScript = `default
{
    state_entry()
    {
        integer x = 5
    }
}
`

// --- Parse tests (unchanged from lslcomp2) ---

func TestParseCleanScript(t *testing.T) {
	if err := lslcomp.Parse(cleanScript); err != nil {
		t.Errorf("expected no error for clean script, got: %v", err)
	}
}

func TestParseTypeError(t *testing.T) {
	err := lslcomp.Parse(typeErrScript)
	if err == nil {
		t.Fatal("expected error for type-mismatch script, got nil")
	}
	const want = "Type mismatch"
	if !strings.Contains(err.Error(), want) {
		t.Errorf("expected %q in error message, got: %v", want, err)
	}
}

func TestParseSyntaxError(t *testing.T) {
	err := lslcomp.Parse(syntaxErrScript)
	if err == nil {
		t.Fatal("expected error for syntax-error script, got nil")
	}
	const want = "Syntax error"
	if !strings.Contains(err.Error(), want) {
		t.Errorf("expected %q in error message, got: %v", want, err)
	}
}

// --- Compile tests ---

// TestCompileClean verifies that a clean script produces non-empty CIL
// beginning with the expected .assembly extern header lines.
func TestCompileClean(t *testing.T) {
	cil, err := lslcomp.Compile(cleanScript, "")
	if err != nil {
		t.Fatalf("Compile returned error for clean script: %v", err)
	}
	if cil == "" {
		t.Fatal("Compile returned empty CIL for clean script")
	}
	const want = ".assembly extern mscorlib"
	if !strings.Contains(cil, want) {
		t.Errorf("expected CIL to contain %q; got:\n%s", want, cil)
	}
}

// TestCompileError verifies that a script with a type error returns an
// error and no CIL.
func TestCompileError(t *testing.T) {
	cil, err := lslcomp.Compile(typeErrScript, "")
	if err == nil {
		t.Fatal("expected error for type-mismatch script, got nil")
	}
	const want = "Type mismatch"
	if !strings.Contains(err.Error(), want) {
		t.Errorf("expected %q in error message, got: %v", want, err)
	}
	if cil != "" {
		t.Errorf("expected empty CIL on error, got: %s", cil)
	}
}

// TestCompileClassName verifies that a supplied className appears in both
// the .assembly and .class directives of the generated CIL.
func TestCompileClassName(t *testing.T) {
	const name = "MyTestScript"
	cil, err := lslcomp.Compile(cleanScript, name)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	// to_class_name prefixes with "LSL-" then mangles; our name is alnum so
	// the result is "LSL-MyTestScript" with '-' converted to '_': "LSL_MyTestScript"
	const want = "LSL_MyTestScript"
	if !strings.Contains(cil, want) {
		t.Errorf("expected class name %q in CIL; got:\n%s", want, cil)
	}
}

// TestCompileDefaultClassName verifies that an empty className produces the
// default class name "LSL_script" in the CIL output.
func TestCompileDefaultClassName(t *testing.T) {
	cil, err := lslcomp.Compile(cleanScript, "")
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	const want = "LSL_script"
	if !strings.Contains(cil, want) {
		t.Errorf("expected default class name %q in CIL; got:\n%s", want, cil)
	}
}

// TestCompileSyntaxError verifies that a syntax error returns a proper
// error message and no CIL.
func TestCompileSyntaxError(t *testing.T) {
	cil, err := lslcomp.Compile(syntaxErrScript, "")
	if err == nil {
		t.Fatal("expected error for syntax-error script, got nil")
	}
	const want = "Syntax error"
	if !strings.Contains(err.Error(), want) {
		t.Errorf("expected %q in error message, got: %v", want, err)
	}
	if cil != "" {
		t.Errorf("expected empty CIL on error, got: %s", cil)
	}
}

// deadCodeScript compiles in Second Life with only a warning: the statement
// after return is unreachable.
const deadCodeScript = `default
{
    state_entry()
    {
        return;
        llOwnerSay("unreachable");
    }
}
`

// TestCompileWarningOnly verifies that a warning does not make Compile fail:
// CIL is produced and the warning is reported separately.
func TestCompileWarningOnly(t *testing.T) {
	cil, warnings, err := lslcomp.CompileWithWarnings(deadCodeScript, "")
	if err != nil {
		t.Fatalf("CompileWithWarnings failed on a warning-only script: %v", err)
	}
	if !strings.Contains(cil, ".assembly extern mscorlib") {
		t.Errorf("expected CIL, got:\n%s", cil)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], " : WARNING : Dead code") {
		t.Errorf("expected one dead-code warning, got %q", warnings)
	}

	if cil2, err := lslcomp.Compile(deadCodeScript, ""); err != nil || cil2 != cil {
		t.Errorf("Compile disagrees with CompileWithWarnings: err=%v", err)
	}
	if err := lslcomp.Parse(deadCodeScript); err != nil {
		t.Errorf("Parse failed on a warning-only script: %v", err)
	}
}

// TestCompileErrorAndWarning verifies that an error still fails when a
// warning is also present, and that the message keeps both lines.
func TestCompileErrorAndWarning(t *testing.T) {
	const src = `default
{
    state_entry()
    {
        string s = 1;
        return;
        llOwnerSay("unreachable");
    }
}
`
	cil, warnings, err := lslcomp.CompileWithWarnings(src, "")
	if err == nil {
		t.Fatal("expected an error")
	}
	msg := err.Error()
	if !strings.Contains(msg, " : WARNING : ") || !strings.Contains(msg, " : ERROR : Type mismatch") {
		t.Errorf("expected both a warning and an error line, got:\n%s", msg)
	}
	if cil != "" || warnings != nil {
		t.Errorf("expected no CIL or warnings on error, got cil=%d bytes, warnings=%q", len(cil), warnings)
	}
}

// TestCompileAll verifies that CompileAll adds the pretty-printed source and
// the assembly listing without changing the CIL or the verdict.
func TestCompileAll(t *testing.T) {
	for _, src := range []string{cleanScript, deadCodeScript, typeErrScript, syntaxErrScript} {
		cil, warnings, err := lslcomp.CompileWithWarnings(src, "")
		out, errAll := lslcomp.CompileAll(src, "")
		if out.CIL != cil || (err == nil) != (errAll == nil) || len(out.Warnings) != len(warnings) {
			t.Errorf("CompileAll disagrees with CompileWithWarnings on:\n%s\nerr %v vs %v", src, errAll, err)
		}
		if parses := src != syntaxErrScript; (out.Pretty != "") != parses {
			t.Errorf("Pretty set %v, want %v, for:\n%s", out.Pretty != "", parses, src)
		}
		if compiles := err == nil; strings.Contains(out.Listing, "STATES") != compiles {
			t.Errorf("Listing %q, want listing only if it compiles, for:\n%s", out.Listing, src)
		}
	}
}

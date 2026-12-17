// Package lslcomp provides LSL script compilation via the LSL compiler.
package lslcomp

/*
#cgo CPPFLAGS: -I${SRCDIR} -I${SRCDIR}/llcommon -I${SRCDIR}/lscript -DLINUX=1

#include <stdlib.h>
#include "lsl_parse.h"
*/
import "C"
import (
	"errors"
	"strings"
	"unsafe"
)

// Parse parses the LSL script contained in input and returns nil if there
// were no errors, or an error whose message contains all the diagnostic
// lines produced by the compiler (one per line, each in the format
// "(line, col) : ERROR : message").  Warnings alone do not make Parse fail.
func Parse(input string) error {
	cs := C.CString(input)
	defer C.free(unsafe.Pointer(cs))

	errs := C.lsl_parse(cs)
	if errs == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(errs))

	diags := C.GoString(errs)
	if !hasError(diags) {
		return nil
	}
	return errors.New(strings.TrimRight(diags, "\n"))
}

// Compile compiles the LSL script contained in input to CIL (Mono/CLR)
// assembly text.  It is CompileWithWarnings without the warnings.
func Compile(input, className string) (string, error) {
	cil, _, err := CompileWithWarnings(input, className)
	return cil, err
}

// CompileWithWarnings compiles the LSL script contained in input to CIL
// (Mono/CLR) assembly text.
//
// className is embedded in the .assembly and .class directives of the
// generated CIL.  If empty, "script" is used (producing class "LSL_script").
//
// On success it returns the full CIL text, any warning lines the compiler
// produced (each "(line, col) : WARNING : message"), and a nil error.
// Warnings never cause failure: the script is accepted, as in Second Life.
//
// On failure it returns ("", nil, err) where err's message holds every
// diagnostic line, errors and warnings, in the order the compiler produced
// them, one per line in the format "(line, col) : ERROR : message".
func CompileWithWarnings(input, className string) (cil string, warnings []string, err error) {
	out, err := compile(input, className, false)
	return out.CIL, out.Warnings, err
}

// Output is everything one compilation produces: the three files the
// original Linden lslcomp tool wrote, and the warnings.
type Output struct {
	// CIL is the Mono/CLR assembly text (the tool's FILE.cil).  It is set
	// only when the script compiled.
	CIL string

	// Pretty is the source re-printed from the parse tree (the tool's
	// FILE.lsl.pp).  It is set whenever the script parsed, even if a later
	// pass found errors, and is empty after a syntax error.
	Pretty string

	// Listing is the resource pass's "Function Args:" / "Local List:" lines
	// followed by the LSO assembly listing (the tool's FILE.out).  It is set
	// only when the script compiled.
	Listing string

	// Warnings holds the warning lines, each "(line, col) : WARNING :
	// message", when the script compiled.
	Warnings []string
}

// CompileAll is CompileWithWarnings that also produces the pretty-printed
// source and the LSO assembly listing.  On failure it still returns what the
// compiler produced (Pretty, if the script parsed) along with the error.
// The extra passes do not change the CIL or which scripts are accepted.
func CompileAll(input, className string) (Output, error) {
	return compile(input, className, true)
}

func compile(input, className string, all bool) (out Output, err error) {
	cs := C.CString(input)
	defer C.free(unsafe.Pointer(cs))

	var cn *C.char
	if className != "" {
		cn = C.CString(className)
		defer C.free(unsafe.Pointer(cn))
	}

	var cilOut, ppOut, listingOut *C.char
	var ppArg, listingArg **C.char
	if all {
		ppArg, listingArg = &ppOut, &listingOut
	}
	errs := C.lsl_compile(cs, cn, &cilOut, ppArg, listingArg)

	diags := takeString(errs)
	cil := takeString(cilOut)
	out.Pretty = takeString(ppOut)
	listing := takeString(listingOut)

	diags = strings.TrimRight(diags, "\n")
	if hasError(diags) {
		return out, errors.New(diags)
	}
	if cilOut == nil {
		// The compiler stops before emitting CIL only when it has found an
		// error, so this should not happen; never report it as success.
		if diags == "" {
			diags = "(0, 0) : ERROR : compiler produced no CIL"
		}
		return out, errors.New(diags)
	}
	out.CIL, out.Listing = cil, listing
	if diags != "" {
		out.Warnings = strings.Split(diags, "\n")
	}
	return out, nil
}

// takeString copies a malloc'd C string into Go and frees it.  It returns
// "" for NULL.
func takeString(p *C.char) string {
	if p == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p)
}

// hasError reports whether diags contains an error line, as opposed to
// only warnings.
func hasError(diags string) bool {
	return strings.Contains(diags, " : ERROR : ")
}

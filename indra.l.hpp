#ifndef _INDRA__L__HPP_
#define _INDRA__L__HPP_

#include "stdtypes.h"

// lscript_compile -- syntax-check src_string.
// Returns NULL if the script is clean, or a malloc'd diagnostic string
// (one line per error/warning, format "(line, col) : ERROR : message").
// Caller must free the returned value.
const char* lscript_compile(const char* src_string);

// lscript_compile_cil -- compile src_string to CIL assembly, optionally
// also producing the original tool's pretty-printed source (FILE.lsl.pp) and
// resource/LSO assembly listing (FILE.out).  pp_out and listing_out may be
// NULL to skip them.  See the definition in indra.l.in for details.
const char* lscript_compile_cil(const char* src_string,
                                const char* class_name,
                                char**      cil_out,
                                char**      pp_out,
                                char**      listing_out);

#endif

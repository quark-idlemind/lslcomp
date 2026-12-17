/*
 * lsl_parse.h -- C-linkage wrappers around lscript_compile and
 * lscript_compile_cil for use from Go via cgo.
 */

#ifndef LSL_PARSE_H
#define LSL_PARSE_H

#ifdef __cplusplus
extern "C" {
#endif

/*
 * lsl_parse -- syntax-check src.
 * Returns NULL if there were no diagnostics, or a malloc'd diagnostic string
 * (one line per error or warning, format "(line, col) : ERROR : message" or
 * "(line, col) : WARNING : message").  Warnings alone leave the script valid.
 * Caller must free() a non-NULL result.
 */
const char* lsl_parse(const char* src);

/*
 * lsl_compile -- compile src to CIL (Mono/CLR) assembly text.
 *
 * If there are no errors, sets *cil_out to a malloc'd NUL-terminated CIL
 *   string; otherwise sets it to NULL.
 * pp_out (may be NULL to skip): set to a malloc'd pretty-printed copy of the
 *   source if it parses, else NULL.
 * listing_out (may be NULL to skip): set to a malloc'd resource/LSO assembly
 *   listing if there are no errors, else NULL.
 * Returns NULL if there were no diagnostics at all, else a malloc'd string
 *   of every error and warning, one per line.  Warnings alone still produce
 *   output, so the return value and *cil_out may both be non-NULL.
 * The caller must free the return value and every non-NULL output.
 *
 * class_name is embedded in the .assembly and .class directives.
 * If NULL or empty, "script" is used (producing class name "LSL_script").
 */
const char* lsl_compile(const char* src,
                        const char* class_name,
                        char**      cil_out,
                        char**      pp_out,
                        char**      listing_out);

#ifdef __cplusplus
}
#endif

#endif /* LSL_PARSE_H */

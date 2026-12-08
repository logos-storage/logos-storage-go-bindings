// The libstorage header encodes the calls in CBOR with TinyCBOR.
// The release archive ships the TinyCBOR sources in libs/tinycbor.
// cgo compiles only the C files of the package.
// So this file includes the TinyCBOR sources.
#include "tinycbor/cborencoder.c"
#include "tinycbor/cborencoder_close_container_checked.c"
#include "tinycbor/cborparser.c"
#include "tinycbor/cborparser_dup_string.c"
#include "tinycbor/cborerrorstrings.c"

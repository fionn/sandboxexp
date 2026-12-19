//go:build darwin && cgo

package sandbox

// #include <stdlib.h>
// #include <sandbox.h>
// #cgo darwin CFLAGS: -Wno-deprecated-declarations
// #cgo noescape sandbox_init
import "C"

import (
	"errors"
	"unsafe"
)

// SandboxInit places the current process into a sandbox(7). It does so by
// wrapping sandbox_init(3) and therefore requires cgo.
func SandboxInit(profile string, flags int) error {
	cProfile := C.CString(profile)
	defer C.free(unsafe.Pointer(cProfile))

	// This gets freed by C.sandbox_free_error on error. On success, it doesn't
	// get allocated so there's nothing to free.
	var errorBuf *C.char

	rc := C.sandbox_init(cProfile, C.uint64_t(flags), &errorBuf)
	if rc != 0 {
		if errorBuf != nil {
			C.sandbox_free_error(errorBuf)
		}

		return errors.New("failed to initialise sandbox")
	}

	return nil
}

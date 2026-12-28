// Package gpuerr holds the no-GPU-context sentinel. It is a leaf with no build
// tag, so gui/backend can export the value on every target, including those
// that do not compile the GL backend.
package gpuerr

import "errors"

// ErrNoGPUContext marks a backend start failure caused by a missing GPU
// context. The GL backend documents when it reports it.
var ErrNoGPUContext = errors.New("gl: no GPU context")

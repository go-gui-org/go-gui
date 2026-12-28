package backend

import "github.com/go-gui-org/go-gui/gui/backend/internal/gpuerr"

// ErrNoGPUContext marks a startup failure caused by a missing GPU context: no
// EGL display on Linux, or no usable WGL context on Windows. Test for it with
// errors.Is on the error from RunE or RunAppE. Only Linux and Windows report
// it. It never matches on other targets, but the name compiles on all of them.
// exportaudit:keep — matched by errors.Is from app mains, not by import
var ErrNoGPUContext = gpuerr.ErrNoGPUContext

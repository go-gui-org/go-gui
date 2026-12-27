package gui

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// TestNoChromaDependency: an app that imports gui does not link chroma (#1710). Chroma registers every lexer in a
// package-level var, so the linker cannot drop it: one import of it
// from here adds megabytes and thousands of init allocations to every
// app.
//
// gui/backend has its own copy of this test. go test caches a result by
// the test binary and the files the test process reads, not by what a
// subprocess reads. A check of gui/backend from here would keep a cached
// PASS after gui/backend gained the dependency.
func TestNoChromaDependency(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go list; skipped with -short")
	}
	// A js/wasm test binary cannot start a process, so it cannot run go.
	// The same holds for the mobile test runners. The native hosts cover
	// the check.
	switch runtime.GOOS {
	case "js", "wasip1", "ios", "android":
		t.Skipf("cannot run go on %s", runtime.GOOS)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go tool not on PATH")
	}
	// Output, not CombinedOutput: a module download notice on stderr
	// must not enter the package list.
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		var stderr []byte
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			stderr = exit.Stderr
		}
		t.Fatalf("go list: %v\n%s", err, stderr)
	}
	for pkg := range strings.FieldsSeq(string(out)) {
		if strings.HasPrefix(pkg, "github.com/alecthomas/chroma") ||
			strings.HasPrefix(pkg, "github.com/dlclark/regexp2") {
			t.Errorf("gui depends on %s", pkg)
		}
	}
}

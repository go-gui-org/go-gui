// Package depcheck holds the check that the dependency tests of gui and
// gui/backend share. Only test files import it.
package depcheck

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// NoChroma fails t if the package in the current directory, which for a
// test is the package under test, depends on chroma (#1710). Chroma
// registers every lexer in a package-level var, so the linker cannot
// drop it: one import adds megabytes and thousands of init allocations
// to every app. name is the package name for the failure message.
//
// Each package that needs the check calls this from its own test. go
// test caches a result by the test binary and the files the test
// process reads, not by what a subprocess reads, so a check of another
// package would keep a cached PASS after that package changed.
func NoChroma(t *testing.T, name string) {
	t.Helper()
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
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not on PATH")
	}
	// A -tags flag given to go test does not reach the subprocess, so
	// each variant of the build is listed by name. "gl" selects the
	// OpenGL backend where another one is the default.
	for _, tags := range []string{"", "gl"} {
		// Output, not CombinedOutput: a module download notice on
		// stderr must not enter the package list.
		// goTool is the go command from exec.LookPath and the arguments
		// are constants, so no outside input reaches the command line.
		out, err := exec.Command(goTool, "list", "-tags="+tags, "-deps", ".").Output() // #nosec G204
		if err != nil {
			var stderr []byte
			if exit, ok := errors.AsType[*exec.ExitError](err); ok {
				stderr = exit.Stderr
			}
			t.Fatalf("go list -tags=%q: %v\n%s", tags, err, stderr)
		}
		for pkg := range strings.FieldsSeq(string(out)) {
			if strings.HasPrefix(pkg, "github.com/alecthomas/chroma") ||
				strings.HasPrefix(pkg, "github.com/dlclark/regexp2") {
				t.Errorf("%s depends on %s (-tags=%q)", name, pkg, tags)
			}
		}
	}
}

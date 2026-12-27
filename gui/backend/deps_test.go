package backend

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// TestBackendNoChromaDependency: an app that imports gui/backend does
// not link chroma (#1710). It is apart from the test in gui so that a
// new dependency of this package invalidates the cached result.
func TestBackendNoChromaDependency(t *testing.T) {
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
			t.Errorf("gui/backend depends on %s", pkg)
		}
	}
}

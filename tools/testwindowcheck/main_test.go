package main

import (
	"os"
	"path/filepath"
	"testing"
)

// newWindow is the call the check looks for. It is built from string(call)
// so this file does not contain the call itself and fail TestRepoPasses.
var newWindow = string(call)

func writeFile(t *testing.T, path, src string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A test file that calls gui.NewWindow is reported. A non-test file, a
// test file that uses gui.NewTestWindow and a hidden directory are not.
func TestCheckFlagsNewWindowInTests(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "x_test.go"), newWindow+"cfg)\n")
	writeFile(t, filepath.Join(root, "a", "x.go"), newWindow+"cfg)\n")
	writeFile(t, filepath.Join(root, "b", "y_test.go"), "gui.NewTestWindow(t, cfg)\n")
	writeFile(t, filepath.Join(root, ".git", "z_test.go"), newWindow+"cfg)\n")

	found, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].path != "a/x_test.go" || found[0].count != 1 {
		t.Fatalf("found = %+v, want one call in a/x_test.go", found)
	}
}

// An allowed file passes up to its count. One more call fails it.
func TestCheckAllowlistIsACount(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "examples", "settings", "main_test.go")
	writeFile(t, path, newWindow+"a)\n")
	found, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 0 {
		t.Fatalf("found = %+v, want none within the allowed count", found)
	}

	writeFile(t, path, newWindow+"a)\n"+newWindow+"b)\n")
	found, err = check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].count != 2 || found[0].limit != 1 {
		t.Fatalf("found = %+v, want one finding over the limit", found)
	}
}

// The repo itself passes.
func TestRepoPasses(t *testing.T) {
	found, err := check(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range found {
		t.Errorf("%s: %d calls, %d allowed", f.path, f.count, f.limit)
	}
}

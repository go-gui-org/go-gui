// testwindowcheck fails when a test file calls gui.NewWindow (issue #1529).
//
// gui.NewWindow adds the window to the live-window list, and only
// WindowCleanup takes it off. A test that never calls WindowCleanup keeps
// the window alive for the rest of the test binary. If the view started a
// repeating animation, its goroutine keeps ticking, and its allocations
// show up in every later testing.AllocsPerRun gate (#840).
//
// gui.NewTestWindow(t, cfg) registers WindowCleanup with the test, so a
// test uses it. The few files that must call gui.NewWindow are listed in
// allowed, each with the number of calls and the reason. Each of those
// calls does its own cleanup.
//
// Usage, from the repo root:
//
//	go run ./tools/testwindowcheck/
//
// Exit code is 0 when every call is allowed, 1 with a ::error:: annotation
// for each call that is not.
package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// allowed maps a test file (slash path from the repo root) to the number
// of gui.NewWindow calls it may make. A count, not a flag, so a new call
// in an allowed file still fails the check.
var allowed = map[string]int{
	// The helper for backend tests: the backend runs OnInit and reads the
	// cfg size itself. The helper registers WindowCleanup.
	"gui/backend/gl/window_helper_test.go": 1,
	// Same helper for the soft renderer: RenderToImage runs OnInit.
	"gui/backend/soft/window_helper_test.go": 1,
	// An Example has no testing.T. It defers WindowCleanup.
	"gui/window_stream_example_test.go": 1,
	// Runs from TestMain before m.Run, with no testing.T. Each window
	// defers WindowCleanup.
	"gui/backend/metal/icon_test.go":         5,
	"gui/backend/metal/frame_pump_test.go":   1,
	"gui/backend/metal/presentation_test.go": 1,
	"gui/backend/metal/rune_test.go":         2,

	"gui/backend/metal/window_fullscreen_darwin_test.go": 1,
	// Shows the headless path, where soft.RenderToPNG runs OnInit.
	"examples/headless_png/main_test.go": 1,
	// Needs the real settings store, and runs OnInit once by hand.
	"examples/settings/main_test.go": 1,
}

var call = []byte("gui.NewWindow(")

// finding is one call that the allowlist does not cover.
type finding struct {
	path  string
	count int
	limit int
}

func main() {
	found, err := check(".")
	if err != nil {
		fmt.Fprintf(os.Stderr, "testwindowcheck: %v\n", err)
		os.Exit(1)
	}
	for _, f := range found {
		fmt.Fprintf(os.Stderr,
			"::error file=%s::%d gui.NewWindow calls, %d allowed. "+
				"Use gui.NewTestWindow(t, cfg) in a test (#1529).\n",
			f.path, f.count, f.limit)
	}
	if len(found) != 0 {
		os.Exit(1)
	}
}

// check walks root and returns the test files whose gui.NewWindow calls
// are more than allowed permits, sorted by path.
func check(root string) ([]finding, error) {
	var found []finding
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Skip hidden directories (.git, .bin) and vendored trees.
			name := d.Name()
			if path != root && (strings.HasPrefix(name, ".") || name == "vendor" ||
				name == "node_modules" || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path) // #nosec G304 -- path comes from WalkDir over the repo tree, not from input
		if err != nil {
			return err
		}
		n := bytes.Count(src, call)
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if limit := allowed[rel]; n > limit {
			found = append(found, finding{path: rel, count: n, limit: limit})
		}
		return nil
	})
	slices.SortFunc(found, func(a, b finding) int { return strings.Compare(a.path, b.path) })
	return found, err
}

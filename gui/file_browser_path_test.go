package gui

// Tests of the filter-or-path box (#831): which text is a path, where
// Enter goes, and what a list change does to a half-made double-click.

import (
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"
)

func TestFileBrowserQueryEnterGoesToPath(t *testing.T) {
	w, _ := fbOpenBrowser(t, nil)
	w.fileBrowser.query = filepath.Join(fbRoot, "sub")
	if err := w.TestKey(fileBrowserPathID, KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(fbRoot, "sub"); w.fileBrowser.dir != want {
		t.Fatalf("dir = %q, want %q", w.fileBrowser.dir, want)
	}
	if w.fileBrowser.query != "" {
		t.Fatalf("query = %q, want cleared by the folder change", w.fileBrowser.query)
	}
}

// In open mode a typed path to a file accepts it.
func TestFileBrowserQueryEnterAcceptsFile(t *testing.T) {
	w, got := fbOpenBrowser(t, nil)
	w.fileBrowser.query = filepath.Join(fbRoot, "b.md")
	if err := w.TestKey(fileBrowserPathID, KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	if got.Status != DialogOK || !slices.Equal(got.PathStrings(), []string{filepath.Join(fbRoot, "b.md")}) {
		t.Fatalf("result = %+v", *got)
	}
}

func TestFileBrowserQueryEnterExpandsHome(t *testing.T) {
	w, _ := fbOpenBrowser(t, homeFS{mapDirFS: mapDirFS{fstest.MapFS{"proj/sub/c.txt": {}}}, home: fbRoot})
	w.fileBrowser.query = "~/sub"
	if err := w.TestKey(fileBrowserPathID, KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(fbRoot, "sub"); w.fileBrowser.dir != want {
		t.Fatalf("dir = %q, want %q", w.fileBrowser.dir, want)
	}
}

// Filter text is not a path: Enter acts on the first match, so typing
// part of a folder name and Enter opens it.
func TestFileBrowserQueryEnterActivatesMatch(t *testing.T) {
	w, _ := fbOpenBrowser(t, nil)
	if err := w.TestFocus(fileBrowserPathID); err != nil {
		t.Fatal(err)
	}
	fileBrowserSetQuery(w, "su")
	w.TestRender(nil)
	if err := w.TestKey(fileBrowserPathID, KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(fbRoot, "sub"); w.fileBrowser.dir != want {
		t.Fatalf("dir = %q, want %q", w.fileBrowser.dir, want)
	}
}

func TestFileBrowserLooksLikePath(t *testing.T) {
	onWindows := filepath.Separator == '\\'
	for s, want := range map[string]bool{
		"":       false,
		"abc":    false,
		"~":      true,
		"~/x":    true,
		"~x":     false,
		"/":      true,
		"1:/x":   false,
		"C:file": false,
		"./x":    true,
		"../x":   true,
		".g":     false,
		"..":     false,
		".":      false,
		"...":    false,
		"~/":     true,
		// "\\" is a separator, and "C:" a drive, only on Windows.
		// Elsewhere both are parts of a name, which filepath.Join would
		// not split.
		`~\x`:   onWindows,
		`\\srv`: onWindows,
		`C:\`:   onWindows,
		"c:/x":  onWindows,
		`..\x`:  onWindows,
		`.\x`:   onWindows,
	} {
		if got := fileBrowserLooksLikePath(s); got != want {
			t.Errorf("fileBrowserLooksLikePath(%q) = %v, want %v", s, got, want)
		}
	}
}

// "./" and "../" in the filter box are paths from the current folder,
// so Enter goes there instead of acting on the cursor row.
func TestFileBrowserQueryEnterRelativePath(t *testing.T) {
	w, _ := fbOpenBrowser(t, nil)
	w.fileBrowser.query = "./sub"
	if err := w.TestKey(fileBrowserPathID, KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(fbRoot, "sub"); w.fileBrowser.dir != want {
		t.Fatalf("after ./sub: dir = %q, want %q", w.fileBrowser.dir, want)
	}
	w.fileBrowser.query = "../sub"
	if err := w.TestKey(fileBrowserPathID, KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(fbRoot, "sub"); w.fileBrowser.dir != want {
		t.Fatalf("after ../sub: dir = %q, want %q", w.fileBrowser.dir, want)
	}
	// With "\" in place of "/": on Windows the same jump; elsewhere one
	// name, so Enter must not open a folder named `..\sub`.
	w.fileBrowser.query = `..\sub`
	if err := w.TestKey(fileBrowserPathID, KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	// A failed jump keeps the folder and shows its error, so the error
	// line is what tells a jump to a missing `..\sub` from a filter.
	if e := w.fileBrowser.errText; e != "" {
		t.Fatalf(`after ..\sub: error %q, want none`, e)
	}
	if filepath.Separator == '\\' {
		if want := filepath.Join(fbRoot, "sub"); w.fileBrowser.dir != want {
			t.Fatalf(`after ..\sub: dir = %q, want %q`, w.fileBrowser.dir, want)
		}
	}
}

// A change that rebuilds the list moves other entries to the clicked
// row's index, so it ends a half-made double-click: the second click
// must not open the entry that now sits where the first one was.
func TestFileBrowserListChangeEndsDoubleClick(t *testing.T) {
	w, got := fbOpenBrowser(t, fbSortedFS())
	// The clock is manual and does not move, so the two row clicks are one
	// run of presses.
	w.TestStep(0)
	// Rows: "..", "z", "a.txt", "b.txt", "c.txt".
	if err := w.TestClick(fileBrowserRowID(2)); err != nil {
		t.Fatal(err)
	}
	// Flip the order as the active Name pill does, so row 2 is now c.txt.
	// Not by a click: that press alone would end the double-click.
	fileBrowserSortClicked(w, fileBrowserSortName)
	w.TestRender(nil)
	if name := w.fileBrowser.entries[2].name; name != "c.txt" {
		t.Fatalf("row 2 after flip = %q, want c.txt", name)
	}
	if err := w.TestClick(fileBrowserRowID(2)); err != nil {
		t.Fatal(err)
	}
	if w.fileBrowser == nil || len(got.Paths) > 0 {
		t.Fatalf("the click after the sort ended the dialog: browser nil %v, result %+v", w.fileBrowser == nil, *got)
	}
}

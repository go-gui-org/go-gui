package gui

// Tests for the browser's navigation aids: sort, hidden files, the
// filter-or-path box, the shortcuts, the breadcrumbs and the places
// row. file_browser_test.go covers the dialog flows.

import (
	"cmp"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// fbNow is a fixed "now" for the date column. Local time, as
// fileBrowserDateText formats in now's location.
var fbNow = time.Date(2026, time.June, 15, 12, 0, 0, 0, time.Local)

// fbOpenBrowser opens the in-window open dialog on fbRoot over fsys and
// renders a first frame. It returns the result OnDone saw.
func fbOpenBrowser(t *testing.T, fsys fileBrowserFS, filters ...NativeFileFilter) (*Window, *NativeDialogResult) {
	t.Helper()
	w := fileBrowserTestWindow(t)
	if fsys != nil {
		w.fileBrowserFS = fsys
	}
	got := &NativeDialogResult{}
	nativeOpenDialogImpl(w, NativeOpenDialogCfg{
		StartDir: fbRoot,
		Filters:  filters,
		OnDone:   func(r NativeDialogResult, _ *Window) { *got = r },
	}, false)
	w.TestRender(nil)
	return w, got
}

// fbSortedFS has files whose name, date and size orders all differ.
func fbSortedFS() mapDirFS {
	return mapDirFS{fstest.MapFS{
		"proj/b.txt":  {Data: make([]byte, 10), ModTime: fbNow.Add(-3 * time.Hour)},
		"proj/a.txt":  {Data: make([]byte, 30), ModTime: fbNow.Add(-1 * time.Hour)},
		"proj/c.txt":  {Data: make([]byte, 20), ModTime: fbNow.Add(-2 * time.Hour)},
		"proj/z/x":    {},
		"proj/.dot":   {},
		"proj/.dotd/": {Mode: fs.ModeDir},
	}}
}

func TestFileBrowserEntryMetadata(t *testing.T) {
	w, _ := fbOpenBrowser(t, mapDirFS{fstest.MapFS{
		"proj/big.bin": {Data: make([]byte, 1536), ModTime: time.Date(2001, 2, 3, 4, 5, 6, 0, time.Local)},
		"proj/sub/x":   {},
	}})
	var big, sub fileBrowserEntry
	for _, e := range w.fileBrowser.entries {
		switch e.name {
		case "big.bin":
			big = e
		case "sub":
			sub = e
		}
	}
	if big.size != 1536 || big.sizeText != "1.5 KB" || big.dateText != "2001-02-03" {
		t.Fatalf("file entry = %+v", big)
	}
	if !sub.isDir || sub.sizeText != "" {
		t.Fatalf("folder entry = %+v; a folder shows no size", sub)
	}
}

func TestFileBrowserSizeText(t *testing.T) {
	for n, want := range map[int64]string{
		0:               "0 B",
		1023:            "1023 B",
		1024:            "1.0 KB",
		5 * 1024 * 1024: "5.0 MB",
		3 << 30:         "3.00 GB",
		// Just under a unit rounds up to the next one, not to "1024.0".
		1048575:    "1.0 MB",
		1073741823: "1.00 GB",
		1048524:    "1023.9 KB",
	} {
		if got := fileBrowserSizeText(n); got != want {
			t.Errorf("fileBrowserSizeText(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestFileBrowserDateText(t *testing.T) {
	tests := []struct {
		t    time.Time
		want string
	}{
		{time.Time{}, ""},
		{fbNow.Add(-2 * time.Hour), "10:00"},
		{time.Date(2026, time.March, 4, 9, 0, 0, 0, time.Local), "Mar 4"},
		{time.Date(2025, time.December, 31, 9, 0, 0, 0, time.Local), "2025-12-31"},
	}
	months := fileBrowserLocale().MonthsShort
	for _, tt := range tests {
		if got := fileBrowserDateText(tt.t, fbNow, &months); got != tt.want {
			t.Errorf("fileBrowserDateText(%v) = %q, want %q", tt.t, got, tt.want)
		}
	}
}

func TestFileBrowserSortOrders(t *testing.T) {
	w, _ := fbOpenBrowser(t, fbSortedFS())
	check := func(label string, want ...string) {
		t.Helper()
		if got := fbEntryNames(w); !slices.Equal(got, want) {
			t.Fatalf("%s: entries = %q, want %q", label, got, want)
		}
	}
	// Folders first in every order; ".." stays first.
	check("name", "..", "z", "a.txt", "b.txt", "c.txt")
	fileBrowserFlipSort(w)
	check("name desc", "..", "z", "c.txt", "b.txt", "a.txt")
	// A new key takes its natural direction: newest first.
	fileBrowserSetSort(w, fileBrowserSortDate)
	check("date", "..", "z", "a.txt", "c.txt", "b.txt")
	fileBrowserSetSort(w, fileBrowserSortSize)
	check("size", "..", "z", "a.txt", "c.txt", "b.txt")
	fileBrowserFlipSort(w)
	check("size asc", "..", "z", "b.txt", "c.txt", "a.txt")
	fileBrowserSetSort(w, fileBrowserSortName)
	check("name again", "..", "z", "a.txt", "b.txt", "c.txt")
}

// The sort survives a folder change: it is a browser setting, not a
// property of one folder.
func TestFileBrowserSortKeptAcrossFolders(t *testing.T) {
	w, _ := fbOpenBrowser(t, fbSortedFS())
	fileBrowserSetSort(w, fileBrowserSortSize)
	fileBrowserNavigate(w, filepath.Join(fbRoot, "z"))
	fileBrowserNavigate(w, fbRoot)
	if got := fbEntryNames(w); !slices.Equal(got, []string{"..", "z", "a.txt", "c.txt", "b.txt"}) {
		t.Fatalf("entries = %q", got)
	}
}

func TestFileBrowserHiddenToggle(t *testing.T) {
	w, _ := fbOpenBrowser(t, fbSortedFS())
	if slices.Contains(fbEntryNames(w), ".dot") {
		t.Fatal("dotfile listed before Hidden is on")
	}
	if err := w.TestClick(fileBrowserHiddenID); err != nil {
		t.Fatal(err)
	}
	if got := fbEntryNames(w); !slices.Contains(got, ".dot") || !slices.Contains(got, ".dotd") {
		t.Fatalf("entries with Hidden on = %q", got)
	}
	// The shortcut turns it off again.
	if err := w.TestKey(fileBrowserListID, KeyPeriod, ShortcutModifier()|ModShift); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(fbEntryNames(w), ".dot") {
		t.Fatal("dotfile still listed after the shortcut")
	}
}

// One extension filter still gets the type select, because its last
// option, "All files", undoes the filter. Picking the filter again
// limits the list again.
func TestFileBrowserTypeSelectAllFiles(t *testing.T) {
	w, _ := fbOpenBrowser(t, nil, NativeFileFilter{Name: "Text", Extensions: []string{"txt"}})
	if _, ok := w.layout.FindByID(fileBrowserFilterID); !ok {
		t.Fatal("no type select for a single extension filter")
	}
	if slices.Contains(fbEntryNames(w), "b.md") {
		t.Fatal("b.md listed under the txt filter")
	}
	fileBrowserFilterSelected([]string{fileBrowserAllFilesValue}, EventCtx{Window: w})
	if !slices.Contains(fbEntryNames(w), "b.md") {
		t.Fatalf("entries with All files = %q", fbEntryNames(w))
	}
	fileBrowserFilterSelected([]string{"0"}, EventCtx{Window: w})
	if slices.Contains(fbEntryNames(w), "b.md") {
		t.Fatalf("entries after picking Text again = %q", fbEntryNames(w))
	}
}

// With no filter, or one filter that limits nothing, there is nothing to
// pick, so the toolbar shows no type select.
func TestFileBrowserTypeSelectHiddenWithoutChoice(t *testing.T) {
	for _, filters := range [][]NativeFileFilter{nil, {{Name: "Any"}}} {
		w, _ := fbOpenBrowser(t, nil, filters...)
		if _, ok := w.layout.FindByID(fileBrowserFilterID); ok {
			t.Errorf("filters %v: type select shown with nothing to pick", filters)
		}
	}
}

// The type select sits in the toolbar row, at its right end, not on a
// row of its own under the filter box.
func TestFileBrowserTypeSelectInToolbar(t *testing.T) {
	w, _ := fbOpenBrowser(t, nil, NativeFileFilter{Name: "Text", Extensions: []string{"txt"}})
	sel := fbFind(t, w, fileBrowserFilterID).Shape
	pill := fbFind(t, w, fileBrowserSortButtonID(fileBrowserSortName)).Shape
	box := fbFind(t, w, fileBrowserPathID).Shape
	if sel.Y+sel.Height <= pill.Y || sel.Y >= pill.Y+pill.Height {
		t.Errorf("select y %.1f..%.1f is not on the pill row %.1f..%.1f",
			sel.Y, sel.Y+sel.Height, pill.Y, pill.Y+pill.Height)
	}
	if right, boxRight := sel.X+sel.Width, box.X+box.Width; right < boxRight-0.5 {
		t.Errorf("select ends at x %.1f, want the row end %.1f", right, boxRight)
	}
}

func TestFileBrowserQueryFilters(t *testing.T) {
	w, _ := fbOpenBrowser(t, nil)
	fileBrowserSetQuery(w, "A.T")
	if got := fbEntryNames(w); !slices.Equal(got, []string{"a.txt"}) {
		t.Fatalf("entries for %q = %q", "A.T", got)
	}
	if i := w.VirtualListFocusedIndex(fileBrowserListID); i != 0 {
		t.Fatalf("cursor = %d, want the first match", i)
	}
	// ".." is listed only when it matches.
	fileBrowserSetQuery(w, "..")
	if got := fbEntryNames(w); !slices.Equal(got, []string{".."}) {
		t.Fatalf("entries for %q = %q", "..", got)
	}
	// A path is a jump, not a filter: the list stays whole while it is
	// typed.
	fileBrowserSetQuery(w, fbRoot)
	if got := fbEntryNames(w); len(got) != 4 {
		t.Fatalf("entries for a path = %q, want the whole folder", got)
	}
}

func TestFileBrowserContainsFold(t *testing.T) {
	tests := []struct {
		name, q string
		want    bool
	}{
		{"Report.TXT", "t.t", true},
		{"Report.TXT", "x", true},
		{"abc", "abcd", false},
		{"Ärger.txt", "ärg", true},
		{"abc", "", true},
	}
	for _, tt := range tests {
		if got := fileBrowserContainsFold(tt.name, tt.q); got != tt.want {
			t.Errorf("fileBrowserContainsFold(%q, %q) = %v", tt.name, tt.q, got)
		}
	}
}

// Escape first clears a typed filter, and only then closes the dialog.
func TestFileBrowserEscapeClearsQueryFirst(t *testing.T) {
	w, got := fbOpenBrowser(t, nil)
	fileBrowserSetQuery(w, "a")
	w.TestRender(nil)
	if err := w.TestKey(fileBrowserPathID, KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	if w.fileBrowser == nil || w.fileBrowser.query != "" {
		t.Fatalf("after first Escape: browser %v, want open with an empty filter", w.fileBrowser != nil)
	}
	if got := fbEntryNames(w); len(got) != 4 {
		t.Fatalf("entries after clear = %q", got)
	}
	w.TestRender(nil)
	if err := w.TestKey(fileBrowserListID, KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	if w.fileBrowser != nil || got.Status != DialogCancel {
		t.Fatalf("after second Escape: result %+v", *got)
	}
}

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

func TestFileBrowserQueryDownFocusesList(t *testing.T) {
	w, _ := fbOpenBrowser(t, nil)
	if err := w.TestKey(fileBrowserPathID, KeyDown, 0); err != nil {
		t.Fatal(err)
	}
	if !w.IsFocus(fileBrowserListID) {
		t.Fatal("Down in the filter box did not move focus to the list")
	}
}

func TestFileBrowserParentShortcut(t *testing.T) {
	w, _ := fbOpenBrowser(t, nil)
	fileBrowserNavigate(w, filepath.Join(fbRoot, "sub"))
	w.TestRender(nil)
	if err := w.TestKey(fileBrowserListID, KeyUp, ShortcutModifier()); err != nil {
		t.Fatal(err)
	}
	if w.fileBrowser.dir != fbRoot {
		t.Fatalf("dir = %q, want the parent %q", w.fileBrowser.dir, fbRoot)
	}
}

func TestFileBrowserCrumbs(t *testing.T) {
	sep := string(filepath.Separator)
	root := fileBrowserAbs(sep)
	abs := func(p string) string { return fileBrowserAbs(filepath.FromSlash(p)) }
	type c = fileBrowserCrumb
	tests := []struct {
		name      string
		dir, home string
		want      []fileBrowserCrumb
	}{
		{"root", root, "", []c{{root, root}}},
		{"plain", abs("/a/b"), "", []c{{root, root}, {"a", abs("/a")}, {"b", abs("/a/b")}}},
		{"home", abs("/h"), abs("/h"), []c{{"~", abs("/h")}}},
		{"under home", abs("/h/x"), abs("/h"), []c{{"~", abs("/h")}, {"x", abs("/h/x")}}},
		// "/hx" shares the prefix "/h" but is not inside it.
		{"home prefix", abs("/hx"), abs("/h"), []c{{root, root}, {"hx", abs("/hx")}}},
		{"deep", abs("/1/2/3/4/5/6/7"), "", []c{
			{root, root}, {"…", ""},
			{"4", abs("/1/2/3/4")}, {"5", abs("/1/2/3/4/5")},
			{"6", abs("/1/2/3/4/5/6")}, {"7", abs("/1/2/3/4/5/6/7")},
		}},
	}
	for _, tt := range tests {
		if got := fileBrowserCrumbs(tt.dir, tt.home); !slices.Equal(got, tt.want) {
			t.Errorf("%s: crumbs = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestFileBrowserCrumbClickNavigates(t *testing.T) {
	w, _ := fbOpenBrowser(t, nil)
	fileBrowserNavigate(w, filepath.Join(fbRoot, "sub"))
	w.TestRender(nil)
	// Crumb 1 is "proj" under the root crumb.
	if err := w.TestClick(bcCrumbID(fileBrowserCrumbsID, "1")); err != nil {
		t.Fatal(err)
	}
	if w.fileBrowser.dir != fbRoot {
		t.Fatalf("dir = %q, want %q", w.fileBrowser.dir, fbRoot)
	}
	// The breadcrumb is not focusable, but its click handler still calls
	// SetFocus with its own ID. The dialog layer moves that escaped focus
	// back to the list on the next arrange (retainDialogFocus), so the
	// list keys keep working and no unknown-focus finding is left.
	w.TestRender(nil)
	if !w.IsFocus(fileBrowserListID) {
		t.Fatalf("focus = %q, want the list", w.FocusID())
	}
	if f := w.TestFindings(DebugAll); len(f) != 0 {
		t.Fatalf("findings = %v", f)
	}
}

func TestFileBrowserPlaces(t *testing.T) {
	home := fileBrowserAbs(filepath.FromSlash("/home/u"))
	fsys := homeFS{
		mapDirFS: mapDirFS{fstest.MapFS{
			"home/u/Desktop/x":   {},
			"home/u/Movies/x":    {},
			"home/u/Videos/x":    {},
			"Volumes/Backup/x":   {},
			"Volumes/.hidden/x":  {},
			"Volumes/Macintosh":  {Mode: fs.ModeSymlink},
			"proj/a.txt":         {},
			"home/u/Documents/x": {},
		}},
		home: home,
		// A drive not in the fake: drives are listed without a Stat,
		// which can stall on a dead network drive.
		drives: []string{fbRoot, fbRoot, `Q:\`},
	}
	labels := func(ps []fileBrowserPlace) []string {
		out := make([]string, len(ps))
		for i, p := range ps {
			out[i] = p.label
		}
		return out
	}
	if got := labels(fileBrowserPlaces(fsys, home, "darwin")); !slices.Equal(got,
		[]string{"Home", "Desktop", "Documents", "Movies", "Backup"}) {
		t.Errorf("darwin places = %q", got)
	}
	if got := labels(fileBrowserPlaces(fsys, home, "linux")); !slices.Equal(got,
		[]string{"Home", "Desktop", "Documents", "Videos"}) {
		t.Errorf("linux places = %q", got)
	}
	// The same drive twice is one place; the drive not on disk is
	// still listed, as nothing touched it.
	got := fileBrowserPlaces(fsys, home, "windows")
	if n := len(got); n != 6 || got[4].path != fbRoot || got[5].path != `Q:\` {
		t.Errorf("windows places = %+v", got)
	}
	if got := fileBrowserPlaces(fsys, "", "linux"); len(got) != 0 {
		t.Errorf("places with no home = %+v", got)
	}
}

func TestFileBrowserPlaceClickNavigates(t *testing.T) {
	w, _ := fbOpenBrowser(t, homeFS{
		mapDirFS: mapDirFS{fstest.MapFS{"proj/sub/c.txt": {}}},
		home:     filepath.Join(fbRoot, "sub"),
	})
	if err := w.TestClick(fileBrowserPlaceButtonID(0)); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(fbRoot, "sub"); w.fileBrowser.dir != want {
		t.Fatalf("dir = %q, want home %q", w.fileBrowser.dir, want)
	}
}

func TestFileBrowserLooksLikePath(t *testing.T) {
	for s, want := range map[string]bool{
		"":       false,
		"abc":    false,
		"~":      true,
		"~/x":    true,
		`~\x`:    true,
		"~x":     false,
		"/":      true,
		`\\srv`:  true,
		`C:\`:    true,
		"c:/x":   true,
		"1:/x":   false,
		"C:file": false,
		"./x":    true,
		"../x":   true,
		`..\x`:   true,
		`.\x`:    true,
		".g":     false,
		"..":     false,
		".":      false,
		"...":    false,
	} {
		if got := fileBrowserLooksLikePath(s); got != want {
			t.Errorf("fileBrowserLooksLikePath(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestFileBrowserEmptyText(t *testing.T) {
	loc := LocaleEnUS
	w, _ := fbOpenBrowser(t, mapDirFS{fstest.MapFS{"proj/a.md": {}}},
		NativeFileFilter{Name: "Text", Extensions: []string{"txt"}})
	st := w.fileBrowser
	if got := fileBrowserEmptyText(st, loc); got != loc.StrNoMatchingFiles {
		t.Errorf("filtered out: %q", got)
	}
	fileBrowserShowAllFiles(w)
	if got := fileBrowserEmptyText(st, loc); got != "" {
		t.Errorf("with a.md listed: %q", got)
	}
	fileBrowserSetQuery(w, "zzz")
	if got := fileBrowserEmptyText(st, loc); got != loc.StrNoMatches {
		t.Errorf("no match: %q", got)
	}
	w.fileBrowserFS = mapDirFS{fstest.MapFS{"proj": {Mode: fs.ModeDir}}}
	fileBrowserNavigate(w, fbRoot)
	if got := fileBrowserEmptyText(st, loc); got != loc.StrEmptyFolder {
		t.Errorf("empty folder: %q", got)
	}
}

func TestFileBrowserEntryIcon(t *testing.T) {
	for _, tt := range []struct {
		e    fileBrowserEntry
		want string
	}{
		{fileBrowserEntry{name: fileBrowserParent, isDir: true}, IconArrowUp},
		{fileBrowserEntry{name: "d", isDir: true}, IconFolder},
		{fileBrowserEntry{name: "clip.MOV"}, IconFileMovie},
		{fileBrowserEntry{name: "song.flac"}, IconFileAudio},
		{fileBrowserEntry{name: "pic.png"}, IconFileImage},
		{fileBrowserEntry{name: "a.zip"}, IconFileZip},
		{fileBrowserEntry{name: "notes"}, IconFile},
	} {
		if got := fileBrowserEntryIcon(tt.e); got != tt.want {
			t.Errorf("icon for %q = %q, want %q", tt.e.name, got, tt.want)
		}
	}
}

// fbManyFS returns a folder of n files with sizes and dates.
func fbManyFS(n int) mapDirFS {
	m := fstest.MapFS{}
	for i := range n {
		name := "proj/f" + strconv.Itoa(i) + ".txt"
		m[name] = &fstest.MapFile{Data: make([]byte, i), ModTime: fbNow.Add(-time.Duration(i) * time.Minute)}
	}
	return mapDirFS{m}
}

// A frame costs the same for a big folder as for a small one: the list
// builds only the rows on screen, and a row formats no text, because
// the size and the date were formatted when the folder was read.
func TestFileBrowserFrameAllocsFlatInFolderSize(t *testing.T) {
	frameAllocs := func(n int) float64 {
		w, _ := fbOpenBrowser(t, fbManyFS(n))
		w.TestRender(nil)
		return testing.AllocsPerRun(20, func() { w.TestRender(nil) })
	}
	// Both folders fill the list, so the same rows are on screen. A
	// cost per entry, or per row formatted each frame, shows as a gap.
	small, big := frameAllocs(50), frameAllocs(500)
	if big > small+2 {
		t.Fatalf("frame allocs: %v for 50 entries, %v for 500", small, big)
	}
}

// The full browser (places, the All files toggle, hidden rows) renders
// with no debug findings: no duplicate or missing IDs.
func TestFileBrowserFullNoDebugFindings(t *testing.T) {
	w, _ := fbOpenBrowser(t, homeFS{mapDirFS: fbSortedFS(), home: fbRoot},
		NativeFileFilter{Name: "Text", Extensions: []string{"txt"}},
		NativeFileFilter{Name: "Any"})
	fileBrowserToggleHidden(w)
	w.TestRender(nil)
	if found := w.TestFindings(DebugAll); len(found) > 0 {
		t.Fatalf("findings: %v", found)
	}
}

// Folder mode lists folders only, so a folder of files has no choice
// in it, but it is not empty: the line says "No folders".
func TestFileBrowserFolderModeFilesOnly(t *testing.T) {
	w := fileBrowserTestWindow(t)
	w.fileBrowserFS = mapDirFS{fstest.MapFS{"proj/a.txt": {}}}
	nativeFolderDialogImpl(w, NativeFolderDialogCfg{StartDir: fbRoot}, false)
	if got := fileBrowserEmptyText(w.fileBrowser, LocaleEnUS); got != LocaleEnUS.StrNoFolders {
		t.Fatalf("folder of files: %q, want %q", got, LocaleEnUS.StrNoFolders)
	}
}

// A Locale an app built before the browser strings existed has them
// empty. The browser falls back to en-US for each, so the overwrite
// question has no "%!(EXTRA" and no label is blank.
func TestFileBrowserEmptyLocaleFallsBack(t *testing.T) {
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })
	SetLocale(Locale{ID: "app-old"})

	loc := fileBrowserLocale()
	if loc.StrReplaceFile != LocaleEnUS.StrReplaceFile ||
		loc.StrNotAFolder != LocaleEnUS.StrNotAFolder ||
		loc.StrBadFileName != LocaleEnUS.StrBadFileName ||
		loc.StrFilterOrPath != LocaleEnUS.StrFilterOrPath ||
		loc.StrOK != LocaleEnUS.StrOK {
		t.Fatalf("fallback locale = %+v", loc)
	}
	// The month names fall back too: a this-year date is not " 4".
	months := loc.MonthsShort
	if got := fileBrowserDateText(time.Date(2026, time.March, 4, 9, 0, 0, 0, time.Local), fbNow, &months); got != "Mar 4" {
		t.Fatalf("this-year date with no month names = %q", got)
	}

	// The real flow: a save over an existing file asks in English.
	w := fileBrowserTestWindow(t)
	nativeSaveDialogImpl(w, NativeSaveDialogCfg{
		StartDir: fbRoot, DefaultName: "a.txt", ConfirmOverwrite: true,
	}, false)
	w.TestRender(nil)
	fileBrowserAccept(w)
	ly := w.TestRender(nil)
	if !fbLayoutHasText(ly, "a.txt already exists. Replace it?") {
		t.Fatal("overwrite question not shown in en-US")
	}
}

// fbLayoutHasText reports whether a text shape in ly shows text.
func fbLayoutHasText(ly *Layout, text string) bool {
	if ly == nil {
		return false
	}
	if ly.Shape != nil && ly.Shape.TC != nil && ly.Shape.TC.Text == text {
		return true
	}
	for i := range ly.Children {
		if fbLayoutHasText(&ly.Children[i], text) {
			return true
		}
	}
	return false
}

// Cmd/Ctrl+Up from the filter box: under the Control binding Input does
// not use Ctrl+Up, so the browser goes to the parent. Under the Command
// binding Input takes Cmd+Up as "caret to start" first, so the folder
// stays (fileBrowserShortcut's doc comment). Both are pinned here, so a
// change to either side is a decision, not an accident.
func TestFileBrowserParentShortcutFromFilterBox(t *testing.T) {
	for _, tt := range []struct {
		mode   KeyBindingMode
		mod    Modifier
		parent bool
	}{
		{KeyBindingControl, ModCtrl, true},
		{KeyBindingCommand, ModSuper, false},
	} {
		setKeyBindingForTest(t, tt.mode)
		w, _ := fbOpenBrowser(t, nil)
		sub := filepath.Join(fbRoot, "sub")
		fileBrowserNavigate(w, sub)
		w.TestRender(nil)
		if err := w.TestKey(fileBrowserPathID, KeyUp, tt.mod); err != nil {
			t.Fatal(err)
		}
		want := sub
		if tt.parent {
			want = fbRoot
		}
		if w.fileBrowser.dir != want {
			t.Errorf("mode %v: dir = %q, want %q", tt.mode, w.fileBrowser.dir, want)
		}
	}
}

// fbLayoutTestWindow is a window wide and tall enough for the whole
// dialog, so geometry checks see the real layout and not a squeezed one.
func fbLayoutTestWindow(t *testing.T, fsys fileBrowserFS) *Window {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{State: new(int), Width: fileBrowserWidth + 40, Height: 640})
	w.fileBrowserFS = fsys
	w.SetView(func(*Window) View { return Column(ContainerCfg{Sizing: FillFill}) })
	nativeOpenDialogImpl(w, NativeOpenDialogCfg{StartDir: fbRoot}, false)
	w.TestRender(nil)
	return w
}

func fbFind(t *testing.T, w *Window, id string) *Layout {
	t.Helper()
	ly, ok := w.layout.FindByID(id)
	if !ok || ly.Shape == nil {
		t.Fatalf("no layout for %q", id)
	}
	return ly
}

// The vertical scrollbar is drawn over the rows. A row keeps room for
// it on the right, so the bar does not cover the date column.
func TestFileBrowserScrollbarClearsDateColumn(t *testing.T) {
	w := fbLayoutTestWindow(t, fbManyFS(60))
	list := fbFind(t, w, fileBrowserListID).Shape
	row := fbFind(t, w, fileBrowserRowID(0))
	date := row.Children[len(row.Children)-1].Shape
	sb := &guiTheme.ScrollbarStyle
	barLeft := list.X + list.Width - sb.GapEdge - sb.Size
	if right := date.X + date.Width; right > barLeft {
		t.Fatalf("date column ends at %.1f, scrollbar starts at %.1f", right, barLeft)
	}
}

// The breadcrumb row sits under the entry list and above the OK
// button, and the places row is the top of the dialog.
func TestFileBrowserCrumbsUnderList(t *testing.T) {
	w := fbLayoutTestWindow(t, homeFS{mapDirFS: mapDirFS{fstest.MapFS{"proj/a.txt": {}}}, home: fbRoot})
	crumbs := fbFind(t, w, fileBrowserCrumbsID).Shape
	refresh := fbFind(t, w, fileBrowserRefreshID).Shape
	list := fbFind(t, w, fileBrowserListID).Shape
	place := fbFind(t, w, fileBrowserPlaceButtonID(0)).Shape
	ok := fbFind(t, w, fileBrowserOKID).Shape
	if top := min(crumbs.Y, refresh.Y); top < list.Y+list.Height {
		t.Fatalf("crumbs top %.1f above list bottom %.1f", top, list.Y+list.Height)
	}
	if bottom := max(crumbs.Y+crumbs.Height, refresh.Y+refresh.Height); bottom > ok.Y {
		t.Fatalf("crumbs bottom %.1f below OK top %.1f", bottom, ok.Y)
	}
	if place.Y >= list.Y {
		t.Fatalf("places y %.1f not above list y %.1f", place.Y, list.Y)
	}
}

// fileBrowserCompareFold must order names as strings.ToLower does,
// ASCII or not, and must not allocate for ASCII names.
func TestFileBrowserCompareFold(t *testing.T) {
	names := []string{
		"", "a", "A", "ab", "aB", "Ab", "b", "B", "a.txt", "A.TXT", "a_b", "a[b",
		"Z", "z", "é", "É", "aé", "aÉ", "ä", "a", "abc", "ABD", "İ", "ı", "~x", "@x",
	}
	sign := func(c int) int { return cmp.Compare(c, 0) }
	for _, a := range names {
		for _, b := range names {
			want := sign(cmp.Compare(strings.ToLower(a), strings.ToLower(b)))
			if got := sign(fileBrowserCompareFold(a, b)); got != want {
				t.Errorf("compareFold(%q, %q) = %d, want %d", a, b, got, want)
			}
		}
	}
	if n := testing.AllocsPerRun(100, func() { fileBrowserCompareFold("ReadMe.TXT", "README.md") }); n != 0 {
		t.Fatalf("allocs = %v, want 0", n)
	}
}

// The toolbar and the filter box drive the list through their real
// handlers: a click on a sort pill, a second click on the same pill
// (which reverses the order), and text typed into the filter box.
func TestFileBrowserToolbarAndFilterBoxDriveList(t *testing.T) {
	w, _ := fbOpenBrowser(t, fbSortedFS())
	if err := w.TestClick(fileBrowserSortButtonID(fileBrowserSortDate)); err != nil {
		t.Fatal(err)
	}
	if got := fbEntryNames(w); !slices.Equal(got, []string{"..", "z", "a.txt", "c.txt", "b.txt"}) {
		t.Fatalf("date sort: entries = %q", got)
	}
	if err := w.TestClick(fileBrowserSortButtonID(fileBrowserSortDate)); err != nil {
		t.Fatal(err)
	}
	if got := fbEntryNames(w); !slices.Equal(got, []string{"..", "z", "b.txt", "c.txt", "a.txt"}) {
		t.Fatalf("date asc: entries = %q", got)
	}
	if err := w.TestType(fileBrowserPathID, "B.T"); err != nil {
		t.Fatal(err)
	}
	if got := fbEntryNames(w); !slices.Equal(got, []string{"b.txt"}) {
		t.Fatalf("filter: entries = %q", got)
	}
}

// A click on another sort pill sorts by that key in its default order,
// and the active pill is the only one with the accent fill.
func TestFileBrowserSortPillsMarkActiveKey(t *testing.T) {
	w, _ := fbOpenBrowser(t, fbSortedFS())
	if err := w.TestClick(fileBrowserSortButtonID(fileBrowserSortSize)); err != nil {
		t.Fatal(err)
	}
	if st := w.fileBrowser; st.sortBy != fileBrowserSortSize || !st.sortDesc {
		t.Fatalf("sort = %v desc=%v, want size desc", st.sortBy, st.sortDesc)
	}
	for by := range fileBrowserSortSize + 1 {
		got := fbFind(t, w, fileBrowserSortButtonID(by)).Shape.A11YState&AccessStateSelected != 0
		if want := by == fileBrowserSortSize; got != want {
			t.Errorf("pill %d selected = %v, want %v", by, got, want)
		}
	}
}

// Refresh reads the folder again: a file added after the browser opened
// shows up.
func TestFileBrowserRefreshRereadsFolder(t *testing.T) {
	fsys := fbSortedFS()
	w, _ := fbOpenBrowser(t, fsys)
	before := len(fbEntryNames(w))
	fsys.m["proj/new.txt"] = &fstest.MapFile{}
	if err := w.TestClick(fileBrowserRefreshID); err != nil {
		t.Fatal(err)
	}
	if got := fbEntryNames(w); len(got) != before+1 || !slices.Contains(got, "new.txt") {
		t.Fatalf("entries after refresh = %q, want new.txt added", got)
	}
}

// The active place takes the accent fill and its icon the on-accent
// color, so the icon does not vanish into the fill. The others are
// dimmed to the secondary text role.
func TestFileBrowserActivePlaceIsAccent(t *testing.T) {
	w := fbLayoutTestWindow(t, homeFS{mapDirFS: mapDirFS{fstest.MapFS{"proj/sub/a.txt": {}}}, home: fbRoot})
	st := w.fileBrowser
	// Home is the start folder, so its place is active. Inside sub no
	// place is: both looks are checked.
	for _, dir := range []string{fbRoot, filepath.Join(fbRoot, "sub")} {
		if !fileBrowserNavigate(w, dir) {
			t.Fatalf("navigate %s failed", dir)
		}
		w.TestRender(nil)
		sawActive, sawQuiet := false, false
		for i, p := range st.places {
			b := fbFind(t, w, fileBrowserPlaceButtonID(i))
			active := fileBrowserPathsEqual(p.path, st.dir)
			sawActive, sawQuiet = sawActive || active, sawQuiet || !active
			if got := b.Shape.Color == guiTheme.buttonStylePrimary.Colors.Base; got != active {
				t.Errorf("%s: place %q accent = %v, want %v", dir, p.label, got, active)
			}
			// Icon and label: on-accent when active, the secondary role
			// when not, so the inactive places read quieter than the
			// file names.
			want := guiTheme.TextStyleSecondary.Color
			if active {
				want = guiTheme.ColorTextOnAccent
			}
			for k, ch := range b.Children {
				if c := ch.Shape.TC.TextStyle.Color; c != want {
					t.Errorf("%s: place %q child %d color = %v, want %v", dir, p.label, k, c, want)
				}
			}
		}
		if dir == fbRoot && !sawActive {
			t.Errorf("%s: no active place", dir)
		}
		if dir != fbRoot && !sawQuiet {
			t.Errorf("%s: no inactive place", dir)
		}
	}
}

func TestFileBrowserExpandHomeEdges(t *testing.T) {
	home := filepath.FromSlash("/home/u")
	for _, tt := range []struct{ in, home, want string }{
		{"~", home, home},
		{"~/src", home, filepath.Join(home, "src")},
		{`~\src`, home, filepath.Join(home, "src")},
		{"~bob/x", home, "~bob/x"}, // another user's home is not expanded
		{"~/x", "", "~/x"},         // unknown home: left as typed
		{"", home, ""},
		{"/abs", home, "/abs"},
	} {
		if got := fileBrowserExpandHome(tt.in, tt.home); got != tt.want {
			t.Errorf("expandHome(%q, %q) = %q, want %q", tt.in, tt.home, got, tt.want)
		}
	}
}

// The list stands out from the dialog in both themes: by its fill
// where the theme's list fill differs from the dialog's (dark), and by
// its border where it does not (light, where both are white). Without
// them the rows ran into the toolbar above and the crumbs below.
func TestFileBrowserListIsDelineated(t *testing.T) {
	for _, th := range []Theme{ThemeDark, ThemeLight} {
		w := fbLayoutTestWindow(t, homeFS{mapDirFS: mapDirFS{fstest.MapFS{"proj/a.txt": {}}}, home: fbRoot})
		w.SetTheme(th)
		w.TestRender(nil)
		list := fbFind(t, w, fileBrowserListID).Shape
		if list.Color != th.listBoxStyle.Colors.Base {
			t.Fatalf("%s: list fill = %v, want the list box fill %v", th.Name, list.Color, th.listBoxStyle.Colors.Base)
		}
		if list.SizeBorder == 0 && list.Color == th.dialogStyle.Colors.Base {
			t.Fatalf("%s: list has no border and the dialog's fill %v", th.Name, list.Color)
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
}

// A change that rebuilds the list moves other entries to the clicked
// row's index, so it ends a half-made double-click: the second click
// must not open the entry that now sits where the first one was.
func TestFileBrowserListChangeEndsDoubleClick(t *testing.T) {
	w, got := fbOpenBrowser(t, fbSortedFS())
	now := goldenInstant()
	w.setVirtualNow(&now)
	// Rows: "..", "z", "a.txt", "b.txt", "c.txt".
	if err := w.TestClick(fileBrowserRowID(2)); err != nil {
		t.Fatal(err)
	}
	// A second click on the active Name pill flips the order, so row 2
	// is now c.txt.
	if err := w.TestClick(fileBrowserSortButtonID(fileBrowserSortName)); err != nil {
		t.Fatal(err)
	}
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

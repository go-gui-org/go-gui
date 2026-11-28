package gui

// file_browser_nav.go — the in-window file browser's navigation aids:
// sorting, the filter-or-path box, the hidden and all-files toggles,
// the breadcrumbs, the places row, and the size and date text. The
// state and the dialog flow are in file_browser.go.

import (
	"cmp"
	"math"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// fileBrowserContainsFold reports whether name holds lowerQ, without
// case. lowerQ is already lower case. ASCII names, the common case, are
// matched without the allocation of strings.ToLower.
func fileBrowserContainsFold(name, lowerQ string) bool {
	for i := 0; i < len(name); i++ {
		if name[i] >= 0x80 {
			return strings.Contains(strings.ToLower(name), lowerQ)
		}
	}
	n := len(lowerQ)
	for i := 0; i+n <= len(name); i++ {
		if strings.EqualFold(name[i:i+n], lowerQ) {
			return true
		}
	}
	return false
}

// fileBrowserSortEntries orders entries: folders first, then by the
// sort key, then by name without case, then by exact name so the order
// is total. desc reverses the key and, for a name sort, the name.
func fileBrowserSortEntries(entries []fileBrowserEntry, by fileBrowserSort, desc bool) {
	slices.SortFunc(entries, func(a, b fileBrowserEntry) int {
		if a.isDir != b.isDir {
			if a.isDir {
				return -1
			}
			return 1
		}
		var c int
		switch by {
		case fileBrowserSortDate:
			c = a.modTime.Compare(b.modTime)
		case fileBrowserSortSize:
			c = cmp.Compare(a.size, b.size)
		}
		if c != 0 {
			if desc {
				return -c
			}
			return c
		}
		c = fileBrowserCompareFold(a.name, b.name)
		if c == 0 {
			c = cmp.Compare(a.name, b.name)
		}
		if by == fileBrowserSortName && desc {
			return -c
		}
		return c
	})
}

// fileBrowserCompareFold orders a and b as strings.ToLower would, but
// without its allocation for ASCII names. The sort calls it about
// n·log n times, so a folder of 100 000 mixed-case names would
// otherwise allocate millions of strings while it opens. A non-ASCII
// byte falls back to strings.ToLower from that byte on: the bytes
// before it are equal without case, so the order is the same.
func fileBrowserCompareFold(a, b string) int {
	n := min(len(a), len(b))
	for i := range n {
		ca, cb := a[i], b[i]
		if ca >= 0x80 || cb >= 0x80 {
			return cmp.Compare(strings.ToLower(a[i:]), strings.ToLower(b[i:]))
		}
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return cmp.Compare(ca, cb)
		}
	}
	return cmp.Compare(len(a), len(b))
}

// fileBrowserSetSort changes the sort key. A new key takes its natural
// direction: names A to Z, dates and sizes newest and largest first.
func fileBrowserSetSort(w *Window, by fileBrowserSort) {
	st := w.fileBrowser
	if st == nil || st.sortBy == by {
		return
	}
	st.sortBy = by
	st.sortDesc = by != fileBrowserSortName
	fileBrowserResort(w)
}

// fileBrowserFlipSort reverses the sort direction.
func fileBrowserFlipSort(w *Window) {
	if st := w.fileBrowser; st != nil {
		st.sortDesc = !st.sortDesc
		fileBrowserResort(w)
	}
}

// fileBrowserResort sorts again and puts the cursor on the first row.
func fileBrowserResort(w *Window) {
	st := w.fileBrowser
	fileBrowserSortEntries(st.all, st.sortBy, st.sortDesc)
	fileBrowserRefilter(st)
	w.SetVirtualListFocusedIndex(fileBrowserListID, 0)
}

// fileBrowserToggleHidden shows or hides dotfiles.
func fileBrowserToggleHidden(w *Window) {
	if st := w.fileBrowser; st != nil {
		st.showHidden = !st.showHidden
		fileBrowserRelist(w)
	}
}

// fileBrowserShowAllFiles lists every file, whatever the filter. Picking
// a filter again (fileBrowserSetFilter) turns it off.
func fileBrowserShowAllFiles(w *Window) {
	if st := w.fileBrowser; st != nil {
		st.showAllFiles = true
		fileBrowserRelist(w)
	}
}

// fileBrowserSetQuery sets the filter box text and filters the list.
// The cursor goes to the first row, which is the first match while a
// query is typed.
func fileBrowserSetQuery(w *Window, q string) {
	if st := w.fileBrowser; st != nil {
		st.query = q
		fileBrowserRelist(w)
	}
}

// fileBrowserRelist refilters and resets the cursor and the marks. A
// marked file the new list hides must not stay part of the choice.
func fileBrowserRelist(w *Window) {
	st := w.fileBrowser
	st.marked = st.marked[:0]
	fileBrowserRefilter(st)
	w.SetVirtualListFocusedIndex(fileBrowserListID, 0)
}

// fileBrowserHasExtFilter reports whether the active filter limits the
// files by extension. "All files" in the type select overrides it.
func fileBrowserHasExtFilter(st *fileBrowserState) bool {
	return st.cfg.mode != fileBrowserFolder &&
		st.filterIdx < len(st.filterExts) && len(st.filterExts[st.filterIdx]) > 0
}

// fileBrowserAnyExtFilter reports whether some filter limits extensions,
// so "All files" is a real choice. Folder mode lists no files.
func fileBrowserAnyExtFilter(st *fileBrowserState) bool {
	if st.cfg.mode == fileBrowserFolder {
		return false
	}
	for _, exts := range st.filterExts {
		if len(exts) > 0 {
			return true
		}
	}
	return false
}

// fileBrowserHasTypeSelect reports whether the toolbar shows the file
// type select: there is more than one filter to pick from, or one that
// "All files" can undo.
func fileBrowserHasTypeSelect(st *fileBrowserState) bool {
	return st.cfg.mode != fileBrowserFolder &&
		(len(st.cfg.filters) > 1 || fileBrowserAnyExtFilter(st))
}

// fileBrowserLooksLikePath reports whether filter box text names a
// path to go to rather than text to filter by: it starts at the home
// folder ("~", "~/"), at a root ("/"), at the current folder ("./",
// "../"), or on Windows also at a drive ("C:\") or a "\\" root. A bare
// "." or ".." and a name such as ".git" stay filter text: ".." finds the
// parent row, ".g" finds dotfiles.
func fileBrowserLooksLikePath(s string) bool {
	switch {
	case s == "":
		return false
	case s == "~", fileBrowserIsSep(s[0]):
		return true
	case fileBrowserHasDirPrefix(s, "~"), fileBrowserHasDirPrefix(s, "."),
		fileBrowserHasDirPrefix(s, ".."):
		return true
	}
	return filepath.Separator == '\\' && len(s) >= 3 && s[1] == ':' &&
		fileBrowserIsSep(s[2]) && (s[0]|0x20 >= 'a' && s[0]|0x20 <= 'z')
}

// fileBrowserIsSep reports whether c ends a folder name in a typed path:
// "/" on every OS, and "\\" on Windows. On other OSes "\\" is a plain
// character in a name, which filepath.Join does not split, so a "..\\x"
// typed there would jump to a folder that does not exist.
func fileBrowserIsSep(c byte) bool {
	return c == '/' || (filepath.Separator == '\\' && c == '\\')
}

// fileBrowserHasDirPrefix reports whether s is dir followed by a
// separator, as "../x" is for "..".
func fileBrowserHasDirPrefix(s, dir string) bool {
	return len(s) > len(dir) && strings.HasPrefix(s, dir) && fileBrowserIsSep(s[len(dir)])
}

// fileBrowserExpandHome replaces a leading "~" with home. Text with no
// "~" prefix, or with an unknown home, is returned as it is.
func fileBrowserExpandHome(s, home string) string {
	if home == "" || s == "" || s[0] != '~' {
		return s
	}
	if s == "~" {
		return home
	}
	if s[1] == '/' || s[1] == '\\' {
		return filepath.Join(home, s[2:])
	}
	return s
}

// fileBrowserSizeText formats a file size: "512 B", "1.5 KB", "3.2 MB",
// "1.25 GB". Binary units, as the native pickers on Linux show them.
//
// The unit is picked from the value as it will print, not before
// rounding: 1048575 bytes is 1023.999 KB, which prints as "1024.0 KB",
// so it moves up and prints "1.0 MB".
func fileBrowserSizeText(n int64) string {
	const k = 1024
	if n < k {
		return strconv.FormatInt(n, 10) + " B"
	}
	v := float64(n) / k
	if math.Round(v*10) < k*10 {
		return strconv.FormatFloat(v, 'f', 1, 64) + " KB"
	}
	v /= k
	if math.Round(v*10) < k*10 {
		return strconv.FormatFloat(v, 'f', 1, 64) + " MB"
	}
	return strconv.FormatFloat(v/k, 'f', 2, 64) + " GB"
}

// fileBrowserDateText formats a modification time against now: the
// time of day for today, the day for this year, else the full date.
// months are the short month names, from fileBrowserLocale: the caller
// reads them once per folder, not once per entry.
func fileBrowserDateText(t, now time.Time, months *[12]string) string {
	if t.IsZero() {
		return ""
	}
	t = t.In(now.Location())
	if t.Year() == now.Year() && t.YearDay() == now.YearDay() {
		return t.Format("15:04")
	}
	if t.Year() == now.Year() {
		return months[t.Month()-1] + " " + strconv.Itoa(t.Day())
	}
	return t.Format("2006-01-02")
}

// fileBrowserCrumbs splits dir into breadcrumbs. A folder inside home
// starts at "~"; any other starts at its root ("/", "C:\"). A trail
// longer than fileBrowserMaxCrumbs keeps the first crumb, an ellipsis,
// and the last crumbs.
func fileBrowserCrumbs(dir, home string) []fileBrowserCrumb {
	if dir == "" {
		return nil
	}
	clean := filepath.Clean(dir)
	sep := string(filepath.Separator)
	var crumbs []fileBrowserCrumb
	var rest, cur string
	switch {
	case home != "" && fileBrowserPathsEqual(clean, home):
		return []fileBrowserCrumb{{label: "~", path: home}}
	case home != "" && fileBrowserHasPrefix(clean, home+sep):
		crumbs = append(crumbs, fileBrowserCrumb{label: "~", path: home})
		cur = home
		rest = clean[len(home)+1:]
	default:
		vol := filepath.VolumeName(clean)
		cur = vol + sep
		crumbs = append(crumbs, fileBrowserCrumb{label: cur, path: cur})
		rest = strings.TrimPrefix(clean[len(vol):], sep)
	}
	for part := range strings.SplitSeq(rest, sep) {
		if part == "" {
			continue
		}
		cur = filepath.Join(cur, part)
		crumbs = append(crumbs, fileBrowserCrumb{label: part, path: cur})
	}
	if len(crumbs) > fileBrowserMaxCrumbs {
		keep := fileBrowserMaxCrumbs - 2
		short := make([]fileBrowserCrumb, 0, fileBrowserMaxCrumbs)
		short = append(short, crumbs[0], fileBrowserCrumb{label: "…"})
		crumbs = append(short, crumbs[len(crumbs)-keep:]...)
	}
	return crumbs
}

// fileBrowserPathsEqual compares cleaned paths, without case on
// Windows, where the file system ignores it.
func fileBrowserPathsEqual(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// fileBrowserHasPrefix is strings.HasPrefix, without case on Windows.
func fileBrowserHasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && fileBrowserPathsEqual(s[:len(prefix)], prefix)
}

// fileBrowserPlaces lists the places row: home and its common folders,
// then the mounted volumes (macOS) or the drives (Windows). A home
// folder that does not exist, or a place listed already, is left out.
// goos is a parameter so tests cover each OS.
//
// Only the home folders are checked with Stat: they are on the local
// disk. A drive or a volume can be a dead network mount, where a Stat
// stalls the dialog's opening for seconds, so those are listed from the
// drive mask and the /Volumes listing as they are. A dead one shows the
// read error when the user clicks it.
func fileBrowserPlaces(fsys fileBrowserFS, home, goos string) []fileBrowserPlace {
	var places []fileBrowserPlace
	add := func(label, path, icon string, check bool) {
		if path == "" {
			return
		}
		if check {
			if fi, err := fsys.Stat(path); err != nil || !fi.IsDir() {
				return
			}
		}
		for _, p := range places {
			if p.path == path {
				return
			}
		}
		places = append(places, fileBrowserPlace{label: label, path: path, icon: icon})
	}
	if home != "" {
		add(fileBrowserLocale().StrHome, home, IconHome, true)
		// The folder names, not translated labels: the name on disk is
		// what the user sees in the breadcrumbs once there.
		add("Desktop", filepath.Join(home, "Desktop"), IconDesktop, true)
		add("Downloads", filepath.Join(home, "Downloads"), IconDownload, true)
		add("Documents", filepath.Join(home, "Documents"), IconFolder, true)
		if goos == "darwin" {
			add("Movies", filepath.Join(home, "Movies"), IconVideo, true)
		} else {
			add("Videos", filepath.Join(home, "Videos"), IconVideo, true)
		}
	}
	switch goos {
	case "windows":
		for _, root := range fsys.Drives() {
			add(strings.TrimRight(root, `\`), root, IconFolder, false)
		}
	case "darwin":
		const vols = "/Volumes"
		des, err := fsys.ReadDir(vols)
		if err != nil {
			break
		}
		for _, de := range des {
			// The boot volume is a link to "/"; any link is skipped, so
			// the row shows only the disks mounted beside it. The type
			// comes from the listing, not from a Stat of the mount.
			if strings.HasPrefix(de.Name(), ".") || !de.IsDir() {
				continue
			}
			add(de.Name(), filepath.Join(vols, de.Name()), IconFolder, false)
		}
	}
	return places
}

// fileBrowserLocaleDefaults holds the en-US browser strings. A copy of
// localeDefaults, not LocaleEnUS: an app may change that var.
var fileBrowserLocaleDefaults = localeDefaults()

// fileBrowserLocale returns the active locale with every browser string
// filled. A Locale an app built before these fields existed has them
// empty, and SetLocale keeps it as given: an empty StrReplaceFile would
// print "%!(EXTRA string=a.txt)", an empty label a blank button. Each
// empty field takes the en-US text, as the browser showed before.
func fileBrowserLocale() Locale {
	loc := activeLocaleShared()
	d := &fileBrowserLocaleDefaults
	for _, f := range [...]struct {
		dst *string
		def string
	}{
		{&loc.StrOK, d.StrOK},
		{&loc.StrCancel, d.StrCancel},
		{&loc.StrSave, d.StrSave},
		{&loc.StrFileName, d.StrFileName},
		{&loc.StrFolder, d.StrFolder},
		{&loc.StrFilterOrPath, d.StrFilterOrPath},
		{&loc.StrHome, d.StrHome},
		{&loc.StrSortName, d.StrSortName},
		{&loc.StrSortDate, d.StrSortDate},
		{&loc.StrSortSize, d.StrSortSize},
		{&loc.StrSortAscending, d.StrSortAscending},
		{&loc.StrSortDescending, d.StrSortDescending},
		{&loc.StrShowHidden, d.StrShowHidden},
		{&loc.StrAllFiles, d.StrAllFiles},
		{&loc.StrRefresh, d.StrRefresh},
		{&loc.StrEmptyFolder, d.StrEmptyFolder},
		{&loc.StrNoFolders, d.StrNoFolders},
		{&loc.StrNoMatches, d.StrNoMatches},
		{&loc.StrNoMatchingFiles, d.StrNoMatchingFiles},
		{&loc.StrReplaceFile, d.StrReplaceFile},
		{&loc.StrBadFileName, d.StrBadFileName},
		{&loc.StrNotAFolder, d.StrNotAFolder},
	} {
		if *f.dst == "" {
			*f.dst = f.def
		}
	}
	// An app Locale built without month names has them empty; a date
	// would print " 4" for March 4.
	for i, m := range loc.MonthsShort {
		if m == "" {
			loc.MonthsShort[i] = d.MonthsShort[i]
		}
	}
	return loc
}

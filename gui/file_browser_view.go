package gui

// The in-window file browser's view and event handlers (#831). The
// state, navigation and accept logic are in file_browser.go.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// fileBrowserView builds the dialog body. It runs every frame and reads
// only w.fileBrowser, which handlers change.
//
// Top to bottom: places, the filter-or-path box, the toolbar (sort,
// Hidden, file type), the entry list, the breadcrumbs with Refresh, the
// name field (save), a status line and the buttons.
func fileBrowserView(w *Window) View {
	st := w.fileBrowser
	if st == nil {
		return Column(ContainerCfg{Padding: NoPadding, SizeBorder: NoBorder})
	}
	loc := CurrentLocale()
	content := make([]View, 0, 9)

	if len(st.places) > 0 {
		content = append(content, fileBrowserPlacesView(st))
	}

	content = append(content, Input(InputCfg{
		ID:            fileBrowserPathID,
		Text:          st.query,
		Placeholder:   loc.StrFilterOrPath,
		Sizing:        FillFit,
		A11YCfg:       A11YCfg{A11YLabel: loc.StrFilterOrPath},
		OnTextChanged: fileBrowserQueryChanged,
		OnEnter:       fileBrowserQueryEnter,
		OnKeyDown:     fileBrowserQueryKeyDown,
	}))

	content = append(content, fileBrowserToolbarView(st, loc))

	content = append(content, VirtualList(VirtualListCfg{
		ID:        fileBrowserListID,
		ItemCount: len(st.entries),
		ItemView:  fileBrowserRowView(w, st),
		ItemKey:   fileBrowserRowKey(st),
		OnKeyDown: fileBrowserListKeyDown,
		Height:    fileBrowserListHeight,
		Sizing:    FillFixed,
		A11YCfg:   A11YCfg{A11YLabel: st.dir},
		Padding:   NoPadding,
		// The theme's list look (fill and border, as on the filter box)
		// marks where the list starts and ends; without it the rows ran
		// into the toolbar and the crumbs. Neither alone is enough: the
		// light theme's list fill is the dialog's white, and a borderless
		// theme draws no border.
	}))

	// The trail sits under the list, as in a file manager's status bar:
	// it says where the rows above are, and the places stay at the top as
	// the ways to jump.
	if len(st.crumbs) > 0 {
		content = append(content, fileBrowserCrumbsRow(st, loc))
	}

	if st.cfg.mode == fileBrowserSave {
		content = append(content, Input(InputCfg{
			ID:            fileBrowserNameID,
			Text:          st.name,
			Sizing:        FillFit,
			A11YCfg:       A11YCfg{A11YLabel: loc.StrFileName},
			OnTextChanged: fileBrowserNameChanged,
			OnEnter:       fileBrowserNameEnter,
		}))
	}

	switch {
	case st.errText != "":
		content = append(content, Text(TextCfg{Text: st.errText, Mode: TextModeWrap}))
	case st.confirmPath != "":
		content = append(content, Text(TextCfg{
			Text: fmt.Sprintf(loc.StrReplaceFile, filepath.Base(st.confirmPath)),
			Mode: TextModeWrap,
		}))
	default:
		if msg := fileBrowserEmptyText(st, loc); msg != "" {
			content = append(content, Text(TextCfg{
				Text:      msg,
				TextStyle: guiTheme.TextStyleSecondary,
				Mode:      TextModeWrap,
			}))
		}
	}

	okLabel := loc.StrOK
	if st.cfg.mode == fileBrowserSave {
		okLabel = loc.StrSave
	}
	content = append(content, Row(ContainerCfg{
		Sizing:     FillFit,
		HAlign:     defaultDialogStyle.AlignButtons,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    SpacingMedium,
		Content: []View{
			Button(ButtonCfg{
				ID:       fileBrowserOKID,
				Disabled: !fileBrowserCanAccept(w),
				Content:  []View{Text(TextCfg{Text: okLabel})},
				OnClick: func(ctx EventCtx) {
					fileBrowserAccept(ctx.Window)
					ctx.Consume()
				},
			}),
			Button(ButtonCfg{
				ID:      fileBrowserCancelID,
				Content: []View{Text(TextCfg{Text: loc.StrCancel})},
				OnClick: func(ctx EventCtx) {
					// DialogDismiss reports the cancel.
					ctx.Window.DialogDismiss()
					ctx.Consume()
				},
			}),
		},
	}))

	return Column(ContainerCfg{
		Sizing:     FillFit,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    SpacingMedium,
		Content:    content,
	})
}

// fileBrowserCrumbsRow is the breadcrumb trail with the Refresh button at
// the right end.
func fileBrowserCrumbsRow(st *fileBrowserState, loc Locale) View {
	return Row(ContainerCfg{
		Sizing:     FillFit,
		VAlign:     VAlignMiddle,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Content: []View{
			Row(ContainerCfg{
				Sizing:     FillFit,
				Clip:       true,
				Padding:    NoPadding,
				SizeBorder: NoBorder,
				Content:    []View{fileBrowserCrumbsView(st, loc)},
			}),
			fileBrowserPill(fileBrowserPillCfg{
				id:      fileBrowserRefreshID,
				icon:    IconSync,
				label:   loc.StrRefresh,
				onClick: fileBrowserRefresh,
			}),
		},
	})
}

// fileBrowserRefresh reads the current folder again.
func fileBrowserRefresh(ctx EventCtx) {
	if st := ctx.Window.fileBrowser; st != nil && st.dir != "" {
		fileBrowserNavigate(ctx.Window, st.dir)
	}
	ctx.Consume()
}

// fileBrowserCrumbsView is the breadcrumb trail. A click on a crumb
// goes to that folder; a click on the last one reads the folder again,
// which is the browser's refresh. The ellipsis crumb is disabled.
func fileBrowserCrumbsView(st *fileBrowserState, loc Locale) View {
	items := make([]BreadcrumbItemCfg, len(st.crumbs))
	for i, c := range st.crumbs {
		items[i] = BreadcrumbItemCfg{ID: strconv.Itoa(i), Label: c.label, Disabled: c.path == ""}
	}
	return Breadcrumb(BreadcrumbCfg{
		ID:    fileBrowserCrumbsID,
		Items: items,
		// "›", not the default "/": the root crumb is "/" itself, and
		// "/ / proj" reads as a typo.
		Separator: "›",
		// No top or bottom inset: the place buttons below have their own.
		// The side inset stays, so "~" lines up with the first place icon.
		PaddingTrail: NewPadding(0, PadSmall, 0, PadSmall),
		Selected:     items[len(items)-1].ID,
		A11YCfg:      A11YCfg{A11YLabel: loc.StrFolder},
		OnSelect:     fileBrowserCrumbSelected,
	})
}

func fileBrowserCrumbSelected(id string, ctx EventCtx) {
	st := ctx.Window.fileBrowser
	i, err := strconv.Atoi(id)
	if st == nil || err != nil || i < 0 || i >= len(st.crumbs) || st.crumbs[i].path == "" {
		return
	}
	fileBrowserNavigate(ctx.Window, st.crumbs[i].path)
	ctx.Consume()
}

// fileBrowserPlacesView is the row of quick-jump buttons. The button for
// the current folder takes the accent fill, the rest are ghosts, so the
// row reads as a set of shortcuts with one "you are here" mark.
func fileBrowserPlacesView(st *fileBrowserState) View {
	buttons := make([]View, len(st.places))
	for i, p := range st.places {
		path := p.path
		buttons[i] = fileBrowserPill(fileBrowserPillCfg{
			id:     fileBrowserPlaceButtonID(i),
			icon:   p.icon,
			label:  p.label,
			active: fileBrowserPathsEqual(p.path, st.dir),
			onClick: func(ctx EventCtx) {
				fileBrowserNavigate(ctx.Window, path)
				ctx.Consume()
			},
		})
	}
	return Row(ContainerCfg{
		Wrap:       true,
		Sizing:     FillFit,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    SpacingSmall,
		Content:    buttons,
	})
}

// fileBrowserPillCfg is one small toolbar button: an optional icon and a
// label. An active pill takes the accent fill; the others are ghosts.
type fileBrowserPillCfg struct {
	onClick func(EventCtx)
	id      string
	icon    string
	label   string
	// desc is the a11y description, for state the label does not say
	// (the sort direction).
	desc   string
	active bool
}

// fileBrowserPill builds a fileBrowserPillCfg. The browser's places, sort
// keys, toggles and Refresh all use it, so the rows above the list share
// one look, as in the go-shirei browser this one follows.
func fileBrowserPill(c fileBrowserPillCfg) View {
	// An inactive pill is quiet: icon and label take the secondary text
	// role, as in go-shirei, so the active pill and the file names stand
	// out.
	variant := ButtonGhost
	a11yState := AccessStateNone
	labelStyle := guiTheme.TextStyleSecondary
	iconStyle := guiTheme.TextStyleIconSmall
	iconStyle.Color = labelStyle.Color
	if c.active {
		variant = ButtonPrimary
		a11yState = AccessStateSelected
		// A Text with no style takes the default color, which the accent
		// variant recolors (TextStyle.defaultedColor). The icon has an
		// explicit style, so it is recolored here.
		labelStyle = TextStyle{}
		iconStyle.Color = guiTheme.ColorTextOnAccent
	}
	content := make([]View, 0, 2)
	if c.icon != "" {
		content = append(content, Text(TextCfg{Text: c.icon, TextStyle: iconStyle}))
	}
	// Not ButtonCfg.Label: it puts the text before the icon.
	content = append(content, Text(TextCfg{Text: c.label, TextStyle: labelStyle}))
	return Button(ButtonCfg{
		ID:        c.id,
		Variant:   variant,
		A11YState: a11yState,
		A11YCfg:   A11YCfg{A11YLabel: c.label, A11YDescription: c.desc},
		Content:   content,
		OnClick:   c.onClick,
	})
}

// fileBrowserToolbarView is the sort keys and the Hidden toggle as pills,
// then the file type select at the right end. The active sort key shows the direction arrow;
// a click on it reverses the order, a click on another key sorts by it.
func fileBrowserToolbarView(st *fileBrowserState, loc Locale) View {
	dirIcon, dirLabel := IconArrowUp, loc.StrSortAscending
	if st.sortDesc {
		dirIcon, dirLabel = IconArrowDown, loc.StrSortDescending
	}
	labels := [...]string{
		fileBrowserSortName: loc.StrSortName,
		fileBrowserSortDate: loc.StrSortDate,
		fileBrowserSortSize: loc.StrSortSize,
	}
	items := make([]View, 0, len(labels)+3)
	for i, label := range labels {
		by := fileBrowserSort(i)
		c := fileBrowserPillCfg{
			id:    fileBrowserSortButtonID(by),
			label: label,
			onClick: func(ctx EventCtx) {
				fileBrowserSortClicked(ctx.Window, by)
				ctx.Consume()
			},
		}
		if by == st.sortBy {
			c.active, c.icon, c.desc = true, dirIcon, dirLabel
		}
		items = append(items, fileBrowserPill(c))
	}
	items = append(items, fileBrowserPill(fileBrowserPillCfg{
		id:     fileBrowserHiddenID,
		icon:   IconEye,
		label:  loc.StrShowHidden,
		active: st.showHidden,
		onClick: func(ctx EventCtx) {
			fileBrowserToggleHidden(ctx.Window)
			ctx.Consume()
		},
	}))
	if fileBrowserHasTypeSelect(st) {
		// A spacer pushes the type select to the right end, apart from
		// the pills: it picks which files show, not how they sort.
		items = append(items,
			Row(ContainerCfg{Sizing: FillFit, Padding: NoPadding, SizeBorder: NoBorder}),
			fileBrowserTypeSelect(st, loc))
	}
	return Row(ContainerCfg{
		Sizing:     FillFit,
		VAlign:     VAlignMiddle,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    SpacingSmall,
		Content:    items,
	})
}

// fileBrowserAllFilesValue is the type select's value for "All files".
// The other values are filter indexes, so they never equal it.
const fileBrowserAllFilesValue = "all"

// fileBrowserTypeSelect is the file type select: one option per filter
// the app gave, then "All files" when every filter limits extensions. An
// app filter that takes every file is that choice already. The select is
// in the toolbar, not under the filter box, so it does not read as a
// second search field.
func fileBrowserTypeSelect(st *fileBrowserState, loc Locale) View {
	opts := make([]SelectOption, 0, len(st.cfg.filters)+1)
	for i, f := range st.cfg.filters {
		opts = append(opts, SelectOption{Label: fileBrowserFilterLabel(f), Value: strconv.Itoa(i)})
	}
	selected := strconv.Itoa(st.filterIdx)
	if fileBrowserAnyExtFilter(st) && !fileBrowserAnyOpenFilter(st) {
		opts = append(opts, SelectOption{Label: loc.StrAllFiles, Value: fileBrowserAllFilesValue})
		if st.showAllFiles {
			selected = fileBrowserAllFilesValue
		}
	}
	return Select(SelectCfg{
		ID:       fileBrowserFilterID,
		Options:  opts,
		Selected: []string{selected},
		OnSelect: fileBrowserFilterSelected,
	})
}

// fileBrowserSortClicked sorts by key by, or reverses the order when by is
// already the sort key.
func fileBrowserSortClicked(w *Window, by fileBrowserSort) {
	if st := w.fileBrowser; st != nil && st.sortBy == by {
		fileBrowserFlipSort(w)
		return
	}
	fileBrowserSetSort(w, by)
}

// fileBrowserEmptyText is the line shown when the list holds no entry
// but "..": why it is empty. "" when the list has entries.
func fileBrowserEmptyText(st *fileBrowserState, loc Locale) string {
	for _, e := range st.entries {
		if e.name != fileBrowserParent {
			return ""
		}
	}
	if st.dir == "" {
		return ""
	}
	q := strings.TrimSpace(st.query)
	switch {
	case q != "" && !fileBrowserLooksLikePath(q):
		return loc.StrNoMatches
	case st.cfg.mode == fileBrowserFolder && fileBrowserHasFiles(st):
		// Folder mode lists folders only: files are there, but none
		// is a choice, so "Empty folder" would be wrong.
		return loc.StrNoFolders
	case fileBrowserHasExtFilter(st) && !st.showAllFiles && fileBrowserHasFiles(st):
		return loc.StrNoMatchingFiles
	}
	return loc.StrEmptyFolder
}

// fileBrowserHasFiles reports whether the folder holds a file the
// hidden toggle lets through. The extension filter is not applied:
// this tells "no files" from "no files of this type".
func fileBrowserHasFiles(st *fileBrowserState) bool {
	for _, e := range st.all {
		if !e.isDir && (st.showHidden || !e.hidden) {
			return true
		}
	}
	return false
}

// fileBrowserEntryIcon picks the row icon from the kind of entry.
func fileBrowserEntryIcon(e fileBrowserEntry) string {
	switch {
	case e.name == fileBrowserParent:
		return IconArrowUp
	case e.isDir:
		return IconFolder
	}
	switch fileBrowserExt(e.name) {
	case "mp4", "webm", "mkv", "mov", "m4v", "avi", "flv", "ogv":
		return IconFileMovie
	case "mp3", "wav", "flac", "ogg", "opus", "m4a", "aac":
		return IconFileAudio
	case "png", "jpg", "jpeg", "webp", "gif", "svg", "ico", "bmp", "tiff":
		return IconFileImage
	case "zip", "gz", "tgz", "bz2", "xz", "7z", "rar", "tar", "zst":
		return IconFileZip
	}
	return IconFile
}

// fileBrowserFilterLabel shows a filter as its name plus its patterns,
// "Text (*.txt)", or just the patterns when it has no name. A filter that
// takes every file has no patterns: it shows its name, or "All files".
func fileBrowserFilterLabel(f NativeFileFilter) string {
	pats := make([]string, 0, len(f.Extensions))
	for _, raw := range f.Extensions {
		ext, anyFile, err := nativeFilterExtension(raw)
		if anyFile {
			pats = pats[:0]
			break
		}
		if err == nil && ext != "" {
			pats = append(pats, "*."+ext)
		}
	}
	p := strings.Join(pats, ", ")
	switch {
	case f.Name == "" && p == "":
		return CurrentLocale().StrAllFiles
	case f.Name == "":
		return p
	case p == "":
		return f.Name
	}
	return f.Name + " (" + p + ")"
}

// fileBrowserRowView returns the VirtualList row builder.
func fileBrowserRowView(w *Window, st *fileBrowserState) func(int, float32) View {
	d := &defaultListboxStyle
	colors := d.Colors
	cursor := w.VirtualListFocusedIndex(fileBrowserListID)
	return func(i int, _ float32) View {
		e := st.entries[i]
		label := e.name
		// "/" marks a folder on every OS. It is a display mark, not a
		// path, and it keeps the goldens the same on Windows.
		if e.isDir && e.name != fileBrowserParent {
			label += "/"
		}
		isCursor := i == cursor
		// The cursor row is the choice unless files are marked, so it
		// takes the selected fill. Folder mode returns the current
		// folder, not a row, so there only the focus ring shows.
		selected := slices.Contains(st.marked, e.name) ||
			(isCursor && len(st.marked) == 0 && st.cfg.mode != fileBrowserFolder)
		bg, bgHover := rowFill(colors, ColorTransparent, selected, false)
		a11yState := AccessStateNone
		if selected {
			a11yState = AccessStateSelected
		}
		row := i
		return Row(ContainerCfg{
			ID:          fileBrowserRowID(i),
			A11YRole:    AccessRoleListItem,
			A11YCfg:     A11YCfg{A11YLabel: label},
			A11YState:   a11yState,
			Color:       bg,
			Padding:     fileBrowserRowPad(),
			SizeBorder:  NoBorder,
			Sizing:      FillFit,
			Spacing:     SpacingMedium,
			VAlign:      VAlignMiddle,
			Content:     fileBrowserRowContent(e, label, d.textStyleNormal),
			AmendLayout: listboxItemRingAmend(isCursor, fileBrowserListID, colors.BorderFocus),
			OnClick: func(ctx EventCtx) {
				fileBrowserRowClick(ctx, row)
				ctx.Consume()
			},
			OnHover: func(ctx EventCtx) {
				ctx.Window.setMouseCursor(CursorPointingHand)
				ctx.Layout.Shape.Color = bgHover
			},
		})
	}
}

// fileBrowserMetaWidth is the width of the size and the date column.
// Fixed, so the columns line up from row to row; wide enough for
// "1023.9 KB" and "2006-01-02" at the body size.
const fileBrowserMetaWidth = 76

// fileBrowserRowContent is one row: icon, name, then the size and the
// date, right-aligned in fixed columns. The name takes the rest of the
// width and is clipped, so a long name does not push the columns out.
func fileBrowserRowContent(e fileBrowserEntry, label string, ts TextStyle) []View {
	meta := guiTheme.TextStyleSecondary
	return []View{
		Text(TextCfg{Text: fileBrowserEntryIcon(e), TextStyle: guiTheme.TextStyleIconSmall}),
		Row(ContainerCfg{
			Sizing:     FillFit,
			Clip:       true,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content:    []View{Text(TextCfg{Text: label, TextStyle: ts})},
		}),
		fileBrowserMetaCell(e.sizeText, meta),
		fileBrowserMetaCell(e.dateText, meta),
	}
}

// fileBrowserRowPad is the row inset plus room on the right for the
// vertical scrollbar, which is drawn over the rows. Without that room
// the bar covers the end of the date column. The room is kept when the
// folder is short and has no bar, so the columns do not move.
//
// The rows are taller than listbox rows (the small padding above and below,
// not 2 px): a file list is read and clicked row by row, and the compact
// rows made the dialog look crowded.
func fileBrowserRowPad() Padding {
	sb := &guiTheme.ScrollbarStyle
	p := guiTheme.PaddingSmall
	p.Right += sb.Size + sb.GapEdge*2
	return p
}

func fileBrowserMetaCell(text string, ts TextStyle) View {
	return Row(ContainerCfg{
		Width:      fileBrowserMetaWidth,
		Sizing:     FixedFit,
		HAlign:     HAlignEnd,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Content:    []View{Text(TextCfg{Text: text, TextStyle: ts})},
	})
}

// fileBrowserRowKey keys rows by name, so a measured height follows its
// entry when the filter or the folder changes.
func fileBrowserRowKey(st *fileBrowserState) func(int) string {
	return func(i int) string { return st.entries[i].name }
}

// fileBrowserRowClick moves the cursor to row i. A second click on the
// same row, completing a double-click, activates it. Ctrl/Cmd-click marks
// a file when AllowMultiple is set.
func fileBrowserRowClick(ctx EventCtx, i int) {
	w := ctx.Window
	st := w.fileBrowser
	if st == nil || i >= len(st.entries) {
		return
	}
	toggle := ctx.Event != nil && isShortcut(ctx.Event.Modifiers)
	// A Ctrl/Cmd-click marks or unmarks; two quick ones on the same file
	// are an unmark, not a double-click that would drop the other marks.
	if !toggle && st.lastClickRow == i &&
		doubleClickAfter(ctx.Event, st.lastClickSeq) {
		st.lastClickSeq = 0
		fileBrowserActivate(w, i)
		return
	}
	// A Ctrl/Cmd-click is no half of a double-click: it records no press.
	st.lastClickRow, st.lastClickSeq = i, 0
	if ctx.Event != nil && !toggle {
		st.lastClickSeq = ctx.Event.PressSeq
	}
	w.SetVirtualListFocusedIndex(fileBrowserListID, i)
	w.SetFocus(fileBrowserListID)
	e := st.entries[i]
	switch {
	case st.cfg.mode == fileBrowserOpen && st.cfg.allowMultiple && toggle && !e.isDir:
		if j := slices.Index(st.marked, e.name); j >= 0 {
			st.marked = slices.Delete(st.marked, j, j+1)
		} else {
			st.marked = append(st.marked, e.name)
		}
	default:
		st.marked = st.marked[:0]
	}
	if st.cfg.mode == fileBrowserSave && !e.isDir {
		st.name = e.name
		st.confirmPath = ""
	}
}

// fileBrowserListKeyDown handles Enter and the shared shortcuts on the
// list. The arrows, pages, Home and End are VirtualList's own; Escape
// with no filter goes on to the dialog.
func fileBrowserListKeyDown(ctx EventCtx) {
	if ctx.Event == nil || fileBrowserShortcut(ctx) {
		return
	}
	if ctx.Event.KeyCode != KeyEnter {
		return
	}
	fileBrowserListEnter(ctx.Window)
	ctx.Consume()
}

// fileBrowserListEnter accepts the marked files, or else acts on the
// cursor row.
func fileBrowserListEnter(w *Window) {
	if st := w.fileBrowser; st != nil && len(st.marked) > 0 {
		fileBrowserAccept(w)
	} else {
		fileBrowserActivate(w, w.VirtualListFocusedIndex(fileBrowserListID))
	}
}

func fileBrowserQueryChanged(text string, ctx EventCtx) {
	fileBrowserSetQuery(ctx.Window, text)
}

// fileBrowserQueryEnter acts on the filter box. Text that names a path
// ("/usr", "~/src", "C:\\") goes there: a folder opens, and in open mode
// a file is accepted. Other text is a filter, and Enter acts on the
// cursor row as Enter on the list does. Empty text does nothing.
func fileBrowserQueryEnter(ctx EventCtx) {
	w := ctx.Window
	st := w.fileBrowser
	if st == nil {
		return
	}
	ctx.Consume()
	q := strings.TrimSpace(st.query)
	switch {
	case q == "":
	case fileBrowserLooksLikePath(q):
		target := fileBrowserResolve(st.dir, fileBrowserExpandHome(q, st.home))
		if st.cfg.mode == fileBrowserOpen {
			if fi, err := fileBrowserFSOf(w).Stat(target); err == nil && !fi.IsDir() {
				fileBrowserFinish(w, []string{fileBrowserAbs(target)})
				return
			}
		}
		fileBrowserNavigate(w, target)
	default:
		fileBrowserListEnter(w)
	}
}

// fileBrowserQueryKeyDown gets the keys the filter box does not use.
// Down moves focus to the list, whose cursor is on the first match.
func fileBrowserQueryKeyDown(ctx EventCtx) {
	if ctx.Event == nil {
		return
	}
	if fileBrowserShortcut(ctx) {
		return
	}
	if ctx.Event.KeyCode == KeyDown && ctx.Event.Modifiers == ModNone {
		ctx.Window.SetFocus(fileBrowserListID)
		ctx.Consume()
	}
}

// fileBrowserShortcut handles the keys the list and the filter box
// share and reports whether it consumed the key:
//
//   - Escape clears a typed filter. With no filter it is left for the
//     dialog, which closes.
//   - Cmd/Ctrl+Up goes to the parent folder.
//   - Cmd/Ctrl+Shift+. shows or hides dotfiles, as in the macOS picker.
//
// The filter box sees only the keys Input does not use itself. Under
// the Command binding (macOS) Input takes Cmd+Up as "caret to start",
// so there the parent shortcut works from the list only. Taking the
// key away from Input would change every text field for one dialog.
func fileBrowserShortcut(ctx EventCtx) bool {
	w := ctx.Window
	st := w.fileBrowser
	if st == nil || ctx.Event == nil {
		return false
	}
	e := ctx.Event
	switch {
	case e.KeyCode == KeyEscape && st.query != "":
		fileBrowserSetQuery(w, "")
	case e.KeyCode == KeyUp && isShortcut(e.Modifiers) && !e.Modifiers.Has(ModShift):
		if parent := filepath.Dir(st.dir); st.dir != "" && parent != st.dir {
			fileBrowserNavigate(w, parent)
		}
	case e.KeyCode == KeyPeriod && isShortcut(e.Modifiers) && e.Modifiers.Has(ModShift):
		fileBrowserToggleHidden(w)
	default:
		return false
	}
	ctx.Consume()
	return true
}

func fileBrowserNameChanged(text string, ctx EventCtx) {
	if st := ctx.Window.fileBrowser; st != nil {
		st.name = text
		st.confirmPath = ""
		st.errText = ""
	}
}

func fileBrowserNameEnter(ctx EventCtx) {
	fileBrowserAccept(ctx.Window)
	ctx.Consume()
}

func fileBrowserFilterSelected(sel []string, ctx EventCtx) {
	if len(sel) > 0 {
		if sel[0] == fileBrowserAllFilesValue {
			fileBrowserShowAllFiles(ctx.Window)
		} else if i, err := strconv.Atoi(sel[0]); err == nil {
			fileBrowserSetFilter(ctx.Window, i)
		}
	}
	ctx.Consume()
}

// fileBrowserResolve turns typed path-bar text into a folder path. A
// path that starts at a root is taken as given; anything else is
// relative to the current folder. filepath.IsAbs alone is not enough:
// on Windows "\proj" has no drive letter and is not "absolute", but it
// still names a folder from the root of the current drive.
func fileBrowserResolve(cur, typed string) string {
	if typed == "" || cur == "" ||
		filepath.IsAbs(typed) || filepath.VolumeName(typed) != "" ||
		os.IsPathSeparator(typed[0]) {
		return filepath.Clean(typed)
	}
	return filepath.Join(cur, typed)
}

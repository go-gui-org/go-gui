package main

import (
	"cmp"
	"slices"

	"github.com/go-gui-org/go-gui/gui"
)

// Sizes of a table.
const (
	headHeight   = 38
	rowHeight    = 59
	compactRow   = 45
	checkWidth   = 48
	moreWidth    = 56
	stripeWidth  = 3
	minFillWidth = 160
)

// listState is what the user set on a list. The app keeps one per page.
type listState struct {
	Search   string
	Filter   map[string]bool // names of statuses and tags
	Sort     string          // ID of a column, or empty for the order of the data
	SortDown bool
	Hidden   map[string]bool // IDs of columns
	Picked   map[string]bool // keys of rows
	Opened   string          // key of the row that shows its details

	cursor     string // key of the row that the arrow keys are at
	showCursor bool   // after a key, not after a click
}

func newListState() *listState {
	return &listState{
		Filter: map[string]bool{},
		Hidden: map[string]bool{},
		Picked: map[string]bool{},
	}
}

// toggleSort goes from up to down to the order of the data.
func (st *listState) toggleSort(column string) {
	switch {
	case st.Sort != column:
		st.Sort, st.SortDown = column, false
	case !st.SortDown:
		st.SortDown = true
	default:
		st.Sort, st.SortDown = "", false
	}
}

// setIn adds a key to a set or takes it out.
func setIn(set map[string]bool, key string, on bool) {
	if on {
		set[key] = true
	} else {
		delete(set, key)
	}
}

// tableCol is a column of a table. The one without a width takes the room
// that is left. Where the room is tight, the highest rank goes first.
type tableCol[T any] struct {
	id, title string
	width     float32
	rank      int
	cell      func(T) gui.View
	compare   func(a, b T) int
}

// by compares two rows by a key.
func by[T any, K cmp.Ordered](key func(T) K) func(a, b T) int {
	return func(a, b T) int { return cmp.Compare(key(a), key(b)) }
}

// table is a list with sortable columns. It is built on gui.VirtualList
// and not on gui.Table, because its columns drop out by rank and its rows
// have their own keyboard cursor and selection.
type table[T any] struct {
	id    string
	label string // for assistive technology, as is name
	st    *listState
	cols  []tableCol[T]
	key   func(T) string
	name  func(T) string

	pickable bool
	menu     func(T) []menuItem   // at the end of a row; may be nil
	open     func(T, *gui.Window) // runs on a click; may be nil
}

// visibleCols returns the columns that are not hidden and fit in width.
func (t *table[T]) visibleCols(u *ui, width float32) []tableCol[T] {
	cols := slices.DeleteFunc(slices.Clone(t.cols),
		func(c tableCol[T]) bool { return t.st.Hidden[c.id] })
	room := width - minFillWidth - 2*u.PaddingMedium.Left
	if t.pickable {
		room -= checkWidth
	}
	if t.menu != nil {
		room -= moreWidth
	}
	for {
		need, first := float32(0), -1
		for i, c := range cols {
			if c.width == 0 {
				continue
			}
			need += c.width + u.SpacingLarge
			if first < 0 || c.rank > cols[first].rank {
				first = i
			}
		}
		if need <= room || first < 0 {
			return cols
		}
		cols = slices.Delete(cols, first, first+1)
	}
}

// sorted sorts by a visible column only: nobody could turn off the order
// of another one.
func (t *table[T]) sorted(rows []T, cols []tableCol[T]) []T {
	rows = slices.Clone(rows)
	i := slices.IndexFunc(cols, func(c tableCol[T]) bool { return c.id == t.st.Sort })
	if i < 0 {
		return rows
	}
	compare := cols[i].compare
	slices.SortStableFunc(rows, func(a, b T) int {
		if t.st.SortDown {
			return compare(b, a)
		}
		return compare(a, b)
	})
	return rows
}

func (t *table[T]) view(u *ui, rows []T, width float32) gui.View {
	cols := t.visibleCols(u, width)
	rows = t.sorted(rows, cols)
	height := float32(rowHeight)
	if u.app.Compact {
		height = compactRow
	}
	list := gui.VirtualList(gui.VirtualListCfg{
		ID:            "rows",
		ItemCount:     len(rows),
		ItemKey:       func(i int) string { return t.key(rows[i]) },
		ItemHeight:    func(int, float32) float32 { return height },
		ItemView:      func(i int, _ float32) gui.View { return t.row(u, rows[i], cols, height) },
		Sizing:        gui.FillFill,
		Padding:       gui.NoPadding,
		SizeBorder:    gui.NoBorder,
		Radius:        gui.NoRadius,
		Colors:        gui.Flat(gui.ColorTransparent),
		FocusDisabled: true, // the card around it has the focus
	})
	c := u.card(t.head(u, rows, cols), rule(), list)
	c.ID = t.id
	c.Sizing = gui.FillFill
	c.Focusable = true
	c.A11YRole = gui.AccessRoleList
	c.A11YLabel = t.label
	c.OnKeyDown = func(ctx gui.EventCtx) { t.onKey(ctx, rows, height) }
	return gui.Column(c)
}

// cells lays out one view per column. The head and the rows share it, so
// their columns line up.
func (t *table[T]) cells(u *ui, cols []tableCol[T], cell func(tableCol[T]) gui.View) gui.View {
	views := make([]gui.View, len(cols))
	for i, c := range cols {
		if c.width == 0 {
			views[i] = row(gui.NoSpacing, cell(c))
		} else {
			views[i] = fixed(c.width, cell(c))
		}
	}
	left, right := u.PaddingMedium.Left, u.PaddingMedium.Right
	if t.pickable {
		left = 0
	}
	if t.menu != nil {
		right = 0
	}
	return gui.Row(line(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Padding: gui.NewPadding(0, right, 0, left),
		Spacing: gui.SpacingLarge,
		Content: views,
	}))
}

func (t *table[T]) head(u *ui, rows []T, cols []tableCol[T]) gui.View {
	views := []gui.View{fixed(stripeWidth)}
	if t.pickable {
		all := len(rows) > 0 && !slices.ContainsFunc(rows,
			func(r T) bool { return !t.st.Picked[t.key(r)] })
		views = append(views, t.checkCell(u, "all", "Select all", all, func() {
			for _, r := range rows {
				setIn(t.st.Picked, t.key(r), !all)
			}
		}))
	}
	views = append(views, t.cells(u, cols,
		func(c tableCol[T]) gui.View { return t.sortButton(u, c.id, c.title) }))
	if t.menu != nil {
		views = append(views, fixed(moreWidth))
	}
	return gui.Row(line(gui.ContainerCfg{
		Height: headHeight, Sizing: gui.FillFixed, Content: views,
	}))
}

func (t *table[T]) sortButton(u *ui, id, title string) gui.View {
	style := u.quiet.Bold()
	sorted := t.st.Sort == id
	if sorted {
		style.Color = u.TextStyleBody.Color
	}
	views := []gui.View{label(title, style)}
	if sorted {
		arrow := iconUp
		if t.st.SortDown {
			arrow = iconDown
		}
		views = append(views, icon(arrow, iconSizeSmall, style.Color))
	}
	side := u.PaddingSmall.Left
	return outdent(side, 0, gui.Button(gui.ButtonCfg{
		ID:      "sort_" + id,
		A11YCfg: gui.A11YCfg{A11YLabel: "Sort by " + title},
		Variant: gui.ButtonGhost,
		Height:  28,
		Sizing:  gui.FitFixed,
		Padding: gui.PadVH(0, side),
		Content: []gui.View{hug(gui.SpacingTight, views...)},
		OnClick: act(func(*gui.Window) { t.st.toggleSort(id) }),
	}))
}

// checkCell takes the click on its whole area, not only on the box.
func (t *table[T]) checkCell(u *ui, id, name string, on bool, toggle func()) gui.View {
	return gui.Row(line(gui.ContainerCfg{
		Width:   checkWidth,
		Sizing:  gui.FixedFill,
		Padding: gui.NewPadding(0, u.SpacingMedium, 0, 0),
		HAlign:  gui.HAlignCenter,
		OnClick: act(func(*gui.Window) { toggle() }),
		Content: []gui.View{u.checkbox(id, name, on, toggle)},
	}))
}

func (t *table[T]) row(u *ui, r T, cols []tableCol[T], height float32) gui.View {
	st, key, name := t.st, t.key(r), t.name(r)
	picked := st.Picked[key]
	marked := st.showCursor && st.cursor == key

	stripe := gui.ColorTransparent
	switch {
	case picked:
		stripe = u.chart1
	case marked, st.Opened == key:
		stripe = u.neutral
	}
	views := []gui.View{gui.Row(bare(gui.ContainerCfg{
		Width: stripeWidth, Sizing: gui.FixedFill, Color: stripe, Radius: gui.NoRadius,
	}))}
	if t.pickable {
		views = append(views, t.checkCell(u, "check_"+key, name, picked,
			func() { setIn(st.Picked, key, !picked) }))
	}
	views = append(views, t.cells(u, cols,
		func(c tableCol[T]) gui.View { return c.cell(r) }))
	if t.menu != nil {
		button := u.ghostIcon("", iconMore, "More for "+name, 24, nil)
		button.FocusDisabled = true // onKey opens it too
		more := u.menu(menuCfg{
			id:        "more_" + key,
			placement: gui.PlacementBottomEnd,
			trigger:   button,
			items:     func() []menuItem { return t.menu(r) },
		})
		views = append(views, centered(moreWidth, height-1, more))
	}

	c := line(gui.ContainerCfg{
		ID:       "row_" + key,
		Height:   height - 1, // the rule below takes 1
		Sizing:   gui.FillFixed,
		Radius:   gui.NoRadius,
		A11YRole: gui.AccessRoleListItem,
		A11YCfg:  gui.A11YCfg{A11YLabel: name},
		Content:  views,
	})
	if t.open != nil {
		c.Hover = gui.HoverStyle{Color: u.ColorHover}
		c.OnClick = act(func(w *gui.Window) {
			st.cursor, st.showCursor = key, false
			u.app.focusTable(w)
			t.open(r, w)
		})
	}
	switch {
	case picked:
		// Lighter than a badge in this color, which has to stand out from it.
		c.Color = u.ColorAccentSubtle.WithOpacity(0.5).Over(u.ColorPanel)
		c.Hover = gui.HoverStyle{}
		c.A11YState = gui.AccessStateSelected
	case st.Opened == key:
		c.Color = u.ColorActive
		c.Hover = gui.HoverStyle{}
	case marked:
		c.Color = u.ColorHover
	}
	return column(gui.NoSpacing, gui.Row(c), rule())
}

// onKey moves a cursor over the rows, so that Tab stops once at the table
// and not at each row.
func (t *table[T]) onKey(ctx gui.EventCtx, rows []T, height float32) {
	if len(rows) == 0 {
		return
	}
	st := t.st
	i := slices.IndexFunc(rows, func(r T) bool { return t.key(r) == st.cursor })
	key := ctx.Event.KeyCode
	next, ok := moveCursor(key, i, len(rows))
	if key == gui.KeyPageUp || key == gui.KeyPageDown {
		next, ok = t.pageCursor(ctx, i, len(rows), height), true
	}
	if ok {
		i = next
		st.cursor, st.showCursor = t.key(rows[i]), true
		ctx.Window.ScrollIndexIntoView(gui.ScopeID(ctx.Window.FocusID(), "rows"), i)
		ctx.Consume()
		return
	}
	openMenu := t.menu != nil && (key == gui.KeyMenu ||
		key == gui.KeyF10 && ctx.Event.Modifiers.Has(gui.ModShift) ||
		key == gui.KeyEnter && t.open == nil)
	onRow := openMenu || key == gui.KeyEnter && t.open != nil || key == gui.KeySpace && t.pickable
	switch {
	case onRow && i >= 0 && !st.showCursor:
		// After a click nothing shows which row the key would be for.
		st.showCursor = true
		ctx.Window.ScrollIndexIntoView(gui.ScopeID(ctx.Window.FocusID(), "rows"), i)
	case key == gui.KeySpace && t.pickable && i >= 0:
		setIn(st.Picked, st.cursor, !st.Picked[st.cursor])
	case key == gui.KeyEnter && t.open != nil && i >= 0:
		t.open(rows[i], ctx.Window)
	case openMenu && i >= 0:
		// The list builds only the rows in view.
		if ids := ctx.Window.ResolveID("more_" + st.cursor); len(ids) == 1 {
			showMenu(ids[0], ctx.Window)
		} else {
			ctx.Window.ScrollIndexIntoView(gui.ScopeID(ctx.Window.FocusID(), "rows"), i)
		}
	case key == gui.KeyEscape && st.Opened != "":
		st.Opened = ""
	case key == gui.KeyEscape && len(st.Picked) > 0:
		clear(st.Picked)
	default:
		return
	}
	ctx.Consume()
}

// pageCursor moves by the rows in view and stops at the ends.
func (t *table[T]) pageCursor(ctx gui.EventCtx, i, n int, height float32) int {
	page := 1
	id := gui.ScopeID(ctx.Window.FocusID(), "rows")
	if list, ok := ctx.Layout.FindByID(id); ok {
		page = max(1, int(list.Shape.Height/height))
	}
	if ctx.Event.KeyCode == gui.KeyPageUp {
		page = -page
	}
	return max(0, min(i+page, n-1))
}

// moveCursor returns where a key moves the cursor in a list of n entries,
// and false for any other key.
func moveCursor(key gui.KeyCode, i, n int) (int, bool) {
	switch key {
	case gui.KeyDown:
		return min(i+1, n-1), true
	case gui.KeyUp:
		return max(i-1, 0), true
	case gui.KeyHome:
		return 0, true
	case gui.KeyEnd:
		return n - 1, true
	}
	return i, false
}

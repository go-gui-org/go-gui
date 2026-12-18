package gui

import (
	"sort"
	"strings"
)

const treeLoadingSuffix = ".__loading__"

// TreeCfg configures a tree view.
type TreeCfg struct {
	// OnSelect runs with the node ID when a row is clicked, and on Enter
	// or Space for the focused row. A click on a row with children also
	// toggles it. The arrow keys move focus and run nothing. The Tree
	// keeps the focused row itself; it has no selected-node field, so
	// keep the ID in app state if the app needs it. The EventCtx has no
	// Layout.
	OnSelect func(string, EventCtx)
	// OnLazyLoad runs with the tree ID and the node ID when a Lazy node
	// with no Nodes opens, by click or the Right key. The tree shows a
	// "Loading" row until Nodes is set; it calls again only after the
	// node closes and reopens. Load the children off the frame and
	// call w.InvalidateLayout when they arrive.
	OnLazyLoad func(string, string, *Window)

	// OnReorder runs with the moved node's ID and the ID of the sibling
	// it now goes before ("" for the end). A node moves only among the
	// children of its own parent. It does not reorder anything: the app
	// changes Nodes. It needs Reorderable.
	OnReorder func(string, string, EventCtx)

	ID string `gui:"auto"`

	A11YCfg

	// ItemPaths is a convenience field for flat path strings. Each
	// string is slash-separated ("a/b/c") and auto-expanded into
	// nested TreeNodeCfg nodes. Duplicate path prefixes are merged.
	// When set, ItemPaths takes precedence over Nodes.
	// exportaudit:keep — caller-facing config (issue #372)
	ItemPaths []string
	// Nodes are the root nodes. A node ID must be unique in the tree.
	// The expanded state and the focused row live in the window, not in
	// the cfg: a node starts closed.
	Nodes []TreeNodeCfg
	// Padding insets the rows from the tree border. Unset takes the
	// theme.
	Padding Padding
	// SizeBorder and Radius style the tree's frame. Unset takes the
	// theme.
	SizeBorder Border
	Radius     Radius

	// Indent is the horizontal pitch per tree depth. Zero takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	Indent  float32
	Spacing Spacing // 0 is a real choice (dense rows); unset falls back to the theme

	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool

	// Width and Height fix the tree's size. A Height or MaxHeight above 0
	// is what turns on virtualization: only the rows in view are built.
	// With neither, every expanded row is built and the tree grows.
	Width     float32
	Height    float32
	MinWidth  float32
	MaxWidth  float32
	MinHeight float32
	MaxHeight float32

	// Color is the tree's resting fill. See Colors.
	Color Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	// Colors.Focus paints the focused row; Colors.BorderFocus is the ring
	// around the tree when it has focus.
	Colors ColorSet

	// Sizing is the tree's size mode. With Height or MaxHeight, a Fixed
	// or Fit axis is bounded by it and the tree scrolls.
	Sizing Sizing

	Disabled bool
	// Invisible drops the tree: it takes no space and draws nothing.
	Invisible bool
	// Reorderable lets the user drag a row among its siblings, or move it
	// with Alt+arrow. It does nothing without OnReorder.
	Reorderable bool

	// Sound overrides the theme's cue for a row activation. A row
	// with children toggles, so it takes the toggle role; a leaf row
	// selects, so it takes the selection role. SoundNone (the zero
	// value) takes the theme's cue for whichever role applies, which
	// is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses every row's sound regardless of the
	// theme and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
	// DisclosureOpen and DisclosureClosed replace the expand arrows of
	// rows with children. The zero value keeps the default arrow;
	// Size, Color or Family alone restyle it. Unset fields take the
	// row's icon style. DisclosureClosed is drawn as given in both
	// text directions: the default closed arrow mirrors under RTL, a
	// custom one does not (#1476).
	DisclosureOpen   IconCfg
	DisclosureClosed IconCfg
	// DisclosureHidden drops the arrow column. A row with children
	// still opens and closes on a click or a key.
	DisclosureHidden bool

	// rowMinHeight is the border-box height floor of every row, set
	// during generation when a custom disclosure icon is taller than
	// the text (treeRowFloor). It keeps rows with and without the icon
	// at the one height the virtualizer assumes. Zero means no floor.
	rowMinHeight float32
}

// TreeNodeCfg configures a single tree node.
type TreeNodeCfg struct {
	// TextStyle styles the node's label. Zero takes the theme default.
	TextStyle TextStyle
	// TextStyleIcon styles the node's icon glyph. Zero takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleIcon TextStyle
	// ID names the node for OnSelect, OnLazyLoad and OnReorder. Empty
	// takes Text. It must be unique in the whole tree.
	ID   string
	Text string
	// Icon is a glyph drawn before the label, for example IconFolder.
	Icon string
	// Nodes are the children. A node with children opens and closes.
	Nodes []TreeNodeCfg
	// Lazy marks a node whose children are not loaded yet. It shows the
	// open/close arrow with no Nodes, and its first open calls
	// TreeCfg.OnLazyLoad.
	Lazy bool
}

type treeView struct {
	cfg TreeCfg
}

type treeFlatRow struct {
	TextStyle       TextStyle
	textStyleIcon   TextStyle
	ID              string
	ParentID        string
	Text            string
	Icon            string
	Depth           int
	HasChildren     bool
	HasRealChildren bool
	IsLazy          bool
	IsExpanded      bool
	IsLoading       bool
}

// itemPathsToNodes converts slash-separated path strings
// ("a/b/c") into nested TreeNodeCfg nodes. Duplicate path
// prefixes are merged. ID is the full path, Text is the
// last segment.
func itemPathsToNodes(paths []string) []TreeNodeCfg {
	const maxDepth = 100 // safety cap on path nesting

	type nodeEntry struct {
		node     *TreeNodeCfg
		children map[string]*nodeEntry
	}
	root := &nodeEntry{children: make(map[string]*nodeEntry)}
	n := min(len(paths), maxDataConvLen)
	for _, p := range paths[:n] {
		parts := strings.Split(p, "/")
		cur := root
		depth := 0
		for _, part := range parts {
			if part == "" {
				continue
			}
			if depth >= maxDepth {
				break
			}
			depth++
			child, ok := cur.children[part]
			if !ok {
				child = &nodeEntry{
					node:     &TreeNodeCfg{Text: part},
					children: make(map[string]*nodeEntry),
				}
				cur.children[part] = child
			}
			cur = child
		}
	}
	// Materialize into slice, assigning full-path IDs.
	var build func(entry *nodeEntry, prefix string) []TreeNodeCfg
	build = func(entry *nodeEntry, prefix string) []TreeNodeCfg {
		var nodes []TreeNodeCfg
		keys := make([]string, 0, len(entry.children))
		for k := range entry.children {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			child := entry.children[k]
			fullPath := k
			if prefix != "" {
				fullPath = prefix + "/" + k
			}
			child.node.ID = fullPath
			child.node.Nodes = build(child, fullPath)
			nodes = append(nodes, *child.node)
		}
		return nodes
	}
	return build(root, "")
}

// Tree creates a tree view with optional virtualization and lazy loading.
func Tree(cfg TreeCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("tree")
			return Tree(autoCfg)
		})
	}
	applyTreeDefaults(&cfg)
	if len(cfg.ItemPaths) > 0 {
		cfg.Nodes = itemPathsToNodes(cfg.ItemPaths)
	}
	return &treeView{cfg: cfg}
}

func (tv *treeView) GenerateLayout(w *Window) Layout {
	cfg := &tv.cfg

	// One resolved identity for every key below; see (*Window).EffID.
	cfg.ID = w.EffID(cfg.ID)

	expanded := treeExpandedState(w, cfg.ID)
	lazyState := StateMap[string, bool](w, nsTreeLazy, capMany)

	flatRows := make([]treeFlatRow, 0, max(8, len(cfg.Nodes)*2))
	treeCollectFlatRows(
		cfg.Nodes, expanded, cfg.ID, lazyState, &flatRows, 0, "")

	visibleIDs, rowByID := treeFlatRowIndex(flatRows)

	listHeight := cfg.Height
	if listHeight <= 0 {
		listHeight = cfg.MaxHeight
	}
	virtualize := listHeight > 0 && len(flatRows) > 0
	rowHeight := float32(0)
	first, last := 0, len(flatRows)-1
	if virtualize {
		rowHeight = treeEstimateRowHeight(*cfg, w)
		first, last = treeVisibleRange(
			listHeight, rowHeight, len(flatRows), cfg.ID, w)
	}

	// A tall custom disclosure icon would make only its own rows
	// taller. Every row takes the same floor instead (#1476).
	cfg.rowMinHeight = treeRowFloor(cfg, w)

	focusedID := StateReadOr(w, nsTreeFocus, cfg.ID, "")
	iconWidth := treeIconWidth(cfg, w)

	canReorder := cfg.Reorderable && cfg.OnReorder != nil
	onReorder := cfg.OnReorder
	scrollID := cfg.ID

	parentOf, siblingsByParent := treeBuildParentMaps(
		flatRows, visibleIDs, canReorder)
	siblingIdx, parentLayoutIDs, parentMidsOff :=
		treeBuildSiblingInfo(cfg.ID, flatRows,
			siblingsByParent, canReorder, first, last)

	var drag dragReorderState
	var dragging bool
	var dragParent string
	if canReorder {
		drag = dragReorderGet(w, cfg.ID)
		dragging = drag.active && !drag.cancelled
		if drag.started || drag.active {
			dragParent = parentOf[drag.itemID]
			dragReorderIDsMetaSet(w, cfg.ID,
				siblingsByParent[dragParent])
		}
	}

	rows, ghostContent := treeBuildRows(w,
		cfg, flatRows, focusedID, iconWidth,
		parentOf, siblingsByParent, siblingIdx,
		parentLayoutIDs, parentMidsOff, scrollID,
		canReorder, dragging, drag, dragParent,
		virtualize, rowHeight, first, last)

	if dragging {
		dragSibs := siblingsByParent[dragParent]
		if drag.currentIndex >= len(dragSibs) {
			rows = append(rows,
				dragReorderGapView(drag, dragReorderVertical))
		}
	}
	if dragging && ghostContent != nil {
		rows = append(rows,
			dragReorderGhostView(drag, ghostContent))
	}

	sizeBorder := cfg.SizeBorder.Or(defaultTreeStyle.SizeBorder)
	radius := cfg.Radius.Or(defaultTreeStyle.Radius)

	return generateViewLayout(Column(ContainerCfg{
		ID:       cfg.ID,
		A11YRole: AccessRoleTree,
		// a11y comes from the explicit field: makeContainerA11Y honors
		// it over the A11YCfg literal, and a11yInfo carries the
		// caller's description with the label.
		a11Y:       cfg.a11yInfo(w, cfg.ID),
		Focusable:  !cfg.FocusDisabled,
		Scrollable: true,
		OnKeyDown: func(ctx EventCtx) {
			if canReorder {
				if dragReorderEscape(cfg.ID, ctx.Event.KeyCode, ctx.Window) {
					ctx.Consume()
					return
				}
				if ctx.Event.Modifiers.Has(ModAlt) {
					treeDropCue := resolveSoundCue(
						ctx.Window.Theme().Sounds.Selection,
						cfg.Sound, cfg.SoundDisabled)
					fid := StateReadOr(
						ctx.Window, nsTreeFocus, cfg.ID, "")
					if fid != "" {
						fp := parentOf[fid]
						sibs := siblingsByParent[fp]
						si := treeSiblingIndex(sibs, fid)
						if si >= 0 &&
							dragReorderKeyboardMove(
								ctx.Event.KeyCode, ctx.Event.Modifiers,
								dragReorderVertical,
								si, sibs, onReorder, treeDropCue, ctx.Window) {
							ctx.Consume()
							return
						}
					}
				}
			}
			treeOnKeyDown(cfg.ID, visibleIDs, rowByID,
				cfg.OnSelect, cfg.OnLazyLoad,
				scrollID, rowHeight, listHeight,
				resolveSoundCues(ctx.Window.Theme().Sounds.Selection,
					cfg.Sound, cfg.SoundDisabled),
				ctx.Event, ctx.Window)
		},
		Sizing:      cfg.Sizing,
		Width:       cfg.Width,
		Height:      cfg.Height,
		MinWidth:    cfg.MinWidth,
		MaxWidth:    cfg.MaxWidth,
		MinHeight:   cfg.MinHeight,
		MaxHeight:   cfg.MaxHeight,
		Color:       cfg.Colors.Base,
		ColorBorder: cfg.Colors.Border,
		SizeBorder:  BorderPx(sizeBorder),
		Radius:      RadiusPx(radius),
		Padding:     cfg.Padding,
		Spacing:     cfg.Spacing,
		Disabled:    cfg.Disabled,
		Invisible:   cfg.Invisible,
		Content:     rows,
		AmendLayout: focusRingAmend(Color{}, cfg.Colors.BorderFocus),
	}), w)
}

// treeFlatRowIndex builds the visible ID list and a lookup map
// from flat rows, skipping loading placeholders.
func treeFlatRowIndex(
	flatRows []treeFlatRow,
) ([]string, map[string]*treeFlatRow) {
	visibleIDs := make([]string, 0, len(flatRows))
	// Pointers into flatRows, not row values: treeFlatRow is too large
	// for a map to store in its buckets, so a value map allocated
	// every entry, each frame. flatRows is made fresh each frame and
	// not changed after this, so the pointers stay valid for the
	// key handler that holds the map.
	rowByID := make(map[string]*treeFlatRow, len(flatRows))
	for i := range flatRows {
		row := &flatRows[i]
		if row.IsLoading {
			continue
		}
		visibleIDs = append(visibleIDs, row.ID)
		rowByID[row.ID] = row
	}
	return visibleIDs, rowByID
}

// treeBuildParentMaps builds parentOf and siblingsByParent maps
// for drag-reorder scoping.
func treeBuildParentMaps(
	flatRows []treeFlatRow, visibleIDs []string, canReorder bool,
) (map[string]string, map[string][]string) {
	if !canReorder {
		return nil, nil
	}
	parentOf := make(map[string]string, len(visibleIDs))
	siblingsByParent := make(map[string][]string)
	for i := range flatRows {
		row := flatRows[i]
		if row.IsLoading {
			continue
		}
		parentOf[row.ID] = row.ParentID
		siblingsByParent[row.ParentID] = append(
			siblingsByParent[row.ParentID], row.ID)
	}
	return parentOf, siblingsByParent
}

// treeBuildSiblingInfo builds sibling index, per-parent layout
// IDs, and per-parent midsOffset for drag-reorder tracking.
func treeBuildSiblingInfo(
	treeID string, flatRows []treeFlatRow,
	siblingsByParent map[string][]string,
	canReorder bool, first, last int,
) (map[string]int, map[string][]string, map[string]int) {
	if !canReorder {
		return nil, nil, nil
	}
	siblingIdx := make(map[string]int, len(flatRows))
	parentLayoutIDs := make(map[string][]string)
	parentMidsOff := make(map[string]int)

	flatIdxOf := make(map[string]int, len(flatRows))
	for i := range flatRows {
		if !flatRows[i].IsLoading {
			flatIdxOf[flatRows[i].ID] = i
		}
	}
	for pid, sibs := range siblingsByParent {
		moff := 0
		var lids []string
		for si, sid := range sibs {
			siblingIdx[sid] = si
			fi, ok := flatIdxOf[sid]
			if !ok {
				continue
			}
			if fi < first {
				moff++
			} else if fi <= last {
				lids = append(lids,
					treeRowID(treeID, sid))
			}
		}
		parentLayoutIDs[pid] = lids
		parentMidsOff[pid] = moff
	}
	return siblingIdx, parentLayoutIDs, parentMidsOff
}

// treeBuildRows builds the list of row views, including
// virtualization spacers and drag-reorder gap/ghost handling.
func treeBuildRows(
	w *Window,
	cfg *TreeCfg,
	flatRows []treeFlatRow,
	focusedID string, iconWidth float32,
	parentOf map[string]string,
	siblingsByParent map[string][]string,
	siblingIdx map[string]int,
	parentLayoutIDs map[string][]string,
	parentMidsOff map[string]int,
	scrollID string,
	canReorder, dragging bool,
	drag dragReorderState, dragParent string,
	virtualize bool, rowHeight float32,
	first, last int,
) ([]View, View) {
	// Rows plus the two spacers. A virtualized tree builds rows only
	// for first..last, so its cap follows the window, as Listbox's
	// does; sizing it by every expanded row allocated in proportion
	// to the data each frame.
	rowsCap := len(flatRows) + 2
	if virtualize && last >= first {
		rowsCap = last - first + 3
	}
	if dragging {
		rowsCap += 3
	}
	rows := make([]View, 0, rowsCap)

	// The rows' click targets (row_click.go), one slice for the whole
	// tree. Sized by the visible window, not rowsCap: a virtualized
	// tree builds rows only for first..last, and sizing by every
	// expanded row would allocate in proportion to the data each
	// frame. The loop adds at most one target per row in the window,
	// so the slice never grows.
	clicks := rowClicks(max(0, min(last, len(flatRows)-1)-max(first, 0)+1))
	var owner rowClickOwner
	if canReorder {
		owner = &treeDragClick{
			sel:              *newTreeClick(cfg),
			onReorder:        cfg.OnReorder,
			parentOf:         parentOf,
			siblingsByParent: siblingsByParent,
			parentLayoutIDs:  parentLayoutIDs,
			parentMidsOff:    parentMidsOff,
			scrollID:         scrollID,
		}
	} else {
		owner = newTreeClick(cfg)
	}

	if virtualize && first > 0 {
		rows = append(rows, Rectangle(RectangleCfg{
			Color:  ColorTransparent,
			Height: float32(first) * rowHeight,
			Sizing: FillFixed,
		}))
	}

	var ghostContent View
	for i := first; i <= last; i++ {
		if i < 0 || i >= len(flatRows) {
			continue
		}
		row := &flatRows[i]
		var rowParent string
		if canReorder {
			rowParent = parentOf[row.ID]
		}
		isDragSibling := dragging && rowParent == dragParent

		if isDragSibling {
			si := siblingIdx[row.ID]
			if si == drag.currentIndex {
				rows = append(rows,
					dragReorderGapView(drag, dragReorderVertical))
			}
			if si == drag.sourceIndex {
				ghostContent = treeRowContent(w,
					*cfg, *row, iconWidth, focusedID)
				continue
			}
		}

		var click *rowClick
		if !row.IsLoading {
			click = addRowClick(&clicks, rowClick{
				owner: owner,
				id:    row.ID,
				index: siblingIdx[row.ID],
				tree:  row,
				cue:   treeRowSound(cfg, *row),
			})
		}
		if canReorder {
			rows = append(rows, treeDragRowView(w,
				*cfg, *row, iconWidth, focusedID, click,
				treeDragLayoutID(cfg.ID, parentLayoutIDs[rowParent],
					parentMidsOff[rowParent], siblingIdx[row.ID], row.ID)))
		} else {
			rows = append(rows, treeRowView(w,
				*cfg, *row, iconWidth, focusedID, click))
		}
	}

	if virtualize && last < len(flatRows)-1 {
		remaining := len(flatRows) - 1 - last
		rows = append(rows, Rectangle(RectangleCfg{
			Color:  ColorTransparent,
			Height: float32(remaining) * rowHeight,
			Sizing: FillFixed,
		}))
	}

	return rows, ghostContent
}

func applyTreeDefaults(cfg *TreeCfg) {
	d := &defaultTreeStyle
	if cfg.Indent == 0 {
		cfg.Indent = d.indent
	}
	if !cfg.Spacing.IsSet() {
		cfg.Spacing = SpacingPx(d.Spacing)
	}
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.Padding.IsSet() {
		cfg.Padding = d.Padding
	}
}

// treeRowID is the layout ID of one tree row. The row builder and the
// scroll-into-view lookup both compose it, so they share this helper.
// treeDragLayoutID is the layout ID of the reorderable row with
// sibling index si. treeBuildSiblingInfo already composed it for drag
// tracking: a parent's siblings are its non-loading rows in flat
// order, lids holds those inside the window and midsOff counts those
// above it, so the row's entry is si - midsOff. Reusing it saves a
// ScopeID string per row per frame. Out of range falls back to
// composing it.
func treeDragLayoutID(
	treeID string, lids []string, midsOff, si int, rowID string,
) string {
	if k := si - midsOff; k >= 0 && k < len(lids) {
		return lids[k]
	}
	return treeRowID(treeID, rowID)
}

func treeRowID(treeID, rowID string) string {
	return ScopeID(treeID, "row", rowID)
}

func treeExpandedState(w *Window, treeID string) map[string]bool {
	if treeID == "" {
		return nil
	}
	return StateReadOr[string, map[string]bool](
		w, nsTreeExpanded, treeID, nil)
}

func treeExpandedSet(w *Window, treeID, nodeID string, expanded bool) {
	if treeID == "" || nodeID == "" {
		return
	}
	sm := StateMap[string, map[string]bool](w, nsTreeExpanded, capModerate)
	nodes, ok := sm.Get(treeID)
	if !ok {
		nodes = make(map[string]bool)
	}
	if expanded {
		nodes[nodeID] = true
		sm.Set(treeID, nodes)
		return
	}
	delete(nodes, nodeID)
	if len(nodes) == 0 {
		sm.Delete(treeID)
		return
	}
	sm.Set(treeID, nodes)
}

func treeFocusedSet(w *Window, treeID, nodeID string) {
	if treeID == "" {
		return
	}
	sm := StateMap[string, string](w, nsTreeFocus, capModerate)
	if nodeID == "" {
		sm.Delete(treeID)
		return
	}
	sm.Set(treeID, nodeID)
}

func treeLazyKey(treeID, nodeID string) string {
	return treeID + "\x1e" + nodeID
}

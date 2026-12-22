package gui

// view_dock_panel.go — DockPanelCfg, DockPanelDef, recursive
// view generation (split -> splitter, panel_group -> tab header +
// content), and dock-drag integration.

// DockPanelDef defines a single panel that can appear in the
// dock layout. Maps panel_id to label and content views.
type DockPanelDef struct {
	ID       string
	Label    string
	Content  []View
	Closable bool
}

// DockPanelCfg configures a dock layout component.
type DockPanelCfg struct {
	// Root is the layout tree. The app owns it: the dock never edits it,
	// it hands back a new root through OnLayoutChange.
	Root *DockNode
	// OnLayoutChange gets the new root after a drop that moves a panel or
	// a drag of a split bar. Store it and pass it back as Root.
	OnLayoutChange func(*DockNode, EventCtx)
	// OnPanelSelect runs when a tab is pressed, with the group and panel
	// ID. The dock does not change the selected tab itself: call
	// DockTreeSelectPanel and store the root.
	OnPanelSelect func(string, string, EventCtx) // (groupID, panelID)
	// OnPanelClose runs when the close button of a tab is pressed, with the
	// panel ID. The close button shows only on a Closable panel while
	// OnPanelClose is set. Remove the panel with DockTreeRemovePanel.
	OnPanelClose func(string, EventCtx)
	ID           string
	// Panels defines every panel the tree names. A panel ID in the tree
	// with no definition here is not drawn.
	Panels []DockPanelDef
	// ColorZonePreview paints the drop-zone highlight while dragging.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorZonePreview Color
	// ColorTab/ColorTabActive/ColorTabHover/ColorTabBar/
	// ColorTabSeparator/ColorContent theme the dock's tab strips and
	// panel background. Unset takes the theme defaults.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorTab Color
	// exportaudit:keep — caller-facing config (issue #372)
	ColorTabActive Color
	// exportaudit:keep — caller-facing config (issue #372)
	ColorTabHover Color
	// exportaudit:keep — caller-facing config (issue #372)
	ColorTabBar Color
	// exportaudit:keep — caller-facing config (issue #372)
	ColorTabSeparator Color
	// exportaudit:keep — caller-facing config (issue #372)
	ColorContent Color
	Sizing       Sizing
	// HideSingleTab hides a group's tab strip when it holds one
	// panel.
	// exportaudit:keep — caller-facing config (issue #372)
	HideSingleTab bool

	// Sound overrides the theme's cue for the tab strip. A tab picks
	// one panel of several, so it takes the selection role; the close
	// button is a momentary activation, so it takes the click one.
	// SoundNone (the zero value) takes the theme's cue for whichever
	// applies, which is itself silent unless the app opted in
	// (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses the tab strip's sounds regardless of
	// the theme and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}

// dockLayoutCore holds callback-relevant fields without content
// arrays. Captured in closures to avoid GC false retention of the
// full DockPanelCfg (which holds []DockPanelDef with []View).
type dockLayoutCore struct {
	root             *DockNode
	onLayoutChange   func(*DockNode, EventCtx)
	onPanelSelect    func(string, string, EventCtx)
	onPanelClose     func(string, EventCtx)
	id               string
	colorZonePreview Color
}

func newDockLayoutCore(cfg *DockPanelCfg) *dockLayoutCore {
	return &dockLayoutCore{
		id:               cfg.ID,
		root:             cfg.Root,
		onLayoutChange:   cfg.OnLayoutChange,
		onPanelSelect:    cfg.OnPanelSelect,
		onPanelClose:     cfg.OnPanelClose,
		colorZonePreview: cfg.ColorZonePreview,
	}
}

// DockPanel creates a docking layout component in the IDE sense: a tree
// of splitters and tabbed panel groups, with drag-and-drop panel
// rearrangement. It is not a WPF-style DockPanel that pins children to
// edges. It was named DockLayout before #1508.
func DockPanel(cfg DockPanelCfg) View {
	applyDockLayoutDefaults(&cfg)
	return &dockLayoutView{cfg: cfg}
}

// dockLayoutView implements View for the dock. It is a struct view
// rather than a ViewFunc because GenerateLayout must hold the generated
// Canvas to make the dock its layoutSizer (#1214).
type dockLayoutView struct {
	cfg DockPanelCfg
}

func (dv *dockLayoutView) GenerateLayout(w *Window) Layout {
	cfg := &dv.cfg
	// One resolved identity for every key below; see (*Window).EffID.
	// A view kept across frames resolves it again each frame, which is
	// fine: the join is idempotent.
	cfg.ID = w.EffID(cfg.ID)
	core := newDockLayoutCore(cfg)
	drag := dockDragGet(w, cfg.ID)

	content := make([]View, 0, 3)
	content = append(content, dockNodeView(core, cfg.Root, cfg, drag))
	content = append(content, dockDragZoneOverlayView(cfg.ColorZonePreview))

	if drag.active {
		ghostLabel := dockFindPanelLabel(cfg.Panels, drag.panelID)
		if len(ghostLabel) > 0 {
			content = append(content, dockDragGhostView(drag, ghostLabel))
		}
	}

	dockID := core.id
	colorZone := core.colorZonePreview

	layout := generateViewLayout(Canvas(ContainerCfg{
		ID:       cfg.ID,
		A11YRole: AccessRoleGroup,
		Sizing:   cfg.Sizing,
		Padding:  NoPadding,
		Spacing:  NoSpacing,
		// Physical left, so positioning adds no alignment shift to the
		// tree view sizeChildren places (see splitterChildOrigin).
		HAlign: HAlignLeft,
		Clip:   true,
		AmendLayout: func(ctx EventCtx) {
			dockLayoutAmend(dockID, colorZone, ctx.Layout, ctx.Window)
		},
		OnKeyDown: func(ctx EventCtx) {
			if ctx.Event.KeyCode == KeyEscape {
				state := dockDragGet(ctx.Window, dockID)
				if state.active {
					dockDragCancel(dockID, ctx.Window)
					ctx.Consume()
				}
			}
		},
		Content: content,
	}), w)
	setLayoutSizer(&layout, core, w)
	return layout
}

func applyDockLayoutDefaults(cfg *DockPanelCfg) {
	cfg.Sizing = cfg.Sizing.Or(FillFill)
	if !cfg.ColorZonePreview.IsSet() {
		// Non-text fill, exempt from the dimming roles (audit §1.2).
		cfg.ColorZonePreview = RGBA(70, 130, 220, 80) // ergonomics-audit:visual
	}
	if !cfg.ColorTab.IsSet() {
		cfg.ColorTab = guiTheme.ColorPanel
	}
	if !cfg.ColorTabActive.IsSet() {
		cfg.ColorTabActive = guiTheme.ColorPanel
	}
	if !cfg.ColorTabHover.IsSet() {
		cfg.ColorTabHover = guiTheme.ColorHover
	}
	if !cfg.ColorTabBar.IsSet() {
		cfg.ColorTabBar = guiTheme.ColorPanel
	}
	if !cfg.ColorTabSeparator.IsSet() {
		cfg.ColorTabSeparator = guiTheme.ColorBorder
	}
	if !cfg.ColorContent.IsSet() {
		cfg.ColorContent = guiTheme.ColorBackground
	}
}

// sizeChildren sizes the tree view, the first child, to fill the dock
// area. It runs as the dock's layoutSizer, once the dock's own size is
// final. With no Root there is no tree view, and the first child is the
// zone overlay, which must keep its own size.
func (core *dockLayoutCore) sizeChildren(layout *Layout, w *Window) {
	if core.root == nil || len(layout.Children) < 1 {
		return
	}
	ox, oy := splitterChildOrigin(layout)
	splitterSizeChild(&layout.Children[0], ox, oy,
		layout.Shape.Width, layout.Shape.Height, w)
}

// dockLayoutAmend positions the zone overlay.
func dockLayoutAmend(
	dockID string, colorZone Color,
	layout *Layout, w *Window,
) {
	if len(layout.Children) < 1 {
		return
	}
	// Zone overlay is positioned by dockDragAmendOverlay (found by id).
	dockDragAmendOverlay(dockID, colorZone, layout, w)
}

// dockNodeView recursively generates views for the dock tree.
func dockNodeView(
	core *dockLayoutCore, node *DockNode,
	cfg *DockPanelCfg, drag dockDragState,
) View {
	if node == nil {
		return nil
	}
	if node.Kind == DockNodeSplit {
		return dockSplitView(core, node, cfg, drag)
	}
	return dockGroupView(core, node, cfg, drag)
}

// dockSplitView generates a splitter for a DockSplit node.
func dockSplitView(
	core *dockLayoutCore, node *DockNode,
	cfg *DockPanelCfg, drag dockDragState,
) View {
	splitID := node.ID
	root := core.root
	onLayoutChange := core.onLayoutChange

	orientation := SplitterVertical
	if node.Dir == DockSplitHorizontal {
		orientation = SplitterHorizontal
	}

	var firstContent, secondContent []View
	if node.First != nil {
		firstContent = []View{dockNodeView(core, node.First, cfg, drag)}
	}
	if node.Second != nil {
		secondContent = []View{dockNodeView(core, node.Second, cfg, drag)}
	}

	return Splitter(SplitterCfg{
		// Absolute, and derived from the dock's own ID rather than the
		// splitter path that currently leads here: a rearrangement must
		// not move the ratio state of a splitter that did not move
		// (issue #389).
		ID:          ScopeID(core.id, "split", node.ID),
		Orientation: orientation,
		Ratio:       SomeF(node.Ratio),
		Sizing:      FillFill,
		OnChange: func(ratio float32, _ SplitterCollapsed, ctx EventCtx) {
			newRoot := dockTreeUpdateRatio(root, splitID, ratio)
			if onLayoutChange != nil {
				onLayoutChange(newRoot, ctx)
			}
		},
		First:  SplitterPaneCfg{Content: firstContent},
		Second: SplitterPaneCfg{Content: secondContent},
	})
}

// dockGroupView generates a tab header + content area for a
// DockPanelGroup node.
func dockGroupView(
	core *dockLayoutCore, group *DockNode,
	cfg *DockPanelCfg, drag dockDragState,
) View {
	dragging := drag.active && drag.sourceGroup == group.ID

	// Tabs plus one separator between each pair.
	tabButtons := make([]View, 0, 2*len(group.PanelIDs))
	var activeContent []View

	colorSep := cfg.ColorTabSeparator
	for _, panelID := range group.PanelIDs {
		panelDef, ok := dockFindPanelDef(cfg.Panels, panelID)
		if !ok {
			continue
		}
		isSelected := panelID == group.SelectedID
		isDragged := dragging && drag.panelID == panelID

		if isDragged {
			continue
		}

		if isSelected {
			activeContent = panelDef.Content
		}

		if len(tabButtons) > 0 {
			tabButtons = append(tabButtons,
				Column(ContainerCfg{
					Width:      1,
					Sizing:     FixedFill,
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Color:      colorSep,
					SnapAsRule: SnapRuleBoth,
				}))
		}
		tabButtons = append(tabButtons,
			dockTabButton(core, group, panelDef, isSelected, cfg))
	}

	// If selected tab was dragged out, show first remaining.
	if len(activeContent) == 0 && len(group.PanelIDs) > 0 {
		for _, pid := range group.PanelIDs {
			if dragging && drag.panelID == pid {
				continue
			}
			if pd, ok := dockFindPanelDef(cfg.Panels, pid); ok {
				activeContent = pd.Content
				break
			}
		}
	}

	groupContent := make([]View, 0, 2)

	// Tab header row — hidden when HideSingleTab is set and the
	// group has only one panel.
	if !cfg.HideSingleTab || len(group.PanelIDs) > 1 {
		groupContent = append(groupContent, Row(ContainerCfg{
			Sizing:     FillFit,
			Padding:    NewPadding(2, 4, 0, 4), // ergonomics-audit:spacing — tab-strip edge, not a surface inset
			Spacing:    NoSpacing,
			SizeBorder: NoBorder,
			Color:      cfg.ColorTabBar,
			Content:    tabButtons,
		}))
	}

	// Content area.
	groupContent = append(groupContent, Column(ContainerCfg{
		Sizing:     FillFill,
		Padding:    NoPadding,
		Spacing:    NoSpacing,
		SizeBorder: NoBorder,
		Clip:       true,
		Color:      cfg.ColorContent,
		Content:    activeContent,
	}))

	return Column(ContainerCfg{
		// Absolute: dock ID + node ID, never the splitter path that leads
		// here. The group scopes its panel content, so a bare node ID
		// would re-key every widget inside the panel on each drop
		// elsewhere in the tree (issue #389).
		ID:         ScopeID(core.id, group.ID),
		Sizing:     FillFill,
		Padding:    NoPadding,
		Spacing:    NoSpacing,
		SizeBorder: NoBorder,
		Clip:       true,
		Content:    groupContent,
	})
}

// dockTabButton creates a single tab button in a panel group
// header.
func dockTabButton(
	core *dockLayoutCore, group *DockNode,
	panel DockPanelDef, isSelected bool, cfg *DockPanelCfg,
) View {
	panelID := panel.ID
	groupID := group.ID
	dockID := core.id
	root := core.root
	onLayoutChange := core.onLayoutChange
	onPanelSelect := core.onPanelSelect
	onPanelClose := core.onPanelClose

	colorTab := cfg.ColorTab
	if isSelected {
		colorTab = cfg.ColorTabActive
	}
	colorHover := cfg.ColorTabHover

	closeSound := resolveSoundCue(
		guiTheme.Sounds.Click, cfg.Sound, cfg.SoundDisabled)
	tabSound := resolveSoundCue(
		guiTheme.Sounds.Selection, cfg.Sound, cfg.SoundDisabled)

	btnContent := make([]View, 0, 3)
	btnContent = append(btnContent, Text(TextCfg{Text: panel.Label}))

	if panel.Closable && onPanelClose != nil {
		btnContent = append(btnContent,
			Rectangle(RectangleCfg{Sizing: FillFill, Color: ColorTransparent}))
		btnContent = append(btnContent, Button(ButtonCfg{
			ID:         ScopeID(dockID, "close", panelID),
			A11YCfg:    A11YCfg{A11YLabel: CurrentLocale().StrClose},
			Width:      18,
			Height:     18,
			Sizing:     FixedFixed,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Color:      colorTab,
			Colors:     ColorSet{Hover: guiTheme.ColorHover}.resolved(colorTab, defaultButtonStyle.Colors),
			Radius:     RadiusSmall,
			// SoundDisabled as well as Sound: a resolved SoundNone
			// reads as "unset" inside ButtonCfg (issue #467).
			Sound:         closeSound,
			SoundDisabled: closeSound == SoundNone,
			OnClick: func(ctx EventCtx) {
				onPanelClose(panelID, ctx)
				// The close button sits inside its own tab button, which
				// selects the panel on click. Closing must not also
				// select. The pre-mark stops that today; consume so it
				// still holds if spec §4.3b removes the pre-mark.
				ctx.Consume()
			},
			Content: []View{
				Text(TextCfg{
					Text: "×", // ×
					TextStyle: glyphStyle(mergeTextStyle(
						TextStyle{Size: guiTheme.SizeTextSmall},
						DefaultTextStyle)),
				}),
			},
		}))
	}

	return Button(ButtonCfg{
		ID:         ScopeID(dockID, "tab", groupID, panelID),
		Sizing:     FillFit,
		HAlign:     Some(HAlignLeft),
		Padding:    NewPadding(4, 8, 4, 8), // ergonomics-audit:spacing — a dock tab, denser than a push button
		Radius:     NoRadius,
		SizeBorder: NoBorder,
		Color:      colorTab,
		Colors:     ColorSet{Hover: colorHover}.resolved(colorTab, defaultButtonStyle.Colors),
		// The cue marks selecting the panel, not the drag this handler
		// also starts: dragging is phase 3's question (issue #467).
		Sound:         tabSound,
		SoundDisabled: tabSound == SoundNone,
		OnClick: func(ctx EventCtx) {
			dockDragStart(dockID, panelID, groupID, root,
				onLayoutChange, tabSound,
				ctx.Layout, ctx.Event, ctx.Window)
			if onPanelSelect != nil {
				onPanelSelect(groupID, panelID, ctx)
			}
			// The tab acted (drag start and select), so the click
			// stays here. Focus pre-mark usually stops the bubble
			// for mouse clicks, but keyboard activation has no
			// focus mark to rely on.
			ctx.Consume()
		},
		Content: btnContent,
	})
}

// dockFindPanelDef looks up a panel definition by id.
func dockFindPanelDef(panels []DockPanelDef, panelID string) (DockPanelDef, bool) {
	for _, p := range panels {
		if p.ID == panelID {
			return p, true
		}
	}
	return DockPanelDef{}, false
}

// dockFindPanelLabel returns the label for a panel id.
func dockFindPanelLabel(panels []DockPanelDef, panelID string) string {
	for _, p := range panels {
		if p.ID == panelID {
			return p.Label
		}
	}
	return ""
}

// DockLayoutCfg is the old name of DockPanelCfg.
//
// Deprecated: use [DockPanelCfg]. Removed in the next minor release (#1508).
// exportaudit:keep — deprecated alias, kept for one release (#1508)
type DockLayoutCfg = DockPanelCfg

// DockLayout is the old name of DockPanel.
//
// Deprecated: use [DockPanel]. Removed in the next minor release (#1508).
// exportaudit:keep — deprecated alias, kept for one release (#1508)
func DockLayout(cfg DockPanelCfg) View { return DockPanel(cfg) }

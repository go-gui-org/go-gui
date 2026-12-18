package gui

import "slices"

// BreadcrumbItemCfg configures one item in a Breadcrumb.
type BreadcrumbItemCfg struct {
	// ID names the crumb for Selected and OnSelect. It must be unique in
	// the trail.
	ID    string
	Label string
	// Content is shown in the panel under the trail while this crumb is
	// the selected one. No panel shows if no item has content.
	Content []View
	// Disabled stops the crumb from taking clicks and keys, and draws it
	// with TextStyleDisabled. It is never the selected crumb.
	Disabled bool
}

// NewBreadcrumbItem creates a BreadcrumbItemCfg.
func NewBreadcrumbItem(id, label string, content []View) BreadcrumbItemCfg {
	return BreadcrumbItemCfg{ID: id, Label: label, Content: content}
}

// BreadcrumbCfg configures a breadcrumb navigation control.
// Controlled component: Selected is owned by app state and
// updated through OnSelect.
type BreadcrumbCfg struct {
	// TextStyle styles the crumb labels. Zero takes the theme default.
	TextStyle TextStyle
	// TextStyleSelected styles the current crumb. Zero takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleSelected TextStyle
	// TextStyleDisabled styles disabled crumbs. Zero takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleDisabled TextStyle
	// TextStyleSeparator styles the separator glyph. Zero takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleSeparator TextStyle
	// OnSelect runs with the crumb ID when the user clicks a crumb, or
	// moves to one with Left, Right, Home or End. Enter and Space run it
	// for the selected crumb again. It does not change Selected: set it
	// in the callback. A click on the selected crumb runs it too. The
	// EventCtx has no Layout.
	OnSelect func(string, EventCtx)
	ID       string
	// Selected is the ID of the current crumb, which takes
	// TextStyleSelected and its content panel. The control keeps no
	// state. An empty or unknown ID, or a disabled crumb, selects the
	// last enabled crumb. Crumbs after it stay in the trail.
	Selected string
	// Separator is drawn between crumbs. Unset takes the theme default.
	Separator string

	A11YCfg
	// Items are the crumbs, in order.
	Items []BreadcrumbItemCfg
	// Padding insets the whole control. Unset takes the theme default.
	Padding Padding
	// PaddingTrail insets the trail. Unset takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	PaddingTrail Padding
	// PaddingCrumb insets each crumb. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	PaddingCrumb Padding
	// PaddingContent insets the content area. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	PaddingContent Padding
	// Radius rounds the whole control. Unset takes the theme default.
	Radius Radius
	// RadiusCrumb rounds each crumb. Unset takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusCrumb Radius
	// RadiusContent rounds the content area. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusContent Radius
	// Spacing is the gap between the trail and the content panel. Unset
	// takes the theme default.
	Spacing Spacing
	// SpacingTrail gaps the crumbs. Unset takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	SpacingTrail Spacing
	// SizeBorder is the border width of the whole control. Unset takes
	// the theme default.
	SizeBorder Border
	// SizeContentBorder widths the content border. Unset takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	SizeContentBorder Border
	// Focusable lets the control take focus, with an ID, so the keys
	// work. It is off unless set.
	Focusable bool
	// Color and ColorBorder are the fill and border of the whole control.
	Color       Color
	ColorBorder Color
	// ColorTrail colors the trail background. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorTrail Color
	// ColorsCrumb sets the crumbs' per-state colors. ColorCrumb
	// below sets only the resting fill. Unlike ColorsCrumb.Base, it
	// does not back Hover, Click or Focus: those use ColorsCrumb.Base
	// when set, else the theme. When both are set, ColorCrumb wins
	// for the resting fill.
	// ColorsCrumb.Selected and ColorsCrumb.Disabled theme the
	// current and disabled crumbs (#741). Unset takes the theme
	// defaults.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorsCrumb ColorSet
	// exportaudit:keep — caller-facing config (issue #372)
	ColorCrumb Color
	// ColorContent colors the content area. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorContent Color
	// ColorContentBorder colors the content border. Unset takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorContentBorder Color
	// Sizing is the control's size. Unset is FillFit.
	Sizing Sizing
	// Disabled stops every crumb from taking input.
	Disabled bool
	// Invisible drops the control: it takes no space and draws nothing.
	Invisible bool

	// Sound overrides the theme's selection cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role,
	// which is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses every crumb's sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}

func applyBreadcrumbDefaults(cfg *BreadcrumbCfg) {
	s := &defaultBreadcrumbStyle
	if cfg.Separator == "" {
		cfg.Separator = s.Separator
	}
	cfg.Sizing = cfg.Sizing.Or(FillFit)
	if !cfg.Color.IsSet() {
		cfg.Color = s.Colors.Base
	}
	if !cfg.ColorBorder.IsSet() {
		cfg.ColorBorder = s.Colors.Border
	}
	if !cfg.ColorTrail.IsSet() {
		cfg.ColorTrail = s.colorTrail
	}
	cfg.ColorsCrumb = cfg.ColorsCrumb.resolved(cfg.ColorCrumb, s.ColorsCrumb)
	if !cfg.ColorContent.IsSet() {
		cfg.ColorContent = s.colorContent
	}
	if !cfg.ColorContentBorder.IsSet() {
		cfg.ColorContentBorder = s.colorContentBorder
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = s.Padding
	}
	if !cfg.PaddingTrail.IsSet() {
		cfg.PaddingTrail = s.paddingTrail
	}
	if !cfg.PaddingCrumb.IsSet() {
		cfg.PaddingCrumb = s.paddingCrumb
	}
	if !cfg.PaddingContent.IsSet() {
		cfg.PaddingContent = s.paddingContent
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = s.TextStyle
	}
	if cfg.TextStyleSelected == (TextStyle{}) {
		cfg.TextStyleSelected = s.textStyleSelected
	}
	if cfg.TextStyleDisabled == (TextStyle{}) {
		cfg.TextStyleDisabled = s.textStyleDisabled
	}
	if cfg.TextStyleSeparator == (TextStyle{}) {
		cfg.TextStyleSeparator = s.textStyleSeparator
	}
}

// Breadcrumb creates a breadcrumb navigation control.
func Breadcrumb(cfg BreadcrumbCfg) View {
	applyBreadcrumbDefaults(&cfg)

	s := &defaultBreadcrumbStyle
	radius := cfg.Radius.Or(s.Radius)
	radiusCrumb := cfg.RadiusCrumb.Or(s.radiusCrumb)
	radiusContent := cfg.RadiusContent.Or(s.radiusContent)
	spacing := cfg.Spacing.Or(s.Spacing)
	spacingTrail := cfg.SpacingTrail.Or(s.spacingTrail)
	sizeBorder := cfg.SizeBorder.Or(s.SizeBorder)
	sizeContentBorder := cfg.SizeContentBorder.Or(s.sizeContentBorder)

	selectedIdx := bcSelectedIndex(cfg.Items, cfg.Selected)

	// One resolve for the whole trail: every crumb takes the same
	// role, so hoisting it out of the loop keeps the per-item cost to
	// a value copy (issue #467).
	soundCue := resolveSoundCue(
		guiTheme.Sounds.Selection, cfg.Sound, cfg.SoundDisabled)

	trailItems := make([]View, 0, len(cfg.Items)*2)
	hasContent := bcHasAnyContent(cfg.Items)

	for i, item := range cfg.Items {
		if i > 0 {
			trailItems = append(trailItems, Text(TextCfg{
				Text:      cfg.Separator,
				TextStyle: cfg.TextStyleSeparator,
			}))
		}

		isSelected := i == selectedIdx
		isDisabled := cfg.Disabled || item.Disabled

		ts := cfg.TextStyle
		if isDisabled {
			ts = cfg.TextStyleDisabled
		} else if isSelected {
			ts = cfg.TextStyleSelected
		}

		// The crumb's resting fill, from the one set: pick answers
		// selected and disabled as well (#741).
		crumbColor, _ := cfg.ColorsCrumb.pick(stateFlags{
			disabled: isDisabled,
			selected: isSelected,
		})

		var onClick func(EventCtx)
		var onHover func(EventCtx)
		// A disabled crumb gets no handler and no cue: navigating the
		// trail is a selection, and a crumb that cannot be navigated
		// to must not answer the click at all (issue #467).
		crumbSound := SoundNone
		if !isDisabled {
			onClick = makeBcOnClick(cfg.OnSelect, item.ID, cfg.ID)
			onHover = makeBcOnHover(cfg.ColorsCrumb, isSelected)
			crumbSound = soundCue
		}

		crumbContent := []View{
			Text(TextCfg{Text: item.Label, TextStyle: ts}),
		}

		trailItems = append(trailItems, Row(ContainerCfg{
			ID:    bcCrumbID(cfg.ID, item.ID),
			Sound: crumbSound,
			Color: crumbColor,
			// A disabled trail disables every crumb through
			// layoutDisables; this is the fill it paints then.
			colorDisabled: cfg.ColorsCrumb.Disabled,
			Padding:       cfg.PaddingCrumb,
			Radius:        RadiusPx(radiusCrumb),
			Spacing:       SpacingPx(spacingTrail),
			OnClick:       onClick,
			OnHover:       onHover,
			Content:       crumbContent,
		}))
	}

	outerContent := make([]View, 0, 2)
	outerContent = append(outerContent, Row(ContainerCfg{
		Color:   cfg.ColorTrail,
		Padding: cfg.PaddingTrail,
		Spacing: SpacingPx(spacingTrail),
		Sizing:  FillFit,
		VAlign:  VAlignMiddle,
		Content: trailItems,
	}))

	if hasContent && selectedIdx >= 0 && selectedIdx < len(cfg.Items) {
		outerContent = append(outerContent, Column(ContainerCfg{
			Color:       cfg.ColorContent,
			ColorBorder: cfg.ColorContentBorder,
			SizeBorder:  BorderPx(sizeContentBorder),
			Radius:      RadiusPx(radiusContent),
			Padding:     cfg.PaddingContent,
			Sizing:      FillFill,
			Content:     cfg.Items[selectedIdx].Content,
		}))
	}

	// The key handler reads locals, not cfg: capturing cfg would move
	// the whole BreadcrumbCfg to the heap on every call.
	disabled, items, selected := cfg.Disabled, cfg.Items, cfg.Selected
	onSelect, bcID := cfg.OnSelect, cfg.ID
	return Column(ContainerCfg{
		ID:        cfg.ID,
		Focusable: cfg.Focusable,
		A11YRole:  AccessRoleToolbar,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yLabel(cfg.A11YLabel, cfg.ID),
			A11YDescription: cfg.A11YDescription,
		},
		Sizing:      cfg.Sizing,
		Color:       cfg.Color,
		ColorBorder: cfg.ColorBorder,
		SizeBorder:  BorderPx(sizeBorder),
		Radius:      RadiusPx(radius),
		Padding:     cfg.Padding,
		Spacing:     SpacingPx(spacing),
		Disabled:    cfg.Disabled,
		Invisible:   cfg.Invisible,
		OnKeyDown: func(ctx EventCtx) {
			bcOnKeydown(disabled, items, selected,
				onSelect, bcID, ctx.Event, ctx.Window)
		},
		Content: outerContent,
	})
}

func makeBcOnClick(
	onSelect func(string, EventCtx),
	id string, focusID string,
) func(EventCtx) {
	return func(ctx EventCtx) {
		if onSelect != nil {
			onSelect(id, EventCtx{nil, ctx.Event, ctx.Window})
		}
		if focusID != "" {
			ctx.Window.SetFocus(focusID)
		}
		ctx.Consume()
	}
}

func makeBcOnHover(cs ColorSet, selected bool) func(EventCtx) {
	return func(ctx EventCtx) {
		if ctx.Layout.Shape.Disabled || !ctx.Layout.Shape.hasEvents() ||
			ctx.Layout.Shape.events.OnClick == nil {
			return
		}
		ctx.Window.SetMouseCursorPointingHand()
		// One precedence rule, not two assignments: pressed
		// (a mouse press that began on this crumb) wins over
		// hovered (issue #720).
		fill, _ := cs.pick(stateFlags{
			selected: selected,
			pressed:  ctx.Window.isMousePressed(ctx.Layout.Shape.idKey()),
			hovered:  true,
		})
		ctx.Layout.Shape.Color = fill
	}
}

func bcOnKeydown(
	disabled bool,
	items []BreadcrumbItemCfg,
	selected string,
	onSelect func(string, EventCtx),
	focusID string,
	e *Event,
	w *Window,
) {
	if disabled || len(items) == 0 || e.Modifiers != ModNone {
		return
	}

	selectedIdx := bcSelectedIndex(items, selected)
	var targetIdx int

	switch e.KeyCode {
	case KeyLeft:
		if selectedIdx >= 0 {
			targetIdx = bcPrevEnabledIndex(items, selectedIdx)
		} else {
			targetIdx = bcLastEnabledIndex(items)
		}
	case KeyRight:
		if selectedIdx >= 0 {
			targetIdx = bcNextEnabledIndex(items, selectedIdx)
		} else {
			targetIdx = bcFirstEnabledIndex(items)
		}
	case KeyHome:
		targetIdx = bcFirstEnabledIndex(items)
	case KeyEnd:
		targetIdx = bcLastEnabledIndex(items)
	// Space reads from KeyCode: backends set CharCode only on
	// EventChar, so testing it from a keydown handler never matched.
	// The space and Enter bodies were already identical, so they group.
	case KeyEnter, KeySpace:
		if selectedIdx >= 0 {
			targetIdx = selectedIdx
		} else {
			targetIdx = bcFirstEnabledIndex(items)
		}
	default:
		return
	}

	if targetIdx < 0 || targetIdx >= len(items) {
		return
	}
	targetID := items[targetIdx].ID
	if len(targetID) == 0 {
		return
	}

	refire := e.KeyCode == KeyEnter || e.KeyCode == KeySpace
	if targetID != selected || refire {
		if onSelect != nil {
			onSelect(targetID, EventCtx{nil, e, w})
		}
	}
	if focusID != "" {
		w.SetFocus(focusID)
	}
	e.IsHandled = true
}

// bcSelectedIndex resolves the selected index. Falls back to
// last enabled item (breadcrumb convention).
func bcSelectedIndex(items []BreadcrumbItemCfg, selected string) int {
	if len(selected) > 0 {
		for i, item := range items {
			if item.ID == selected && !item.Disabled {
				return i
			}
		}
	}
	return bcLastEnabledIndex(items)
}

func bcFirstEnabledIndex(items []BreadcrumbItemCfg) int {
	for i, item := range items {
		if !item.Disabled {
			return i
		}
	}
	return -1
}

func bcLastEnabledIndex(items []BreadcrumbItemCfg) int {
	for i, item := range slices.Backward(items) {
		if !item.Disabled {
			return i
		}
	}
	return -1
}

func bcNextEnabledIndex(items []BreadcrumbItemCfg, selectedIdx int) int {
	n := len(items)
	if n == 0 {
		return -1
	}
	idx := selectedIdx
	if idx < 0 || idx >= n {
		idx = -1
	}
	for range n {
		idx = (idx + 1 + n) % n
		if !items[idx].Disabled {
			return idx
		}
	}
	return -1
}

func bcPrevEnabledIndex(items []BreadcrumbItemCfg, selectedIdx int) int {
	n := len(items)
	if n == 0 {
		return -1
	}
	idx := selectedIdx
	if idx < 0 || idx >= n {
		idx = 0
	}
	for range n {
		idx = (idx - 1 + n) % n
		if !items[idx].Disabled {
			return idx
		}
	}
	return -1
}

func bcHasAnyContent(items []BreadcrumbItemCfg) bool {
	for _, item := range items {
		if len(item.Content) > 0 {
			return true
		}
	}
	return false
}

func bcCrumbID(controlID, itemID string) string {
	return ScopeID(controlID, "crumb", itemID)
}

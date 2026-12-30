package gui

import "time"

// tooltipReshow is how long after a card closes the next hover still opens
// its card at once. It covers the space between two buttons of a toolbar.
const tooltipReshow = 300 * time.Millisecond

// tooltipState tracks active tooltip bounds and ID.
type tooltipState struct {
	hoverStart time.Time // when hover began
	closedAt   time.Time // when a WithTooltip card last closed
	// hoverDelay is the delay the hover began with, which is the one its
	// timer was armed with.
	hoverDelay time.Duration
	id         string
	popupID    string   // cached popup ID string
	hoverID    string   // trigger currently hovered
	text       string   // RTF tooltip content
	blockKey   uint64   // FNV hash of owning RichText
	bounds     drawClip // absolute run bounds (mouse check)
	// The run's box, relative to the RTF block, that the float popup
	// hangs from: its offset from the block and its size.
	floatOffsetX, floatOffsetY float32
	floatWidth, floatHeight    float32
	// anchors lists the WithTooltip wrappers whose box held the pointer
	// in this arrange pass. resolveTooltipHover reads and empties it at
	// the end of the pass.
	anchors []tooltipAnchor
}

// tooltipAnchor is a WithTooltip wrapper that had the pointer in its
// box during an arrange pass. The shape is valid for that pass only.
type tooltipAnchor struct {
	shape   *Shape
	tipID   string
	popupID string
	delay   time.Duration
}

// setRun records the hovered run r, in the frame of the RTF block ly:
// its bounds and the box its float popup hangs from.
func (ts *tooltipState) setRun(ly *Layout, r drawClip) {
	// Readers test the window pointer against the bounds, so they are
	// kept in the window: the box of the run's corners mapped out
	// through any view transforms.
	local := drawClip{
		X:      ly.Shape.X + r.X,
		Y:      ly.Shape.Y + r.Y,
		Width:  r.Width,
		Height: r.Height,
	}
	drawn, mapped := xfBoxToWindowOK(ly, local)
	if !mapped {
		drawn = local
	}
	ts.bounds = drawn
	// The popup's anchor hangs in the window, outside any transform, so
	// it takes the run's box as drawn: the bounds, with their origin
	// mapped back into the block's frame, where float offsets are
	// given. A box that did not map is still in the block's frame, and
	// the run's own box stands in.
	ts.floatOffsetX, ts.floatOffsetY = r.X, r.Y
	ts.floatWidth, ts.floatHeight = r.Width, r.Height
	if x, y, ok := xfWindowToLocal(ly, drawn.X, drawn.Y, false); mapped && ok {
		ts.floatOffsetX, ts.floatOffsetY = x-ly.Shape.X, y-ly.Shape.Y
		ts.floatWidth, ts.floatHeight = drawn.Width, drawn.Height
	}
}

// clearText resets RTF-sourced tooltip state. No-op when
// text is empty so WithTooltip-managed state is preserved.
func (ts *tooltipState) clearText() {
	if ts.text == "" {
		return
	}
	ts.hoverID = ""
	ts.hoverStart = time.Time{}
	ts.id = ""
	ts.popupID = ""
	ts.text = ""
	ts.bounds = drawClip{}
	ts.floatOffsetX = 0
	ts.floatOffsetY = 0
	ts.floatWidth = 0
	ts.floatHeight = 0
	ts.blockKey = 0
}

// TooltipCfg configures a tooltip popup. Tooltip only builds the
// floating card: it does not watch the pointer or decide when to show.
// For a hover tooltip use WithTooltip.
type TooltipCfg struct {
	// TextStyle is not read by Tooltip: style the text in Content.
	TextStyle TextStyle
	ID        string
	// Content is what the card shows. The card is at most 300 wide.
	Content []View
	// Delay is not read by Tooltip. WithTooltipCfg.Delay sets the delay
	// of a hover tooltip.
	Delay time.Duration
	// FloatZIndex orders the card against other floats.
	FloatZIndex int
	// Padding insets Content. Unset takes the theme default.
	Padding Padding
	// Radius and SizeBorder style the card. Unset takes the theme
	// default.
	Radius     Radius
	SizeBorder Border
	// OffsetX and OffsetY move the card from its anchor. Unset keeps a
	// 4 point gap on the side the card hangs from, set by Anchor and
	// TieOff, and is 0 on the other axis. A pair that asks for an overlap
	// gets no gap. Both reverse when the card flips at a window edge, and
	// OffsetX reverses in right-to-left text.
	OffsetX Opt[float32]
	OffsetY Opt[float32]
	// Color and ColorBorder are the card fill and border. Unset takes the
	// theme default.
	Color       Color
	ColorBorder Color
	// Anchor is the point on the wrapped widget the card ties to. Unset
	// is FloatBottomCenter.
	Anchor Opt[FloatAttach]
	// TieOff is the point on the card that sits on Anchor. Unset is
	// FloatTopCenter, so the card hangs below the widget. It flips to the
	// other side at a window edge.
	TieOff Opt[FloatAttach]
}

// Tooltip creates a floating tooltip view.
// exportaudit:keep — collides with the tooltipState var
func Tooltip(cfg TooltipCfg) View {
	applyTooltipDefaults(&cfg)
	d := &defaultTooltipStyle
	anchor := cfg.Anchor.Get(FloatBottomCenter)
	tieOff := cfg.TieOff.Get(FloatTopCenter)
	gapX, gapY := tooltipGapOffsets(anchor, tieOff, d.gap)
	return Column(ContainerCfg{
		ID:            cfg.ID,
		Float:         true,
		FloatAutoFlip: true,
		FloatAnchor:   anchor,
		FloatTieOff:   tieOff,
		FloatOffsetX:  cfg.OffsetX.Get(gapX),
		FloatOffsetY:  cfg.OffsetY.Get(gapY),
		FloatZIndex:   cfg.FloatZIndex,
		Shadow:        d.Shadow,
		Color:         cfg.Color,
		ColorBorder:   cfg.ColorBorder,
		SizeBorder:    BorderPx(cfg.SizeBorder.Or(d.SizeBorder)),
		Radius:        RadiusPx(cfg.Radius.Or(d.Radius)),
		Padding:       cfg.Padding,
		MaxWidth:      300,
		Content:       cfg.Content,
	})
}

// tooltipGapOffsets returns the default card offsets: gap away from the
// control on the one axis where anchor and tieOff put the card outside it.
// Other pairs ask for an overlap and get none. The vertical side is tested
// first, so a corner-to-corner pair moves only up or down.
func tooltipGapOffsets(anchor, tieOff FloatAttach, gap float32) (float32, float32) {
	// FloatAttach counts a 3×3 grid row by row.
	const top, bottom, left, right = 0, 2, 0, 2
	switch {
	case anchor/3 == bottom && tieOff/3 == top:
		return 0, gap
	case anchor/3 == top && tieOff/3 == bottom:
		return 0, -gap
	case anchor%3 == right && tieOff%3 == left:
		return gap, 0
	case anchor%3 == left && tieOff%3 == right:
		return -gap, 0
	}
	return 0, 0
}

// AnimationTooltip returns an Animate that checks mouse position
// after a delay and activates the tooltip if the mouse is still
// inside the trigger bounds.
func animationTooltip(cfg TooltipCfg) *Animate {
	delay := cfg.Delay
	if delay == 0 {
		delay = defaultTooltipStyle.Delay
	}
	id := cfg.ID
	return &Animate{
		AnimID: "___tooltip___",
		Delay:  delay,
		Callback: func(_ *Animate, w *Window) {
			ts := &w.viewState.tooltip
			b := ts.bounds
			mx := w.viewState.mousePosX
			my := w.viewState.mousePosY
			if ts.hoverID == id &&
				mx >= b.X && my >= b.Y &&
				mx < b.X+b.Width && my < b.Y+b.Height {
				ts.id = id
				ts.popupID = ScopeID(id, "popup")
			}
		},
	}
}

func applyTooltipDefaults(cfg *TooltipCfg) {
	d := &defaultTooltipStyle
	if !cfg.Color.IsSet() {
		cfg.Color = d.Colors.Base
	}
	if !cfg.ColorBorder.IsSet() {
		cfg.ColorBorder = d.Colors.Border
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = d.Padding
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = d.TextStyle
	}
	if cfg.Delay == 0 {
		cfg.Delay = d.Delay
	}
}

// WithTooltipCfg configures a tooltip wrapper.
type WithTooltipCfg struct {
	// Card builds the content of the card, in place of Text. It runs only
	// while the card is open. The card is at most 300 wide. It closes when
	// the pointer leaves the wrapped widget, so do not put controls in it.
	// Set Text too: it stays the accessible description.
	Card func(*Window) []View
	// ID keys the hover state and the popup. Empty takes Text, so two
	// tooltips with the same text in one scope share a key. Give each an
	// ID when that can happen. With ID and Text both empty, the wrapper
	// takes a generated ID.
	ID string `gui:"auto"`
	// Text is the tooltip text, in the theme's tooltip text style. It wraps
	// at 300 wide. It is also the accessible description of the wrapper.
	Text string
	// Content is the wrapped widget. The wrapper adds no space of its
	// own.
	Content []View
	// Delay is how long the pointer rests before the tooltip shows. 0
	// takes the theme default. There is no wait while another WithTooltip
	// card is open, or for 300 ms after one closes.
	Delay time.Duration
	// Anchor and TieOff place the card. Unset is Anchor FloatBottomCenter
	// and TieOff FloatTopCenter: the card hangs below the widget, centred.
	// See TooltipCfg.
	Anchor Opt[FloatAttach]
	TieOff Opt[FloatAttach]
	// OffsetX and OffsetY move the card from its anchor. Unset keeps a gap
	// from the widget. See TooltipCfg.OffsetX.
	OffsetX Opt[float32]
	OffsetY Opt[float32]
}

// WithTooltip wraps content and shows a tooltip on hover after
// a delay. Tooltip state is managed via AmendLayout.
//
// The build is deferred to layout generation. It is load-bearing
// rather than a style choice: withTooltipBuild resolves the tip ID
// with [Window.EffID] and keys the hover state, the popup's own ID and
// the AmendLayout closure on the result, and the generation-time ID
// scope is only live while the framework descends the View tree.
// Building here would resolve against the enclosing scope, so the same
// label in two ID-bearing panels would share one hover entry. See
// issue #528.
func WithTooltip(_ *Window, cfg WithTooltipCfg) View {
	return ViewFunc(func(w *Window) View {
		return withTooltipBuild(w, cfg)
	})
}

// withTooltipBuild assembles the wrapper under the ID scope of the
// panel it sits in.
func withTooltipBuild(w *Window, cfg WithTooltipCfg) View {
	tipID := cfg.ID
	if tipID == "" {
		tipID = cfg.Text
	}
	if tipID == "" {
		// A Card with no Text. Taken open or closed, so the count of the
		// wrappers after this one does not move when a card opens.
		tipID = w.autoLeaf("tooltip")
	}
	// Scope the tooltip's identity like any other widget key, so the
	// same label used in two ID-bearing panels tracks hover separately.
	// Both the state writes and the popup's shape ID derive from this
	// one string, so they cannot disagree.
	tipID = w.EffID(tipID)

	delay := cfg.Delay
	if delay == 0 {
		delay = defaultTooltipStyle.Delay
	}

	anchor := cfg.Anchor.Get(FloatBottomCenter)
	tieOff := cfg.TieOff.Get(FloatTopCenter)

	content := make([]View, 0, len(cfg.Content)+1)
	content = append(content, cfg.Content...)

	ts := &w.viewState.tooltip
	if ts.id == tipID {
		var card []View
		if cfg.Card != nil {
			card = cfg.Card(w)
		} else {
			card = []View{Text(TextCfg{
				Text:      cfg.Text,
				TextStyle: defaultTooltipStyle.TextStyle,
				Mode:      TextModeWrap,
			})}
		}
		content = append(content, Tooltip(TooltipCfg{
			ID:      ts.popupID,
			Anchor:  Some(anchor),
			TieOff:  Some(tieOff),
			OffsetX: cfg.OffsetX,
			OffsetY: cfg.OffsetY,
			Content: card,
		}))
	}

	// The wrapper only adds a hover test: it takes no room of its own
	// around the view it wraps (#1381).
	return Column(ContainerCfg{
		A11YRole:    AccessRoleGroup,
		A11YCfg:     A11YCfg{A11YDescription: cfg.Text},
		SizeBorder:  NoBorder,
		Padding:     PaddingNone,
		Spacing:     NoSpacing,
		Content:     content,
		AmendLayout: withTooltipAmend(tipID, delay),
		// The hook tests the pointer against the wrapper's bounds, so
		// a move into them must rebuild (#973).
		pointerAmend: true,
	})
}

// withTooltipAmend returns the AmendLayout callback for a
// WithTooltip wrapper. It only records that the pointer is in the
// wrapper's box. Whether the wrapper is what the pointer is on is
// decided after the whole pass, in resolveTooltipHover: this hook runs
// inside its own layer's pipeline, before the layers above it are laid
// out, so it cannot see a dialog or a popup drawn over the wrapper
// (#1243).
func withTooltipAmend(
	tipID string, delay time.Duration,
) func(EventCtx) {
	popupID := ScopeID(tipID, "popup")
	return func(ctx EventCtx) {
		// The pointer is a window position; the shape's box is in its own
		// frame, which a view transform moves. No clip test here: layout
		// sets the clips after the AmendLayout hooks. The hit test in
		// resolveTooltipHover runs with them.
		mx, my, onView := xfWindowToLocal(ctx.Layout,
			ctx.Window.viewState.mousePosX, ctx.Window.viewState.mousePosY, false)
		// With no clip test the mapping does not refuse an inert view
		// (the turned-away face of a FlipPanel), so check it here: a
		// view that takes no pointer opens no tooltip.
		inside := onView && !layoutInert(ctx.Layout) &&
			mx >= ctx.Layout.Shape.X && my >= ctx.Layout.Shape.Y &&
			mx < ctx.Layout.Shape.X+ctx.Layout.Shape.Width &&
			my < ctx.Layout.Shape.Y+ctx.Layout.Shape.Height
		if !inside {
			return
		}
		ts := &ctx.Window.viewState.tooltip
		ts.anchors = append(ts.anchors, tooltipAnchor{
			shape:   ctx.Layout.Shape,
			tipID:   tipID,
			popupID: popupID,
			delay:   delay,
		})
	}
}

// resolveTooltipHover starts, keeps or ends the WithTooltip hover once
// every layer of the pass is placed and clipped. Of the wrappers that
// recorded the pointer in their box, the one that counts is the
// topmost widget under the pointer that has a tooltip (pointedAnchor).
// A dialog, an open dropdown or any other layer drawn over a wrapper,
// or a clip that hides that part of it, keeps its tooltip shut (#1243).
//
// Runs under w.mu from layoutArrange. A change to the shown tooltip
// asks for another layout pass, which FrameFn runs in the same frame,
// so a tooltip under a dialog that just opened goes in that frame.
func (w *Window) resolveTooltipHover(layers []Layout) {
	ts := &w.viewState.tooltip
	if len(ts.anchors) == 0 && ts.hoverID == "" {
		return
	}
	a, ok := ts.pointedAnchor(layers, w)
	clear(ts.anchors) // drop the pass's shape pointers
	ts.anchors = ts.anchors[:0]
	if ts.text != "" {
		// A RichText run holds the tooltip (view_rtf.go); it ends its
		// own hover.
		return
	}
	shown := ts.id
	switch {
	case !ok:
		if ts.id != "" {
			ts.closedAt = w.clockNow()
		}
		ts.hoverID = ""
		ts.hoverStart = time.Time{}
		ts.id = ""
		ts.popupID = ""

	case ts.hoverID != a.tipID:
		// A new hover, or the pointer went straight from one wrapper
		// to another: the old one's tooltip ends here.
		now := w.clockNow()
		ts.hoverID = a.tipID
		ts.hoverStart = now
		ts.hoverDelay = a.delay
		// Quick re-show: the user is reading tooltips, so do not ask for a
		// second wait. A card that is open now, or closed just before,
		// shows that; a hover that never opened one does not.
		if ts.id != "" ||
			(!ts.closedAt.IsZero() && now.Sub(ts.closedAt) <= tooltipReshow) {
			ts.id = a.tipID
			ts.popupID = a.popupID
			break
		}
		// The animation only asks for a layout pass when the delay ends.
		// The case below opens the card in that pass, after it has seen
		// where the pointer is. A callback that set ts.id itself would
		// open a card the pointer had already left, and the quick re-show
		// above would count that card as open.
		w.AnimationAdd(&Animate{
			AnimID:   "___tooltip___",
			Delay:    a.delay,
			Callback: func(*Animate, *Window) {},
		})

	case ts.id == "" && w.clockNow().Sub(ts.hoverStart) >= ts.hoverDelay:
		ts.id = a.tipID
		ts.popupID = a.popupID
	}
	// Compare the IDs, not shown or hidden: a switch from one card to the
	// next also needs a layout pass to draw the new one.
	if shown != ts.id {
		w.InvalidateLayout()
	}
}

// pointedAnchor returns the recorded wrapper the pointer is on: the
// first one met climbing from the topmost shape under the pointer
// through its ancestors, so the topmost widget there that has a
// tooltip wins. A nested wrapper's content is drawn over the wrapper
// around it, so on a button with a tooltip inside a card with one,
// the button's opens.
//
// At a float the climb leaves that float's layer for the tree it was
// lifted from only when nothing in the layer has an ID. Such a float
// is part of the widget it hangs from, like a ColorSwatch's color or a
// slider's track. A layer with an ID anywhere, such as a dropdown, a
// menu panel or a dialog, is drawn over the wrapper and ends the
// climb, also where the pointer is on its padding or a gap between
// its items. The wrapper's own tooltip popup has an ID but counts as
// the wrapper, for offsets or an Anchor that put it over the wrapper.
func (ts *tooltipState) pointedAnchor(layers []Layout, w *Window) (tooltipAnchor, bool) {
	if len(ts.anchors) == 0 {
		return tooltipAnchor{}, false
	}
	hit := layoutAtPoint(layers,
		w.viewState.mousePosX, w.viewState.mousePosY, w)
	// The depth cap also ends the climb on a malformed Parent cycle.
	for p, depth := hit, 0; p != nil && !overMaxDepth(depth); p, depth = p.Parent, depth+1 {
		if p.Shape == nil {
			continue
		}
		if i := ts.anchorIndex(p.Shape); i >= 0 {
			return ts.anchors[i], true
		}
		if p.Shape.Float && layerHasID(p, 0) && !ts.isAnchorPopup(p) {
			return tooltipAnchor{}, false
		}
	}
	return tooltipAnchor{}, false
}

// layerHasID reports whether l or a shape inside it has an ID, enabled
// or not. A float lifted out of l left an ID-less placeholder behind,
// so the walk stays in l's layer.
func layerHasID(l *Layout, depth int) bool {
	if overMaxDepth(depth) || l.Shape == nil {
		return false
	}
	if l.Shape.idKey() != "" {
		return true
	}
	for i := range l.Children {
		if layerHasID(&l.Children[i], depth+1) {
			return true
		}
	}
	return false
}

// anchorIndex returns the index of the recorded wrapper with shape s,
// or -1.
func (ts *tooltipState) anchorIndex(s *Shape) int {
	for i := range ts.anchors {
		if ts.anchors[i].shape == s {
			return i
		}
	}
	return -1
}

// isAnchorPopup reports whether the float layer root p is the tooltip
// popup of the recorded wrapper it was lifted from.
func (ts *tooltipState) isAnchorPopup(p *Layout) bool {
	if p.Parent == nil || p.Parent.Shape == nil {
		return false
	}
	i := ts.anchorIndex(p.Parent.Shape)
	return i >= 0 && p.Shape.idKey() == ts.anchors[i].popupID
}

package gui

// view_markdown_copy.go holds the Markdown copy button: the document's
// and each code block's.

// mdCopyButtonInset is how far the copy button sits in from the right
// edge of its container, and from the top where no text is beside it. mdCopyButtonPadX is its side
// padding around the icon.
const (
	mdCopyButtonInset float32 = 4
	mdCopyButtonPadX  float32 = 4
	mdCopyButtonPadY  float32 = 2
)

// mdCopyButtonReserve is the width the copy button covers, counted
// from the right edge it sits against, plus a gap so text does
// not touch it. The icon glyph is about as wide as its font size.
func mdCopyButtonReserve() float32 {
	return mdCopyButtonInset + 2*mdCopyButtonPadX +
		guiTheme.TextStyleIconXSmall.Size + gapTight
}

// mdCopyButtonMinHeight is the least height a container needs to hold
// its copy button. The button is not a float, so its container's box
// bounds where it can be clicked: in a shorter one (a lone rule, an empty
// source) the button was drawn below the box and ignored the pointer.
func mdCopyButtonMinHeight(w *Window) float32 {
	// The inset above, the icon line, and the button's top and bottom
	// padding.
	return mdCopyButtonInset + fontHeight(guiTheme.TextStyleIconXSmall, w) +
		2*mdCopyButtonPadY
}

// mdCopyButton builds a copy-to-clipboard button with a 2-second
// check-mark animation. It sits over the top-right corner of its
// container (see mdCopyButtonView and mdCopyButtonY). lead is the index
// of the container's child to level with: 1 for a document that opens
// with the margin row of a level-1 heading, else 0.
func mdCopyButton(
	animID string, w *Window,
	onClick func(EventCtx), lead int,
) View {
	// HasAnimation, not hasAnimationLocked: this runs in a view
	// function, which holds w.mu but not w.animMu, and the animation
	// loop writes w.animations from its own goroutine under animMu.
	copied := w.HasAnimation(animID)

	iconStyle := guiTheme.TextStyleIconXSmall
	iconStyle.Color = Gray

	var btnContent []View
	if copied {
		checkStyle := iconStyle
		checkStyle.Color = RGBA(80, 200, 80, 255)
		btnContent = []View{
			Text(TextCfg{Text: IconCheck, TextStyle: checkStyle}),
		}
	} else {
		btnContent = []View{
			Text(TextCfg{Text: IconFile, TextStyle: iconStyle}),
		}
	}

	return mdCopyButtonView{lead: lead, button: Button(ButtonCfg{
		// animID already identifies this code block uniquely (it keys
		// the check-mark animation), so it namespaces the button too.
		ID: ScopeID(animID, "copy"),
		// The button holds only an icon glyph, so it needs a name.
		A11YCfg:    A11YCfg{A11YLabel: CurrentLocale().StrCopy},
		Radius:     RadiusSmall,
		Color:      ColorTransparent,
		SizeBorder: NoBorder,
		Padding:    NewPadding(mdCopyButtonPadY, mdCopyButtonPadX, mdCopyButtonPadY, mdCopyButtonPadX), // ergonomics-audit:spacing — icon-sized corner button
		Content:    btnContent,
		OnClick:    onClick,
	})}
}

// mdCopyButtonView takes the copy button out of its container's layout
// flow without making it a float. A float gets its own window-level
// layer, so it escaped the clip of a scroll view: it was drawn and
// clickable over whatever sat above and below the viewport (#1655, the
// same defect as the color knobs of #1244). Out of flow, the button stays
// in the document's layer and is clipped, hit and stacked with it.
type mdCopyButtonView struct {
	button View
	lead   int
}

// Content implements View. The button generates its own subtree.
func (mdCopyButtonView) Content() []View { return nil }

// GenerateLayout implements View.
func (v mdCopyButtonView) GenerateLayout(w *Window) Layout {
	layout := generateViewLayout(v.button, w)
	layout.Shape.outOfFlow = true
	// Replaces the button's own hook, which mdCopyButtonAmendLayout
	// calls. ButtonCfg.AmendLayout cannot place the button: a disabled
	// button returns before it runs that hook.
	if layout.Shape.events != nil {
		// A click on a copy button must leave the caret or the selection's
		// owner as it was. Tab still reaches the button.
		layout.Shape.events.noPressFocus = true
		// Two plain funcs, so that lead costs no closure per frame.
		layout.Shape.events.AmendLayout = mdCopyButtonAmendLayout
		if v.lead == 1 {
			layout.Shape.events.AmendLayout = mdCopyButtonAmendLayoutLead1
		}
	}
	return layout
}

// mdFirstText returns the first text shape in layout, in pre-order, and
// the style its first line is set in. Icon glyphs are passed over: a task
// box's check or a blocked image's picture is not the line, and an icon
// face has no capitals to measure (probing for one loads a fallback font,
// #872).
func mdFirstText(layout *Layout, depth int) (*Shape, TextStyle, bool) {
	if overMaxDepth(depth) {
		return nil, TextStyle{}, false
	}
	s := layout.Shape
	switch {
	case s.shapeType == shapeText && s.TC != nil &&
		!textStyleOrDefault(s).glyphRole:
		return s, textStyleOrDefault(s), true
	case s.shapeType == shapeRTF && s.TC != nil && s.TC.rtf != nil &&
		s.TC.rtf.rTFRuns != nil && len(s.TC.rtf.rTFRuns.Runs) > 0:
		return s, s.TC.rtf.rTFRuns.Runs[0].Style, true
	}
	for i := range layout.Children {
		if t, style, ok := mdFirstText(&layout.Children[i], depth+1); ok {
			return t, style, true
		}
	}
	return nil, TextStyle{}, false
}

// mdCopyButtonY puts the top of the icon level with the top of the first
// line of text of the block beside it: the top of the capitals, which is
// what reads as the top of a line. A fixed inset from the container's top
// put the icon below a line of body text, and further off beside a heading
// or a padded code block. With no text there (an image, a rule, an empty
// document), the button sits mdCopyButtonInset below the top. So it does
// when the text starts more than one line below the block's top (a caption
// under a figure from RenderBlock): that is not the block's first line, and
// a button moved down there can pass the container's bottom edge.
//
// The result can be above the container by a few pixels: the button's own
// space above the icon. Only that empty space can be cut by a clip.
func mdCopyButtonY(ctx EventCtx, lead int) float32 {
	parent := ctx.Layout.Parent
	// The button is the last child: in an empty document it is the only
	// one, and there is no block to level with.
	if lead < len(parent.Children)-1 {
		block := &parent.Children[lead]
		if text, style, ok := mdFirstText(block, 0); ok {
			top := text.Y + text.PaddingTop()
			if top-block.Shape.Y <= fontHeight(style, ctx.Window) {
				return mdCopyButtonLevel(ctx, top, style)
			}
		}
	}
	return parent.Shape.Y + mdCopyButtonInset
}

// mdCopyButtonLevel returns the button's Y for a line of text in style
// whose box starts at lineTop. Without ink measurements (no measurer, or a
// backend that cannot read outlines) the button's top takes lineTop.
func mdCopyButtonLevel(
	ctx EventCtx, lineTop float32, style TextStyle,
) float32 {
	if len(ctx.Layout.Children) == 0 {
		return lineTop
	}
	icon := ctx.Layout.Children[0].Shape
	if icon.TC == nil {
		return lineTop
	}
	capTop, capOK := ctx.Window.inkTop(opticalProbe, style)
	// Always the file icon, also while the check mark shows: its ink
	// starts elsewhere, and the button would jump for those two seconds.
	style = textStyleOrDefault(icon)
	iconTop, iconOK := ctx.Window.inkTop(IconFile, style)
	if !capOK || !iconOK {
		return lineTop
	}
	// How far the file icon's ink starts below the button's top: the
	// padding, the shift buttonAmendLayout gives a glyph, then the ink's
	// own lead. Worked out, not read from the shown icon, for the same
	// reason as above.
	lead := mdCopyButtonPadY +
		ctx.Window.opticalTextOffset(style, IconFile) + iconTop
	return lineTop + capTop - lead
}

// inkTopEntry is a memoized inkTop result. ok is false for a run the
// backend cannot measure, which is not worth asking again.
type inkTopEntry struct {
	top float32
	ok  bool
}

// inkTop returns how far the ink of probe starts below the top of its
// line box. Memoized as opticalOffset is, for the same reason: a
// measurement costs a shaping pass and an outline read, and the amend pass
// runs on every frame.
func (w *Window) inkTop(probe string, style TextStyle) (float32, bool) {
	// A non-finite size must not reach the memo (see opticalOffset): a NaN
	// key never equals itself, so every pass would measure again and add
	// an entry that eviction cannot delete.
	if w == nil || style.Size <= 0 || !f32IsFinite(style.Size) {
		return 0, false
	}
	key := newOpticalKey(style, probe, false)
	cache := StateMap[opticalKey, inkTopEntry](w, nsInkTop, capOptical)
	if e, ok := cache.Get(key); ok {
		return e.top, e.ok
	}
	ink, ok := w.textInkBounds(probe, style)
	cache.Set(key, inkTopEntry{top: ink.Y, ok: ok})
	return ink.Y, ok
}

// mdCopyButtonAmendLayout runs the button's own amend pass, then puts the
// copy button at its container's right edge (the left edge in a
// right-to-left one), level with the first line (mdCopyButtonY). The
// button's pass goes first: it moves the icon inside the button.
func mdCopyButtonAmendLayout(ctx EventCtx) { mdPlaceCopyButton(ctx, 0) }

// mdCopyButtonAmendLayoutLead1 is mdCopyButtonAmendLayout for a document
// whose first child is a heading's margin row.
func mdCopyButtonAmendLayoutLead1(ctx EventCtx) { mdPlaceCopyButton(ctx, 1) }

// mdPlaceCopyButton is the body of both.
func mdPlaceCopyButton(ctx EventCtx, lead int) {
	buttonAmendLayout(ctx)
	if parent := ctx.Layout.Parent; parent != nil {
		p, s := parent.Shape, ctx.Layout.Shape
		x := p.X + p.Width - s.Width - mdCopyButtonInset
		if effectiveTextDir(p) == TextDirRTL {
			x = p.X + mdCopyButtonInset
		}
		// layoutShift moves the icon with the button.
		layoutShift(ctx.Layout, x-s.X, mdCopyButtonY(ctx, lead)-s.Y)
	}
}

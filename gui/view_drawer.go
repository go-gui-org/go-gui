package gui

import "time"

// DrawerEdge is the window edge a drawer slides in from.
type DrawerEdge uint8

// DrawerEdge constants. The zero value is the left edge. Go-Gui has no
// right-to-left layout, so Start and End do not flip.
const (
	DrawerStart DrawerEdge = iota
	DrawerEnd
	DrawerTop
	DrawerBottom
)

// drawerSlideDuration is how long a drawer takes to slide in or out. The slide
// id is fixed, so a drawer shown mid-slide replaces the running one.
const (
	drawerSlideDuration = 200 * time.Millisecond
	drawerSlideAnimID   = "___drawer_slide___"
)

// drawerPanelID is the panel's leaf ID. The scroll state is keyed by the
// effective ID: the leaf under the dialog layer root.
const drawerPanelID = "drawer_panel"

// drawerPanelScrollID is the effective ID of the panel's scroll state.
var drawerPanelScrollID = ScopeID(reservedDialogID, drawerPanelID)

// drawerDefaultSize is the panel thickness when DrawerCfg.Size is zero.
const drawerDefaultSize float32 = 360

// DrawerCfg configures Window.Drawer: a modal panel that fills one edge of the
// window, with the window dimmed behind it.
type DrawerCfg struct {
	// Content builds the body of the drawer. The drawer calls it on every
	// frame while it shows, so content that reads window state
	// (State[T](w)) stays current.
	Content func(*Window) View
	// OnDismiss runs when the drawer starts to close, with the reason:
	// DismissEscape for the Escape key, DismissOutside for a click on the
	// dimmed window. The drawer is still sliding out at that moment, so an
	// app that opens another dialog from here replaces it at once. A drawer
	// that the app closes with DialogDismiss does not call it, and goes at
	// once, with no slide.
	OnDismiss func(DismissReason, *Window)

	Title string

	// CurtainColor dims the window behind the drawer. Unset takes the theme
	// backdrop color.
	CurtainColor Color

	// Size is the thickness of the panel: its width for DrawerStart and
	// DrawerEnd, its height for DrawerTop and DrawerBottom. Zero takes a
	// default of 360. It never exceeds the window.
	Size float32 // ergonomics-audit:opt-plain — zero takes the default size

	// Edge picks the side the panel sits on. The zero value is DrawerStart.
	Edge DrawerEdge

	// ClickOutsideDisabled stops a click on the dimmed window from closing
	// the drawer. Escape still closes it.
	ClickOutsideDisabled bool
	// EscapeDisabled stops the Escape key from closing the drawer.
	EscapeDisabled bool
}

// Drawer shows a modal drawer: the dialog slot, so the one-dialog rule,
// Escape, focus trap and focus return are the dialog's own. A later Dialog,
// Alert or Drawer replaces it.
func (w *Window) Drawer(cfg DrawerCfg) {
	curtain := cfg.CurtainColor
	if !curtain.IsSet() {
		curtain = w.Theme().commandPaletteStyle.backdropColor
	}
	onDismiss := cfg.OnDismiss
	dc := DialogCfg{
		DialogType:     DialogDrawer,
		Title:          cfg.Title,
		CustomView:     cfg.Content,
		CurtainColor:   curtain,
		EscapeDisabled: cfg.EscapeDisabled,
		drawerEdge:     cfg.Edge,
		drawerSize:     cfg.Size,
	}
	// The panel starts off its edge and slides in. A user who asks the system
	// for less motion gets the drawer at rest at once.
	// Every drawer gets a number, with or without the slide, so a later call
	// can tell whether this one still holds the slot.
	w.drawerSeq++
	dc.drawerSeq = w.drawerSeq
	if w.PrefersReducedMotion() {
		dc.drawerStill = true
	} else {
		dc.drawerHidden = 1
	}
	if onDismiss != nil {
		dc.OnCancelNo = func(dw *Window) { onDismiss(DismissEscape, dw) }
	}
	// A nil onCurtain with clicks enabled still closes the drawer.
	if !cfg.ClickOutsideDisabled {
		dc.curtainDismiss = true
		if onDismiss != nil {
			dc.onCurtain = func(dw *Window) { onDismiss(DismissOutside, dw) }
		}
	}
	w.Dialog(dc)
	// Dialog reports a replaced file browser last, and its callback may open
	// another drawer. That drawer then holds the slot and has its own slide:
	// this call must not reset its scroll or replace its tween.
	if w.dialogCfg.DialogType != DialogDrawer || w.dialogCfg.drawerSeq != dc.drawerSeq {
		return
	}
	// The panel keeps one scroll ID for every drawer, so a new drawer would
	// open at the offset the last one was left at. A wheel ease the last
	// drawer left running would write the old offset back, so stop it first.
	scrollSmoothCancel(w, drawerPanelScrollID, scrollAxisY)
	w.scrollY().Set(drawerPanelScrollID, 0)
	if dc.drawerHidden > 0 {
		w.drawerSlide(dc.drawerSeq, 1, 0, EaseOutCubic, nil)
	}
}

// drawerSlide moves the open drawer numbered seq from one hidden fraction to
// another. The panel is laid out at rest on every frame and only its boxes
// move (see drawerView), so the content never reflows while it slides. done
// runs once the slide ends, if the drawer still holds the dialog slot.
func (w *Window) drawerSlide(
	seq uint64, from, to float32, ease EasingFn, done func(*Window),
) {
	own := func(w *Window) bool {
		return w.dialogCfg.DialogType == DialogDrawer && w.dialogCfg.drawerSeq == seq
	}
	w.AnimationAdd(&TweenAnimation{
		AnimID:   drawerSlideAnimID,
		Duration: drawerSlideDuration,
		Easing:   ease,
		From:     from,
		To:       to,
		OnValue: func(v float32, w *Window) {
			if own(w) {
				w.dialogCfg.drawerHidden = v
			}
		},
		OnDone: func(w *Window) {
			if done != nil && own(w) {
				done(w)
			}
		},
	})
}

// dialogClose is how a user's Escape or click closes the dialog. A drawer
// slides out and then goes; every other dialog goes at once. It reports
// whether this call started the close, so a second Escape or click while the
// drawer slides does not run the dismiss callback twice.
func (w *Window) dialogClose() bool {
	dc := &w.dialogCfg
	if dc.DialogType != DialogDrawer || dc.drawerStill || dc.drawerSeq == 0 {
		w.DialogDismiss()
		return true
	}
	if dc.drawerClosing {
		return false
	}
	dc.drawerClosing = true
	w.drawerSlide(dc.drawerSeq, dc.drawerHidden, 1, EaseInCubic, func(w *Window) {
		w.DialogDismiss()
	})
	return true
}

// drawerView builds the drawer layer. The layer is the curtain: a float that
// covers the window and takes the clicks outside the panel. The panel is an
// in-flow child of it, pushed to one edge by the curtain's alignment. Keeping
// the panel in the layer's own subtree means the dialog's focus walk, its
// first-tab-stop fallback and key bubbling (a widget sees Escape before the
// dialog does) all work as they do for any dialog.
func drawerView(cfg DialogCfg) View {
	return ViewFunc(func(w *Window) View {
		ww, wh := w.WindowSize()
		fw, fh := float32(ww), float32(wh)
		dn := &defaultDialogStyle

		size := cfg.drawerSize
		if size <= 0 || !f32IsFinite(size) {
			size = drawerDefaultSize
		}
		sizing := FixedFixed
		width, height := size, fh
		if cfg.drawerEdge == DrawerTop || cfg.drawerEdge == DrawerBottom {
			width, height = fw, size
		}
		// The panel never exceeds the window.
		width = min(width, fw)
		height = min(height, fh)

		var content []View
		if cfg.Title != "" {
			content = append(content, Text(TextCfg{
				Text:      cfg.Title,
				TextStyle: cfg.TitleTextStyle,
			}))
		}
		if cfg.CustomView != nil {
			content = append(content, ViewFunc(cfg.CustomView))
		}

		panel := Column(ContainerCfg{
			// Tall content scrolls inside the panel and never spills past it.
			// The scroll needs an ID; the dialog layer root scopes it.
			ID:          drawerPanelID,
			Scrollable:  true,
			Clip:        true,
			Color:       cfg.Color,
			ColorBorder: cfg.ColorBorder,
			SizeBorder:  BorderPx(cfg.SizeBorder.Or(dn.SizeBorder)),
			// Square corners: the panel sits flush on the window edge.
			Radius:     NoRadius,
			BlurRadius: dn.BlurRadius,
			Shadow:     dn.Shadow,
			Padding:    cfg.Padding,
			Sizing:     sizing,
			Width:      width,
			Height:     height,
			Spacing:    SpacingMedium,
			Content:    content,
			// The slide moves the finished panel; it never resizes it. The
			// boxes are shifted after layout, so the text inside keeps the
			// line breaks it has at rest.
			AmendLayout: drawerSlideAmend(cfg, drawerShadowReach(dn.Shadow)),
			// Absorb the click so it never reaches the curtain, which
			// would close the drawer the user is clicking into. Nothing is
			// consumed for you, so the consume has to be said.
			OnClick: func(ctx EventCtx) { ctx.Consume() },
		})

		onCurtain := cfg.onCurtain
		dismiss := cfg.curtainDismiss
		root := Row
		hAlign, vAlign := HAlignStart, VAlignTop
		switch cfg.drawerEdge {
		case DrawerEnd:
			hAlign = HAlignEnd
		case DrawerTop:
			root = Column
		case DrawerBottom:
			root = Column
			vAlign = VAlignBottom
		}
		return root(ContainerCfg{
			ID:      reservedDialogID,
			HAlign:  hAlign,
			VAlign:  vAlign,
			Spacing: NoSpacing,
			// The curtain fades in and out with the slide.
			Color:            cfg.CurtainColor.WithOpacity(1 - cfg.drawerHidden),
			Radius:           NoRadius,
			Float:            true,
			FloatAnchor:      FloatTopLeft,
			FloatTieOff:      FloatTopLeft,
			floatWindowFixed: true,
			Sizing:           FixedFixed,
			Width:            fw,
			Height:           fh,
			Padding:          NoPadding,
			SizeBorder:       NoBorder,
			OnKeyDown:        dialogKeyDown(cfg),
			A11YRole:         AccessRoleDialog,
			A11YState:        AccessStateModal,
			AmendLayout: func(ctx EventCtx) {
				if ctx.Window == nil {
					return
				}
				bw, bh := ctx.Window.WindowSize()
				sh := ctx.Layout.Shape
				sh.X, sh.Y = 0, 0
				sh.Width, sh.Height = float32(bw), float32(bh)
			},
			OnClick: func(ctx EventCtx) {
				// The drawer is modal: a click here never reaches the app.
				ctx.Consume()
				if !dismiss {
					return
				}
				// The press closes the drawer, so its release must not reach the
				// app shape now under the pointer (a splitter, a canvas).
				// Here and not only in DialogDismiss: a sliding drawer
				// is dismissed later, with no press to drop.
				ctx.Window.dropDismissPress()
				// A drawer already sliding out has been told once: no second callback.
				if ctx.Window.dialogClose() && onCurtain != nil {
					onCurtain(ctx.Window)
				}
			},
			Content: []View{panel},
		})
	})
}

// drawerShadowReach is how far the panel's shadow reaches past its box: the
// blur, the spread and the offset. A nil shadow reaches nowhere.
func drawerShadowReach(sh *BoxShadow) float32 {
	if sh == nil {
		return 0
	}
	off := f32Max(f32Abs(sh.OffsetX), f32Abs(sh.OffsetY))
	return f32Max(0, sh.BlurRadius) + f32Max(0, sh.Spread) + off
}

// drawerSlideAmend shifts the panel and everything in it toward its edge by
// the hidden fraction of its extent. The extent is the panel plus the reach of
// its shadow, so a hidden panel leaves no shadow at the window edge.
func drawerSlideAmend(cfg DialogCfg, reach float32) func(EventCtx) {
	hidden := cfg.drawerHidden
	edge := cfg.drawerEdge
	return func(ctx EventCtx) {
		if hidden <= 0 {
			return
		}
		sh := ctx.Layout.Shape
		var dx, dy float32
		switch edge {
		case DrawerStart:
			dx = -(sh.Width + reach)
		case DrawerEnd:
			dx = sh.Width + reach
		case DrawerTop:
			dy = -(sh.Height + reach)
		case DrawerBottom:
			dy = sh.Height + reach
		}
		shiftLayoutXY(ctx.Layout, dx*hidden, dy*hidden, 0)
	}
}

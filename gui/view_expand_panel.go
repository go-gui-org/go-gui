package gui

// ExpandPanelCfg configures an expand panel. It consists of a
// header (always visible) and content (visible when expanded).
type ExpandPanelCfg struct {
	// Head is the header view, always visible. A click anywhere on the
	// header row toggles the panel.
	Head View
	// Content is the body. It is built every frame, but drawn and laid
	// out only while Open is set.
	Content View
	// OnToggle runs on a click on the header, and on Space or Enter when
	// the header has focus. The panel does not flip itself: change the
	// state behind Open here. Without OnToggle the header does nothing
	// when clicked. The callback consumes the event.
	OnToggle func(EventCtx)
	ID       string `gui:"auto"`

	// Accessibility
	A11YCfg
	// Padding is the outer frame between the border and the header
	// and body. Unset takes the theme default.
	Padding Padding
	// PaddingHeader insets the head view and the disclosure arrow
	// inside the header row, so the hover and press tint has room
	// around them. Unset takes the theme default (#1494).
	// exportaudit:keep — caller-facing config (issue #1494)
	PaddingHeader Padding
	// PaddingContent insets the body below the header. Unset takes
	// the theme default (#1494).
	// exportaudit:keep — caller-facing config (issue #1494)
	PaddingContent Padding
	// SizeBorder and Radius style the frame around header and body. Unset
	// takes the theme default.
	SizeBorder Border
	Radius     Radius
	// MinWidth to MaxHeight bound the panel's size.
	MinWidth  float32
	MaxWidth  float32
	MinHeight float32
	MaxHeight float32

	// Color is the panel's resting fill. See Colors.
	Color Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors ColorSet
	// Sizing is the size mode. Unset is FillFit: full width, height from
	// the content.
	Sizing Sizing
	// Open shows the body. The app owns it.
	Open bool
	// FocusDisabled opts the header row out of the tab order and
	// its focus ring. Use it for decorative or demo panels where
	// keyboard toggling is not wanted.
	FocusDisabled bool

	// Sound overrides the theme's toggle cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role,
	// which is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses the header's sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
	// DisclosureOpen and DisclosureClosed replace the triangle at the
	// header's trailing edge. The zero value keeps the triangle. A set
	// icon draws in the theme icon family at body size and color unless
	// it names its own; Size, Color or Family alone restyle the
	// IconDropUp / IconDropDown glyph (#1476).
	DisclosureOpen   IconCfg
	DisclosureClosed IconCfg
}

// ExpandPanel creates an expandable panel view.
func ExpandPanel(cfg ExpandPanelCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go. Also with FocusDisabled: the header ID is scoped by
	// this one, so every ID-less panel would claim "head". The header
	// ID is built from the effective ID, not the leaf: an auto leaf
	// opens no scope, and "~expandpanel0:head" holds IDSep, so it would
	// resolve as absolute and collide across panels. The explicit-ID
	// path defers for the same reason: the leaf-built absolute would
	// ignore the enclosing scope.
	return deferCfg(cfg, func(vw *Window, c ExpandPanelCfg) View {
		if c.ID == "" {
			c.ID = vw.autoLeaf("expandpanel")
		}
		return expandPanel(c, ScopeID(vw.EffID(c.ID), "head"))
	})
}

// expandPanelArrow is the header's disclosure icon: the shared
// triangle, or the custom icon for the panel's state.
func expandPanelArrow(cfg *ExpandPanelCfg) View {
	custom, glyph := cfg.DisclosureClosed, IconDropDown
	if cfg.Open {
		custom, glyph = cfg.DisclosureOpen, IconDropUp
	}
	if custom.isZero() {
		return disclosureArrow(cfg.Open, guiTheme.TextStyleBody)
	}
	return iconSlot(custom.orGlyph(glyph),
		textIconStyle(guiTheme.TextStyleBody), 0)
}

// expandPanel builds the panel. headID is the header row's ID.
func expandPanel(cfg ExpandPanelCfg, headID string) View {
	applyExpandPanelDefaults(&cfg)
	sizeBorder := cfg.SizeBorder.Or(guiTheme.expandPanelStyle.SizeBorder)
	radius := cfg.Radius.Or(guiTheme.expandPanelStyle.Radius)

	// A header that cannot take focus never draws a focus ring, so
	// skip the amend closure rather than install a dead one.
	headFocusable := !cfg.FocusDisabled
	colors := cfg.Colors
	// The header is a transparent row over the panel body: at rest
	// the panel shows through, and hover/press tint only the header.
	// Its set leaves Base and Border unset rather than taking the
	// panel's, which is exactly what the header row carries out of
	// generation, so pick's resting answer paints nothing. Used
	// directly — no resolve(), which would back Hover and Click from
	// Base and wipe them.
	headerColors := ColorSet{
		Hover:       colors.Hover,
		Click:       colors.Click,
		BorderFocus: colors.BorderFocus,
	}
	// Captured at generation; see focusRingAmend.
	ring := guiTheme.focusRing
	var headAmend func(EventCtx)
	if headFocusable {
		headAmend = func(ctx EventCtx) {
			// Same guards focusRingAmend carries: a hand-built
			// Layout in a test reaches the amend pass with no
			// Window and no Shape.
			if ctx.Layout == nil || ctx.Window == nil {
				return
			}
			shape := ctx.Layout.Shape
			if shape == nil {
				return
			}
			// Amend sees focus and a held Space but no pointer, so
			// hovered stays false. Space toggles the panel
			// (ClickOnSpace), so a held Space is the press this pass
			// can see, the way it is for Button; the hover pass
			// re-picks with the pointer state.
			// ANDed with !Disabled, like Input's amend: a disabled
			// header that still holds focus must not draw the ring.
			// focusRingAmend, which this replaced, returned early on
			// a disabled shape for the same reason.
			key := shape.idKey()
			focused := !shape.Disabled && ctx.Window.focusCue(key)
			shape.Color, shape.ColorBorder = headerColors.pick(stateFlags{
				disabled: shape.Disabled,
				pressed:  ctx.Window.isKeyPressed(key),
				focused:  focused,
			})
			if focused {
				applyFocusRingShadow(shape, ctx.Window, ring)
			}
		}
	}

	onToggle := cfg.OnToggle

	a11yState := AccessState(0)
	if cfg.Open {
		a11yState = AccessStateExpanded
	}

	// The cue names what the click will do: an open panel is about to
	// close (issue #467).
	themeCue := guiTheme.Sounds.ToggleOn
	if cfg.Open {
		themeCue = guiTheme.Sounds.ToggleOff
	}
	soundCue := resolveSoundCue(themeCue, cfg.Sound, cfg.SoundDisabled)

	// The header row joins the tab order: Space/Enter toggle the
	// panel (issue #345). The body's own focusables sit after it in
	// tab order because the header row precedes them in the Column.

	return Column(ContainerCfg{
		ID:          cfg.ID,
		A11YRole:    AccessRoleDisclosure,
		A11YState:   a11yState,
		A11YCfg:     cfg.A11YCfg,
		Color:       colors.Base,
		ColorBorder: colors.Border,
		SizeBorder:  BorderPx(sizeBorder),
		Padding:     cfg.Padding,
		Radius:      RadiusPx(radius),
		Sizing:      cfg.Sizing,
		MinWidth:    cfg.MinWidth,
		MaxWidth:    cfg.MaxWidth,
		MinHeight:   cfg.MinHeight,
		MaxHeight:   cfg.MaxHeight,
		Spacing:     NoSpacing,
		Content: []View{
			Row(ContainerCfg{
				ID:           headID,
				Padding:      cfg.PaddingHeader,
				Sizing:       FillFit,
				VAlign:       VAlignMiddle,
				Focusable:    headFocusable,
				ClickOnSpace: true,
				ClickOnEnter: true,
				Sound:        soundCue,
				AmendLayout:  headAmend,
				Content: []View{
					cfg.Head,
					// Flexible gap: it absorbs the surplus width, so
					// the disclosure arrow sits at the header's
					// trailing edge instead of hugging the head view.
					Row(ContainerCfg{
						Sizing:     FillFit,
						Padding:    NoPadding,
						SizeBorder: NoBorder, // structural wrapper
					}),
					// The header's own right inset spaces the arrow
					// from the tint edge, matching the head view's left
					// inset (#1494).
					Row(ContainerCfg{
						Padding:    NoPadding,
						SizeBorder: NoBorder, // structural wrapper
						Content: []View{
							expandPanelArrow(&cfg),
						},
					}),
				},
				OnClick: func(ctx EventCtx) {
					if onToggle != nil {
						onToggle(ctx)
						ctx.Consume()
					}
				},
				OnHover: func(ctx EventCtx) {
					ctx.Window.SetMouseCursorPointingHand()
					// This pass sees everything the amend pass saw plus
					// the pointer, so it re-picks both channels outright.
					// Either press counts: a mouse press begun here, a
					// held Space from the amend pass's half of the state.
					ctx.Layout.Shape.Color, ctx.Layout.Shape.ColorBorder =
						headerColors.pick(stateFlags{
							disabled: ctx.Layout.Shape.Disabled,
							pressed:  ctx.Window.IsPressed(ctx.Layout.Shape.idKey()),
							focused: ctx.Window.focusCue(
								ctx.Layout.Shape.idKey()),
							hovered: true,
						})
					ctx.Consume()
				},
			}),
			Column(ContainerCfg{
				Invisible: !cfg.Open,
				Padding:   cfg.PaddingContent,
				Sizing:    FillFit,
				Spacing:   NoSpacing,
				Content: []View{
					cfg.Content,
				},
			}),
		},
	})
}

// applyExpandPanelDefaults fills zero-value color fields from the theme.
func applyExpandPanelDefaults(cfg *ExpandPanelCfg) {
	d := &defaultExpandPanelStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.Padding.IsSet() {
		cfg.Padding = d.Padding
	}
	cfg.PaddingHeader = cfg.PaddingHeader.Or(d.paddingHeader)
	cfg.PaddingContent = cfg.PaddingContent.Or(d.paddingContent)
	// A disclosure panel is a full-width block whose height follows
	// its body. Left at the zero Sizing (FitFit) it widens to its
	// longest unwrapped line — and since a container does not clip,
	// it paints through its own border and off the window.
	cfg.Sizing = cfg.Sizing.Or(FillFit)
}

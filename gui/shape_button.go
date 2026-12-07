package gui

import "time"

// shapeButtonColors holds per-button color state read by
// package-level button event handlers, avoiding per-frame
// closure allocations.
type shapeButtonColors struct {
	OnHover func(EventCtx)
	OnAmend func(EventCtx)
	// colors is the button's whole resolved set, not just the states
	// that override the resting pair. ColorSet.pick assigns both
	// channels on every call, so it needs Base and Border too — the
	// resting pair used to live only on the Shape, which worked while
	// each state was applied conditionally (#690).
	colors ColorSet
	// focusRing is the theme's focus-ring shadow, captured at
	// generation because buttonAmendLayout is a plain func with no
	// closure to read guiTheme from at the right time.
	focusRing *BoxShadow
	// outline is the ring inside a focused button (#1430), captured at
	// generation like focusRing.
	outline focusOutline
	// labelColor is a filled variant's ColorTextOnAccent, captured at
	// generation for the same reason focusRing is; the amend pass
	// recolors defaulted-color label shapes with it. Unset means no
	// recolor.
	labelColor Color
	// opticalDigits centres the button's label on the face's figure
	// band instead of its cap band, for a button whose label is digits
	// by construction — a date picker's day cell. Set from the
	// unexported ButtonCfg.opticalDigitLabel; see buttonAmendLayout.
	opticalDigits bool
	// selected makes pick start from colors.Selected (#741). Set from
	// the unexported ButtonCfg.selected.
	selected bool
	// loading is ButtonCfg.Loading (#1264). The amend pass hides the
	// content layer, and both passes keep painting focus and hover
	// although Button dropped the OnClick.
	loading bool
	// holdDuration, holdAction and holdSound are ButtonCfg.HoldDuration,
	// the caller's OnClick and the click cue. Zero holdDuration means the
	// button is not a hold button. The handlers that run the hold are
	// plain funcs (view_button_hold.go) and read these off the shape.
	holdDuration time.Duration
	holdAction   func(EventCtx)
	holdSound    SoundCue
}

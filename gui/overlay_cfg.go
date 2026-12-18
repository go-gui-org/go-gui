package gui

// Placement says where an anchored overlay sits against its anchor. The
// first word is the side of the anchor the overlay opens on. The second
// is how it lines up along that side: Start is the leading edge, End the
// trailing edge, Center the middle. The zero value is PlacementBottomStart,
// the usual dropdown. An overlay that would cross the window edge flips
// to the other side (FloatAutoFlip).
type Placement uint8

// Placement constants.
const (
	PlacementBottomStart Placement = iota
	PlacementBottomCenter
	PlacementBottomEnd
	PlacementTopStart
	PlacementTopCenter
	PlacementTopEnd
	PlacementRightStart
	PlacementRightCenter
	PlacementRightEnd
	PlacementLeftStart
	PlacementLeftCenter
	PlacementLeftEnd
)

// floatPair returns the float anchor (the point on the anchor) and the
// tie-off (the point on the overlay that sits there) for p. An unknown
// value takes the zero placement.
func (p Placement) floatPair() (anchor, tieOff FloatAttach) {
	switch p {
	case PlacementBottomCenter:
		return FloatBottomCenter, FloatTopCenter
	case PlacementBottomEnd:
		return FloatBottomRight, FloatTopRight
	case PlacementTopStart:
		return FloatTopLeft, FloatBottomLeft
	case PlacementTopCenter:
		return FloatTopCenter, FloatBottomCenter
	case PlacementTopEnd:
		return FloatTopRight, FloatBottomRight
	case PlacementRightStart:
		return FloatTopRight, FloatTopLeft
	case PlacementRightCenter:
		return FloatMiddleRight, FloatMiddleLeft
	case PlacementRightEnd:
		return FloatBottomRight, FloatBottomLeft
	case PlacementLeftStart:
		return FloatTopLeft, FloatTopRight
	case PlacementLeftCenter:
		return FloatMiddleLeft, FloatMiddleRight
	case PlacementLeftEnd:
		return FloatBottomLeft, FloatBottomRight
	default:
		return FloatBottomLeft, FloatTopLeft
	}
}

// DismissReason tells OnDismiss why an overlay closed itself.
type DismissReason uint8

// DismissReason constants.
const (
	// DismissEscape: the user pressed Escape while focus was inside the
	// overlay.
	DismissEscape DismissReason = iota
	// DismissOutside: focus left the overlay. A press outside it, Tab
	// past its last control, or code that moved focus all cause this.
	DismissOutside
	// DismissSelect: the user chose an item of a menu overlay. It follows
	// the item's own Action and the widget's Action.
	DismissSelect
)

// OverlayCfg is the shared shape of an overlay that opens next to an
// anchor. A widget Cfg embeds it, so reads stay flat (cfg.Placement).
// The zero value is a usable overlay.
type OverlayCfg struct {
	// Placement is the side and alignment against the anchor. Zero is
	// PlacementBottomStart.
	Placement Placement
	// OffsetX and OffsetY shift the overlay from its placement, in
	// pixels. Positive values move it right and down.
	OffsetX float32
	OffsetY float32
	// EscapeDisabled stops Escape from closing the overlay. The key then
	// goes on to whatever else handles it.
	EscapeDisabled bool
	// OutsideDisabled stops the overlay from closing when focus leaves
	// it. The overlay then closes only by Escape, by its own trigger, or
	// by the XDismiss call of the widget.
	OutsideDisabled bool
	// OnDismiss runs after the overlay closed itself, with the reason.
	// It does not run when the app closes the overlay by a Dismiss call
	// or by the trigger. The *Window is safe to use: the callback runs
	// outside the frame lock.
	OnDismiss func(DismissReason, *Window)
	// FloatZIndex orders the open overlay against other floats.
	FloatZIndex int
}

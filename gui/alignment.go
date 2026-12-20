package gui

// Axis defines if a Layout arranges children horizontally,
// vertically, or not at all.
// exportaudit:keep — lowercase axis is pervasive as a local (layout code)
type Axis uint8

// Axis constants.
const (
	axisNone        Axis = iota
	axisTopToBottom      // vertical
	axisLeftToRight      // horizontal
	// axisStack lays every child over the others at the content origin
	// (Stack). Sizing treats both axes as a cross axis: a Fit size is the
	// largest child, and a Fill child takes the content box.
	axisStack
	// axisGrid places each child in a cell of rows and columns (Grid,
	// UniformGrid). Track sizes come from layout_grid.go.
	axisGrid
)

// HorizontalAlign specifies horizontal alignment.
type HorizontalAlign uint8

// HorizontalAlign constants.
const (
	HAlignStart HorizontalAlign = iota // culture-dependent
	HAlignEnd                          // culture-dependent
	HAlignCenter
	HAlignLeft  // always left
	HAlignRight // always right
)

// VerticalAlign specifies vertical alignment.
type VerticalAlign uint8

// VerticalAlign constants.
const (
	VAlignTop VerticalAlign = iota
	VAlignMiddle
	VAlignBottom
)

// TextAlignment specifies horizontal text alignment.
type TextAlignment uint8

// TextAlignment constants.
const (
	TextAlignLeft TextAlignment = iota
	TextAlignCenter
	TextAlignRight
)

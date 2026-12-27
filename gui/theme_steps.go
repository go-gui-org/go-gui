package gui

import (
	"cmp"
	"math"
)

// How the steps of a theme size follow from its base value.
//
// A theme states one value per size: ThemeCfg.Padding, Radius, Spacing
// and TextStyleDef.Size. That value is the medium step. The other steps
// are always calculated from it, so there is one place to change a
// size. A theme that wants other proportions states them here.

// Steps are the factors of the small and the large step: the base times
// the factor, rounded to a whole pixel. A base of 0 makes all steps 0.
//
// exportaudit:keep — type of ThemeCfg.PaddingSteps and RadiusSteps.
type Steps struct {
	Small, Large float32
}

// SpacingSteps are the factors of the gap steps, like Steps.
//
// exportaudit:keep — type of ThemeCfg.SpacingSteps.
type SpacingSteps struct {
	Tight, Small, Large float32
}

// TextSteps are added to the body size; they are not factors. Whole
// numbers keep the sizes on whole pixels, where text is sharpest.
//
// exportaudit:keep — type of ThemeCfg.TextSteps.
type TextSteps struct {
	Tiny, XSmall, Small, Large, XLarge float32
}

// The default steps: with the default bases they give the built-in
// sizes, 6/14/22 for padding, 4/6/12 for corners, 2/6/14/28 for gaps
// and 10/11/12/14/17/22 for text.
var (
	paddingStepsDef = Steps{
		Small: float32(PadSmall) / PadMedium, Large: float32(PadLarge) / PadMedium}
	radiusStepsDef = Steps{
		Small: radiusSmall / radiusMedium, Large: radiusLarge / radiusMedium}
	spacingStepsDef = SpacingSteps{
		Tight: gapTight / gapMedium, Small: gapSmall / gapMedium, Large: gapLarge / gapMedium}
	textStepsDef = TextSteps{
		Tiny: sizeTextTiny - sizeTextMedium, XSmall: sizeTextXSmall - sizeTextMedium,
		Small: sizeTextSmall - sizeTextMedium, Large: sizeTextLarge - sizeTextMedium,
		XLarge: sizeTextXLarge - sizeTextMedium}
)

// stepOf is one step: base times factor on a whole pixel. A NaN,
// infinite or negative result is 0.
func stepOf(base, factor float32) float32 {
	return shapeLength(float32(math.Round(float64(base * factor))))
}

// fillSteps states the default steps where a theme states none. Theme.Cfg
// then holds the real factors, and WithChanges can change one of them
// without setting the others to 0.
func (c *ThemeCfg) fillSteps() {
	c.PaddingSteps = cmp.Or(c.PaddingSteps, paddingStepsDef)
	c.RadiusSteps = cmp.Or(c.RadiusSteps, radiusStepsDef)
	c.SpacingSteps = cmp.Or(c.SpacingSteps, spacingStepsDef)
	c.TextSteps = cmp.Or(c.TextSteps, textStepsDef)
}

func (c *ThemeCfg) paddingSteps() (small, large Padding) {
	s := c.PaddingSteps
	step := func(f float32) Padding {
		return NewPadding(stepOf(c.Padding.Top, f), stepOf(c.Padding.Right, f),
			stepOf(c.Padding.Bottom, f), stepOf(c.Padding.Left, f))
	}
	return step(s.Small), step(s.Large)
}

func (c *ThemeCfg) radiusSteps() (small, large float32) {
	return stepOf(c.Radius, c.RadiusSteps.Small), stepOf(c.Radius, c.RadiusSteps.Large)
}

func (c *ThemeCfg) spacingSteps() (tight, small, large float32) {
	s := c.SpacingSteps
	return stepOf(c.Spacing, s.Tight), stepOf(c.Spacing, s.Small), stepOf(c.Spacing, s.Large)
}

// textSizeLadder holds the six text sizes of a theme.
type textSizeLadder struct {
	tiny, xSmall, small, medium, large, xLarge float32
}

// textLadder calculates the text sizes from the body size. None goes
// below sizeTextFloor. An unset body size takes the built-in one.
func (c *ThemeCfg) textLadder() textSizeLadder {
	body := c.TextStyleDef.Size
	if body <= 0 { // unset, not "0px text"
		body = sizeTextMedium
	}
	s := c.TextSteps
	size := func(step float32) float32 { return max(body+step, sizeTextFloor) }
	return textSizeLadder{
		tiny: size(s.Tiny), xSmall: size(s.XSmall), small: size(s.Small),
		medium: size(0), large: size(s.Large), xLarge: size(s.XLarge),
	}
}

package main

import (
	"fmt"
	"math"

	"github.com/go-gui-org/go-gui/gui"
)

// oldStepsJSON is how a theme file stated its steps before padding_steps
// and radius_steps: as sizes, not as factors. nil is "not in the file".
type oldStepsJSON struct {
	RadiusSmall   *float32     `json:"radius_small"`
	RadiusMedium  *float32     `json:"radius_medium"`
	RadiusLarge   *float32     `json:"radius_large"`
	PaddingSmall  *paddingJSON `json:"padding_small"`
	PaddingMedium *paddingJSON `json:"padding_medium"`
	PaddingLarge  *paddingJSON `json:"padding_large"`
}

// migrate turns the old sizes into factors, so an old file keeps its look.
//
// A theme now calculates its steps from one base with one factor each, so
// some old files cannot keep every size: a medium step that differs from
// the base, sides with different proportions, or a step above a base of 0.
// migrate returns a line for each size that changed by more than the
// rounding to whole pixels.
func (old oldStepsJSON) migrate(cfg *gui.ThemeCfg) (changed []string) {
	// A step that the file leaves out keeps the built-in proportion.
	builtin := gui.ThemeDark.Cfg
	radius := cfg.RadiusSteps == (gui.Steps{})
	if radius {
		cfg.RadiusSteps = builtin.RadiusSteps
		setFactor(&cfg.RadiusSteps.Small, old.RadiusSmall, cfg.Radius)
		setFactor(&cfg.RadiusSteps.Large, old.RadiusLarge, cfg.Radius)
	}
	padding := cfg.PaddingSteps == (gui.Steps{})
	if padding {
		cfg.PaddingSteps = builtin.PaddingSteps
		side, base := widestSide(cfg.Padding)
		if old.PaddingSmall != nil {
			setFactor(&cfg.PaddingSteps.Small, &old.PaddingSmall.sides()[side], base)
		}
		if old.PaddingLarge != nil {
			setFactor(&cfg.PaddingSteps.Large, &old.PaddingLarge.sides()[side], base)
		}
	}

	th := gui.ThemeMaker(*cfg)
	if radius {
		changed = appendChanged(changed, "radius_small", old.RadiusSmall, th.RadiusSmall)
		changed = appendChanged(changed, "radius_medium", old.RadiusMedium, th.RadiusMedium)
		changed = appendChanged(changed, "radius_large", old.RadiusLarge, th.RadiusLarge)
	}
	if padding {
		changed = appendChangedPadding(changed, "padding_small", old.PaddingSmall, th.PaddingSmall)
		changed = appendChangedPadding(changed, "padding_medium", old.PaddingMedium, th.PaddingMedium)
		changed = appendChangedPadding(changed, "padding_large", old.PaddingLarge, th.PaddingLarge)
	}
	return changed
}

// setFactor sets factor so that base times it gives size.
func setFactor(factor, size *float32, base float32) {
	if size != nil && base > 0 {
		*factor = *size / base
	}
}

// widestSide returns the largest side of p and its index in sides. The
// factor taken from it has the smallest rounding error.
func widestSide(p gui.Padding) (side int, size float32) {
	for i, v := range paddingJSONFromPadding(p).sides() {
		if v > size {
			side, size = i, v
		}
	}
	return side, size
}

// sides returns top, right, bottom and left.
func (p paddingJSON) sides() []float32 {
	return []float32{p.Top, p.Right, p.Bottom, p.Left}
}

// sizeChanged reports whether is differs from was by more than a step's
// rounding to a whole pixel.
func sizeChanged(was, is float32) bool {
	return math.Abs(float64(was-is)) > 0.501
}

func appendChanged(changed []string, name string, was *float32, is float32) []string {
	if was == nil || !sizeChanged(*was, is) {
		return changed
	}
	return append(changed, fmt.Sprintf("%s: %g is now %g", name, *was, is))
}

func appendChangedPadding(
	changed []string, name string, was *paddingJSON, is gui.Padding,
) []string {
	if was == nil {
		return changed
	}
	now := paddingJSONFromPadding(is).sides()
	for i, v := range was.sides() {
		if sizeChanged(v, now[i]) {
			return append(changed, fmt.Sprintf("%s: %g is now %g", name, was.sides(), now))
		}
	}
	return changed
}

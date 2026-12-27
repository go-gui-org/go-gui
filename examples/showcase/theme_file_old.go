package main

import (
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
// migrate reports whether a size changed by more than the rounding to
// whole pixels.
func (old oldStepsJSON) migrate(cfg *gui.ThemeCfg) (changed bool) {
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
	return radius && (sizeChanged(old.RadiusSmall, th.RadiusSmall) ||
		sizeChanged(old.RadiusMedium, th.RadiusMedium) ||
		sizeChanged(old.RadiusLarge, th.RadiusLarge)) ||
		padding && (paddingChanged(old.PaddingSmall, th.PaddingSmall) ||
			paddingChanged(old.PaddingMedium, th.PaddingMedium) ||
			paddingChanged(old.PaddingLarge, th.PaddingLarge))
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
// rounding to a whole pixel. A size that the file leaves out did not
// change.
func sizeChanged(was *float32, is float32) bool {
	return was != nil && math.Abs(float64(*was-is)) > 0.501
}

func paddingChanged(was *paddingJSON, is gui.Padding) bool {
	return was != nil && (sizeChanged(&was.Top, is.Top) ||
		sizeChanged(&was.Right, is.Right) ||
		sizeChanged(&was.Bottom, is.Bottom) ||
		sizeChanged(&was.Left, is.Left))
}

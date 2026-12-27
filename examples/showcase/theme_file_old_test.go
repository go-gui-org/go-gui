package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// A theme file from before the step factors states the steps as sizes.
// They must keep their effect where the theme can have them, and every
// size it cannot have must be named.
func TestThemeCfgLoadOldSteps(t *testing.T) {
	const showcaseFile = `"radius":10,"radius_small":6.4,"radius_medium":10,"radius_large":13.6,
"padding":{"top":10,"right":10,"bottom":10,"left":10},
"padding_small":{"top":5,"right":5,"bottom":5,"left":5},
"padding_medium":{"top":10,"right":10,"bottom":10,"left":10},
"padding_large":{"top":15,"right":15,"bottom":15,"left":15}`
	cases := []struct {
		name, file   string
		radius       [2]float32 // small, large
		small, large gui.Padding
		changed      []string
	}{
		{
			name: "saved by the showcase", file: showcaseFile,
			radius: [2]float32{6, 14}, // 6.4 and 13.6, rounded
			small:  gui.PadAll(5), large: gui.PadAll(15),
		},
		{
			name: "uneven sides, same proportion",
			file: `"padding":{"top":0,"right":20,"bottom":0,"left":10},
"padding_small":{"top":0,"right":10,"bottom":0,"left":5},
"padding_large":{"top":0,"right":40,"bottom":0,"left":20}`,
			small: gui.NewPadding(0, 10, 0, 5), large: gui.NewPadding(0, 40, 0, 20),
		},
		{
			name: "own medium steps",
			file: `"radius":10,"radius_medium":4,"radius_small":5,"radius_large":20,
"padding":{"top":10,"right":10,"bottom":10,"left":10},
"padding_medium":{"top":20,"right":20,"bottom":20,"left":20},
"padding_small":{"top":5,"right":5,"bottom":5,"left":5},
"padding_large":{"top":15,"right":15,"bottom":15,"left":15}`,
			radius: [2]float32{5, 20},
			small:  gui.PadAll(5), large: gui.PadAll(15),
			changed: []string{
				"radius_medium: 4 is now 10",
				"padding_medium: [20 20 20 20] is now [10 10 10 10]",
			},
		},
		{
			name: "sides with different proportions",
			file: `"padding":{"top":10,"right":20,"bottom":10,"left":20},
"padding_small":{"top":10,"right":10,"bottom":10,"left":10}`,
			small: gui.NewPadding(5, 10, 5, 10), large: gui.NewPadding(16, 31, 16, 31),
			changed: []string{"padding_small: [10 10 10 10] is now [5 10 5 10]"},
		},
		{
			name:    "a step above a base of 0",
			file:    `"radius":0,"radius_small":3,"padding":{"top":0,"right":0,"bottom":0,"left":0}`,
			changed: []string{"radius_small: 3 is now 0"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "old.json")
			if err := os.WriteFile(path, []byte("{"+tc.file+"}"), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, changed, err := themeCfgLoad(path)
			if err != nil {
				t.Fatal(err)
			}
			th := gui.ThemeMaker(cfg)
			if got := [2]float32{th.RadiusSmall, th.RadiusLarge}; got != tc.radius {
				t.Errorf("radii = %v, want %v", got, tc.radius)
			}
			// Or gives an unset want the value a zero padding has.
			if got, want := th.PaddingSmall, tc.small.Or(gui.PaddingNone); got != want {
				t.Errorf("small padding = %v, want %v", got, want)
			}
			if got, want := th.PaddingLarge, tc.large.Or(gui.PaddingNone); got != want {
				t.Errorf("large padding = %v, want %v", got, want)
			}
			if !slices.Equal(changed, tc.changed) {
				t.Errorf("changed = %q, want %q", changed, tc.changed)
			}
		})
	}
}

// A file saved by this version has the factors, so nothing is migrated or
// reported.
func TestThemeCfgLoadNewFileReportsNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new.json")
	want := gui.ThemeDark.Cfg
	if err := themeCfgSave(path, want); err != nil {
		t.Fatal(err)
	}
	got, changed, err := themeCfgLoad(path)
	if err != nil || len(changed) != 0 {
		t.Fatalf("changed = %q, err = %v, want none", changed, err)
	}
	if got.PaddingSteps != want.PaddingSteps || got.RadiusSteps != want.RadiusSteps {
		t.Errorf("steps = %v, %v", got.PaddingSteps, got.RadiusSteps)
	}
}

// The user sees the changed sizes in a toast, and no toast without any.
func TestReportChangedSizes(t *testing.T) {
	for _, changed := range [][]string{nil, {"radius_medium: 4 is now 10"}} {
		w := gui.NewTestWindow(t, gui.WindowCfg{Width: 800, Height: 600})
		w.TestRender(func(*gui.Window) gui.View { return gui.Column(gui.ContainerCfg{}) })
		reportChangedSizes(w, changed)
		_, found := w.TestRender(nil).FindLayout(func(l gui.Layout) bool {
			return l.Shape != nil && l.Shape.TC != nil &&
				strings.Contains(l.Shape.TC.Text, "radius_medium: 4")
		})
		if found != (len(changed) > 0) {
			t.Errorf("changed %q: toast text shown = %v", changed, found)
		}
	}
}

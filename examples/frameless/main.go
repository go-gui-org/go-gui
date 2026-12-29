// Frameless shows a window with no native title bar or border, built
// with WindowCfg.Decorations. Because the OS draws nothing to grab, the
// app supplies its own: the header strip calls Window.StartWindowDrag to
// move the window, and the bottom-right grip calls
// Window.StartWindowResize. Both hand the gesture to the OS, so window
// snapping and edge tiling keep working. The header buttons stand in for
// the missing window controls through Window.Minimize, Maximize and
// Restore.
package main

import (
	"flag"
	"log"
	"os"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

// App holds which decoration the window was created with, so the view
// can say so on screen.
type App struct {
	Decoration gui.WindowDecoration
}

const (
	headerHeight = 40.0
	gripSize     = 22.0
	gripDot      = 3.0
)

// framelessScope owns every ID in this window, so the header, body and
// grip helpers stay reusable when dropped into another owner.
const framelessScope = "frameless"

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	hidden := flag.Bool("hidden-titlebar", false,
		"use DecorationHiddenTitlebar instead of DecorationNone")
	flag.Parse()

	gui.SetTheme(gui.ThemeDark)

	decoration := gui.DecorationNone
	if *hidden {
		decoration = gui.DecorationHiddenTitlebar
	}

	w := gui.NewWindow(gui.WindowCfg{
		State:       &App{Decoration: decoration},
		Title:       "frameless",
		Width:       520,
		Height:      280,
		Decorations: decoration,
		// Only the hidden title bar reads it: macOS then centers its
		// window buttons in the header.
		TitlebarHeight: headerHeight,
		OnInit: func(w *gui.Window) {
			w.SetView(mainView)
		},
	})

	if *screenshot != "" {
		if err := soft.RenderToPNG(w, 2, *screenshot); err != nil {
			log.Fatalf("screenshot: %v", err)
		}
		os.Exit(0)
	}
	backend.Run(w)
}

func mainView(w *gui.Window) gui.View {
	return gui.Column(gui.ContainerCfg{
		ID:         gui.ScopeID(framelessScope, "root"),
		Sizing:     gui.FillFill,
		SizeBorder: gui.NoBorder,
		// The header stands in for the title bar, so it must reach the
		// window edges. TitlebarArea's insets are measured from them.
		Padding: gui.PaddingNone,
		Content: []gui.View{
			header(framelessScope, w),
			body(framelessScope, w),
			grip(framelessScope),
		},
	})
}

// header is the drag strip that stands in for the missing title bar.
// The press starts a native move; the app never sees the matching
// release, so there is no drag state of its own to keep.
func header(owner string, w *gui.Window) gui.View {
	theme := gui.CurrentTheme()
	// TitlebarArea is zero for DecorationNone. For a hidden title bar
	// it says how far to stay clear of the macOS traffic lights, and
	// how tall the strip is.
	area := w.TitlebarArea()
	left := theme.SpacingMedium + area.LeadingInset
	height := max(headerHeight, area.Height)
	// gui.WindowControls sits flush in the corner, as native caption
	// buttons do. The app's own buttons keep a margin.
	right := theme.SpacingMedium
	if gui.State[App](w).Decoration == gui.DecorationHiddenTitlebar {
		right = 0
	}
	// A right-to-left macOS app has its traffic lights on the right.
	if area.TrailingInset > 0 {
		right = theme.SpacingMedium + area.TrailingInset
	}
	return gui.Row(gui.ContainerCfg{
		ID:         gui.ScopeID(owner, "header"),
		Sizing:     gui.FillFixed,
		Height:     height,
		SizeBorder: gui.NoBorder,
		Padding:    gui.NewPadding(0, right, 0, left),
		Spacing:    gui.SpacingSmall,
		VAlign:     gui.VAlignMiddle,
		Color:      theme.ColorPanel,
		// A title bar strip has square corners; the window rounds its own.
		Radius: gui.NoRadius,
		OnMouseDown: func(ctx gui.EventCtx) {
			ctx.Window.StartWindowDrag()
			ctx.Consume()
		},
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Drag me",
				TextStyle: theme.TextStyleDisplay,
			}),
			// Fill container: pushes the close button to the right.
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				SizeBorder: gui.NoBorder,
			}),
			controls(owner, w),
		},
	})
}

// controls picks the window buttons. A hidden-title-bar window uses
// gui.WindowControls: it draws nothing on macOS, where the OS keeps its
// own, and draws the three buttons elsewhere. A DecorationNone window
// has no title bar at all, so the app builds the buttons itself.
func controls(owner string, w *gui.Window) gui.View {
	if gui.State[App](w).Decoration == gui.DecorationHiddenTitlebar {
		return gui.WindowControls(w)
	}
	return gui.Row(gui.ContainerCfg{
		ID:         gui.ScopeID(owner, "controls"),
		Sizing:     gui.FitFit,
		SizeBorder: gui.NoBorder,
		// Theme padding would make this row taller than the header and
		// push the buttons out through its bottom edge.
		Padding: gui.PaddingNone,
		Spacing: gui.SpacingSmall,
		Content: []gui.View{
			gui.Button(gui.ButtonCfg{
				ID:      gui.ScopeID(owner, "minimize"),
				A11YCfg: gui.A11YCfg{A11YLabel: "Minimize window"},
				Content: []gui.View{gui.Text(gui.TextCfg{Text: "Minimize"})},
				OnClick: func(ctx gui.EventCtx) {
					ctx.Window.Minimize()
					ctx.Consume()
				},
			}),
			maximizeButton(owner, w),
			gui.Button(gui.ButtonCfg{
				ID:      gui.ScopeID(owner, "close"),
				A11YCfg: gui.A11YCfg{A11YLabel: "Close window"},
				Content: []gui.View{gui.Text(gui.TextCfg{Text: "Close"})},
				OnClick: func(ctx gui.EventCtx) {
					ctx.Window.Close()
					ctx.Consume()
				},
			}),
		},
	})
}

// maximizeButton reads the state from the window, so it stays right when
// the user maximizes through the OS: by snapping, or with a shortcut.
func maximizeButton(owner string, w *gui.Window) gui.View {
	label := "Maximize"
	if w.IsMaximized() {
		label = "Restore"
	}
	return gui.Button(gui.ButtonCfg{
		ID:      gui.ScopeID(owner, "maximize"),
		A11YCfg: gui.A11YCfg{A11YLabel: label + " window"},
		Content: []gui.View{gui.Text(gui.TextCfg{Text: label})},
		OnClick: func(ctx gui.EventCtx) {
			if ctx.Window.IsMaximized() {
				ctx.Window.Restore()
			} else {
				ctx.Window.Maximize()
			}
			ctx.Consume()
		},
	})
}

func body(owner string, w *gui.Window) gui.View {
	theme := gui.CurrentTheme()
	label := "Decorations: DecorationNone"
	if gui.State[App](w).Decoration == gui.DecorationHiddenTitlebar {
		label = "Decorations: DecorationHiddenTitlebar"
	}
	return gui.Column(gui.ContainerCfg{
		ID:         gui.ScopeID(owner, "body"),
		Sizing:     gui.FillFill,
		SizeBorder: gui.NoBorder,
		HAlign:     gui.HAlignCenter,
		VAlign:     gui.VAlignMiddle,
		Spacing:    gui.SpacingSmall,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: label, TextStyle: theme.TextStyleDisplay}),
			gui.Text(gui.TextCfg{
				Text:      "Corner grip resizes on Windows and X11.",
				TextStyle: theme.TextStyleSecondary,
			}),
			gui.Text(gui.TextCfg{
				Text:      "macOS resizes from any edge, so the grip is inert there.",
				TextStyle: theme.TextStyleSecondary,
			}),
		},
	})
}

// gripDots is one row of the grip mark: n dots, right aligned.
func gripDots(owner string, n int) gui.View {
	theme := gui.CurrentTheme()
	dots := make([]gui.View, n)
	for i := range dots {
		dots[i] = gui.Column(gui.ContainerCfg{
			Sizing:     gui.FixedFixed,
			Width:      gripDot,
			Height:     gripDot,
			SizeBorder: gui.NoBorder,
			Color:      theme.TextStyleSecondary.Color,
			// The theme radius is larger than a dot, which draws nothing.
			Radius: gui.RadiusPx(1), // ergonomics-audit:spacing — pixel mark, not a control corner
		})
	}
	return gui.Row(gui.ContainerCfg{
		ID:         gui.ScopeIDN(owner, "grip_dots", n),
		Sizing:     gui.FitFit,
		SizeBorder: gui.NoBorder,
		Padding:    gui.PaddingNone,
		Spacing:    gui.SpacingPx(1), // ergonomics-audit:spacing — hairline gap between grip dots
		Content:    dots,
	})
}

// grip is the bottom-right resize handle. macOS ignores the request
// because AppKit already resizes a borderless window from its edges.
func grip(owner string) gui.View {
	theme := gui.CurrentTheme()
	return gui.Row(gui.ContainerCfg{
		ID:         gui.ScopeID(owner, "grip_row"),
		Sizing:     gui.FillFixed,
		Height:     gripSize,
		SizeBorder: gui.NoBorder,
		HAlign:     gui.HAlignRight,
		// A container takes the theme padding unless told otherwise. The
		// default would leave this fixed-height row with no room inside.
		Padding: gui.PaddingNone,
		Content: []gui.View{
			gui.Column(gui.ContainerCfg{
				ID:         gui.ScopeID(owner, "grip"),
				Sizing:     gui.FixedFixed,
				Width:      gripSize,
				Height:     gripSize,
				SizeBorder: gui.NoBorder,
				Color:      theme.ColorPanel,
				HAlign:     gui.HAlignRight,
				VAlign:     gui.VAlignBottom,
				Padding:    gui.PadAll(4),    // ergonomics-audit:spacing — centres the dots in the fixed-size grip
				Spacing:    gui.SpacingPx(1), // ergonomics-audit:spacing — hairline gap between grip dots
				OnMouseDown: func(ctx gui.EventCtx) {
					ctx.Window.StartWindowResize(gui.EdgeBottomRight)
					ctx.Consume()
				},
				// Panel and window colors are nearly the same, so the
				// square alone is invisible. A staircase of dots in the
				// secondary text color is the familiar resize-grip mark.
				Content: []gui.View{
					gripDots(owner, 1),
					gripDots(owner, 2),
					gripDots(owner, 3),
				},
			}),
		},
	})
}

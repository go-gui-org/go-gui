// This example demonstrates multi-window support: two windows with independent state and cross-window messaging (advanced: multi-window).
// Multi_window demonstrates multi-window support: two windows
// with independent state, cross-window communication, and
// runtime window creation.
package main

import (
	"fmt"
	"image"
	"math"
	"strings"

	"flag"
	"log"
	"os"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

type MainState struct {
	Clicks int
}

type InspectorState struct {
	Log string
}

// maxInspectorLogLines caps the inspector event log: the demo appends
// one line per broadcast click, so an unattended run would otherwise
// grow it without bound.
const maxInspectorLogLines = 200

// childWidth and childHeight are the size of a window opened from the main
// one, in logical pixels.
const (
	childWidth  = 250
	childHeight = 150
)

// besidePoint is where to put the content corner of a new window so that it
// sits beside its opener, all in desktop units. opener is the opener's content
// area, child the new content size, frame the frame around a window, and work
// the monitor's work area. The frames are flush, on the right when there is
// room, else on the left, else inside the work area over the opener.
func besidePoint(opener image.Rectangle, child image.Point,
	frame gui.Insets, work image.Rectangle) image.Point {
	width := child.X + frame.Left + frame.Right
	height := child.Y + frame.Top + frame.Bottom

	x := opener.Max.X + frame.Right
	if x+width > work.Max.X {
		x = opener.Min.X - frame.Left - width
		if x < work.Min.X {
			x = max(work.Max.X-width, work.Min.X)
		}
	}
	// An opener partly off screen puts either side outside the work area. The
	// left edge wins when the child is wider than the work area.
	x = max(min(x, work.Max.X-width), work.Min.X)
	// Tops level with the opener's, pulled inside the work area.
	y := max(min(opener.Min.Y-frame.Top, work.Max.Y-height), work.Min.Y)

	return image.Pt(x+frame.Left, y+frame.Top)
}

// placeBeside asks the OS about w and returns where a child of it goes. ok is
// false where the OS does not say (Wayland, web, mobile), and the window then
// opens where the OS puts it.
func placeBeside(w *gui.Window) (image.Point, bool) {
	screen, screenOK := w.Screen()
	frame, frameOK := w.FrameInsets()
	x, y, posOK := w.Position()
	if !screenOK || !frameOK || !posOK {
		return image.Point{}, false
	}
	// WindowSize is logical pixels; the rest is desktop units.
	units := func(v int) int {
		return int(math.Round(float64(v) * float64(screen.DesktopScale)))
	}
	width, height := w.WindowSize()
	// The child has no frame yet, so it is taken to be the opener's.
	return besidePoint(
		image.Rect(x, y, x+units(width), y+units(height)),
		image.Pt(units(childWidth), units(childHeight)),
		frame, screen.WorkArea), true
}

// trimLogLines keeps the last n lines of a newline-terminated log.
func trimLogLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	flag.Parse()

	gui.SetTheme(gui.ThemeDark)
	app := gui.NewApp()
	app.ExitMode = gui.ExitOnMainClose

	w1 := gui.NewWindow(gui.WindowCfg{
		State:  &MainState{},
		Title:  "Main Window",
		Width:  400,
		Height: 300,
		OnInit: func(w *gui.Window) {
			w.SetView(mainView)
		},
	})

	w2 := gui.NewWindow(gui.WindowCfg{
		State:  &InspectorState{Log: "Ready.\n"},
		Title:  "Inspector",
		Width:  300,
		Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(inspectorView)
		},
	})

	if *screenshot != "" {
		if err := soft.RenderToPNG(w1, 2, *screenshot); err != nil {
			log.Fatalf("screenshot: %v", err)
		}
		os.Exit(0)
	}
	backend.RunApp(app, w1, w2)
}

func mainView(w *gui.Window) gui.View {
	app := gui.State[MainState](w)

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFill,
		HAlign:  gui.HAlignCenter,
		VAlign:  gui.VAlignMiddle,
		Spacing: gui.SpacingMedium,
		// Structural wrapper: an unset border still reserves height.
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Main Window",
				TextStyle: gui.CurrentTheme().TextStyleDisplay,
			}),
			gui.Button(gui.ButtonCfg{
				ID: "mw_broadcast_clicks",
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						Text: fmt.Sprintf(
							"Clicked %d times", app.Clicks),
					}),
				},
				OnClick: func(ctx gui.EventCtx) {
					src := ctx.Window
					srcState := gui.State[MainState](src)
					srcState.Clicks++
					// Snapshot for the queued closure below:
					// it runs later, on another window, where
					// the event-scoped ctx is long gone.
					clicks := srcState.Clicks
					// Broadcast to inspector.
					if a := src.App(); a != nil {
						a.Broadcast(func(other *gui.Window) {
							if other == src {
								return
							}
							other.QueueCommand(
								func(o *gui.Window) {
									s := gui.State[InspectorState](o)
									s.Log += fmt.Sprintf(
										"Click #%d\n", clicks)
									s.Log = trimLogLines(s.Log,
										maxInspectorLogLines)
									o.InvalidateLayout()
								})
						})
					}
				},
			}),
			gui.Button(gui.ButtonCfg{
				ID: "mw_open_child",
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						Text: "Open New Window",
					}),
				},
				OnClick: func(ctx gui.EventCtx) {
					if a := ctx.Window.App(); a != nil {
						at, placed := placeBeside(ctx.Window)
						a.OpenWindow(gui.WindowCfg{
							State: &InspectorState{
								Log: "New window opened.\n",
							},
							Title:  "Dynamic Window",
							Width:  childWidth,
							Height: childHeight,
							OnInit: func(w *gui.Window) {
								if placed {
									w.SetPosition(at.X, at.Y)
								}
								w.SetView(inspectorView)
							},
						})
					}
				},
			}),
		},
	})
}

func inspectorView(w *gui.Window) gui.View {
	state := gui.State[InspectorState](w)

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFill,
		Padding: gui.PaddingSmall,

		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Event Log",
				TextStyle: gui.CurrentTheme().TextStyleTitle,
			}),
			gui.Text(gui.TextCfg{
				Text: state.Log,
			}),
		},
	})
}

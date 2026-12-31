# Frameless windows

Status: implemented. Issue #473.

## Problem

`gui.WindowCfg` could not drop the OS window decorations. Custom title bars,
overlay tools and borderless desktop apps were impossible. The window style was
hardcoded in each backend: the macOS style mask in `metalWindowCreate`, the
Win32 style in `platform_win32.go`, and X11 set no decoration hint at all.

A second gap made a flag on its own useless. No backend had window drag-to-move
or client-driven resize. An undecorated window has nothing the user can grab, so
a `Borderless: true` flag would ship a window that cannot be moved.

## Design

One config field selects the frame, and two `Window` methods hand a gesture to
the OS.

```go
w := gui.NewWindow(gui.WindowCfg{
    Title:       "App",
    Width:       800,
    Height:      600,
    Decorations: gui.DecorationNone,
})
```

`WindowDecoration` has three values. The zero value is `DecorationDefault`, so
every existing caller keeps the standard frame.

| Value                      | macOS                                         | Windows                     | X11                      | Wayland          |
| -------------------------- | --------------------------------------------- | --------------------------- | ------------------------ | ---------------- |
| `DecorationDefault`        | standard frame                                | standard                    | standard                 | standard         |
| `DecorationHiddenTitlebar` | full-size content view, window controls float | caption removed, frame kept | Motif hints, no WM frame | CSD, no libdecor |
| `DecorationNone`           | borderless, edge resize kept                  | popup + grip                | Motif hints              | CSD, no libdecor |

`DecorationHiddenTitlebar` has one rule on every desktop backend: the content
runs the full height of the window. Where the OS can keep its window controls
(macOS), it does. Where it cannot (Windows, X11, Wayland), the app draws
minimize, maximize and close with `gui.WindowControls`. Web, iOS and Android
have no title bar and ignore the value.

### Titlebar area

```go
type TitlebarArea struct {
    Height         float32 // logical px of the strip the app draws under
    LeadingInset   float32 // px reserved at the left (macOS traffic lights)
    TrailingInset  float32 // px reserved at the right
    NativeControls bool    // true: the OS draws the controls
    ClientResize   bool    // true: gui resizes from the window edges
}

func (w *Window) TitlebarArea() TitlebarArea
```

`TitlebarArea` tells the app where to put its header. It is the zero value for
`DecorationDefault`, `DecorationNone`, fullscreen, and a backend with no title
bar to report. A backend with no native height gets 32 logical pixels. The
backend adds the optional `nativeTitlebar` interface to report it, found by type
assertion like the other optional capabilities.

### Titlebar height

```go
gui.WindowCfg{
    Decorations:    gui.DecorationHiddenTitlebar,
    TitlebarHeight: 44,
}
```

`WindowCfg.TitlebarHeight` sets the height of the strip, and `TitlebarArea`
reports it on every desktop backend. Zero keeps the platform's own height. Only
macOS has something to move: it centers the traffic lights in the strip. The
buttons of `WindowControls` fill the app's header, so they need nothing.

### Window controls

```go
func WindowControls(w *Window) View
```

`WindowControls` is a row of minimize, maximize/restore and close buttons. It
draws nothing when `NativeControls` is true, so one layout works on every
platform. The buttons call `Window.Minimize`, `Maximize`, `Restore` and `Close`,
carry A11Y labels, and the close button takes the theme error color on hover.

### Client edge resize

When `ClientResize` is true, gui treats a 6 px band along the window edge as a
resize handle. A press in the band calls `StartWindowResize` for that edge, and
the cursor changes on hover. The X11 and Wayland frames that did this are gone
with the title bar.

### Gestures

```go
func (w *Window) StartWindowDrag()
func (w *Window) StartWindowResize(edge WindowEdge)
```

```go
func TitlebarPress(ctx EventCtx)
```

`TitlebarPress` is the `OnMouseDown` handler for the app's title bar (#1753). A
left press calls `StartWindowDrag`. The second press of a double-click maximizes
or restores instead, unless the window is `FixedSize` or fullscreen. Both
presses must reach the handler: a fast second click on a header button that
turned disabled falls through to the bar, and must not maximize.

The window must also be within 4 units of the position it had at the first
press. Windows, X11 and Wayland report no click count, so gui counts it from
positions inside the window, and a native drag does not change those. Without
the check, a quick drag and a new press maximize the window. Wayland reports no
window position, so the limit stays there.

Rejected:

- Maximize inside `StartWindowDrag`. It changes behaviour without notice for an
  app that drags an overlay or a whole body with it, and the name hides it.
- The rule in each app. Each one copies it, and the short copy (`ClickCount` of
  2 alone) fails on the disabled-button case.
- The macOS setting `AppleActionOnDoubleClick`. Not done here.

Call `StartWindowDrag` (for a surface that must only drag) or
`StartWindowResize` from an `OnMouseDown` handler. Both give the gesture to the
OS, which then owns the pointer until the button comes up. The app never sees
the matching release, so it holds no drag state of its own.

Giving the gesture to the OS is what keeps window snapping and edge tiling
working. A client-side `setFrameOrigin` loop would fight the window manager.

`WindowEdge` values are the `_NET_WM_MOVERESIZE` direction codes, so X11 passes
them through unmapped.

## Platform implementation

**macOS.** `metalWindowCreate` takes a `decorations` parameter. `DecorationNone`
uses `NSWindowStyleMaskBorderless`, and keeps `NSWindowStyleMaskResizable` so
AppKit still resizes the window from its edges — which is why
`StartWindowResize` is a no-op on macOS and the app needs no grip.
`DecorationHiddenTitlebar` adds `NSWindowStyleMaskFullSizeContentView`, sets
`titlebarAppearsTransparent` and hides the title. `TitlebarArea` measures the
strip from the frame and `contentLayoutRect`, and the inset from the zoom
button. It is `LeadingInset`, or `TrailingInset` in a right-to-left app, where
the buttons are at the right edge. `NativeControls` is true.

AppKit has no public call for the height of a title bar. An empty `NSToolbar`
gives two fixed heights, and an `NSTitlebarAccessoryViewController` does not
move the buttons. So `placeWindowButtons` makes the title bar's container view
as high as `TitlebarHeight` and centers the three buttons in it. The close
button gets the same space beside it as above it, as AppKit does at its own
heights. AppKit undoes this each time it lays out the title bar, so the backend
repeats it after a resize, a new title, fullscreen and a light or dark switch.

The window's frame view keeps the area where the pointer shows the symbols in
the buttons. It does not follow them, and the public `updateTrackingAreas` only
adds more areas. The private `_updateMouseTracking` moves it. It is called only
if the view has it: without it the buttons still work, and only that area is off
by the distance they moved.

**Windows (hidden title bar).** The window keeps `WS_OVERLAPPEDWINDOW`, so snap,
the Alt+Space menu and the animations stay. `WM_NCCALCSIZE` lets `DefWindowProc`
compute the rect, then puts back the original top edge, which removes only the
caption. A maximized window insets the top by the frame thickness so content is
not cut off. `WM_NCHITTEST` returns `HTTOP` for the top 4 px of a resizable
window; fullscreen and fixed-size windows keep the default. `NativeControls` is
false. The caption's drag region went with the caption, so the app's header sets
`OnMouseDown: gui.TitlebarPress`. Its drag uses `SC_MOVE`, which keeps snap
working.

**X11 and Wayland (hidden title bar).** X11 sets the same Motif hints as
`DecorationNone`. Wayland takes the `DecorationNone` path: client-side
decorations through xdg-decoration, and no libdecor. This holds on KDE and
wlroots too, which offer server-side frames, so every compositor looks the same.
Both report `NativeControls` false and `ClientResize` true. The window manager's
frame that moved the window is gone with the title bar, so the app's header sets
`OnMouseDown: gui.TitlebarPress`, as a `DecorationNone` window's header does.

`storeEvent` retains the last mouse-down `NSEvent`, because
`performWindowDragWithEvent:` wants the press that started the gesture and Go
only receives the flattened coordinates.

**Windows.** A frameless window is
`WS_POPUP | WS_THICKFRAME | WS_MINIMIZEBOX | WS_MAXIMIZEBOX`. `WS_THICKFRAME`
stays because it is what gives the window OS resize, Aero snap and the drop
shadow; the caption strip it would reserve is removed by returning 0 from
`WM_NCCALCSIZE`. Because the style stays, a frameless window also answers
`WM_NCACTIVATE` by calling `DefWindowProc` with `lParam` -1. Without that,
`DefWindowProc` paints the sizing frame over the content on each focus change
(#1742).

Intel's old OpenGL drivers (build lines 9.x and 10.x) place the picture of a
restored window inset by that border whenever the style has `WS_THICKFRAME`,
although the client area is the whole window. A resizable frameless GL window on
such a driver therefore drops the style once the context exists
(`dropThickFrameForDriver`), and has no Aero snap or drop shadow there.
Rejected: dropping it on every machine; offsetting the viewport by the border; a
1 px resize after show, or adding the style after the context, which both left
the shift on the affected machine. `GOGUI_RENDERER=soft` draws correctly there.

Zeroing the non-client area also removes the inset Windows applies when
maximizing, so `WM_GETMINMAXINFO` clamps the maximized rect to the monitor work
area. Without the clamp a maximized frameless window overhangs every screen edge
and covers the taskbar.

`StartWindowDrag` calls `ReleaseCapture` then
`SendMessage(WM_SYSCOMMAND, SC_MOVE|HTCAPTION)`; `StartWindowResize` sends
`SC_SIZE` with the matching `WMSZ_*` direction.

**X11.** X11 has no decoration property of its own. Every mainstream window
manager still reads the Motif hints CDE left behind, so `_MOTIF_WM_HINTS` with
flags 2 and decorations 0 is how a client asks for a bare frame. The property
has to be set before `MapWindow`, because the window manager reads it when it
reparents.

Gestures send `_NET_WM_MOVERESIZE` to the root window. The button press left an
implicit pointer grab on the app, so the grab is released first or the window
manager never sees the drag. The backend records the press position in root
coordinates, which the Go-side event no longer carries.

## Not included

- No `gui.TitleBar` widget. `examples/frameless` builds its header from a plain
  `Row`, and uses `WindowControls` for the buttons.
- No Windows 11 Snap Layouts flyout over the maximize button. It needs
  `HTMAXBUTTON` from `WM_NCHITTEST` and non-client mouse forwarding.
- Web, software, iOS and Android backends are no-ops.

## Files

- `gui/window_decoration.go` — `WindowDecoration`, `WindowEdge`, `TitlebarArea`,
  the `Window` methods.
- `gui/window_controls.go` — `WindowControls`.
- `gui/window_client_resize.go` — the edge band and cursor for `ClientResize`.
- `gui/window_cfg.go` — the `Decorations` and `TitlebarHeight` fields.
- `gui/backend/metal/window_titlebar_darwin.go` — the macOS strip and its
  buttons.
- `gui/native_platform.go` — `StartWindowDrag`, `StartWindowResize`.
- `gui/backend/metal/metal_window_darwin.m`, `metal_window.h`, `backend.go`.
- `gui/backend/gl/decoration_win32.go`, `decoration_x11.go`, and the create and
  event paths in `platform_win32.go`, `platform_x11.go`, `events_win32.go`,
  `events_x11.go`.
- `examples/frameless/`.

## See also

- `docs/specs/window-size-limits.md` — `MinWidth`/`MaxWidth` and friends. It
  extends the Win32 `WM_GETMINMAXINFO` handler described here, and it is what
  finally makes `FixedSize` work on X11.

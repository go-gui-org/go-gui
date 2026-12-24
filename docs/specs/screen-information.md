# Screen information

Issue #1417. Status: **step 1 done**, steps 2 and 3 not started.

An app knew the position and the size of its window, but not the monitor around
it, the display scale, or the frame. So it could not place a second window
beside the first.

## Phases

| Step | Content                                                                         | Status      |
| ---- | ------------------------------------------------------------------------------- | ----------- |
| 1    | `Window.Screen`, `Window.FrameInsets` (Windows, macOS, X11)                     | done        |
| 2    | `Window.Screens`, a change event, `Name` and the fields that describe a monitor | not started |
| 3    | Wayland monitors through xdg-output: scales and names                           | not started |

## Decisions

- **A screen list, built in steps.** The full design is `Screens()`, `Screen()`,
  `FrameInsets()` and a change event.
- **Each call asks the OS.** Nothing is cached, and an app must not keep a
  result.
- **`Screen` has no id.** No OS gives a monitor id that is certain to last. An
  app that saves one can later match the wrong monitor.
- **`FrameInsets` is the full frame,** with the invisible resize border of
  Windows. A window placed outside these insets never covers the other window.
- **`Insets` is a new type.** `Padding` holds `float32` logical pixels and
  carries theme roles. Insets are whole desktop units from the OS.
- **`DesktopScale` is the scale that Go-Gui draws at,** in desktop units per
  logical pixel. It is 1 on macOS. On Windows it is the factor behind
  `WindowSize`, also under `GOGUI_DEVICE_SCALE`. On X11 it is `Xft.dpi`. When
  that is not set, it is the RandR scale, or 1 if the server is XWayland or
  RandR gives no usable scale (`pickDPIScale`). The issue says "always
  `Xft.dpi`". That is not correct, and a second value would not match the size
  of the window.

- **`Primary` is false on every monitor when the OS names none.** X11 allows
  that. Go-Gui does not pick one in place of the user.

## Where each value comes from

| Value     | Windows                      | macOS                      | X11                                |
| --------- | ---------------------------- | -------------------------- | ---------------------------------- |
| Monitor   | `MonitorFromWindow`          | `NSWindow.screen`          | RandR 1.5 `GetMonitors`, else root |
| Work area | `rcWork`                     | `visibleFrame`             | see below                          |
| Frame     | `GetWindowRect` minus client | `contentRectForFrameRect:` | `_NET_FRAME_EXTENTS`               |

X11 has no call for a work area. The first source that answers is used:

1. `_GTK_WORKAREAS_D<desktop>`, the entry that overlaps the monitor the most.
2. `_NET_WORKAREA`, only with one monitor, because it is one rect for all.
3. `_NET_WM_STRUT_PARTIAL` of the windows in `_NET_CLIENT_LIST` that are on the
   current desktop.
4. The bounds of the monitor.

Any client can write these properties. So the reads have caps, each value has a
range check, and an empty or impossible result is ignored.

## Rejected

- **A placement helper** (`PlaceBeside`) as the only API. Each new layout needs
  a change in Go-Gui. An app can build it from `Screen` and `FrameInsets`, and
  `examples/multi_window` shows how.
- **Only the window's own monitor** (`DesktopScale`, `WorkArea` methods). It has
  no path to the other monitors.
- **Native handles** (`HMONITOR`, `NSScreen`, RandR ids) in the API. They tie an
  app to one platform.
- **A monitor id,** also one that lasts only for the session, and a hash of the
  monitor data.
- **RandR physical DPI as the X11 scale** when `Xft.dpi` is set (#871, #918).
- **A work area on Wayland.** There is no protocol for it, and a guess is wrong
  on every compositor with a panel.

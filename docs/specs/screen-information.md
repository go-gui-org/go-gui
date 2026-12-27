# Screen information

Issue #1417. Status: **done**.

An app knew the position and the size of its window, but not the monitor around
it, the display scale, or the frame. So it could not place a second window
beside the first.

## Phases

| Step | Content                                                     | Status |
| ---- | ----------------------------------------------------------- | ------ |
| 1    | `Window.Screen`, `Window.FrameInsets` (Windows, macOS, X11) | done   |
| 2a   | `Window.Screens`, `EventScreensChanged`                     | done   |
| 2b   | `Name` and the other fields that describe a monitor         | done   |
| 3    | Wayland monitors through xdg-output                         | done   |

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

## Fields that describe a monitor

| Field       | Windows                     | macOS                    | X11               |
| ----------- | --------------------------- | ------------------------ | ----------------- |
| `Name`      | `monitorFriendlyDeviceName` | `NSScreen.localizedName` | EDID name (0xFC)  |
| `Connector` | output type and instance    | empty, no public API     | RandR output name |
| `Maker`     | EDID                        | `CGDisplayVendorNumber`  | EDID              |
| `Model`     | EDID product code           | `CGDisplayModelNumber`   | EDID product code |
| `Serial`    | EDID                        | `CGDisplaySerialNumber`  | EDID              |

- An empty field means that no value is available. No field stands in for
  another.
- `Serial` is the EDID text serial (0xFF), else the 32-bit number in decimal.
  macOS has only the number, also for a monitor with a text serial.
- Windows reads the EDID from the device's registry key. If that fails, `Maker`
  and `Model` come from the display configuration target.
- The EDID comes from the monitor, so `gui/backend/internal/edid` keeps only
  printable ASCII. It does not test the checksum.
- The fields are part of the compare for `EventScreensChanged`.

## Wayland

`wl_output` describes a monitor. `zxdg_output_manager_v1` gives its rect.

| Value          | Source                                                    |
| -------------- | --------------------------------------------------------- |
| `Bounds`       | xdg-output logical position and size                      |
| `WorkArea`     | empty, there is no protocol                               |
| `DesktopScale` | 1: `WindowSize` and `Bounds` are both logical             |
| `Primary`      | false, there is no protocol                               |
| `Name`         | output description, else model                            |
| `Connector`    | output name                                               |
| `Maker`        | `wl_output` make, only when it is a three-letter PNP code |
| `Model`        | empty: Wayland gives no product code                      |
| `Serial`       | empty: Wayland has no serial field                        |

- The name and description come from `wl_output` v4, else from xdg-output v2.
- The issue said that Wayland gives no positions. xdg-output does give the place
  of each monitor, and `Bounds` uses it, so the window's own entry can be found
  in `Screens` by `Bounds`. `Window.SetPosition` still does nothing.
- A client does not know where its window is. `Screen` is the first output the
  surface entered and has not left, and `ok` is false before the first frame.
- When the surface enters or leaves an output and `Screen` then answers
  differently, the view is rebuilt. No event is sent. Without this, a view built
  before the first frame kept `ok` false.
- Without an xdg-output manager, `ok` is false and the list is `nil`.
- The list is in the order of the registry global names. Outputs with equal
  rects are one entry.
- The texts come from the compositor, so only printable UTF-8 is kept, to 128
  bytes. A rect outside 16-bit coordinates is dropped.

## The change event

`EventScreensChanged` is sent only when the result of `Screens` changes. A
window that moves to another monitor sends nothing. The event has no data,
because data would be old by the time an app reads it.

A backend calls `DispatchScreensChanged` for any OS signal that can mean a
change. These signals are frequent and come in groups, so `gui` queues one check
and compares the new list with the last one. The first call only stores the
list. A time-travel freeze keeps the old list, and resume checks again.

| OS      | Signals                                                                                               |
| ------- | ----------------------------------------------------------------------------------------------------- |
| Windows | `WM_DISPLAYCHANGE`, `WM_SETTINGCHANGE`, `WM_DPICHANGED`                                               |
| macOS   | `applicationDidChangeScreenParameters:`                                                               |
| X11     | RandR screen change, root `ConfigureNotify`, `_NET_WORKAREA`, `_GTK_WORKAREAS_D<n>`, desktop switches |
| Wayland | a changed `wl_output` or xdg-output value, a removed output                                           |

On X11 a live change of `Xft.dpi` reaches a window when it next rescales, on its
next move. `Screens` keeps the window's scale until then, and the event is sent
at that time.

Known gap on X11: under a bare window manager with several monitors, a new panel
that changes none of these properties sends no event. `Screens` still reads its
strut.

## Rejected

- **A placement helper** (`PlaceBeside`) as the only API. Each new layout needs
  a change in Go-Gui. An app can build it from `Screen` and `FrameInsets`, and
  `examples/multi_window` shows how.
- **Only the window's own monitor** (`DesktopScale`, `WorkArea` methods). It has
  no path to the other monitors.
- **Native handles** (`HMONITOR`, `NSScreen`, RandR ids) in the API. They tie an
  app to one platform.
- **Readable text in `Model`.** macOS and the EDID give a number, and the
  readable name is already `Name`.
- **The Windows GDI name (`\\.\DISPLAY1`) as `Connector`.** It numbers a display
  adapter output, not a connector.
- **A monitor id,** also one that lasts only for the session, and a hash of the
  monitor data.
- **RandR physical DPI as the X11 scale** when `Xft.dpi` is set (#871, #918).
- **A work area on Wayland.** There is no protocol for it, and a guess is wrong
  on every compositor with a panel.
- **An empty `Bounds` on Wayland.** An app then cannot match its monitor in
  `Screens`, and a change of resolution sends no event.
- **The monitor size at origin 0,0 on Wayland.** Two equal monitors get equal
  `Bounds`, so the match picks the wrong one.
- **`Bounds` from the `wl_output` mode and integer scale** when there is no
  xdg-output. It is wrong with a fractional scale, and a compositor can give
  false values there.
- **The `wl_output` scale as `DesktopScale`.** `WindowSize * DesktopScale` is
  then not in the units of `Bounds`.
- **A serial parsed from the output description.** Its format is not defined.
- **Each backend compares and sends the event.** Three copies of the compare and
  of the freeze handling.
- **`OnScreensChanged(cb)`,** like `OnSystemAppearance`. A second way to get
  window events, with a subscription to manage.
- **An event when the window changes monitor.** It gives one event two meanings,
  and on X11 it needs a monitor lookup during each drag.
- **Data on the event.** It is old by the time the app reads it.

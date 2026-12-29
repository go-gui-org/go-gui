# Go-Gui

![Go version](https://img.shields.io/badge/go-1.26%2B-blue)
![License](https://img.shields.io/badge/license-MIT-blue)
![CI](https://github.com/go-gui-org/go-gui/actions/workflows/ci.yml/badge.svg)
[![Wiki](https://img.shields.io/badge/docs-wiki-blue)](https://github.com/go-gui-org/go-gui/wiki)

**A modern, CGO-free GUI framework for Go.**

**Build modern, cross-platform applications entirely in Go — no browser runtime,
no JavaScript, HTML, or CSS.**

Write your UI entirely in Go. Your data stays in Go structs. Your UI stays in Go
code. Render with native GPU acceleration — Metal on macOS, OpenGL on Linux and
Windows (all cgo-free on desktop), and WebGL/WASM in the browser.

https://go-gui.com · [Documentation](https://github.com/go-gui-org/go-gui/wiki)
· [Showcase](https://go-gui-org.github.io/showcase/) · [llms.txt](llms.txt) (for
AI coding tools)

---

## Showcase

![showcase](assets/showcase.png)

Explore the widgets, layouts, animation, text rendering, and other capabilities
interactively. Every demo includes built-in documentation.

**[Open the Showcase →](https://go-gui-org.github.io/showcase/)** _Zero install.
Instant evaluation._

---

## It's just Go

Your UI is Go code. Your state is Go data. Your application is a Go program.

```go
// This example demonstrates the smallest stateful go-gui app: one button and one counter.
package main

import (
	"fmt"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
)

// App holds the window state. The view reads it on every frame.
type App struct {
	Clicks int
}

func main() {
	w := gui.SimpleWindow("Get Started", 300, 300, &App{}, func(w *gui.Window) {
		w.SetView(mainView)
	})
	backend.Run(w)
}

// mainView builds the UI from the current state. It runs again for each frame.
func mainView(w *gui.Window) gui.View {
	app := gui.State[App](w)

	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill,
		HAlign: gui.HAlignCenter,
		VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			gui.Label("Hello GUI!", gui.CurrentTheme().TextStyleDisplay),
			gui.Label(fmt.Sprintf("%d Clicks", app.Clicks), gui.TextStyle{}),
			gui.TextButton("Click Me", func(ctx gui.EventCtx) {
				// Change the state. The next frame shows the new count.
				gui.State[App](ctx.Window).Clicks++
			}),
		},
	})
}
```

`gui.Label(text, style)` uses the default theme style with `TextStyle{}`.
`gui.TextButton(label, onClick)` and `gui.SimpleWindow` are thin convenience
forms. A `TextButton` takes a generated ID; a caller that names the button
(`SetFocus`, `FindByID`, tests) uses `gui.Button` with an explicit `ID`.

This is [`examples/get_started/main.go`](examples/get_started/main.go). See
[`examples/web_demo/`](examples/web_demo/) for the browser build.

Guides: [Debugging](https://github.com/go-gui-org/go-gui/wiki/Debugging) ·
[Theming](https://github.com/go-gui-org/go-gui/wiki/Theming) ·
[Testing](https://github.com/go-gui-org/go-gui/wiki/Testing)

---

## What it can do

Go-Gui takes a different approach: a pure-Go UI with native GPU rendering. There
is no browser runtime, JavaScript bridge, or web stack underneath your
application.

Go-Gui is also an ecosystem of composable libraries. **go-glyph** handles text,
**go-charts** handles data visualization, and **go-edit** provides code editing
— each usable independently or together.

- **50+ widgets** — buttons, inputs, sliders, tables, trees, tabs, menus,
  dialogs, toasts, DataGrid with CSV/XLSX/PDF export and a toolbar the app can
  replace ([`examples/data_grid_toolbar/`](examples/data_grid_toolbar/)),
  Markdown and RTF views, SVG rendering, and more
- **Virtualized data** — `Listbox`, `Table`, and `Tree` virtualize rows they
  own. `VirtualList` handles rows the app builds, including rows whose height is
  known only during layout. `Window.ScrollToIndex` can address a row that does
  not exist yet. On a `datagrid`, `ScrollRowIntoView` takes a data row index
- **DataGridView-style tables** — `TableCfg.RowHeader` adds a row selector
  column and a select-all corner. The app can style the current-row marker and
  own which row shows it, for apps moving from WinForms
  ([`examples/table_row_header/`](examples/table_row_header/)).
  `TableCfg.FreezeColumns` and `FreezeRowHeader` keep the first columns and the
  row header in place while the others scroll sideways
  ([`examples/table_freeze/`](examples/table_freeze/))
- **GPU-accelerated rendering** — cgo-free Metal on macOS, cgo-free OpenGL on
  Linux and Windows, WebGL/WASM in the browser, and Metal/UIKit on iOS (cgo)
- **Rich interaction** — keyframe, spring, and tween animation, hero
  transitions, gestures, scrolling, focus management, color filters, box
  shadows, blur effects, canvas paths that draw themselves in
  ([`examples/path_trim/`](examples/path_trim/)), and sharp-edged pixel art with
  nearest-neighbor image sampling ([`examples/pixel_art/`](examples/pixel_art/))
- **Custom shaders** — a fragment shader paints any container, with Shadertoy's
  `iTime` and `iResolution` built in. `cmd/shaderport` converts a Shadertoy
  shader into one Go value that runs on Metal, OpenGL, WebGL2 and Android
  ([`examples/custom_shader/`](examples/custom_shader/),
  [`docs/shader-porting.md`](docs/shader-porting.md)). A shader can also read
  the planes of a `PixelSurface` as textures, for video and other streamed
  images ([`examples/shader_channels/`](examples/shader_channels/)). On Linux
  the planes can be GPU buffers a hardware video decoder hands over, drawn
  without a copy ([`examples/dmabuf_surface/`](examples/dmabuf_surface/))
- **Live pixel surfaces** — `PixelSurface` is an image the app updates every
  frame from any goroutine, for video frames, camera feeds or emulator screens.
  A new frame redraws without rebuilding layout, on every backend
  ([`examples/pixel_surface/`](examples/pixel_surface/))
- **Icons** — `IconCfg` describes one icon: a glyph from the bundled Feather
  font or a custom icon font, or an inline SVG. `Icon` draws one on its own, and
  ThemePicker, Combobox and Select options, Tree and ExpandPanel take one in
  place of their default icons ([`examples/icons/`](examples/icons/))
- **Toggle buttons** — `ToggleButton` stays pressed while on, for toolbar
  toggles such as Bold and Italic; `ButtonCfg.Icon` puts an icon before a
  button's label, or makes an icon-only button
  ([`examples/toggle_button/`](examples/toggle_button/))
- **Toggle groups** — `ToggleGroup` gives a set of options one selection state,
  single or multiple, drawn as toggle buttons, switches, checkboxes or radios,
  with an optional custom layout
  ([`examples/toggle_group/`](examples/toggle_group/))
- **Embedded raster images** — `RegisterEncodedImage` decodes PNG, JPEG or GIF
  bytes from `go:embed` (or any other source) into an image `Src`, without a
  temporary file ([`examples/embedded_image/`](examples/embedded_image/))
- **Content transitions** — a `Text` animates a change of its value: a counter
  rolls only the digits that change, a label fades to its new words, an icon
  shrinks away while the next grows in
  ([`examples/content_transition/`](examples/content_transition/))
- **Layered layout** — `Stack` puts children one over the other: controls over a
  background image or canvas, a badge on an avatar, a game HUD
  ([`examples/stack/`](examples/stack/))
- **Rows and columns** — `Grid` lines up Fixed, Fit and Fill tracks, with cells
  that span rows or columns: a form with labels and fields in step, a dashboard.
  `UniformGrid` makes every cell the same size
  ([`examples/grid/`](examples/grid/))
- **HTML subset preview** — `Window.HTML` draws a small, safe subset of HTML
  (headings, paragraphs, lists, links, images, bold and italic) with the
  Markdown renderer. It is not a browser: no CSS and no script
  ([`examples/html_preview/`](examples/html_preview/))
- **View transforms** — move, scale, rotate, skew or flip any container in 3D
  with `ContainerCfg.Transform`. Clicks and typing follow the drawn view.
  `FlipPanel` is a card that turns over to show its back face
  ([`examples/flip_panel/`](examples/flip_panel/))
- **Selectable text** — a `Text` with `Focusable` and an `ID` selects and copies
  like an input: drag a range, double-click a word, Shift+arrows, Cmd/Ctrl+C.
  The I-beam shows over all three. `RTF` selects a whole block; `Markdown`
  selects across its text blocks, skipping fenced code and tables. See the Text
  card in [`examples/showcase/`](examples/showcase/)
- **Professional text & accessibility** — text shaping, rendering, bidirectional
  layout, font fallback, IME, soft-keyboard hints for touch devices, spell
  checking, and full accessibility support
- **Native application integration** — file dialogs, menus, notifications,
  printing, PDF, system tray, frameless windows, and other platform services
- **Window control** — `Window.Minimize`, `Maximize`, `Restore`,
  `SetFullscreen`, `SetWindowSize` and `SetPosition` drive the OS window on
  Windows, macOS and X11. Wayland cannot place a window or bring back a
  minimized one. The getters follow changes the user makes through the OS
  ([`examples/window_state/`](examples/window_state/))
- **Screen information** — `Window.Screen` gives the monitor, its name, work
  area and the desktop scale, `Window.Screens` lists all monitors, and
  `Window.FrameInsets` gives the window frame, on Windows, macOS and X11.
  Wayland lists the monitors too, without a work area or a frame.
  `EventScreensChanged` reports a change of the monitors
  ([`examples/multi_window/`](examples/multi_window/),
  [`examples/window_state/`](examples/window_state/))
- **Window visibility** — `EventVisibilityChanged` tells an app when nobody sees
  its window: it is minimized, hidden, or the app is in the background on
  Android, iOS or the web. A player stops decoding and pauses audio there
  ([`examples/visibility/`](examples/visibility/))
- **Keep the display awake** — `Window.KeepAwake` keeps the display on while a
  window is on screen, for example during video playback. Each caller holds its
  own request ([`examples/keep_awake/`](examples/keep_awake/))
- **Light and dark** — `Window.FollowSystemAppearance` switches the theme with
  the desktop's light/dark setting. On Windows, and on GNOME under Wayland, the
  window frame switches with it
  ([`examples/system_appearance/`](examples/system_appearance/))
- **Single instance and open-with** — `gui/instance` keeps one running copy per
  user and hands a second launch's files and URLs to it. `App.OnOpen` also gets
  files opened from Finder and custom-scheme links on macOS
  ([`examples/single_instance/`](examples/single_instance/))
- **Hold-to-action button** — `ButtonCfg.HoldDuration` makes a button fire only
  after a press and hold. The fill sweeps across the button, and an early
  release cancels. A screen reader press fires at once. A guard for delete and
  wipe actions that is lighter than a confirm dialog
  ([`examples/hold_button/`](examples/hold_button/))
- **Developer tools** — time-travel debugging, headless testing, headless
  rendering, layout inspection, and pixel-level regression testing. A key
  inspector shows what every key press reports on your keyboard layout
  ([`examples/key_inspector/`](examples/key_inspector/))
- **A complete app to start from** — a small order manager with a title bar of
  its own, a sidebar, cards, charts, tables and a dialog, in a light and a dark
  theme ([`examples/coffee_shop_demo/`](examples/coffee_shop_demo/))

![gallery](assets/gallery.png)

### Go-Gui ecosystem

Build on a collection of composable Go libraries that share the same rendering
pipeline and event system.

- **go-charts** — Interactive chart widgets.
  https://github.com/go-gui-org/go-charts
- **go-edit** — Code editor widget. https://github.com/go-gui-org/go-edit
- **go-map** — SMIL map widgets. https://github.com/go-gui-org/go-map
- **go-term** — Embeddable terminal emulator.
  https://github.com/go-gui-org/go-term
- **go-webview** — Web pages in a native window beside a Go-Gui window.
  https://github.com/go-gui-org/go-webview
- **go-video** — Video playback with the operating system's codecs.
  https://github.com/go-gui-org/go-video
- **go-glyph** — Text rendering engine. https://github.com/go-gui-org/go-glyph

### Example applications

- **go-kite** — Desktop Bluesky client. https://github.com/go-gui-org/go-kite
- **go-speedtest** — Network speed test with a live dashboard.
  https://github.com/go-gui-org/go-speedtest

---

## Under the Hood

Hybrid immediate-mode UI with a retained widget tree. No virtual DOM, no diffing
— each frame rebuilds the UI from your view function, then the framework handles
layout, rendering, input, and state persistence.

```text
View fn → generateViewLayout() → Layout tree
  → layoutArrange() (Fit/Fixed/Fill sizing)
  → renderLayout() (emits into w.renderers)
  → Backend (Metal on macOS; native GL on Linux/Windows; WebGL/WASM on web)
```

One typed state slot per window (`gui.State[T](w)`), plus per-widget internal
state via `StateMap`. See [`docs/architecture.md`](docs/architecture.md) for the
full pipeline, event dispatch, and backend layer.

### Full control

Every convenience form forwards to the matching `Cfg` struct. Use it when you
need the knobs — fonts, colors, sizing, padding, events:

```go
w := gui.NewWindow(gui.WindowCfg{
    State:     &App{},
    Title:     "Counter",
    Width:     300,
    Height:    150,
    MinWidth:  200, // the OS stops the resize drag here
    MinHeight: 120,
    OnInit:    func(w *gui.Window) { w.SetView(mainView) },
})

gui.Button(gui.ButtonCfg{
    ID:      "counter",
    Content: []gui.View{gui.Text(gui.TextCfg{Text: "Click Me"})},
    Padding: gui.NewPadding(8, 16, 8, 16), // overrides Theme.PaddingButton
    OnClick: func(ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Clicks++
    },
})
```

---

## Installation

Requires **Go 1.26+**. The desktop builds need no C toolchain: macOS, Linux and
Windows build fully cgo-free (`CGO_ENABLED=0 go build ./...`). macOS needs an
Apple silicon Mac (darwin/arm64); Intel Macs are not supported. The desktop
backends are native: Metal on macOS, X11 + EGL on Linux, Win32 + WGL on Windows.
Text shaping and rasterization are pure Go via go-glyph. On a Wayland desktop,
Linux apps use a native Wayland backend; `GOGUI_WAYLAND=0` keeps X11 (see
`docs/deployment.md`). On a Linux machine without a GPU, the X11 and Wayland
backends draw on the CPU with go-gui's own renderer instead of Mesa's llvmpipe;
`GOGUI_RENDERER=gl` or `soft` overrides the choice. On native Wayland only
`GOGUI_RENDERER=soft` runs with no GL library installed: with the variable unset
the backend loads EGL to make the choice, and an EGL that fails to load falls
back to X11. On Windows, an app whose first window gets no usable OpenGL
context, as in a VM or RDP session without a GPU driver, draws on the CPU with
the same renderer. `GOGUI_RENDERER=gl` reports the error instead, and
`GOGUI_RENDERER=soft` draws on the CPU with no OpenGL loaded at all.

Text keeps its exact glyph outlines by default. To snap text stems to whole
pixels, set `WindowCfg.EnableTextHinting` or call `Window.SetTextHinting(true)`.
The snap runs only at a fractional display scale, such as 125% or 150%. The 4x
multisample antialiasing (MSAA) has no setting. It smooths only SVG paths and
other triangle meshes, and does not change text or rectangle borders.

```bash
go get github.com/go-gui-org/go-gui
```

See the
[Installation Guide](https://github.com/go-gui-org/go-gui/wiki/Installation) for
platform-specific instructions.

### Showcase downloads

| Platform       | Download                                                                                       |
| -------------- | ---------------------------------------------------------------------------------------------- |
| Browser (WASM) | [**Open Showcase**](https://go-gui-org.github.io/showcase/) — zero install, instant evaluation |
| macOS          | [Go-Gui-Showcase-<version>.dmg](https://github.com/go-gui-org/go-gui/releases)                 |
| Linux          | [go-gui-showcase-<version>-linux-amd64.tar.gz](https://github.com/go-gui-org/go-gui/releases)  |
| Windows        | [go-gui-showcase-<version>-windows-amd64.zip](https://github.com/go-gui-org/go-gui/releases)   |

See [Deploying your app](docs/deployment.md) to ship your own `.app`/`.dmg`,
icon-embedded `.exe`, or menu-installable Linux tarball.

---

## Contributing

1. Install **Go 1.26+** (no C toolchain needed for desktop; iOS/Android and
   optional `-tags hunspell` need one — see [Installation](#installation)).
2. Clone the repo.
3. Run tests and lint:

```bash
go test ./...
go vet ./...
make lint
```

4. Open a pull request with a clear description of the change.

---

![Digital Rain Screenshot](assets/digital-rain.png)

## Roadmap

Planning lives in [GitHub Issues](../../issues) and the go-gui-org project
board, not a checked-in roadmap file. Browse open issues for current and planned
work.

---

## Debugging

Set `GOGUI_DEBUG=1` (or `gui.Debug(true)`) to audit every frame for duplicate
widget IDs and opt-in focusable shapes without IDs (focusable-by-default
controls take a generated ID when `ID` is empty). `gui.DebugCategories` enables
each class of finding — duplicates, missing IDs, unconsumed events, listbox
virtualization, over-stop gradients, unresolved state keys, unclaimed focus IDs,
stamp drift, dropped callbacks and links, refused window features —
independently. Set `GOGUI_DEBUG_REBUILDS=1` to log why each frame rebuilds;
`GOGUI_DEBUG=1` does not turn this on, because it logs normal operation.

Two more variables help with tests and manual runs. `GOGUI_DEVICE_SCALE=2` uses
that device scale in place of the monitor's, so 2x layout and text bugs show on
a 1x monitor. `GOGUI_EMULATE_CLIPBOARD=1` keeps the clipboard and the PRIMARY
selection inside each window, so the system clipboard does not change;
`GOGUI_CLIPBOARD_TEXT` sets the text it holds at the start. See the
[Debugging](https://github.com/go-gui-org/go-gui/wiki/Debugging) wiki page.

## License

[MIT](LICENSE)

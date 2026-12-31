# Frameless

> **Framework:** system, platform **Description:** Window with no native title
> bar or border, moved and resized by the app through native gestures.

![Preview](screenshot.png)

<!-- explorer: tags=system,platform category=system run=go -->

---

## Run

```sh
go run ./examples/frameless/
```

Add `-hidden-titlebar` to run the content the window's full height, drawing the
app's own header where the title bar was. Windows keeps the standard frame and
drops only the caption; X11 and Wayland drop the frame entirely. On macOS the
window controls stay and float over the header; on Windows, X11 and Wayland
`gui.WindowControls` draws them. `WindowCfg.TitlebarHeight` gives the header's
height, so macOS centers its buttons in it:

```sh
go run ./examples/frameless/ -hidden-titlebar
```

## What it demonstrates

`WindowCfg.Decorations` selects the native frame. `DecorationNone` removes it
completely, so the app draws its own header and supplies the gestures the frame
used to provide:

- The header strip sets `OnMouseDown: gui.TitlebarPress`, which hands the move
  to the OS. Window snapping and edge tiling keep working, except on Windows
  with an old Intel OpenGL driver. A double-click maximizes the window, and a
  second one restores it.
- The corner grip calls `Window.StartWindowResize(gui.EdgeBottomRight)`. macOS
  needs no grip, because a borderless window still resizes from any edge, so the
  call is a no-op there.
- The header buttons call `Window.Minimize`, `Window.Maximize` and
  `Window.Restore`. The label reads `Window.IsMaximized`, so it stays right when
  the user maximizes through the OS.

See `main.go` for the implementation.

# Multi Window

> **Framework:** system **Description:** Two windows with independent state and
> cross-window messaging. Shows runtime window creation.

![Preview](screenshot.png)

<!-- explorer: tags=system category=system run=go -->

---

## Run

```sh
go run ./examples/multi_window/
```

## What it demonstrates

Two windows with independent state and cross-window messaging. Shows runtime
window creation.

"Open New Window" puts the new window beside the main window: on the right, or
on the left when there is no room. `Window.Screen`, `Window.FrameInsets` and
`Window.Position` give the numbers, and `besidePoint` does the arithmetic. Web
gives none of them, and Wayland gives no position or frame. The OS then places
the window.

See `main.go` for the implementation.

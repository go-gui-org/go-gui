# Native Menu

> **Framework:** system, platform **Description:** Native macOS menubar with
> auto-wired Edit menu and command integration. Platform-specific example.

![Preview](screenshot.png)

<!-- explorer: tags=system,platform category=system run=go -->

---

## Run

```sh
go run ./examples/native_menu/
```

## What it demonstrates

Native macOS menubar with auto-wired Edit menu and command integration.
Platform-specific example.

The menus that go-gui adds (the app menu, Edit and Window) have the texts of the
app's locale and follow `gui.SetLocale`. The menus in `NativeMenubarCfg.Menus`
are the app's own: after a change of locale, call `App.SetNativeMenubar` again
with the new texts. macOS names Undo, Redo and the entries it adds itself, in
the language it picked for the app at the start.

See `main.go` for the implementation.

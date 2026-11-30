# Hold Button

> **Framework:** input, feedback **Description:** A hold-to-action button. The
> action fires only after the user presses and holds until the fill is full.

![Preview](screenshot.png)

<!-- explorer: tags=input,feedback category=input run=go -->

---

## Run

```sh
go run ./examples/hold_button/
```

## What it demonstrates

A guard for a destructive action that is stronger than a click and lighter than
a confirm dialog. Set `ButtonCfg.HoldDuration`:

```go
gui.Button(gui.ButtonCfg{
    ID:           "delete",
    Variant:      gui.ButtonDanger,
    Label:        "Hold to delete",
    HoldDuration: 1200 * time.Millisecond,
    OnClick: func(ctx gui.EventCtx) {
        deleteItem()
        ctx.Consume()
    },
})
```

- Press and hold the button. The fill sweeps from left to right. `OnClick` fires
  once, when the fill reaches the right edge.
- Release early, move the pointer off the button, or lose focus. The fill drains
  back in about 150 ms and `OnClick` does not fire.
- Tab to the button and hold Space. It fills the same way. Enter does nothing.
- A screen reader's press action fires `OnClick` at once, because it cannot
  hold.

See `main.go` for the implementation.

Capture the pointer for a drag. `Window.MouseLock` sends the mouse events of the
window to your callbacks until you unlock it, even when the pointer leaves the
widget that started the drag. Use it for a slider-like drag, a splitter handle,
a draw tool, or a reorder.

The lock is a window-level state: one lock at a time. A new `MouseLock` replaces
the old one.

## Usage

Take the lock in a press handler. Release it in `MouseUp`.

```go
OnClick: func(ctx gui.EventCtx) {
    // The press position is shape-local here. The lock reports window
    // coordinates, so keep the origin of the shape to convert.
    ox, oy := ctx.Layout.Shape.X, ctx.Layout.Shape.Y
    ctx.Window.MouseLock(gui.MouseLockCfg{
        MouseMove: func(ctx gui.EventCtx) {
            x := ctx.Event.MouseX - ox
            y := ctx.Event.MouseY - oy
            // update the drag from x and y
            ctx.Consume()
        },
        MouseUp: func(ctx gui.EventCtx) {
            ctx.Window.MouseUnlock()
            ctx.Consume()
        },
    })
    ctx.Consume() // the press started the drag; no parent may take it
},
```

`examples/particles` uses this pattern.

## Callbacks

| Field     | Signature      | Runs when                                              |
| --------- | -------------- | ------------------------------------------------------ |
| MouseDown | func(EventCtx) | A press happens while locked; replaces normal dispatch |
| MouseMove | func(EventCtx) | The pointer moves while locked                         |
| MouseUp   | func(EventCtx) | A button is released while locked                      |
| Cancel    | func(*Window)  | The drag ends with no release (see below)              |

Nothing unlocks for you. `MouseUp` must call `MouseUnlock`, or the lock stays
and every later move keeps driving the drag. A lock that sets only `Cancel` does
not count as locked: set at least one of the other three.

While the lock holds, moves and releases go to the callbacks only. A press goes
to `MouseDown` when it is set. Without `MouseDown`, a press reaches the widgets
as usual, except the press of another button while the button that took the lock
is still down: the lock drops it, and its release as well.

## Coordinates

In a lock callback, `MouseX` and `MouseY` are window coordinates. This differs
from `OnClick`, which gives coordinates local to the shape. Subtract the `X` and
`Y` of the shape, read when you took the lock, to get a shape-local position.

A lock taken while a press is dispatched inside a view transform
(`ContainerCfg.Transform`) gets its coordinates in the frame of that view, so a
drag there follows the pointer as drawn.

## Which Button Owns the Lock

The lock belongs to the button whose press took it. While that button is down,
the releases of other buttons do not reach `MouseUp`. A lock taken with no
button held, such as one taken by an assistive press, gets every release.

## Cancel

`MouseUp` is not called when the platform takes the mouse away mid-drag (a
system dialog, a lock screen, another process, or a touch taken by a second
finger). The backend then calls `Window.MouseCancel`. It unlocks and runs
`Cancel`. Put the undo of a half-done drag in `Cancel`, for example a pending
drop or a pressed flag. A release would commit the drag, and a cancel must not.
`Cancel` is optional: the lock ends either way. `Cancel` gets the `*Window`
only, because there is no event to carry.

Call `MouseCancel` from your own code to end a drag, for example on the Escape
key. It runs `Cancel` too.

## API

| Function                       | Description                                              |
| ------------------------------ | -------------------------------------------------------- |
| Window.MouseLock(MouseLockCfg) | Take the lock; replaces any lock                         |
| Window.MouseUnlock()           | Release the lock; does not run `Cancel`                  |
| Window.MouseCancel()           | Release the lock and run `Cancel`; no-op when not locked |

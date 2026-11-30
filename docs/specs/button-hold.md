# Spec: hold-to-action button

Issue: none; PR #1397. Status: **implemented** (unreleased).

## Problem

A destructive action (delete, wipe, revoke) needs a guard that is stronger than
a click and lighter than a confirm dialog. The common answer is hold-to-action:
press and hold, a fill sweeps across the button, and the action fires when the
fill is full. Go-Gui had no such control. An app had to build it from
`OnMouseDown`, a mouse lock and an animation, and most would miss the cancel
cases (drag off, lost capture, lost focus) and the keyboard.

## Decision

One field, `ButtonCfg.HoldDuration time.Duration`. Zero is a plain button.

```go
gui.Button(gui.ButtonCfg{
    ID:           "delete",
    Variant:      gui.ButtonDanger,
    Label:        "Hold to delete",
    HoldDuration: 1200 * time.Millisecond,
    OnClick:      deleteItem,
})
```

Rules:

- **Fire.** `OnClick` fires once, when the fill reaches the right edge. It does
  not fire on the press. A synthetic mouse-down event is passed, so a handler
  that reads `ctx.Event` (a `CommandButton`'s does) works.
- **Cancel.** A release before the end, a pointer that leaves the button, a lost
  mouse capture (`MouseCancel`), a lost focus (Space hold), a window blur,
  Escape and a button that turns `Loading` all cancel. The fill drains from
  where it is to 0 in 150 ms with `EaseOutCubic`.
- **Keyboard.** Space down on the focused button starts a hold, Space up
  cancels. Enter does nothing, because a guard that Enter bypasses guards
  nothing. A key repeat is ignored.
- **Assistive technology.** The AT press action fires `OnClick` at once. It is
  deliberate and cannot hold.
- **Never starts** when `Disabled`, `Loading`, or with no `OnClick`.
- **One hold per window.** A pointer or Space key holds one button at a time.
- **Sound.** The click cue plays on completion, not on the press.
- **Gone while held.** The action looks the button up by ID again. A button that
  left the tree or went disabled fires nothing.

### Mechanics

- State is one struct, `viewState.hold` (`gui/view_button_hold.go`): the button
  ID, the caller's `OnClick`, the progress, flags, the button rect at the press
  and a reused gradient buffer. No map.
- `Button` swaps `OnClick` for `buttonHoldPress`, a plain func, and keeps the
  caller's `OnClick` in `shapeButtonColors.holdAction`. It turns off
  `ClickOnSpace` and `ClickOnEnter` and sets `OnKeyDown` and `OnKeyUp`. No
  closure is built per frame.
- A press takes the mouse lock (`MouseMove`, `MouseUp`, `Cancel`) and starts a
  linear `TweenAnimation` from 0 to 1. An early exit replaces it, under the same
  animation ID, with the drain tween. A press costs one tween, plus one on an
  early release.
- `buttonAmendLayout` paints the fill. It writes four gradient stops (`fill@0`,
  `fill@p`, `base@p`, `base@1`), left to right, into the shape. The stops live
  in `viewState.hold`, so painting a frame allocates nothing.
- The base is the pressed color. The fill is the pressed color moved one more
  OKLCH lightness step (`accentShift`), so it follows caller colors, variants
  and themes. There is no new theme color role.
- The fill ends in `holdFillDone`, which runs from the command queue, outside
  the frame lock, so the action may call any window API.

### Known limits

- A release in the same frame that the fill completes cancels the hold. The
  completion is queued, and the release wins. Counting it as a fire was
  rejected: it would need a second state for "filled, not yet fired" and gains
  one frame of grace.
- The drag-off check uses the button rect at the press. If the button moves
  during the hold (a scroll), the check uses the old place.
- No progress value for assistive tech yet. A screen reader sees a plain button
  while it is held.
- The hold has no default duration constant. The caller picks it. About 1.2
  seconds works for delete.

## Testing

- `gui/view_button_hold_test.go`: fires once at full duration, early release
  drains, drag off, move inside, `MouseCancel`, Space hold, Space repeat, early
  Space up, focus loss, Enter, `Loading` and `Disabled`, zero duration, AT
  press, the painted gradient, a removed button, and zero allocations to paint a
  frame.
- `gui/golden_cases_test.go`: `button_hold_fill` and `button_hold_drain` in both
  themes.
- `examples/hold_button/main_test.go`: a full hold removes the item, an early
  release keeps it.

## Rejected Approaches

- **`HoldButton(HoldButtonCfg)` as a new widget.** It duplicates about 40
  `ButtonCfg` fields, or embeds the whole Cfg, so there are two ways to build a
  button and the two drift apart.
- **No gui support, an example only.** The hard parts (mouse-lock cancel, Space
  hold, drag off, lost focus) are the ones that should not be written by each
  app.
- **A `Float` child for the fill.** A float child draws after the label and
  covers it. `AmendLayout` cannot size an element that has children.
- **A new theme color role for the fill.** It is derived from the pressed color,
  so caller colors work too.
- **Fire on Enter.** It would let the keyboard bypass the guard.
- **Ignore the AT press.** It would make the action unreachable for a screen
  reader user. The AT press is deliberate, so it fires.

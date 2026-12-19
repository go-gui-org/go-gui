# Anchored overlay API

Issue #1575 (parent #1415, items 26, 45, 46, 49, 50). Status: **step 2 in
progress** (Popover merged, MenuButton built, docs pending).

- **Extends:** `gui/view_context_menu.go`, `gui/view_command_palette.go`,
  `gui/view_dialog.go`, `gui/window_event.go` (`dismissPopups`)
- **Breaking:** no. All changes are additive.

## Problem

Five missing or uneven widgets share one need: a view that floats next to an
anchor and closes in a predictable way.

| Item | Widget                | Gap today                                        |
| ---- | --------------------- | ------------------------------------------------ |
| 49   | Popover               | Does not exist.                                  |
| 46   | MenuButton            | Does not exist. Menus open only from ContextMenu |
| 26   | Menu radio / checkbox | `MenuItemCfg` has no checked state or a11y role  |
| 45   | Alert                 | `w.Dialog` paints no curtain. No alert type.     |
| 50   | Drawer                | Does not exist.                                  |

Three overlays already work (ContextMenu, CommandPalette, Select). Each has
inline view code, library-owned open state and its own Show/Dismiss calls. They
do not share one Cfg shape, so each new overlay would invent its own.

## Design

One embedded struct, `OverlayCfg`, holds the shared fields: placement, offset,
dismiss flags, `OnDismiss` and `FloatZIndex`. Each overlay widget embeds it.
Reads stay flat (`cfg.Placement`), like `A11YCfg`.

Non-modal overlays (Popover, MenuButton) are inline views. Open state lives in a
`StateMap` keyed by widget ID, as in ContextMenu. Each has
`XShow/XDismiss/XIsOpen(id, w)`. Popover closes when focus leaves the panel (a
focus-moving press outside, or Tab) with `DismissOutside`. It does not use
`dismissPopups`, which clears on any press, including one inside the panel, and
it does not close on window blur. ContextMenu-style anchoring uses
`floatAnchorBox`.

Modal overlays (Alert, Drawer) use the existing dialog slot (`w.dialogCfg`).
They get Escape, the focus trap and focus return from the dialog code. No second
modality engine is added.

### Exported surface

- `OverlayCfg`, `Placement` (12 values mapped to Anchor/TieOff pairs),
  `DismissReason`.
- `Popover`, `PopoverCfg` and `PopoverShow/Dismiss/IsOpen`.
- `MenuButton`, `MenuButtonCfg` and `MenuButtonShow/Dismiss/IsOpen`.
- `MenuItemCfg.Check` (`MenuCheckKind`: none, checkbox, radio) and
  `MenuItemCfg.RadioGroup`. Constructors `MenuItemCheck`, `MenuItemRadio`.
- `DialogCfg.CurtainColor` (opt-in), `DialogAlert`, `w.Alert`.
- `DrawerCfg`, `w.Drawer`, edges `DrawerStart/End/Top/Bottom`.

## Candidates considered

| Design                                        | Alloc cost                             | Surface                    | Migration | Misuse failure                                       |
| --------------------------------------------- | -------------------------------------- | -------------------------- | --------- | ---------------------------------------------------- |
| **A. Embedded `OverlayCfg` + inline widgets** | One map entry per open overlay         | Cfg, enums, Show/Dismiss   | None      | Show needs an explicit ID. Bad placement auto-flips. |
| B. Window overlay stack                       | Closure + slice entry per open overlay | `OpenOverlay/CloseOverlay` | None      | Typo in anchor ID floats at 0,0, one frame late.     |
| C. Controlled-only (`Open bool`)              | None                                   | Enums only                 | None      | App forgets to clear `Open`. Overlay cannot close.   |

**Picked: A.** It matches the three working overlays and reuses their dismiss,
anchor and focus code.

## Rejected Approaches

- **B, window overlay stack.** It copies the dialog's routing, focus and hover
  rules (the source of #810 and #1242) for a second, N-deep stack. Anchor lookup
  from the last frame is one frame late and fails silently on a typo.
- **C, controlled-only.** It is the only overlay API in the repo that cannot
  close itself. Every caller would write the same state slot. It can be added
  later on top of A as an optional `Open Opt[bool]`.
- **Inline modal Drawer with its own focus trap.** Tab, hover and the
  interaction cut would escape it unless the dialog code is copied.
- **Move ContextMenu and Tooltip onto `OverlayCfg` in this work.** It changes
  sibling call sites and adds no behavior. Open a follow-up issue if wanted.
- **Curtain on every dialog by default.** It changes the look of every existing
  dialog and every dialog golden. `CurtainColor` is opt-in. Alert and Drawer set
  it from the theme `backdropColor`.

## Phasing

Two PRs. Each PR carries its own `CHANGELOG.md` entry, showcase entry,
`examples/showcase/docs/widget_*.md` row, wiki text,
`TestAutoIDEveryWidgetTwiceHasNoDuplicates` row, and golden cases in dark and
light.

| PR  | Steps                                                               | Status |
| --- | ------------------------------------------------------------------- | ------ |
| 1   | 1. `OverlayCfg`, `Placement`, `DismissReason`, Popover (49) + tests | built  |
|     | 2. MenuButton (46)                                                  | built  |
|     | 3. Menu radio / checkbox items (26)                                 | built  |
| 2   | 4. `DialogCfg.CurtainColor`, `DialogAlert`, `w.Alert` (45)          | built  |
|     | 5. Drawer (50)                                                      | built  |

Step 2 notes: the menu panel is the focus target (its ID is the popup ID the
popover state watches), so `menu()` keeps its own keyboard handling. The widget
borrows Popover's state, focus-loss close and focus save. `menu`'s `onEscape`
hook closes it with focus restore. A pick closes first, then runs the app's
`Action`, then `OnDismiss(DismissSelect)`. The trigger is a library-built
Button, with Down opening through an unexported `ButtonCfg.onKeyDown`.

Step 5 notes: `w.Drawer(DrawerCfg)` fills a `DialogCfg` of type `DialogDrawer`.
The layer root (the `reservedDialogID` shape) is the curtain: a window-sized
float with the curtain color and the click-outside handler. The panel is an
in-flow child of it, pushed to one edge by the root's alignment. A first build
made the panel a float that lifted to its own layer; review showed the dialog's
focus walk and Escape bubbling assume the content sits in the root's subtree, so
a lifted panel got neither. `dialogLayerIndex`, `dialogRoute` and the focus code
are unchanged. The root and panel are built in a `ViewFunc` that reads the
window size, as the palette backdrop does. The panel consumes its own clicks, so
a click inside never reaches the curtain. The `DialogCfg` fields for edge, size
and curtain click are unexported: apps use `w.Drawer`. Rejected: a second drawer
slot with its own routing, an inline non-modal drawer (Tab, hover and clicks
would reach the app), dismiss on curtain click for every dialog (it would change
existing dialogs). The slide animation was first left out, then added: see the
slide note below.

Step 5 slide note: the panel is laid out at rest on every frame, and a tween
(`hidden`, 1 to 0 on open, 0 to 1 on close) shifts the finished boxes in the
panel's `AmendLayout` with `shiftLayoutXY`. Nothing is resized, so wrapped text
and fill children do not reflow while it slides. The curtain fades with it. A
slide is not a size change: animating the width would re-wrap the content on
every frame, which is what the user asked to avoid. Escape and a curtain click
slide out and then close (`dialogClose`); `DialogDismiss` from the app closes at
once. A drawer number (`drawerSeq`) keeps a late slide from closing a later
dialog. A window that asks for reduced motion gets no slide.

Step 4 notes: the curtain is its own window-sized float layer injected just
under the dialog in `layoutArrange`, so the dialog layer, `dialogLayerIndex` and
`dialogRoute` are unchanged. It only paints. Alert is `DialogAlert` plus
`w.Alert(AlertCfg)`, with `Level` as the existing `NativeAlertLevel` (info,
warning, critical), because `AlertInfo` and `AlertWarning` already name those.
The icon is hidden from the accessibility tree and the role stays dialog (no
alert-dialog role exists). Rejected: a wrapper holding curtain and card (the
dialog layer would no longer be the `reservedDialogID` layer, breaking focus and
routing), a separate alert slot, a success level (the native levels are three).

Step 3 notes: the shape changed from the plan. `MenuItemCfg.RadioGroup` is
dropped: the app owns `Checked` (as with `Checkbox` and `Radio`), so a group
name would do nothing. `Check` (`MenuCheckKind`) and `Checked` stay, with
`MenuItemCheck` and `MenuItemRadio`. `menuBuild` sets a gutter on every item of
a submenu level that holds a check item; an unchecked item draws a space to keep
the width, and the gutter is hidden from the accessibility tree. The a11y role
stays menu item (the checkbox and radio roles are form controls and not valid
inside a menu) and a checked item adds `AccessStateChecked`. The web backend
maps it to `aria-checked`; the macOS and Windows backends do not map it for a
menu item yet (follow-up). A pick closes the menu. The native macOS menubar
(`NativeMenuItemCfg.Checked`) is not mapped yet. Rejected: library-owned check
state (two sources of truth), a new `menuitemcheckbox` role (a mapping in every
backend).

Step 1 tests: Escape closes, a focus-moving outside press closes, focus loss
closes, focus returns to the trigger.

## Open questions

None. Decided 2026-12-18: design A, opt-in curtain, two PRs, spec now.

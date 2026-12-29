# Polished App

> **Framework:** layout, theme, app **Description:** A small complete app with a
> finished look: sidebar, cards, charts, tables and a dialog, in a light and a
> dark theme.

![Preview](screenshot.png)

<!-- explorer: tags=layout,theme,app category=app run=go -->

---

## Run

```sh
go run ./examples/polished_app/
go run ./examples/polished_app/ -dark -page orders
```

## What it demonstrates

The app manages the orders of a made-up coffee roastery.

- **Shell:** a title bar of its own with back and forward, and a sidebar that
  shrinks to icons in a narrow window.
- **Cards:** a status bar, a list of what needs attention, charts and recent
  activity. Two cards stand below each other when there is no room for both.
- **Tables:** search, filter, sorting, selection, row menus, optional columns
  and compact rows. Columns drop out by rank when the window gets narrow. The
  details of an order open next to the list, or in its place.
- **Dialog:** a form that shows what is wrong next to the field.
- **Keyboard:** the pages in the sidebar, the rows of a table and the items of a
  menu are one Tab stop each. The arrow keys, Home and End move in them. Enter
  opens an order, the orders of a customer or the menu of a coffee. Space
  selects an order, and the menu key or Shift+F10 opens the menu of a row.

## How it works

- `theme.go` makes both themes from the stock ones. It sets colors, text steps,
  spacing and radius once, and the views read them back as roles. The few colors
  without a role travel with the theme through `gui.WithExt`.
- `kit.go`, `controls.go` and `menu.go` combine stock widgets into the parts
  that the pages share, such as a card, a badge or a menu with icons.
- `table.go` is a generic table, and `list_page.go` adds the toolbar above it.
  `lists.go` and `orders.go` use them.
- `confirm.go` asks before something is lost.
- `shell.go` has the title bar, the sidebar and the frame of a page.
  `dashboard.go`, `reports.go`, `settings.go` and `order_form.go` have the other
  views.
- `app.go` holds the state and the actions, `data.go` the types and `sample.go`
  the made-up data.

## Gaps

Places where a stock widget did not fit, and what the example does instead:

- **Table:** the columns of `gui.Table` do not stretch to its width. The table
  here is built on `gui.VirtualList`.
- **Menu:** `gui.MenuButton` closes when the user ticks an item, and an item
  with an icon needs a `CustomView`, which loses the stock padding. The menus
  here are a `gui.Popover` with a list.
- **Question before an action:** the buttons of a `gui.DialogConfirm` are always
  Yes and No. The dialogs here name the action, so they are custom ones.
- **Badge:** `gui.Badge` can have a tinted fill, but no border. The badges here
  are rows.
- **Search field:** `gui.Input` has no shadow, so a box behind it draws one.
- **Text in a row:** `gui.OpticalCenterText` centers each text by its own
  letters, so neighbors can miss a common baseline. `centerCapitals` in `kit.go`
  works around it.
- **Charts and the fade below the cards:** they are plain boxes on a
  `gui.Canvas`.

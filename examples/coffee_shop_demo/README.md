# Coffee Shop Demo

> **Framework:** layout, theme, app **Description:** A small complete app with a
> finished look: sidebar, cards, charts, tables and a dialog, in a light and a
> dark theme.

![Preview](screenshot.png)

<!-- explorer: tags=layout,theme,app category=app run=go -->

---

## Run

```sh
go run ./examples/coffee_shop_demo/
go run ./examples/coffee_shop_demo/ -dark -page orders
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
  menu are one Tab stop each. The arrow keys, Home and End move in them, and
  PageUp and PageDown in a table. A menu opens on Up and Down too and wraps at
  its ends. Enter opens an order, the orders of a customer or the menu of a
  coffee. Space selects an order, and the menu key or Shift+F10 opens the menu
  of a row.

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

- **Table:** `gui.Table` can give its columns the free width
  (`TableCfg.ColumnFlex`). The table here stays custom, because its columns drop
  out by rank when the window gets narrow and its rows have their own keyboard
  cursor and selection.
- **Menu:** `gui.MenuButton` closes when the user ticks an item, and an item
  with an icon needs a `CustomView`, which loses the stock padding. The menus
  here are a `gui.Popover` with a list
  ([#1745](https://github.com/go-gui-org/go-gui/issues/1745)).
- **Badge:** `gui.Badge` can have a tinted fill, but no border. The badges here
  are rows ([#1746](https://github.com/go-gui-org/go-gui/issues/1746)).
- **Search field:** `gui.Input` has no shadow, so a box behind it draws one
  ([#1748](https://github.com/go-gui-org/go-gui/issues/1748)).
- **Charts and the fade below the cards:** they are plain boxes on a
  `gui.Canvas` ([#1750](https://github.com/go-gui-org/go-gui/issues/1750)).

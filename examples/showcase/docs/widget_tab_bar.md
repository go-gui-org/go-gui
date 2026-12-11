A strip of tabs with keyboard navigation (Left/Right/Home/End). The bar draws
the tabs only: the app builds the content for the selected tab. Controlled
component: Selected is owned by app state and updated through OnSelect. The tab
strip is one tab stop; side views keep their own focus. Supports drag-reorder.

## Usage

```go
gui.TabBar(gui.TabBarCfg{
    ID:       "tabs",
    Selected: app.Tab,
    Items: []gui.TabBarItem{
        {ID: "general", Label: "General"},
        {ID: "advanced", Label: "Advanced"},
    },
    OnSelect: func(id string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Tab = id
    },
})
```

Start `app.Tab` with a real tab ID. An unknown ID shows the first enabled tab as
selected, but your content switch still sees the unknown ID.

## Variants

Set `Variant` to select the look.

| Variant      | Look                                             | `ColorsTab.Selected` is |
| ------------ | ------------------------------------------------ | ----------------------- |
| TabUnderline | Labels on a baseline, accent line (default)      | the accent line         |
| TabLifted    | The selected tab is a folder tab, open downwards | the fill of that tab    |
| TabBoxed     | Filled, bordered boxes, as `TabControl`          | the fill of that tab    |

For `TabLifted`, put the content directly under the bar, with no gap, and give
it the color of the selected tab (the theme panel color by default). `TabLifted`
ignores the bottom value of `Padding`.

## Tab Width

Set `TabWidth` to select how wide the tabs are.

| TabWidth        | Each tab is                                          |
| --------------- | ---------------------------------------------------- |
| TabWidthContent | As wide as its label needs (default)                 |
| TabWidthEqual   | As wide as the widest tab. The strip can have a rest |
| TabWidthStretch | A share of the strip. Equal when there is room       |

## Overflow

Set `Overflow` to select what the bar does when its tabs do not fit.

| Overflow  | Behavior                                                                     |
| --------- | ---------------------------------------------------------------------------- |
| TabScroll | The strip scrolls sideways and shows a newly selected tab (default)          |
| TabMenu   | Tabs that do not fit move to a menu. The selected tab stays                  |
| TabShrink | Tabs get narrower, down to `MinTabWidth`, and long labels end in an ellipsis |

With `TabMenu`, Alt+Down on the focused bar opens the menu and Escape closes it.

`TabScroll` has no scrollbar. Scroll it with a trackpad, with Shift and the
mouse wheel, or select tabs with the arrow keys.

With `TabShrink`, tabs that still do not fit at `MinTabWidth` are cut off.

## Leading and Trailing Views

Put views at the two ends of the bar, such as a "new tab" button or a menu.

```go
gui.TabBar(gui.TabBarCfg{
    ID:       "tabs",
    Selected: app.Tab,
    Items:    items,
    OnSelect: onSelect,
    Trailing: []gui.View{
        gui.Button(gui.ButtonCfg{
            ID:      "new-tab",
            Content: []gui.View{gui.Text(gui.TextCfg{Text: "+"})},
            OnClick: onNewTab,
        }),
    },
})
```

The views stay in place when the tabs scroll or overflow. Each takes the width
it needs, and the tabs take the rest. A focusable side view is a tab stop of its
own. The bar's ID does not scope their IDs, but the scopes around the bar do:
the button above is `new-tab`, or `panel:new-tab` when the bar is inside a
container with the ID `panel`. A disabled bar disables them.

## Reorderable Tabs

```go
gui.TabBar(gui.TabBarCfg{
    ID:          "tabs",
    Reorderable: true,
    Items:       items,
    Selected:    app.Tab,
    OnSelect:    onSelect,
    OnReorder: func(movedID, beforeID string, ctx gui.EventCtx) {
        // reorder items in app state
    },
})
```

## TabBarItem

| Property | Type   | Description      |
| -------- | ------ | ---------------- |
| ID       | string | Tab identifier   |
| Label    | string | Tab header text  |
| Disabled | bool   | Disable this tab |

## Key Properties

| Property      | Type         | Description                                   |
| ------------- | ------------ | --------------------------------------------- |
| ID            | string       | Identifier; empty takes a generated one       |
| Items         | []TabBarItem | Tab definitions                               |
| Leading       | []View       | Views at the start of the bar                 |
| Trailing      | []View       | Views at the end of the bar                   |
| Variant       | TabVariant   | Look (default TabUnderline)                   |
| TabWidth      | TabWidth     | Tab widths (default TabWidthContent)          |
| Overflow      | TabOverflow  | Overflow policy (default TabScroll)           |
| MinTabWidth   | float32      | TabShrink floor (zero selects the 48 default) |
| Selected      | string       | Active tab ID                                 |
| Sizing        | Sizing       | Combined axis sizing (default FillFit)        |
| Reorderable   | bool         | Enable drag-reorder of tabs                   |
| FocusDisabled | bool         | Opt out of focus                              |
| Disabled      | bool         | Disable interaction                           |
| Invisible     | bool         | Hide without removing from layout             |
| Spacing       | Spacing      | Gap between tabs                              |

## Appearance

| Property          | Type      | Description                                                                              |
| ----------------- | --------- | ---------------------------------------------------------------------------------------- |
| Color             | Color     | Strip background                                                                         |
| ColorBorder       | Color     | Strip border color                                                                       |
| ColorsTab         | ColorSet  | Tab per-state colors: Base, Hover, Click, Focus, Border, BorderFocus, Selected, Disabled |
| Padding           | Padding   | Strip padding                                                                            |
| PaddingTab        | Padding   | Individual tab padding                                                                   |
| SizeBorder        | Border    | Strip border width                                                                       |
| SizeTabBorder     | Border    | Tab button border width                                                                  |
| Radius            | Radius    | Strip corner radius                                                                      |
| RadiusTab         | Radius    | Tab button corner radius                                                                 |
| TextStyle         | TextStyle | Default tab text style                                                                   |
| TextStyleSelected | TextStyle | Selected tab text style                                                                  |
| TextStyleDisabled | TextStyle | Disabled tab text style                                                                  |

## Events

| Callback  | Signature                                | Fired when            |
| --------- | ---------------------------------------- | --------------------- |
| OnSelect  | func(string, EventCtx)                   | Tab selection changes |
| OnReorder | func(movedID, beforeID string, EventCtx) | Tab reordered         |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.

## TabControl

`TabControl` was an earlier design and is not recommended. It is kept for
compatibility. Use `TabBar` instead.

To move: write each `TabItemCfg` as a `TabBarItem`, and put its `Content` in a
view after the bar that you select with `Selected`.

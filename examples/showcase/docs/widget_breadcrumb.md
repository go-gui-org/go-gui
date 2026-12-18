Trail navigation with clickable path segments and optional content panels.
Supports keyboard navigation (Left/Right/Home/End), custom separators, and
per-crumb content.

## Usage

```go
gui.Breadcrumb(gui.BreadcrumbCfg{
    ID:      "nav",
    Items: []gui.BreadcrumbItemCfg{
        {ID: "home",     Label: "Home"},
        {ID: "settings", Label: "Settings"},
        {ID: "display",  Label: "Display"},
    },
    Selected: app.Page,
    OnSelect: func(id string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Page = id
    },
})
```

## With Content Panels

```go
gui.Breadcrumb(gui.BreadcrumbCfg{
    Items: []gui.BreadcrumbItemCfg{
        {ID: "home", Label: "Home", Content: []gui.View{homeView}},
        {ID: "docs", Label: "Docs", Content: []gui.View{docsView}},
    },
    Selected: app.Page,
    OnSelect: onSelect,
})
```

## Selection

`Selected` is the ID of the current crumb. The control keeps no state: set
`Selected` in `OnSelect`. An empty or unknown `Selected`, or a disabled crumb,
selects the last enabled crumb. The crumbs after the selected one stay in the
trail. A click on any enabled crumb, the selected one included, calls
`OnSelect`. Only the selected crumb's `Content` shows in the panel under the
trail, and no panel shows when no item has content.

The keys need `Focusable` and an `ID`. Left and Right move to the previous and
next enabled crumb (they wrap), Home and End go to the first and last, and Enter
and Space call `OnSelect` for the selected crumb again.

## BreadcrumbItemCfg

| Property | Type   | Description                    |
| -------- | ------ | ------------------------------ |
| ID       | string | Segment identifier             |
| Label    | string | Display text                   |
| Content  | []View | Panel content for this segment |
| Disabled | bool   | Disable this segment           |

## Key Properties

| Property      | Type                | Description                                   |
| ------------- | ------------------- | --------------------------------------------- |
| ID            | string              | Unique identifier                             |
| Items         | []BreadcrumbItemCfg | Path segments                                 |
| Selected      | string              | Active segment ID; default: last enabled      |
| Focusable     | bool                | Take focus, so the keys work (off by default) |
| Sound         | SoundCue            | Replaces the selection cue                    |
| SoundDisabled | bool                | Mute the crumb cues                           |
| Separator     | string              | Separator character                           |
| Sizing        | Sizing              | Combined axis sizing                          |
| Disabled      | bool                | Disable interaction                           |
| Invisible     | bool                | Takes no space and draws nothing              |

## Appearance

| Property           | Type      | Description                                                                                   |
| ------------------ | --------- | --------------------------------------------------------------------------------------------- |
| Color              | Color     | Outer background                                                                              |
| ColorBorder        | Color     | Outer border color                                                                            |
| ColorTrail         | Color     | Trail row background                                                                          |
| ColorCrumb         | Color     | Crumb background (resting only; hover and press come from `ColorsCrumb.Base`, else the theme) |
| ColorsCrumb        | ColorSet  | Crumb per-state colors: Base, Hover, Click, Selected, Disabled                                |
| ColorContent       | Color     | Content panel background                                                                      |
| ColorContentBorder | Color     | Content panel border                                                                          |
| Padding            | Padding   | Outer padding                                                                                 |
| PaddingTrail       | Padding   | Trail row padding                                                                             |
| PaddingCrumb       | Padding   | Individual crumb padding                                                                      |
| PaddingContent     | Padding   | Content panel padding                                                                         |
| Radius             | Radius    | Outer corner radius                                                                           |
| RadiusCrumb        | Radius    | Crumb corner radius                                                                           |
| RadiusContent      | Radius    | Content panel corner radius                                                                   |
| Spacing            | Spacing   | Gap between the trail and the content panel                                                   |
| SpacingTrail       | Spacing   | Trail item spacing                                                                            |
| SizeBorder         | Border    | Outer border width                                                                            |
| SizeContentBorder  | Border    | Content panel border width                                                                    |
| TextStyle          | TextStyle | Default crumb text style                                                                      |
| TextStyleSelected  | TextStyle | Selected crumb text style                                                                     |
| TextStyleDisabled  | TextStyle | Disabled crumb text style                                                                     |
| TextStyleSeparator | TextStyle | Separator text style                                                                          |

## Events

| Callback | Signature              | Fired when                           |
| -------- | ---------------------- | ------------------------------------ |
| OnSelect | func(string, EventCtx) | Crumb clicked, or reached with a key |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.

Hierarchical expandable node display with virtualization, lazy-loading, keyboard
navigation, and drag-reorder support.

## Usage

```go
gui.Tree(gui.TreeCfg{
    ID:        "project-tree",
    MaxHeight: 240,
    OnSelect: func(nodeID string, ctx gui.EventCtx) {
        gui.State[AppState](ctx.Window).SelectedNode = nodeID
    },
    Nodes: []gui.TreeNodeCfg{
        {
            ID:   "src",
            Text: "src",
            Icon: gui.IconFolder,
            Nodes: []gui.TreeNodeCfg{
                {Text: "main.go"},
                {Text: "view_tree.go"},
            },
        },
    },
})
```

## Behaviour

- **Selection.** `OnSelect` runs with the node ID on a click, and on Enter or
  Space for the focused row. A click on a row with children also toggles it. The
  arrow keys move focus and run nothing. The tree has no selected-node field:
  keep the ID in app state.
- **State.** Open nodes and the focused row live in the window. Every node
  starts closed.
- **IDs.** A node ID must be unique in the whole tree. An empty `ID` takes
  `Text`.
- **Lazy nodes.** A `Lazy` node with no `Nodes` calls `OnLazyLoad` when it
  opens, and shows a "Loading" row until `Nodes` is set. Close and reopen to
  load again.
- **Reorder.** `Reorderable` needs `OnReorder`. A node moves only among its
  siblings. `OnReorder` gets the moved ID and the ID it now goes before (`""`
  for the end). The app changes `Nodes`. Alt+arrow moves the focused row.

## Lazy Loading

```go
gui.Tree(gui.TreeCfg{
    ID: "lazy-tree",
    OnLazyLoad: func(treeID, nodeID string, w *gui.Window) {
        // Fetch children async, update state, call w.InvalidateLayout()
    },
    Nodes: []gui.TreeNodeCfg{
        {ID: "remote", Text: "remote", Lazy: true},
    },
})
```

`TreeNodeCfg.ID` defaults to `Text` when omitted. Node IDs must be unique within
a tree.

## Virtualization

Renders only visible nodes (flattened) when height is constrained. The tree
always scrolls, so `Height` or `MaxHeight > 0` is the only requirement. Scroll
state is keyed by the widget's string ID. The main usage example above shows the
required configuration.

## Keyboard Navigation

A click or a tap hides the focus ring of the tree border. The fill of the
focused row shows the position, so it stays. While the pointer is over that row,
the hover color replaces the fill.

`Up` / `Down` / `Left` (collapse) / `Right` (expand) / `Home` / `End` / `Enter`
/ `Space`

## Stdlib Data Binding

Use `ItemPaths []string` for flat path strings. Slash-separated paths
auto-expand into nested nodes:

```go
gui.Tree(gui.TreeCfg{
    ID:        "simple-tree",
    ItemPaths: []string{"src/main.go", "src/lib.go", "docs/readme.md"},
    OnSelect: func(nodeID string, ctx gui.EventCtx) { ... },
})
```

When `ItemPaths` is set, `Nodes` is ignored.

## Key Properties

| Property      | Type          | Description                                |
| ------------- | ------------- | ------------------------------------------ |
| ItemPaths     | []string      | Flat slash-separated paths (alt.)          |
| Nodes         | []TreeNodeCfg | Root-level tree nodes                      |
| Indent        | float32       | Indent per nesting level                   |
| Spacing       | Spacing       | Vertical spacing between rows              |
| Reorderable   | bool          | Drag or Alt+arrow reorder; needs OnReorder |
| Disabled      | bool          | Disable interaction                        |
| Invisible     | bool          | Takes no space and draws nothing           |
| Sizing        | Sizing        | Combined axis sizing mode                  |
| Width         | float32       | Fixed width                                |
| Height        | float32       | Fixed height; turns on virtualization      |
| MinWidth      | float32       | Minimum width                              |
| MaxWidth      | float32       | Maximum width                              |
| MinHeight     | float32       | Minimum height                             |
| MaxHeight     | float32       | Maximum height; turns on virtualization    |
| FocusDisabled | bool          | Opt out of default-on focus                |
| Sound         | SoundCue      | Row-activation cue                         |
| SoundDisabled | bool          | Suppress row sounds                        |

## Disclosure Icons

| Property         | Type    | Description                               |
| ---------------- | ------- | ----------------------------------------- |
| DisclosureOpen   | IconCfg | Replaces the arrow of an open row         |
| DisclosureClosed | IconCfg | Replaces the arrow of a closed row        |
| DisclosureHidden | bool    | Drops the arrow column; rows still toggle |

The zero `IconCfg` keeps the default arrow. Under right-to-left text the default
closed arrow points left; a custom `DisclosureClosed` is drawn as given.

```go
// filesTree shows plus and minus in place of the arrows.
func filesTree(nodes []gui.TreeNodeCfg) gui.View {
	return gui.Tree(gui.TreeCfg{
		ID:               "files",
		DisclosureOpen:   gui.IconCfg{Glyph: gui.IconMinus},
		DisclosureClosed: gui.IconCfg{Glyph: gui.IconPlus},
		Nodes:            nodes,
	})
}
```

## TreeNodeCfg

| Property      | Type          | Description                              |
| ------------- | ------------- | ---------------------------------------- |
| ID            | string        | Node identifier (defaults to Text)       |
| Text          | string        | Display text                             |
| Icon          | string        | Icon string (for example IconFolder)     |
| Lazy          | bool          | Children load on first open (OnLazyLoad) |
| Nodes         | []TreeNodeCfg | Child nodes                              |
| TextStyle     | TextStyle     | Text styling                             |
| TextStyleIcon | TextStyle     | Icon text styling                        |

## Appearance

| Property   | Type     | Description                                                |
| ---------- | -------- | ---------------------------------------------------------- |
| Color      | Color    | Resting fill only; wins over Colors.Base                   |
| Colors     | ColorSet | Focus paints the focused row; BorderFocus is the tree ring |
| Padding    | Padding  | Inner padding                                              |
| SizeBorder | Border   | Border width                                               |
| Radius     | Radius   | Corner radius                                              |

## Events

| Callback   | Signature                                | Fired when                                     |
| ---------- | ---------------------------------------- | ---------------------------------------------- |
| OnSelect   | func(string, EventCtx)                   | Row clicked, or Enter/Space on the focused row |
| OnLazyLoad | func(string, string, *Window)            | Lazy node with no Nodes opens                  |
| OnReorder  | func(movedID, beforeID string, EventCtx) | A node is dropped among its siblings           |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.

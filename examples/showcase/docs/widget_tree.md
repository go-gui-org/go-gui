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

| Property      | Type          | Description                       |
| ------------- | ------------- | --------------------------------- |
| ItemPaths     | []string      | Flat slash-separated paths (alt.) |
| Nodes         | []TreeNodeCfg | Root-level tree nodes             |
| Indent        | float32       | Indent per nesting level          |
| Spacing       | Spacing       | Vertical spacing between rows     |
| Reorderable   | bool          | Enable drag-reorder of siblings   |
| Disabled      | bool          | Disable interaction               |
| Invisible     | bool          | Hide without removing from layout |
| Sizing        | Sizing        | Combined axis sizing mode         |
| Width         | float32       | Fixed width                       |
| Height        | float32       | Fixed height                      |
| MinWidth      | float32       | Minimum width                     |
| MaxWidth      | float32       | Maximum width                     |
| MinHeight     | float32       | Minimum height                    |
| MaxHeight     | float32       | Maximum height                    |
| FocusDisabled | bool          | Opt out of default-on focus       |
| Sound         | SoundCue      | Row-activation cue                |
| SoundDisabled | bool          | Suppress row sounds               |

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

| Property      | Type          | Description                          |
| ------------- | ------------- | ------------------------------------ |
| ID            | string        | Node identifier (defaults to Text)   |
| Text          | string        | Display text                         |
| Icon          | string        | Icon string (for example IconFolder) |
| Lazy          | bool          | Load children on expand              |
| Nodes         | []TreeNodeCfg | Child nodes                          |
| TextStyle     | TextStyle     | Text styling                         |
| TextStyleIcon | TextStyle     | Icon text styling                    |

## Appearance

| Property   | Type     | Description                                          |
| ---------- | -------- | ---------------------------------------------------- |
| Color      | Color    | Resting fill only; wins over Colors.Base             |
| Colors     | ColorSet | Per-state colors; Hover and Focus paint the node row |
| Padding    | Padding  | Inner padding                                        |
| SizeBorder | Border   | Border width                                         |
| Radius     | Radius   | Corner radius                                        |

## Events

| Callback   | Signature                                | Fired when          |
| ---------- | ---------------------------------------- | ------------------- |
| OnSelect   | func(string, EventCtx)                   | Node selected       |
| OnLazyLoad | func(string, string, *Window)            | Lazy node expanded  |
| OnReorder  | func(movedID, beforeID string, EventCtx) | Node drag-reordered |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.

IDE-style docking layout with splits, tabs, and drag-and-drop panel
rearrangement. The layout is a user-owned binary tree of DockNode values:
internal nodes are splits, leaves are panel groups.

## Usage

```go
gui.DockPanel(gui.DockPanelCfg{
    ID:     "dock",
    Root:   app.Root,
    Panels: panels,
    OnLayoutChange: func(root *gui.DockNode, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Root = root
    },
    OnPanelSelect: func(groupID, panelID string, ctx gui.EventCtx) {
        a := gui.State[App](ctx.Window)
        a.Root = gui.DockTreeSelectPanel(a.Root, groupID, panelID)
    },
    OnPanelClose: func(panelID string, ctx gui.EventCtx) {
        a := gui.State[App](ctx.Window)
        a.Root = gui.DockTreeRemovePanel(a.Root, panelID)
    },
})
```

## Building the Tree

```go
root := gui.DockSplit("root", gui.DockSplitHorizontal, 0.2,
    gui.DockPanelGroup("left", []string{"explorer"}, "explorer"),
    gui.DockSplit("right", gui.DockSplitVertical, 0.75,
        gui.DockPanelGroup("top", []string{"editor", "preview"}, "editor"),
        gui.DockPanelGroup("bottom", []string{"console"}, "console"),
    ),
)
```

## DockPanelCfg

| Property          | Type                           | Description                                                     |
| ----------------- | ------------------------------ | --------------------------------------------------------------- |
| ID                | string                         | Unique identifier                                               |
| Root              | *DockNode                      | Layout tree root                                                |
| Panels            | []DockPanelDef                 | Panel definitions                                               |
| OnLayoutChange    | func(*DockNode, EventCtx)      | Fired on a drop or a split drag; gets the new root              |
| OnPanelSelect     | func(string, string, EventCtx) | Fired on tab press (groupID, panelID); the dock does not select |
| OnPanelClose      | func(string, EventCtx)         | Fired on close button (panelID); needs a Closable panel         |
| Sizing            | Sizing                         | Combined axis sizing                                            |
| HideSingleTab     | bool                           | Hide the tab strip of a group with one panel                    |
| ColorZonePreview  | Color                          | Drop zone highlight color                                       |
| ColorTab          | Color                          | Tab background                                                  |
| ColorTabActive    | Color                          | Active tab background                                           |
| ColorTabHover     | Color                          | Tab hover background                                            |
| ColorTabBar       | Color                          | Tab bar background                                              |
| ColorTabSeparator | Color                          | Tab separator color                                             |
| ColorContent      | Color                          | Content area background                                         |

## DockPanelDef

| Property | Type   | Description                                  |
| -------- | ------ | -------------------------------------------- |
| ID       | string | Unique panel identifier                      |
| Label    | string | Tab label text                               |
| Content  | []View | Panel content views                          |
| Closable | bool   | Show a close button; it needs `OnPanelClose` |

## Tree Operations

| Function                  | Description                                                         |
| ------------------------- | ------------------------------------------------------------------- |
| DockTreeRemovePanel       | Remove panel. Collapse empty splits                                 |
| DockTreeAddTab            | Add panel as tab in existing group                                  |
| DockTreeSelectPanel       | Set active tab in a group                                           |
| DockTreeFindGroupByPanel  | Find group containing a panel                                       |
| DockTreeFindGroupByID     | Find a group by its ID                                              |
| DockTreeCollectPanelNodes | Every panel group in the tree, in order                             |
| DockTreeMovePanel         | Move a panel onto a group; a `DockDropZone` picks tab or split side |
| DockTreeSplitAt           | Split a group and put a panel in the new half                       |
| DockTreeWrapRoot          | Dock a panel at a window edge (`DockDropWindow*`)                   |
| DockNodeSanitize          | Repair a loaded tree in place (see Serialization)                   |

The editors return the new root, the finders return the node they found, and
`DockNodeSanitize` edits in place.

## Serialization

DockNode has JSON struct tags and text-marshaled enums, so standard
encoding/json works directly.

```go
// Save
data, _ := json.Marshal(app.Root)
os.WriteFile("layout.json", data, 0644)

// Restore
root := new(gui.DockNode)
data, _ = os.ReadFile("layout.json")
json.Unmarshal(data, root)
gui.DockNodeSanitize(root)
```

`DockNodeSanitize` repairs a deserialized tree in place (clamped ratios, a valid
`SelectedID` in every group). Call it after `json.Unmarshal` so a hand-edited or
truncated file cannot put the layout in a state the widget cannot draw.

Example output:

```json
{
  "kind": "split",
  "id": "root",
  "dir": "horizontal",
  "ratio": 0.2,
  "first": {
    "kind": "panelGroup",
    "id": "left",
    "panelIDs": ["explorer"],
    "selectedID": "explorer"
  },
  "second": { ... }
}
```

## Events

| Callback       | Signature                      | Fired when                                      |
| -------------- | ------------------------------ | ----------------------------------------------- |
| OnLayoutChange | func(*DockNode, EventCtx)      | A drop moves a panel, or a split bar is dragged |
| OnPanelSelect  | func(string, string, EventCtx) | A tab is pressed; select it yourself            |
| OnPanelClose   | func(string, EventCtx)         | The close button is pressed; remove it yourself |

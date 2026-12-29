# Component matrix

The rule IDs are in [interaction.md](interaction.md). "Golden" is the prefix of
the recorded cases in `gui/testdata/goldens/`. A dash shows that there is no
recorded case. Guides are in `examples/showcase/docs/`.

## Actions and toggles

| Widget                                                                       | Keys               | Tab stops    | A11y role    | Golden          | Gaps    |
| ---------------------------------------------------------------------------- | ------------------ | ------------ | ------------ | --------------- | ------- |
| [Button](../../examples/showcase/docs/widget_button.md)                      | Space, Enter       | 1            | Button       | `button`        | G8, G11 |
| [MenuButton](../../examples/showcase/docs/widget_menu_button.md)             | Space, Enter, Down | 1            | Button       | `menu_button`   | G11     |
| [ToggleButton](../../examples/showcase/docs/widget_toggle_button.md)         | Space, Enter       | 1            | ToggleButton | `toggle_button` | G11     |
| [Checkbox](../../examples/showcase/docs/widget_checkbox.md)                  | Space              | 1            | Checkbox     | `toggle`        | G11     |
| [Switch](../../examples/showcase/docs/widget_switch.md)                      | Space              | 1            | SwitchToggle | `switch`        | G11     |
| [Radio](../../examples/showcase/docs/widget_radio.md)                        | Space              | 1            | RadioButton  | `radio`         | G11     |
| [Radio group](../../examples/showcase/docs/widget_radio_group.md)            | Space              | 1 per option | RadioGroup   | `radio_group`   | G1      |
| [SegmentedControl](../../examples/showcase/docs/widget_segmented_control.md) | Arrows, Home, End  | 1            | RadioGroup   | `segmented`     | none    |

## Fields

| Widget                                                               | Keys               | Tab stops | A11y role           | Golden          | Gaps        |
| -------------------------------------------------------------------- | ------------------ | --------- | ------------------- | --------------- | ----------- |
| [Input](../../examples/showcase/docs/widget_input.md)                | Text editing keys  | 1         | TextField, TextArea | `input`         | G9, G10     |
| [NumericInput](../../examples/showcase/docs/widget_numeric_input.md) | Up, Down           | 1         | TextField           | `numeric_input` | G9, G10     |
| [InputDate](../../examples/showcase/docs/widget_input_date.md)       | Down opens, Escape | 1         | DateField           | `input_date`    | G9, G10     |
| [Slider](../../examples/showcase/docs/widget_slider.md)              | Arrows, Home, End  | 1         | Slider              | `slider`        | G5, G7, G11 |

## Dropdowns and menus

| Widget                                                                   | Keys                                         | Tab stops | A11y role | Golden            | Gaps       |
| ------------------------------------------------------------------------ | -------------------------------------------- | --------- | --------- | ----------------- | ---------- |
| [Select](../../examples/showcase/docs/widget_select.md)                  | Enter, Space, arrows, Home, End, type-ahead  | 1         | Combobox  | `select`          | G2, G3, G5 |
| [Combobox](../../examples/showcase/docs/widget_combobox.md)              | Enter, Space, arrows, Home, End, text filter | 1         | Combobox  | `combobox`        | G3, G5     |
| [Menubar](../../examples/showcase/docs/widget_menus.md)                  | Arrows, Enter, Space, Escape                 | 1         | MenuBar   | `menubar`         | G4, G6, G7 |
| [ContextMenu](../../examples/showcase/docs/widget_context_menu.md)       | Arrows, Enter, Space, Escape                 | 1         | Menu      | `context_menu`    | G4, G6, G7 |
| [CommandPalette](../../examples/showcase/docs/widget_command_palette.md) | Text filter, arrows, Enter, Escape           | 1         | Dialog    | `command_palette` | G5         |

## Collections

| Widget                                                             | Keys                                  | Tab stops | A11y role | Golden         | Gaps            |
| ------------------------------------------------------------------ | ------------------------------------- | --------- | --------- | -------------- | --------------- |
| [Listbox](../../examples/showcase/docs/widget_listbox.md)          | Arrows, Home, End, Page, Enter, Space | 1         | List      | `listbox`      | G6, G11         |
| [VirtualList](../../examples/showcase/docs/widget_virtual_list.md) | Arrows, Home, End, Page               | 1         | List      | `virtual_list` | none            |
| [Tree](../../examples/showcase/docs/widget_tree.md)                | Arrows, Home, End, Enter, Space       | 1         | Tree      | `tree`         | G5, G6, G7, G11 |
| [Table](../../examples/showcase/docs/widget_table.md)              | Arrows, Home, End, Enter, Space       | 1, opt-in | Grid      | `table`        | G5              |
| [DataGrid](../../examples/showcase/docs/widget_data_grid.md)       | Arrows, Home, End, Page               | 1         | Grid      | -              | none            |

## Navigation

| Widget                                                             | Keys                            | Tab stops | A11y role  | Golden         | Gaps |
| ------------------------------------------------------------------ | ------------------------------- | --------- | ---------- | -------------- | ---- |
| [TabBar](../../examples/showcase/docs/widget_tab_bar.md)           | Arrows, Home, End, Enter, Space | 1         | Tab        | `tab_bar`      | none |
| TabControl                                                         | Arrows, Home, End, Enter, Space | 1, opt-in | Tab        | `tab_control`  | none |
| [Breadcrumb](../../examples/showcase/docs/widget_breadcrumb.md)    | Arrows, Home, End, Enter, Space | 1, opt-in | Toolbar    | `breadcrumb`   | none |
| [ExpandPanel](../../examples/showcase/docs/widget_expand_panel.md) | Space, Enter                    | 1         | Disclosure | `expand_panel` | none |
| [Splitter](../../examples/showcase/docs/widget_splitter.md)        | Arrows, Home, End, Enter, Space | 1, opt-in | Splitter   | -              | none |

## Overlays

| Widget                                                    | Keys   | Tab stops   | A11y role | Golden    | Tracked |
| --------------------------------------------------------- | ------ | ----------- | --------- | --------- | ------- |
| [Popover](../../examples/showcase/docs/widget_popover.md) | Escape | Its content | Group     | `popover` | #1724   |
| [Dialog](../../examples/showcase/docs/widget_dialog.md)   | Escape | Trapped     | Dialog    | -         | #1724   |
| [Tooltip](../../examples/showcase/docs/widget_tooltip.md) | None   | None        | Group     | -         | #1721   |
| [Toast](../../examples/showcase/docs/widget_toast.md)     | None   | Its buttons | Group     | -         | none    |
| [Drawer](../../examples/showcase/docs/widget_dialog.md)   | Escape | Trapped     | Dialog    | `drawer`  | #1724   |

## Pickers

| Widget                                                                        | Keys                      | Tab stops | A11y role | Golden              | Gaps |
| ----------------------------------------------------------------------------- | ------------------------- | --------- | --------- | ------------------- | ---- |
| [DatePicker](../../examples/showcase/docs/widget_date_picker.md)              | Arrows, Home, End, Enter  | 1         | Grid      | `datepicker`        | none |
| [DatePickerRoller](../../examples/showcase/docs/widget_date_picker_roller.md) | Up, Down, with Shift, Alt | 1, opt-in | DateField | `datepicker_roller` | none |
| [Color controls](../../examples/showcase/docs/widget_color_fields.md)         | Arrows, Shift for 10x     | 1 each    | ColorWell | `color_plane`       | none |
| [ThemePicker](../../examples/showcase/docs/widget_theme_picker.md)            | Space, Enter              | 1, opt-in | Button    | `theme_picker`      | none |

## Known gaps

| Gap | Today                                                                               | Rule           |
| --- | ----------------------------------------------------------------------------------- | -------------- |
| G1  | Each radio in a group is a tab stop, and arrows do nothing                          | FOCUS-GROUP    |
| G2  | Select does not open on Up or Down                                                  | POPUP-OPEN     |
| G3  | Tab on an open Select or Combobox closes it and keeps focus                         | POPUP-TAB      |
| G4  | Menus ignore Home and End                                                           | NAV-END        |
| G5  | Select, Combobox, CommandPalette, Tree, Table and Slider ignore PageUp and PageDown | NAV-PAGE       |
| G6  | Listbox, Tree and menus have no type-ahead                                          | TYPE-AHEAD     |
| G7  | Tree, Slider and menus do not mirror Left and Right                                 | RTL            |
| G8  | The pressed fill of a default or ghost button is `ColorFocus`, not `ColorActive`    | STATE-PRESSED  |
| G9  | A read-only field looks like an editable field                                      | STATE-READONLY |
| G10 | No field has an invalid or required state                                           | STATE-INVALID  |
| G11 | Controls and rows show a pointing hand                                              | CURSOR         |

TabControl, Breadcrumb, Splitter, Table, DatePickerRoller, ThemePicker and
ColorSwatch are tab stops only if the app sets `Focusable`. This breaks
FOCUS-REACH, which is a SHOULD rule. There is no decision on a change yet.

Related issues that are tracked separately: #1719 (tinted badge), #1721
(tooltip), #1723 (radius, separators, segmented tint), #1724 (popover hover,
dialog click-outside, reduced motion).

## Exceptions

| Widget | Rule | Reason |
| ------ | ---- | ------ |
| none   |      |        |

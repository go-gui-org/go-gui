package gui

// NativeMenuItemCfg defines a native OS menu item.
type NativeMenuItemCfg struct {
	// ID is what a click reports. If it names a registered command, that
	// command runs (when it can execute) and OnAction is not called.
	// NativeMenubarCfg.OnAction gets only the IDs with no registered
	// command.
	ID string
	// Text is the label.
	Text string
	// CommandID is not read when the menubar is built. To run a
	// registered command, give the item that command's ID as ID.
	CommandID string
	// Submenu holds nested items. An item with a submenu opens it and has
	// no action of its own.
	Submenu []NativeMenuItemCfg
	// Shortcut is the key equivalent shown beside the item. Escape and
	// function keys have none on macOS.
	Shortcut Shortcut
	// Separator makes the item a divider. The other fields are ignored.
	Separator bool
	// Disabled draws the item gray and stops its click.
	Disabled bool
	// Checked puts a check mark beside the item.
	Checked bool
}

// NativeMenuCfg defines a single top-level native menu.
type NativeMenuCfg struct {
	Title string
	Items []NativeMenuItemCfg
}

// NativeMenubarCfg configures the native OS menubar. The menus that go-gui
// adds (the app menu, Edit and Window) have the texts of the app's locale
// and follow SetLocale. The texts in Menus are the app's own: after a
// change of locale, call App.SetNativeMenubar again with the new ones.
// macOS names Undo, Redo and the items it adds itself.
type NativeMenubarCfg struct {
	OnAction func(id string) // fallback for items without CommandID
	AppName  string          // "About <AppName>", etc.
	// AboutActionID, if non-empty, routes the app-menu "About" click through
	// OnAction with this ID instead of the default system About panel.
	AboutActionID   string
	Menus           []NativeMenuCfg // File, Edit, View, etc.
	IncludeEditMenu bool            // auto-wire standard Edit menu
	// SuppressSystemEditItems removes the AutoFill, Writing Tools and
	// Dictation entries that macOS adds to the Edit menu, in any
	// language. macOS titles those entries, and Undo and Redo, in a
	// language that the bundle lists (the languages key of
	// appinfo.toml), not in the locale of SetLocale.
	SuppressSystemEditItems bool
	// OmitAboutItem drops "About <AppName>" (and its separator) from the app
	// menu, leaving Quit alone. For apps that put About under their own Help
	// menu. Takes precedence over AboutActionID — no About item is created.
	OmitAboutItem bool
	// IncludeWindowMenu auto-wires the standard Window menu (Close, Minimize,
	// Zoom, Bring All to Front) and registers it with the OS window list.
	// Installing a menubar replaces the backend's default one, so without
	// this the app loses Cmd+W / Cmd+M.
	IncludeWindowMenu bool
}

// NativeMenuItemsFromMenuItems converts in-app MenuItemCfg
// to NativeMenuItemCfg. It maps ID, Text, CommandID, Separator,
// Disabled and the submenu tree. Fields with no in-app source —
// Shortcut, Checked — and in-app-only concerns (CustomView, Action,
// styling) are left zero or dropped.
func nativeMenuItemsFromMenuItems(
	items []MenuItemCfg,
) []NativeMenuItemCfg {
	out := make([]NativeMenuItemCfg, len(items))
	for i, item := range items {
		out[i] = NativeMenuItemCfg{
			ID:        item.ID,
			Text:      item.Text,
			CommandID: item.CommandID,
			Separator: item.Separator,
			Disabled:  item.disabled,
		}
		if len(item.Submenu) > 0 {
			out[i].Submenu = nativeMenuItemsFromMenuItems(
				item.Submenu)
		}
	}
	return out
}

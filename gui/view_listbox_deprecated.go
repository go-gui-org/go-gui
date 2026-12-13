package gui

// Old names of the Listbox widget and of the combobox role. Before
// #1510 they were spelled ListBox and AccessRoleComboBox, while
// Checkbox and Combobox were one word. Every "-box" compound is now
// one word, the WAI-ARIA spelling (checkbox, combobox, listbox). The
// old names stay as aliases for one minor release, then are removed.
// Only the entry points carry a Deprecated marker: ListboxOption and
// the two constants are payload names, and a marker on them makes
// staticcheck SA1019 fire in every caller that must keep building.

// ListBoxCfg is the old name of ListboxCfg.
//
// Deprecated: use [ListboxCfg]. Removed in the next minor release (#1510).
// exportaudit:keep — deprecated alias, kept for one release (#1510)
type ListBoxCfg = ListboxCfg

// ListBoxOption is the old name of ListboxOption, removed in the next
// minor release (#1510).
// exportaudit:keep — deprecated alias, kept for one release (#1510)
type ListBoxOption = ListboxOption

// ListBox is the old name of Listbox.
//
// Deprecated: use [Listbox]. Removed in the next minor release (#1510).
// exportaudit:keep — deprecated alias, kept for one release (#1510)
func ListBox(cfg ListboxCfg) View { return Listbox(cfg) }

// NewListBoxOption is the old name of NewListboxOption.
//
// Deprecated: use [NewListboxOption]. Removed in the next minor
// release (#1510).
// exportaudit:keep — deprecated alias, kept for one release (#1510)
func NewListBoxOption(id, name, value string) ListboxOption {
	return NewListboxOption(id, name, value)
}

// NewListBoxSubheading is the old name of NewListboxSubheading.
//
// Deprecated: use [NewListboxSubheading]. Removed in the next minor
// release (#1510).
// exportaudit:keep — deprecated alias, kept for one release (#1510)
func NewListBoxSubheading(id, title string) ListboxOption {
	return NewListboxSubheading(id, title)
}

const (
	// DebugListBoxNoHeight is the old name of DebugListboxNoHeight,
	// removed in the next minor release (#1510).
	// exportaudit:keep — deprecated alias, kept for one release (#1510)
	DebugListBoxNoHeight = DebugListboxNoHeight

	// AccessRoleComboBox is the old name of AccessRoleCombobox,
	// removed in the next minor release (#1510).
	// exportaudit:keep — deprecated alias, kept for one release (#1510)
	AccessRoleComboBox = AccessRoleCombobox
)

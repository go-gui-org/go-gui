//go:build linux

package atspi

import "github.com/go-gui-org/go-gui/gui"

// AT-SPI2 role numbers: the position of each member in AtspiRole (at-spi2-core
// atspi/atspi-constants.h). roles_linux_test.go pins them.
const (
	roleInvalid     uint32 = 0  // ATSPI_ROLE_INVALID
	roleCheckBox    uint32 = 7  // ATSPI_ROLE_CHECK_BOX
	roleColorChsr   uint32 = 9  // ATSPI_ROLE_COLOR_CHOOSER
	roleComboBox    uint32 = 11 // ATSPI_ROLE_COMBO_BOX
	roleDateEditor  uint32 = 12 // ATSPI_ROLE_DATE_EDITOR
	roleDialog      uint32 = 16 // ATSPI_ROLE_DIALOG
	roleFrame       uint32 = 23 // ATSPI_ROLE_FRAME
	roleImage       uint32 = 27 // ATSPI_ROLE_IMAGE
	roleLabel       uint32 = 29 // ATSPI_ROLE_LABEL
	roleList        uint32 = 31 // ATSPI_ROLE_LIST
	roleListItem    uint32 = 32 // ATSPI_ROLE_LIST_ITEM
	roleMenu        uint32 = 33 // ATSPI_ROLE_MENU
	roleMenuBar     uint32 = 34 // ATSPI_ROLE_MENU_BAR
	roleMenuItem    uint32 = 35 // ATSPI_ROLE_MENU_ITEM
	rolePageTab     uint32 = 37 // ATSPI_ROLE_PAGE_TAB
	rolePageTabLst  uint32 = 38 // ATSPI_ROLE_PAGE_TAB_LIST
	rolePanel       uint32 = 39 // ATSPI_ROLE_PANEL
	roleProgressBr  uint32 = 42 // ATSPI_ROLE_PROGRESS_BAR
	rolePushButton  uint32 = 43 // ATSPI_ROLE_BUTTON
	roleRadioBtn    uint32 = 44 // ATSPI_ROLE_RADIO_BUTTON
	roleRadioGroup  uint32 = 39 // ATSPI_ROLE_PANEL
	roleScrollBar   uint32 = 48 // ATSPI_ROLE_SCROLL_BAR
	roleScrollPane  uint32 = 49 // ATSPI_ROLE_SCROLL_PANE
	roleSeparator   uint32 = 50 // ATSPI_ROLE_SEPARATOR
	roleSlider      uint32 = 51 // ATSPI_ROLE_SLIDER
	roleSwitchTgl   uint32 = 62 // ATSPI_ROLE_TOGGLE_BUTTON
	roleToggleBtn   uint32 = 62 // ATSPI_ROLE_TOGGLE_BUTTON
	roleToolbar     uint32 = 63 // ATSPI_ROLE_TOOL_BAR
	roleTree        uint32 = 65 // ATSPI_ROLE_TREE
	roleApplication uint32 = 75 // ATSPI_ROLE_APPLICATION
	roleEntry       uint32 = 79 // ATSPI_ROLE_ENTRY
	roleTextArea    uint32 = 79 // ATSPI_ROLE_ENTRY
	roleHeading     uint32 = 83 // ATSPI_ROLE_HEADING
	roleLink        uint32 = 88 // ATSPI_ROLE_LINK
	roleTreeItem    uint32 = 91 // ATSPI_ROLE_TREE_ITEM
)

// atspiRole maps AccessRole to AT-SPI2 role uint32.
var atspiRole [gui.AccessRoleToggleButton + 1]uint32

// atspiRoleName maps AccessRole to AT-SPI2 role name strings
// used by screen readers.
var atspiRoleName [gui.AccessRoleToggleButton + 1]string

func init() {
	atspiRole[gui.AccessRoleNone] = roleInvalid
	atspiRole[gui.AccessRoleButton] = rolePushButton
	atspiRole[gui.AccessRoleCheckbox] = roleCheckBox
	atspiRole[gui.AccessRoleColorWell] = roleColorChsr
	atspiRole[gui.AccessRoleCombobox] = roleComboBox
	atspiRole[gui.AccessRoleDateField] = roleDateEditor
	atspiRole[gui.AccessRoleDialog] = roleDialog
	atspiRole[gui.AccessRoleDisclosure] = roleToggleBtn
	atspiRole[gui.AccessRoleGrid] = rolePanel
	atspiRole[gui.AccessRoleGridCell] = rolePanel
	atspiRole[gui.AccessRoleGroup] = rolePanel
	atspiRole[gui.AccessRoleHeading] = roleHeading
	atspiRole[gui.AccessRoleImage] = roleImage
	atspiRole[gui.AccessRoleLink] = roleLink
	atspiRole[gui.AccessRoleList] = roleList
	atspiRole[gui.AccessRoleListItem] = roleListItem
	atspiRole[gui.AccessRoleMenu] = roleMenu
	atspiRole[gui.AccessRoleMenuBar] = roleMenuBar
	atspiRole[gui.AccessRoleMenuItem] = roleMenuItem
	atspiRole[gui.AccessRoleProgressBar] = roleProgressBr
	atspiRole[gui.AccessRoleRadioButton] = roleRadioBtn
	atspiRole[gui.AccessRoleRadioGroup] = roleRadioGroup
	atspiRole[gui.AccessRoleScrollArea] = roleScrollPane
	atspiRole[gui.AccessRoleScrollBar] = roleScrollBar
	atspiRole[gui.AccessRoleSlider] = roleSlider
	atspiRole[gui.AccessRoleSplitter] = roleSeparator
	atspiRole[gui.AccessRoleStaticText] = roleLabel
	atspiRole[gui.AccessRoleSwitchToggle] = roleSwitchTgl
	atspiRole[gui.AccessRoleTab] = rolePageTabLst
	atspiRole[gui.AccessRoleTabItem] = rolePageTab
	atspiRole[gui.AccessRoleTextField] = roleEntry
	atspiRole[gui.AccessRoleTextArea] = roleTextArea
	atspiRole[gui.AccessRoleToolbar] = roleToolbar
	atspiRole[gui.AccessRoleTree] = roleTree
	atspiRole[gui.AccessRoleTreeItem] = roleTreeItem
	// ROLE_TOGGLE_BUTTON with CHECKED, which Orca reads as "pressed"
	// (#1483). The constant's name predates the toggle-button role.
	atspiRole[gui.AccessRoleToggleButton] = roleSwitchTgl

	atspiRoleName[gui.AccessRoleNone] = "unknown"
	atspiRoleName[gui.AccessRoleButton] = "button"
	atspiRoleName[gui.AccessRoleCheckbox] = "check box"
	atspiRoleName[gui.AccessRoleColorWell] = "color chooser"
	atspiRoleName[gui.AccessRoleCombobox] = "combo box"
	atspiRoleName[gui.AccessRoleDateField] = "date editor"
	atspiRoleName[gui.AccessRoleDialog] = "dialog"
	atspiRoleName[gui.AccessRoleDisclosure] = "toggle button"
	atspiRoleName[gui.AccessRoleGrid] = "panel"
	atspiRoleName[gui.AccessRoleGridCell] = "panel"
	atspiRoleName[gui.AccessRoleGroup] = "panel"
	atspiRoleName[gui.AccessRoleHeading] = "heading"
	atspiRoleName[gui.AccessRoleImage] = "image"
	atspiRoleName[gui.AccessRoleLink] = "link"
	atspiRoleName[gui.AccessRoleList] = "list"
	atspiRoleName[gui.AccessRoleListItem] = "list item"
	atspiRoleName[gui.AccessRoleMenu] = "menu"
	atspiRoleName[gui.AccessRoleMenuBar] = "menu bar"
	atspiRoleName[gui.AccessRoleMenuItem] = "menu item"
	atspiRoleName[gui.AccessRoleProgressBar] = "progress bar"
	atspiRoleName[gui.AccessRoleRadioButton] = "radio button"
	atspiRoleName[gui.AccessRoleRadioGroup] = "panel"
	atspiRoleName[gui.AccessRoleScrollArea] = "scroll pane"
	atspiRoleName[gui.AccessRoleScrollBar] = "scroll bar"
	atspiRoleName[gui.AccessRoleSlider] = "slider"
	atspiRoleName[gui.AccessRoleSplitter] = "separator"
	atspiRoleName[gui.AccessRoleStaticText] = "label"
	atspiRoleName[gui.AccessRoleSwitchToggle] = "toggle button"
	atspiRoleName[gui.AccessRoleTab] = "page tab list"
	atspiRoleName[gui.AccessRoleTabItem] = "page tab"
	atspiRoleName[gui.AccessRoleTextField] = "entry"
	atspiRoleName[gui.AccessRoleTextArea] = "entry"
	atspiRoleName[gui.AccessRoleToolbar] = "tool bar"
	atspiRoleName[gui.AccessRoleTree] = "tree"
	atspiRoleName[gui.AccessRoleTreeItem] = "tree item"
	atspiRoleName[gui.AccessRoleToggleButton] = "toggle button"
}

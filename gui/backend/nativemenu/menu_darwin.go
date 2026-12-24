//go:build darwin && !ios

// Package nativemenu provides native macOS menubar and system tray.
package nativemenu

import (
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/internal/darwinffi"
)

// The menubar and the tray are built through purego, so they work with
// cgo off (#1314). A menu is built when the app sets it, not per frame,
// so the objc.Send form, which allocates per call, is fine.

// AppKit constants (NSEvent.h, NSCell.h, NSStatusBar.h).
const (
	modShift   = 1 << 17 // NSEventModifierFlagShift
	modControl = 1 << 18 // NSEventModifierFlagControl
	modOption  = 1 << 19 // NSEventModifierFlagOption
	modCommand = 1 << 20 // NSEventModifierFlagCommand

	controlStateOn   = 1  // NSControlStateValueOn
	eventTypeKeyDown = 10 // NSEventTypeKeyDown

	// variableStatusItemLength is NSVariableStatusItemLength, a CGFloat.
	variableStatusItemLength = -1.0
)

// nsSize is NSSize: two CGFloats. It goes in two float registers.
type nsSize struct {
	Width, Height float64
}

// Callback registries — set by Go, called from the menu target.
var (
	mu              sync.Mutex
	menubarActionCb func(string)
	trayActionCbs   = map[int]func(string){}

	// trays holds each tray's NSStatusItem, retained, by tray ID. IDs
	// start at 1: a menu item's tag is its tray ID, and tag 0 marks a
	// menubar item.
	trays      = map[int]objc.ID{}
	nextTrayID = 1
)

// keyEquivalent holds the virtual key code of the key-down that last fired a
// menubar item through its key equivalent, plus one. Zero means none: the
// offset keeps key code 0 (kVK_ANSI_A) distinct from "no key".
//
// Written by menubarAction during [NSApp sendEvent:] and read by the
// metal backend's event mapper right after that sendEvent: returns. Both run
// on the main thread; the atomic only keeps the race detector quiet and costs
// nothing.
var keyEquivalent atomic.Int32

// TakeKeyEquivalent reports whether a menubar item fired from a key
// equivalent since the last call, and the virtual key code of that key-down.
// It clears the record, so each key-down is claimed at most once.
//
// The metal backend stores every key-down for Go before AppKit sees it, so a
// key the menu consumed would otherwise also reach the window's command
// registry. A backend calls this for each event it maps and drops a key-down
// whose code matches.
func TakeKeyEquivalent() (keyCode uint16, ok bool) {
	v := keyEquivalent.Swap(0)
	if v == 0 {
		return 0, false
	}
	return uint16(v - 1), true
}

// noteKeyEquivalent records the key-down behind a menubar action. keyCode is
// -1 (or any negative) when the action did not come from a key equivalent;
// that clears any stale record rather than leaving it to eat a later key.
func noteKeyEquivalent(keyCode int) {
	if keyCode < 0 || keyCode > 0xFFFF {
		keyEquivalent.Store(0)
		return
	}
	keyEquivalent.Store(int32(keyCode) + 1)
}

// menubarAction runs the app callback for a menubar item.
func menubarAction(id string, keyCode int) {
	// Recorded before the callback runs, so the record exists even when the
	// callback is nil — the menu still consumed the key.
	noteKeyEquivalent(keyCode)
	mu.Lock()
	cb := menubarActionCb
	mu.Unlock()
	if cb != nil {
		cb(id)
	}
}

// trayAction runs the app callback for an item of tray trayID.
func trayAction(trayID int, id string) {
	mu.Lock()
	cb := trayActionCbs[trayID]
	mu.Unlock()
	if cb != nil {
		cb(id)
	}
}

func sel(name string) objc.SEL { return darwinffi.Sel(name) }

// class returns the AppKit or Foundation class name. AppKit loads
// first: before it loads, GetClass finds no NSMenu and gives 0, and
// every send to 0 does nothing. Open is a map read after the first call.
func class(name string) objc.ID {
	darwinffi.Open(darwinffi.PathAppKit)
	return darwinffi.Class(name)
}

// nsApp returns the NSApp global. It is 0 before the app exists; a send
// to 0 returns 0.
func nsApp() objc.ID {
	return objc.ID(darwinffi.Data(darwinffi.Open(darwinffi.PathAppKit), "NSApp"))
}

// text returns an autoreleased NSString for text that the user sees: a
// title, the app name, a tooltip. Bytes that are not valid UTF-8 show
// as U+FFFD. The cgo form gave such text to stringWithUTF8String:,
// which returns nil, and NSMenuItem raises an exception on a nil title,
// so the app stopped.
func text(s string) objc.ID {
	return darwinffi.NSString(strings.ToValidUTF8(s, "\uFFFD"))
}

// menuTarget returns the one target object of every custom item, on the
// menubar and on each tray. A menu item does not retain its target, so
// the object lives for the process, as the cgo singleton did. A class
// can be registered only once per process, so tests share it too.
var menuTarget = sync.OnceValue(func() objc.ID {
	darwinffi.Open(darwinffi.PathAppKit)
	cls, err := objc.RegisterClass("GoGuiMenuTarget",
		objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
			{Cmd: sel("menuItemClicked:"), Fn: menuItemClicked},
			{Cmd: sel("stripSystemEditItems:"), Fn: stripMainMenuEditItems},
		})
	if err != nil {
		panic("nativemenu: " + err.Error())
	}
	return objc.ID(cls).Send(sel("new"))
})

// menuItemClicked is the action of every custom item. The item's tag
// tells a tray item (the tray ID) from a menubar item (0). The cgo form
// had one target class per kind to carry the tray ID instead.
func menuItemClicked(_ objc.ID, _ objc.SEL, sender objc.ID) {
	idObj := sender.Send(sel("representedObject"))
	if idObj == 0 {
		return
	}
	id := darwinffi.GoString(uintptr(idObj)) // NSString is a CFString
	if trayID := objc.Send[int](sender, sel("tag")); trayID != 0 {
		trayAction(trayID, id)
		return
	}
	// A key equivalent fires inside [NSApp sendEvent:] for its key-down,
	// so the current event is that key-down. The metal backend already
	// stored the same key-down for Go before it called sendEvent:, and
	// uses this code to drop it — otherwise a shortcut shared by the menu
	// item and a command fires twice (a toggle opens and closes at once).
	keyCode := -1
	ev := nsApp().Send(sel("currentEvent"))
	if ev != 0 && objc.Send[uint](ev, sel("type")) == eventTypeKeyDown {
		keyCode = int(objc.Send[uint16](ev, sel("keyCode")))
	}
	menubarAction(id, keyCode)
}

// newMenu returns an autoreleased NSMenu.
func newMenu(title string) objc.ID {
	return class("NSMenu").Send(sel("alloc")).
		Send(sel("initWithTitle:"), text(title)).Send(sel("autorelease"))
}

// newItem returns an autoreleased NSMenuItem. action 0 is no action.
func newItem(title string, action objc.SEL, key string) objc.ID {
	return class("NSMenuItem").Send(sel("alloc")).
		Send(sel("initWithTitle:action:keyEquivalent:"),
			text(title), action, darwinffi.NSString(key)).
		Send(sel("autorelease"))
}

func separator() objc.ID {
	return class("NSMenuItem").Send(sel("separatorItem"))
}

// modifierMask maps encodeShortcut's mask (1=Cmd, 2=Shift, 4=Alt,
// 8=Ctrl) to NSEventModifierFlags.
func modifierMask(mods int) uint {
	var flags uint
	if mods&1 != 0 {
		flags |= modCommand
	}
	if mods&2 != 0 {
		flags |= modShift
	}
	if mods&4 != 0 {
		flags |= modOption
	}
	if mods&8 != 0 {
		flags |= modControl
	}
	return flags
}

// buildMenu returns an autoreleased NSMenu that holds items. tag goes on
// every item: the tray ID for a tray menu, 0 for the menubar.
func buildMenu(title string, items []gui.NativeMenuItemCfg, tag int) objc.ID {
	menu := newMenu(title)
	menu.Send(sel("setAutoenablesItems:"), false)
	target := menuTarget()
	clicked := sel("menuItemClicked:")
	for i := range items {
		it := &items[i]
		if it.Separator {
			menu.Send(sel("addItem:"), separator())
			continue
		}
		ch, mods := encodeShortcut(it.Shortcut)
		key := ""
		if ch != 0 {
			// NSMenuItem key equivalents are lowercase.
			key = strings.ToLower(string(rune(ch)))
		}
		// An item with a submenu opens it; it has no action of its own.
		hasSub := len(it.Submenu) > 0
		var action objc.SEL
		if !hasSub {
			action = clicked
		}
		mi := newItem(it.Text, action, key)
		// Marks the item as the app's, so that a title such as
		// "AutoFill" does not get it removed as one that macOS added.
		// A submenu item has no other mark: macOS gives it the same
		// action as its own.
		mi.Send(sel("setIdentifier:"), darwinffi.NSString(appItemID))
		mi.Send(sel("setKeyEquivalentModifierMask:"), modifierMask(mods))
		mi.Send(sel("setEnabled:"), !it.Disabled)
		state := 0
		if it.Checked {
			state = controlStateOn
		}
		mi.Send(sel("setState:"), state)
		mi.Send(sel("setTag:"), tag)
		if !hasSub {
			mi.Send(sel("setTarget:"), target)
		}
		if it.ID != "" {
			// An ID that is not valid UTF-8 gives 0: the item fires no
			// callback, as in the cgo form. A changed ID would name
			// nothing the app set.
			mi.Send(sel("setRepresentedObject:"), darwinffi.NSString(it.ID))
		}
		if hasSub {
			mi.Send(sel("setSubmenu:"), buildMenu(it.Text, it.Submenu, tag))
		}
		menu.Send(sel("addItem:"), mi)
	}
	return menu
}

// The marks of the items that macOS adds to an Edit menu. Unlike their
// titles, they are the same in every language. The identifiers are private
// to AppKit, seen on macOS 27.3; isSystemEditTitle covers other versions
// in English.
const (
	writingToolsItemID = "__NSTextViewContextSubmenuIdentifierWritingTools"
	autoFillItemID     = "_NSMenuItemAutoFillIdentifier"
	dictationAction    = "startDictation:"
)

// appItemID is the identifier of every item that buildMenu makes.
const appItemID = "org.go-gui.menu-item"

// isSystemEditItem reports whether item carries the mark of an item that
// macOS adds. An app's own items never do.
func isSystemEditItem(item objc.ID) bool {
	if objc.Send[objc.SEL](item, sel("action")) == sel(dictationAction) {
		return true
	}
	id := darwinffi.GoString(uintptr(item.Send(sel("identifier"))))
	return id == writingToolsItemID || id == autoFillItemID
}

// isAppItem reports whether buildMenu made item.
func isAppItem(item objc.ID) bool {
	return darwinffi.GoString(uintptr(item.Send(sel("identifier")))) == appItemID
}

// isSystemEditTitle reports whether title is the English title of an item
// that macOS adds.
func isSystemEditTitle(title string) bool {
	return title == "Start Dictation…" || title == "Start Dictation" ||
		strings.HasPrefix(title, "Writing Tools") ||
		strings.HasPrefix(title, "AutoFill")
}

// stripSystemEditItems removes the items that macOS adds (AutoFill,
// Writing Tools, Start Dictation) from the Edit menu of bar, and then a
// separator that the removal leaves at the end. added is the Edit submenu
// that go-gui added, or 0. With 0 the app's own Edit menu can have any
// title, so every menu is searched for the marks.
func stripSystemEditItems(bar, added objc.ID) {
	n := objc.Send[int](bar, sel("numberOfItems"))
	for i := range n {
		menu := bar.Send(sel("itemAtIndex:"), i).Send(sel("submenu"))
		if menu == 0 || added != 0 && menu != added {
			continue
		}
		// Titles alone count only in a menu that is known to be Edit:
		// elsewhere an app can use the same words.
		byTitle := menu == added || itemTitle(bar, i) == "Edit"
		removed := false
		// Back to front, so a removal does not move the items still to
		// test.
		for j := objc.Send[int](menu, sel("numberOfItems")) - 1; j >= 0; j-- {
			item := menu.Send(sel("itemAtIndex:"), j)
			if isSystemEditItem(item) ||
				byTitle && !isAppItem(item) && isSystemEditTitle(itemTitle(menu, j)) {
				menu.Send(sel("removeItemAtIndex:"), j)
				removed = true
			}
		}
		last := objc.Send[int](menu, sel("numberOfItems")) - 1
		if removed && last >= 0 && objc.Send[bool](
			menu.Send(sel("itemAtIndex:"), last), sel("isSeparatorItem")) {
			menu.Send(sel("removeItemAtIndex:"), last)
		}
	}
}

// stripMainMenuEditItems is the deferred form of stripSystemEditItems,
// on the installed menubar.
func stripMainMenuEditItems(_ objc.ID, _ objc.SEL, _ objc.ID) {
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	stripSystemEditItems(nsApp().Send(sel("mainMenu")), installed.edit)
}

func encodeShortcut(s gui.Shortcut) (byte, int) {
	if !s.IsSet() {
		return 0, 0
	}
	var ch byte
	k := s.Key
	switch {
	case k >= gui.KeyA && k <= gui.KeyZ:
		ch = byte('A' + (k - gui.KeyA))
	case k >= gui.Key0 && k <= gui.Key9:
		ch = byte('0' + (k - gui.Key0))
	// Punctuation keys pass straight through: each is a valid AppKit key
	// equivalent, and buildMenu's lowercase fold is a no-op for them.
	// Spelled out per key rather than by ASCII range — the KeyCode values
	// only coincide with ASCII by convention (see event.go).
	case k == gui.KeySpace:
		ch = ' '
	case k == gui.KeyApostrophe:
		ch = '\''
	case k == gui.KeyComma:
		ch = ','
	case k == gui.KeyMinus:
		ch = '-'
	case k == gui.KeyPeriod:
		ch = '.'
	case k == gui.KeySlash:
		ch = '/'
	case k == gui.KeySemicolon:
		ch = ';'
	case k == gui.KeyEqual:
		ch = '='
	case k == gui.KeyLeftBracket:
		ch = '['
	case k == gui.KeyBackslash:
		ch = '\\'
	case k == gui.KeyRightBracket:
		ch = ']'
	case k == gui.KeyGraveAccent:
		ch = '`'
	default:
		return 0, 0
	}
	var mods int
	if s.Modifiers.Has(gui.ModSuper) {
		mods |= 1
	}
	if s.Modifiers.Has(gui.ModShift) {
		mods |= 2
	}
	if s.Modifiers.Has(gui.ModAlt) {
		mods |= 4
	}
	if s.Modifiers.Has(gui.ModCtrl) {
		mods |= 8
	}
	return ch, mods
}

// SetMenubar installs a native macOS menubar.
func SetMenubar(
	cfg gui.NativeMenubarCfg, actionCb func(string),
) {
	mu.Lock()
	menubarActionCb = actionCb
	mu.Unlock()

	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	buildMenubar(cfg).install()

	if cfg.SuppressSystemEditItems {
		// macOS adds its items after setMainMenu: returns, so remove them
		// on a later pass of the main run loop. The cgo form used
		// dispatch_async to the main queue, which the same run loop
		// drains.
		menuTarget().Send(sel("performSelectorOnMainThread:withObject:waitUntilDone:"),
			sel("stripSystemEditItems:"), objc.ID(0), false)
	}
}

// ClearMenubar removes the native menubar.
func ClearMenubar() {
	mu.Lock()
	menubarActionCb = nil
	mu.Unlock()
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	newMenubar().install()
}

// imageFromPNG returns an autoreleased template NSImage of the standard
// status item size, or 0 when b is empty or not an image.
func imageFromPNG(b []byte) objc.ID {
	if len(b) == 0 {
		return 0
	}
	// dataWithBytes:length: copies b before it returns.
	data := class("NSData").Send(sel("dataWithBytes:length:"),
		unsafe.Pointer(&b[0]), uint(len(b)))
	img := class("NSImage").Send(sel("alloc")).Send(sel("initWithData:"), data)
	if img == 0 {
		return 0
	}
	img.Send(sel("autorelease"))
	// Template images adapt to menu bar appearance.
	img.Send(sel("setTemplate:"), true)
	img.Send(sel("setSize:"), nsSize{Width: 18, Height: 18})
	return img
}

// configureTray sets the icon, tooltip and menu of status item si. An
// empty icon, tooltip or menu keeps the one si has, as in the cgo form.
func configureTray(si objc.ID, trayID int, cfg gui.SystemTrayCfg) {
	button := si.Send(sel("button"))
	if img := imageFromPNG(cfg.IconPNG); img != 0 {
		button.Send(sel("setImage:"), img)
	}
	if cfg.Tooltip != "" {
		button.Send(sel("setToolTip:"), text(cfg.Tooltip))
	}
	if len(cfg.Menu) > 0 {
		si.Send(sel("setMenu:"), buildMenu("", cfg.Menu, trayID))
	}
}

// CreateSystemTray creates a tray icon with menu.
func CreateSystemTray(
	cfg gui.SystemTrayCfg, actionCb func(string),
) (int, error) {
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)

	mu.Lock()
	trayID := nextTrayID
	nextTrayID++
	mu.Unlock()

	si := class("NSStatusBar").Send(sel("systemStatusBar")).
		Send(sel("statusItemWithLength:"), variableStatusItemLength).
		Send(sel("retain")) // released by RemoveSystemTray
	configureTray(si, trayID, cfg)

	mu.Lock()
	trays[trayID] = si
	trayActionCbs[trayID] = actionCb
	mu.Unlock()
	return trayID, nil
}

// UpdateSystemTray updates an existing tray entry.
func UpdateSystemTray(id int, cfg gui.SystemTrayCfg) {
	mu.Lock()
	si := trays[id]
	mu.Unlock()
	if si == 0 {
		return
	}
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	configureTray(si, id, cfg)
}

// RemoveSystemTray removes a tray icon.
func RemoveSystemTray(id int) {
	mu.Lock()
	si := trays[id]
	delete(trays, id)
	delete(trayActionCbs, id)
	mu.Unlock()
	if si == 0 {
		return
	}
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	class("NSStatusBar").Send(sel("systemStatusBar")).Send(sel("removeStatusItem:"), si)
	si.Send(sel("release"))
}

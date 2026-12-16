//go:build darwin && !ios

package nativemenu

import (
	"strings"

	"github.com/ebitengine/purego/objc"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/internal/darwinffi"
)

// The menubar and the menus that go-gui adds to it: the app menu, Edit and
// Window. macOS has no ready-made titles for them, so they come from the
// locale and follow a switch to another one (#1567).

// menuText picks a menu's or an item's text from a locale.
type menuText func(*gui.Locale) string

// menubar is a built menubar.
type menubar struct {
	bar     objc.ID // NSMenu, autoreleased
	windows objc.ID // the Window submenu, or 0
	edit    objc.ID // the Edit submenu that go-gui added, or 0
	loc     gui.Locale
	titles  []localeTitle
}

// localeTitle is an NSMenu or an NSMenuItem whose title is a text of the
// locale. The app's own menus are not among them: only the app knows
// their translations.
type localeTitle struct {
	obj  objc.ID
	text menuText
}

// installed is the menubar that NSApp has. Its titles are retained. Main
// thread only, like the menus.
var installed menubar

// install makes m the app's menubar.
func (m *menubar) install() {
	for _, t := range m.titles {
		t.obj.Send(sel("retain"))
	}
	app := nsApp()
	if m.windows != 0 {
		// AppKit appends the open-window list to this menu.
		app.Send(sel("setWindowsMenu:"), m.windows)
	}
	app.Send(sel("setMainMenu:"), m.bar)
	for _, t := range installed.titles {
		t.obj.Send(sel("release"))
	}
	installed = *m
}

// setTitles gives every title of m its text in loc.
func (m *menubar) setTitles(loc *gui.Locale) {
	for _, t := range m.titles {
		t.obj.Send(sel("setTitle:"), text(t.text(loc)))
	}
}

// LocaleChanged gives the menus that go-gui added the texts of the app's
// locale. The menubar stays in place, so an open menu and the list of open
// windows are not disturbed. Main thread only.
func LocaleChanged() {
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	loc := gui.CurrentLocale()
	installed.setTitles(&loc)
}

// InstallDefaultMenubar installs the menubar of an app that sets none: the
// app menu and the Window menu. Quit sends quit to target.
func InstallDefaultMenubar(appName string, target objc.ID, quit objc.SEL) {
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	m := newMenubar()
	m.add(m.appMenu(gui.NativeMenubarCfg{AppName: appName}, target, quit))
	m.add(m.windowMenu())
	m.install()
}

func newMenubar() *menubar {
	return &menubar{bar: newMenu(""), loc: gui.CurrentLocale()}
}

func (m *menubar) add(item objc.ID) { m.bar.Send(sel("addItem:"), item) }

// item returns a menu item with a text of the locale.
func (m *menubar) item(t menuText, action objc.SEL, key string) objc.ID {
	it := newItem(t(&m.loc), action, key)
	m.titles = append(m.titles, localeTitle{it, t})
	return it
}

// stdItem is one item of a standard menu. A nil text is a separator.
type stdItem struct {
	text        menuText
	action, key string
	mods        uint
}

// editItems are the standard Edit menu items. They go to the responder
// chain, so a text view handles them.
//
// Undo and Redo have no text in the locale: each time the menu opens,
// NSWindow gives them its own titles, in the language that macOS picked for
// the app.
var editItems = []stdItem{
	{func(*gui.Locale) string { return "Undo" }, "undo:", "z", modCommand},
	{func(*gui.Locale) string { return "Redo" }, "redo:", "Z", modCommand | modShift},
	{},
	{func(l *gui.Locale) string { return l.StrCut }, "cut:", "x", modCommand},
	{func(l *gui.Locale) string { return l.StrCopy }, "copy:", "c", modCommand},
	{func(l *gui.Locale) string { return l.StrPaste }, "paste:", "v", modCommand},
	{},
	{func(l *gui.Locale) string { return l.StrSelectAll }, "selectAll:", "a", modCommand},
}

// windowItems are the items of the Window menu, which gives an app Cmd+W
// and Cmd+M.
var windowItems = []stdItem{
	{func(l *gui.Locale) string { return l.StrClose }, "performClose:", "w", modCommand},
	{func(l *gui.Locale) string { return l.StrMinimize }, "performMiniaturize:", "m", modCommand},
	{func(l *gui.Locale) string { return l.StrZoom }, "performZoom:", "", 0},
	{},
	{func(l *gui.Locale) string { return l.StrBringAllToFront }, "arrangeInFront:", "", 0},
}

// stdMenu returns a menubar item whose submenu holds items.
func (m *menubar) stdMenu(title menuText, items []stdItem) objc.ID {
	menu := newMenu(title(&m.loc))
	m.titles = append(m.titles, localeTitle{menu, title})
	for _, s := range items {
		if s.text == nil {
			menu.Send(sel("addItem:"), separator())
			continue
		}
		mi := m.item(s.text, sel(s.action), s.key)
		if s.key != "" {
			mi.Send(sel("setKeyEquivalentModifierMask:"), s.mods)
		}
		menu.Send(sel("addItem:"), mi)
	}
	item := m.item(title, 0, "")
	item.Send(sel("setSubmenu:"), menu)
	return item
}

func (m *menubar) editMenu() objc.ID {
	item := m.stdMenu(func(l *gui.Locale) string { return l.StrMenuEdit }, editItems)
	m.edit = item.Send(sel("submenu"))
	return item
}

func (m *menubar) windowMenu() objc.ID {
	item := m.stdMenu(func(l *gui.Locale) string { return l.StrMenuWindow }, windowItems)
	m.windows = item.Send(sel("submenu"))
	return item
}

// withAppName puts name at the %s of format. A format with no %s, such as
// an app's own "Quit", stays as it is.
func withAppName(format, name string) string {
	return strings.Replace(format, "%s", name, 1)
}

// appMenu returns the app menu: About, then Quit, which sends quit to
// target. A target of 0 is the responder chain.
func (m *menubar) appMenu(cfg gui.NativeMenubarCfg, target objc.ID, quit objc.SEL) objc.ID {
	name := cfg.AppName
	menu := newMenu(name)
	// OmitAboutItem leaves the app menu with Quit only — for apps that
	// place About under their own Help menu. The separator goes with it:
	// a leading separator above Quit reads as a rendering bug.
	if !cfg.OmitAboutItem {
		title := func(l *gui.Locale) string { return withAppName(l.StrAboutApp, name) }
		var about objc.ID
		if cfg.AboutActionID != "" {
			// Route through the user action callback so the app can show
			// its own About dialog instead of the system About panel.
			// Deliberate deviation from the AppKit-selector pattern used
			// by Quit: About content is app-defined, not OS-defined.
			about = m.item(title, sel("menuItemClicked:"), "")
			about.Send(sel("setTarget:"), menuTarget())
			about.Send(sel("setRepresentedObject:"), darwinffi.NSString(cfg.AboutActionID))
		} else {
			about = m.item(title, sel("orderFrontStandardAboutPanel:"), "")
		}
		menu.Send(sel("addItem:"), about)
		menu.Send(sel("addItem:"), separator())
	}
	quitItem := m.item(func(l *gui.Locale) string { return withAppName(l.StrQuitApp, name) }, quit, "q")
	quitItem.Send(sel("setKeyEquivalentModifierMask:"), uint(modCommand))
	if target != 0 {
		quitItem.Send(sel("setTarget:"), target)
	}
	menu.Send(sel("addItem:"), quitItem)

	item := newItem(name, 0, "")
	item.Send(sel("setSubmenu:"), menu)
	return item
}

// itemTitle returns the title of the item at index i of menu.
func itemTitle(menu objc.ID, i int) string {
	t := menu.Send(sel("itemAtIndex:"), i).Send(sel("title"))
	return darwinffi.GoString(uintptr(t))
}

// buildMenubar returns the menubar for cfg.
func buildMenubar(cfg gui.NativeMenubarCfg) *menubar {
	m := newMenubar()
	m.add(m.appMenu(cfg, 0, sel("terminate:")))

	for i := range cfg.Menus {
		c := &cfg.Menus[i]
		top := newItem(c.Title, 0, "")
		top.Send(sel("setSubmenu:"), buildMenu(c.Title, c.Items, 0))
		m.add(top)
	}

	if cfg.IncludeEditMenu {
		// Insert after File if present, or at index 1.
		idx := 1
		if objc.Send[int](m.bar, sel("numberOfItems")) > 1 {
			idx = 2
		}
		m.bar.Send(sel("insertItem:atIndex:"), m.editMenu(), idx)
	}

	// macOS convention puts the Window menu second to last, immediately
	// before Help — so insert before a user-supplied Help menu when there
	// is one, else append. The app's title for it is English or the
	// locale's word. The first menu is the app menu, whose title is the
	// app's name, so the search skips it.
	if cfg.IncludeWindowMenu {
		n := objc.Send[int](m.bar, sel("numberOfItems"))
		idx := n
		for i := 1; i < n; i++ {
			if t := itemTitle(m.bar, i); t == "Help" || t == m.loc.StrMenuHelp {
				idx = i
				break
			}
		}
		m.bar.Send(sel("insertItem:atIndex:"), m.windowMenu(), idx)
	}
	return m
}

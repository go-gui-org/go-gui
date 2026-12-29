package main

import "github.com/go-gui-org/go-gui/gui"

func (u *ui) settings(room float32) gui.View {
	a := u.app
	look := u.sheet("Look", nil,
		u.setting("Theme", "Colors of the whole window",
			toggle("theme", "Theme", a.Dark, false, "Light", "Dark", func(dark bool, w *gui.Window) {
				a.Dark = dark
				applyTheme(w)
			})),
		u.setting("Sidebar", "Icons alone leave more room",
			toggle("sidebar", "Sidebar", u.navIsNarrow(), u.smallWindow(), "Names", "Icons",
				func(narrow bool, _ *gui.Window) { a.NarrowNav = narrow })),
		u.setting("Rows", "How much a list shows at once",
			toggle("rows", "Rows", a.Compact, false, "Roomy", "Compact",
				func(compact bool, _ *gui.Window) { a.Compact = compact })))
	data := u.sheet("Sample data", nil,
		u.setting("Start over", "Brings back all orders and the stock as they were",
			gui.Button(u.button("reset", "", "Reset…", a.askReset))))
	return u.scroll(room, gui.Column(look), gui.Column(data))
}

func (a *App) askReset(w *gui.Window) {
	ask(w, question{
		title: "Reset the sample data?",
		text:  "Your changes to orders, stock and activity are lost.",
		no:    "Keep changes",
		yes:   "Reset",
		do: func(win *gui.Window) {
			a.resetData()
			win.Toast(gui.ToastCfg{
				Title: "Sample data is back", Severity: gui.ToastSuccess,
			})
		},
	})
}

func (u *ui) setting(name, text string, control gui.View) gui.View {
	return u.listRow(64, u.twoLines(name, text), control)
}

// toggle is a choice between two names, the second of which is on.
func toggle(
	id, name string, on, disabled bool, off, yes string, set func(bool, *gui.Window),
) gui.View {
	value := off
	if on {
		value = yes
	}
	return choice(id, name, value, []string{off, yes}, disabled,
		func(v string, w *gui.Window) { set(v == yes, w) })
}

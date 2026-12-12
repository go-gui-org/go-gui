// The toggle_group example shows gui.ToggleGroup: one selection state
// shared by a set of options, drawn as toggle buttons, switches or
// checkboxes. It has a single-select alignment toolbar, a multi-select
// switch group in a group box, and a checkbox group laid out by the
// Layout hook.
package main

import (
	"flag"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

// App is the window state. The app owns the selection: OnSelect reports
// the clicked value, and the app stores it for the next frame.
type App struct {
	Align    string
	Notify   []string
	Toppings []string
}

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	flag.Parse()

	gui.SetTheme(gui.ThemeDark)
	w := gui.NewWindow(gui.WindowCfg{
		State: &App{
			Align:    "left",
			Notify:   []string{"email"},
			Toppings: []string{"cheese", "olives"},
		},
		Title:  "Toggle Group",
		Width:  520,
		Height: 420,
		OnInit: func(w *gui.Window) {
			w.SetView(mainView)
		},
	})

	if *screenshot != "" {
		if err := soft.RenderToPNG(w, 2, *screenshot); err != nil {
			log.Fatalf("screenshot: %v", err)
		}
		os.Exit(0)
	}
	backend.Run(w)
}

func mainView(w *gui.Window) gui.View {
	ww, wh := w.WindowSize()
	app := gui.State[App](w)
	return gui.Column(gui.ContainerCfg{
		Width:   float32(ww),
		Height:  float32(wh),
		Sizing:  gui.FixedFixed,
		Padding: gui.PaddingLarge,
		Spacing: gui.SpacingLarge,
		Content: []gui.View{
			alignToolbar(app),
			notifyGroup(app),
			toppingsGroup(app),
			gui.Text(gui.TextCfg{Text: status(app)}),
		},
	})
}

// doc:snippet-begin align-toolbar

// alignToolbar is a single-select group of icon-only toggle buttons.
// The group sets each option's selected state from Value and reports
// the clicked option to OnSelect. Icon-only options set A11YLabel.
func alignToolbar(app *App) gui.View {
	return gui.ToggleGroupRow(gui.ToggleGroupCfg{
		ID:         "align",
		Kind:       gui.ToggleGroupButton,
		Variant:    gui.ButtonGhost,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Value:      app.Align,
		Options: []gui.ToggleOption{
			{Value: "left", Icon: gui.IconCfg{Glyph: gui.IconAlignLeft},
				A11YCfg: gui.A11YCfg{A11YLabel: "Align left"}},
			{Value: "center", Icon: gui.IconCfg{Glyph: gui.IconAlignCenter},
				A11YCfg: gui.A11YCfg{A11YLabel: "Align center"}},
			{Value: "right", Icon: gui.IconCfg{Glyph: gui.IconAlignRight},
				A11YCfg: gui.A11YCfg{A11YLabel: "Align right"}},
		},
		OnSelect: func(v string, ctx gui.EventCtx) {
			gui.State[App](ctx.Window).Align = v
			ctx.Consume()
		},
	})
}

// doc:snippet-end align-toolbar

// doc:snippet-begin notify-group

// notifyGroup is a multi-select group of switches. With Multiple the
// group reads Values, and OnSelect still reports one clicked value:
// the app adds it to its set or removes it.
func notifyGroup(app *App) gui.View {
	return gui.ToggleGroupColumn(gui.ToggleGroupCfg{
		ID:       "notify",
		Title:    "Notifications",
		Kind:     gui.ToggleGroupSwitch,
		Multiple: true,
		Values:   app.Notify,
		Options: []gui.ToggleOption{
			{Label: "Email", Value: "email"},
			{Label: "Push", Value: "push"},
			{Label: "SMS", Value: "sms"},
		},
		OnSelect: func(v string, ctx gui.EventCtx) {
			s := gui.State[App](ctx.Window)
			s.Notify = flip(s.Notify, v)
			ctx.Consume()
		},
	})
}

// flip adds v to set, or removes it when it is there already.
func flip(set []string, v string) []string {
	if i := slices.Index(set, v); i >= 0 {
		return slices.Delete(set, i, i+1)
	}
	return append(set, v)
}

// doc:snippet-end notify-group

// toppingsGroup is a multi-select checkbox group. Layout puts the
// option views in a wrapping row; the group box, its ID scope and its
// a11y role stay the group's.
func toppingsGroup(app *App) gui.View {
	return gui.ToggleGroupColumn(gui.ToggleGroupCfg{
		ID:       "toppings",
		Title:    "Toppings",
		Kind:     gui.ToggleGroupCheckbox,
		Multiple: true,
		Values:   app.Toppings,
		Items:    []string{"cheese", "olives", "peppers", "onions", "basil"},
		Sizing:   gui.FillFit,
		Layout: func(opts []gui.View) gui.View {
			return gui.Wrap(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Spacing:    gui.SpacingMedium,
				Content:    opts,
			})
		},
		OnSelect: func(v string, ctx gui.EventCtx) {
			s := gui.State[App](ctx.Window)
			s.Toppings = flip(s.Toppings, v)
			ctx.Consume()
		},
	})
}

// status names the current selection of each group.
func status(app *App) string {
	return "Align: " + app.Align +
		" · Notify: " + list(app.Notify) +
		" · Toppings: " + list(app.Toppings)
}

func list(set []string) string {
	if len(set) == 0 {
		return "none"
	}
	return strings.Join(set, ", ")
}

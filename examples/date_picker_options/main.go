// This example demonstrates DatePicker configuration with toggleable options, weekday, month, and year filters, date bounds, and theme switching.
// Date Picker Options example demonstrates DatePicker configuration
// with toggleable options, weekday/month/year filters, MinDate/MaxDate
// bounds, a DateDisabled predicate, and theme switching.
package main

import (
	"time"

	"flag"
	"log"
	"os"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

type App struct {
	WeekdaysLen string

	Dates              []time.Time
	HideTodayIndicator bool
	MondayFirst        bool
	ShowAdjacentMonths bool
	SelectMultiple     bool

	// Date bounds and the disabled-day predicate (#1497).
	DisablePast    bool
	Next60Days     bool
	BlockThirteens bool
	MarkPaydays    bool

	AllowMonday    bool
	AllowTuesday   bool
	AllowWednesday bool
	AllowThursday  bool
	AllowFriday    bool
	AllowSaturday  bool
	AllowSunday    bool

	AllowJanuary   bool
	AllowFebruary  bool
	AllowMarch     bool
	AllowApril     bool
	AllowMay       bool
	AllowJune      bool
	AllowJuly      bool
	AllowAugust    bool
	AllowSeptember bool
	AllowOctober   bool
	AllowNovember  bool
	AllowDecember  bool

	AllowYearNow  bool
	AllowYearLast bool
	AllowYearNext bool

	AllowToday        bool
	AllowYesterday    bool
	AllowFirstOfMonth bool

	LightTheme bool
}

// state is the typed state accessor for this window. Callbacks
// reach the app state through it instead of repeating
// gui.State[App](...) at every site.
func state(w *gui.Window) *App {
	return gui.State[App](w)
}

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	flag.Parse()

	gui.SetTheme(gui.ThemeDark)

	w := gui.NewWindow(gui.WindowCfg{
		State:  &App{WeekdaysLen: "one"},
		Title:  "Date Picker Options Demo",
		Width:  1200,
		Height: 950,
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
	app := state(w)

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFill,
		HAlign:  gui.HAlignCenter,
		VAlign:  gui.VAlignMiddle,
		Spacing: gui.SpacingLarge,
		Content: []gui.View{
			borderedGroup("Calendar", []gui.View{datePicker(app, w)}),
			gui.Row(gui.ContainerCfg{
				Padding: gui.NoPadding,
				Spacing: gui.SpacingPx(2 * w.Theme().SpacingLarge),
				Content: []gui.View{
					optionsGroup(app),
					weekdaysGroup(app),
					monthsGroup(app),
					yearsDatesGroup(app, w),
				},
			}),
		},
	})
}

func datePicker(app *App, w *gui.Window) gui.View {
	var weekdaysLen gui.DatePickerWeekdayLen
	switch app.WeekdaysLen {
	case "three":
		weekdaysLen = gui.WeekdayThreeLetter
	case "full":
		weekdaysLen = gui.WeekdayFull
	default:
		weekdaysLen = gui.WeekdayOneLetter
	}

	var allowedWeekdays []gui.DatePickerWeekdays
	if app.AllowMonday {
		allowedWeekdays = append(allowedWeekdays, gui.DatePickerMonday)
	}
	if app.AllowTuesday {
		allowedWeekdays = append(allowedWeekdays, gui.DatePickerTuesday)
	}
	if app.AllowWednesday {
		allowedWeekdays = append(allowedWeekdays, gui.DatePickerWednesday)
	}
	if app.AllowThursday {
		allowedWeekdays = append(allowedWeekdays, gui.DatePickerThursday)
	}
	if app.AllowFriday {
		allowedWeekdays = append(allowedWeekdays, gui.DatePickerFriday)
	}
	if app.AllowSaturday {
		allowedWeekdays = append(allowedWeekdays, gui.DatePickerSaturday)
	}
	if app.AllowSunday {
		allowedWeekdays = append(allowedWeekdays, gui.DatePickerSunday)
	}

	var allowedMonths []gui.DatePickerMonths
	if app.AllowJanuary {
		allowedMonths = append(allowedMonths, gui.DatePickerJanuary)
	}
	if app.AllowFebruary {
		allowedMonths = append(allowedMonths, gui.DatePickerFebruary)
	}
	if app.AllowMarch {
		allowedMonths = append(allowedMonths, gui.DatePickerMarch)
	}
	if app.AllowApril {
		allowedMonths = append(allowedMonths, gui.DatePickerApril)
	}
	if app.AllowMay {
		allowedMonths = append(allowedMonths, gui.DatePickerMay)
	}
	if app.AllowJune {
		allowedMonths = append(allowedMonths, gui.DatePickerJune)
	}
	if app.AllowJuly {
		allowedMonths = append(allowedMonths, gui.DatePickerJuly)
	}
	if app.AllowAugust {
		allowedMonths = append(allowedMonths, gui.DatePickerAugust)
	}
	if app.AllowSeptember {
		allowedMonths = append(allowedMonths, gui.DatePickerSeptember)
	}
	if app.AllowOctober {
		allowedMonths = append(allowedMonths, gui.DatePickerOctober)
	}
	if app.AllowNovember {
		allowedMonths = append(allowedMonths, gui.DatePickerNovember)
	}
	if app.AllowDecember {
		allowedMonths = append(allowedMonths, gui.DatePickerDecember)
	}

	today := time.Now()
	var allowedYears []int
	if app.AllowYearNow {
		allowedYears = append(allowedYears, today.Year())
	}
	if app.AllowYearLast {
		allowedYears = append(allowedYears, today.Year()-1)
	}
	if app.AllowYearNext {
		allowedYears = append(allowedYears, today.Year()+1)
	}

	var allowedDates []time.Time
	if app.AllowToday {
		allowedDates = append(allowedDates, today)
	}
	if app.AllowYesterday {
		allowedDates = append(allowedDates, today.AddDate(0, 0, -1))
	}
	if app.AllowFirstOfMonth {
		allowedDates = append(allowedDates,
			time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.Local))
	}

	minDate, maxDate, dateDisabled := dateRules(app, today)

	// Unset, the week starts on the locale's first day.
	var firstDay gui.Opt[time.Weekday]
	if app.MondayFirst {
		firstDay = gui.Some(time.Monday)
	}

	return gui.DatePicker(gui.DatePickerCfg{
		ID:                 "example",
		MinDate:            minDate,
		MaxDate:            maxDate,
		DateDisabled:       dateDisabled,
		DayStyle:           dayStyle(app, w.Theme()),
		Dates:              app.Dates,
		HideTodayIndicator: app.HideTodayIndicator,
		FirstDayOfWeek:     firstDay,
		ShowAdjacentMonths: app.ShowAdjacentMonths,
		SelectMultiple:     app.SelectMultiple,
		WeekdaysLen:        weekdaysLen,
		AllowedWeekdays:    allowedWeekdays,
		AllowedMonths:      allowedMonths,
		AllowedYears:       allowedYears,
		AllowedDates:       allowedDates,
		OnSelect: func(times []time.Time, ctx gui.EventCtx) {
			state(ctx.Window).Dates = times
			ctx.Consume()
		},
	})
}

// dateRules builds the bounds and the predicate from the options.
// MinDate and MaxDate are inclusive and compare the calendar day only,
// so today's time of day does not matter. A zero value leaves that
// side open. DateDisabled covers what a bound cannot, such as
// holidays. It runs once per visible day each frame, so it stays cheap.
func dateRules(app *App, today time.Time) (
	minDate, maxDate time.Time, dateDisabled func(time.Time) bool,
) {
	if app.DisablePast {
		minDate = today
	}
	if app.Next60Days {
		maxDate = today.AddDate(0, 0, 60)
	}
	if app.BlockThirteens {
		dateDisabled = func(d time.Time) bool { return d.Day() == 13 }
	}
	return minDate, maxDate, dateDisabled
}

// dayStyle marks paydays, the 1st and the 15th, with the theme's
// subtle accent fill. Every other day keeps the picker's own look:
// the colors left unset in the returned style change nothing.
func dayStyle(app *App, theme gui.Theme) func(time.Time, gui.DatePickerDayState) gui.DatePickerDayStyle {
	if !app.MarkPaydays {
		return nil
	}
	fill := theme.ColorAccentSubtle
	return func(day time.Time, st gui.DatePickerDayState) gui.DatePickerDayStyle {
		if st.Selected || (day.Day() != 1 && day.Day() != 15) {
			return gui.DatePickerDayStyle{}
		}
		return gui.DatePickerDayStyle{Fill: fill}
	}
}

func optionsGroup(app *App) gui.View {
	return gui.Column(gui.ContainerCfg{
		Padding: gui.NoPadding,
		Content: []gui.View{
			borderedGroup("Options", []gui.View{
				gui.Checkbox(gui.CheckboxCfg{
					ID:       "date_picker_options_options_group",
					Label:    "Monday first day of week",
					Selected: app.MondayFirst,
					OnClick: func(ctx gui.EventCtx) {
						state(ctx.Window).MondayFirst =
							!state(ctx.Window).MondayFirst
						ctx.Consume()
					},
				}),
				gui.Checkbox(gui.CheckboxCfg{
					ID:       "date_picker_options_options_group_2",
					Label:    "Show adjacent months",
					Selected: app.ShowAdjacentMonths,
					OnClick: func(ctx gui.EventCtx) {
						state(ctx.Window).ShowAdjacentMonths =
							!state(ctx.Window).ShowAdjacentMonths
						ctx.Consume()
					},
				}),
				gui.Checkbox(gui.CheckboxCfg{
					ID:       "date_picker_options_options_group_3",
					Label:    "Hide today indicator",
					Selected: app.HideTodayIndicator,
					OnClick: func(ctx gui.EventCtx) {
						state(ctx.Window).HideTodayIndicator =
							!state(ctx.Window).HideTodayIndicator
						ctx.Consume()
					},
				}),
				gui.Checkbox(gui.CheckboxCfg{
					ID:       "date_picker_options_options_group_4",
					Label:    "Multiple select",
					Selected: app.SelectMultiple,
					OnClick: func(ctx gui.EventCtx) {
						state(ctx.Window).SelectMultiple =
							!state(ctx.Window).SelectMultiple
						ctx.Consume()
					},
				}),
				gui.Checkbox(gui.CheckboxCfg{
					ID:       "date_picker_options_disable_past",
					Label:    "Disable past dates",
					Selected: app.DisablePast,
					OnClick: func(ctx gui.EventCtx) {
						state(ctx.Window).DisablePast =
							!state(ctx.Window).DisablePast
						ctx.Consume()
					},
				}),
				gui.Checkbox(gui.CheckboxCfg{
					ID:       "date_picker_options_next_60_days",
					Label:    "Up to 60 days ahead",
					Selected: app.Next60Days,
					OnClick: func(ctx gui.EventCtx) {
						state(ctx.Window).Next60Days =
							!state(ctx.Window).Next60Days
						ctx.Consume()
					},
				}),
				gui.Checkbox(gui.CheckboxCfg{
					ID:       "date_picker_options_block_13",
					Label:    "Block every 13th",
					Selected: app.BlockThirteens,
					OnClick: func(ctx gui.EventCtx) {
						state(ctx.Window).BlockThirteens =
							!state(ctx.Window).BlockThirteens
						ctx.Consume()
					},
				}),
				gui.Checkbox(gui.CheckboxCfg{
					ID:       "date_picker_options_paydays",
					Label:    "Mark paydays (1st, 15th)",
					Selected: app.MarkPaydays,
					OnClick: func(ctx gui.EventCtx) {
						state(ctx.Window).MarkPaydays =
							!state(ctx.Window).MarkPaydays
						ctx.Consume()
					},
				}),
			}),
		},
	})
}

func weekdaysGroup(app *App) gui.View {
	return gui.Column(gui.ContainerCfg{
		Padding: gui.NoPadding,
		Content: []gui.View{
			weekdaysLenGroup(app),
			gui.Rectangle(gui.RectangleCfg{Color: gui.ColorTransparent}),
			allowedWeekdaysGroup(app),
		},
	})
}

func weekdaysLenGroup(app *App) gui.View {
	return borderedGroup("Weekdays", []gui.View{
		gui.RadioButtonGroupColumn(gui.RadioButtonGroupCfg{
			ID:      "date_picker_options_weekdays_len_group",
			Sizing:  gui.FillFit,
			Padding: gui.NoPadding,
			Value:   app.WeekdaysLen,
			Options: []gui.RadioOption{
				gui.NewRadioOption("One letter", "one"),
				gui.NewRadioOption("Three letter", "three"),
				gui.NewRadioOption("Full", "full"),
			},
			OnSelect: func(value string, ctx gui.EventCtx) {
				state(ctx.Window).WeekdaysLen = value
				ctx.Consume()
			},
		}),
	})
}

func allowedWeekdaysGroup(app *App) gui.View {
	type weekdayToggle struct {
		id       string
		label    string
		selected bool
		toggle   func(*App)
	}
	days := []weekdayToggle{
		{"mon", "Monday", app.AllowMonday, func(a *App) { a.AllowMonday = !a.AllowMonday }},
		{"tue", "Tuesday", app.AllowTuesday, func(a *App) { a.AllowTuesday = !a.AllowTuesday }},
		{"wed", "Wednesday", app.AllowWednesday, func(a *App) { a.AllowWednesday = !a.AllowWednesday }},
		{"thu", "Thursday", app.AllowThursday, func(a *App) { a.AllowThursday = !a.AllowThursday }},
		{"fri", "Friday", app.AllowFriday, func(a *App) { a.AllowFriday = !a.AllowFriday }},
		{"sat", "Saturday", app.AllowSaturday, func(a *App) { a.AllowSaturday = !a.AllowSaturday }},
		{"sun", "Sunday", app.AllowSunday, func(a *App) { a.AllowSunday = !a.AllowSunday }},
	}

	content := make([]gui.View, len(days))
	for i, d := range days {
		toggle := d.toggle
		content[i] = gui.Checkbox(gui.CheckboxCfg{
			ID:       d.id,
			Label:    d.label,
			Selected: d.selected,
			OnClick: func(ctx gui.EventCtx) {
				toggle(state(ctx.Window))
				ctx.Consume()
			},
		})
	}

	return borderedGroup("Allowed weekdays", content)
}

func monthsGroup(app *App) gui.View {
	type monthToggle struct {
		id       string
		label    string
		selected bool
		toggle   func(*App)
	}
	months := []monthToggle{
		{"jan", "January", app.AllowJanuary, func(a *App) { a.AllowJanuary = !a.AllowJanuary }},
		{"feb", "February", app.AllowFebruary, func(a *App) { a.AllowFebruary = !a.AllowFebruary }},
		{"mar", "March", app.AllowMarch, func(a *App) { a.AllowMarch = !a.AllowMarch }},
		{"apr", "April", app.AllowApril, func(a *App) { a.AllowApril = !a.AllowApril }},
		{"may", "May", app.AllowMay, func(a *App) { a.AllowMay = !a.AllowMay }},
		{"jun", "June", app.AllowJune, func(a *App) { a.AllowJune = !a.AllowJune }},
		{"jul", "July", app.AllowJuly, func(a *App) { a.AllowJuly = !a.AllowJuly }},
		{"aug", "August", app.AllowAugust, func(a *App) { a.AllowAugust = !a.AllowAugust }},
		{"sep", "September", app.AllowSeptember, func(a *App) { a.AllowSeptember = !a.AllowSeptember }},
		{"oct", "October", app.AllowOctober, func(a *App) { a.AllowOctober = !a.AllowOctober }},
		{"nov", "November", app.AllowNovember, func(a *App) { a.AllowNovember = !a.AllowNovember }},
		{"dec", "December", app.AllowDecember, func(a *App) { a.AllowDecember = !a.AllowDecember }},
	}

	content := make([]gui.View, len(months))
	for i, m := range months {
		toggle := m.toggle
		content[i] = gui.Checkbox(gui.CheckboxCfg{
			ID:       m.id,
			Label:    m.label,
			Selected: m.selected,
			OnClick: func(ctx gui.EventCtx) {
				toggle(state(ctx.Window))
				ctx.Consume()
			},
		})
	}

	return borderedGroup("Allowed months", content)
}

func yearsDatesGroup(app *App, _ *gui.Window) gui.View {
	return gui.Column(gui.ContainerCfg{
		Padding: gui.NoPadding,
		Sizing:  gui.FitFill,
		Content: []gui.View{
			allowedYearsGroup(app),
			gui.Rectangle(gui.RectangleCfg{Color: gui.ColorTransparent}),
			allowedDatesGroup(app),
			gui.Rectangle(gui.RectangleCfg{Sizing: gui.FitFill}),
			gui.Row(gui.ContainerCfg{
				HAlign:  gui.HAlignRight,
				VAlign:  gui.VAlignMiddle,
				Padding: gui.NoPadding,
				Sizing:  gui.FillFit,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID: "date_picker_options_reset",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Reset"}),
						},
						OnClick: func(ctx gui.EventCtx) {
							ctx.Window.DatePickerReset("example")
							app := state(ctx.Window)
							app.Dates = []time.Time{time.Now()}
							app.WeekdaysLen = "one"
							app.MondayFirst = false
							app.ShowAdjacentMonths = false
							app.HideTodayIndicator = false
							app.SelectMultiple = false
							app.DisablePast = false
							app.Next60Days = false
							app.BlockThirteens = false
							app.MarkPaydays = false
							app.AllowMonday = false
							app.AllowTuesday = false
							app.AllowWednesday = false
							app.AllowThursday = false
							app.AllowFriday = false
							app.AllowSaturday = false
							app.AllowSunday = false
							app.AllowJanuary = false
							app.AllowFebruary = false
							app.AllowMarch = false
							app.AllowApril = false
							app.AllowMay = false
							app.AllowJune = false
							app.AllowJuly = false
							app.AllowAugust = false
							app.AllowSeptember = false
							app.AllowOctober = false
							app.AllowNovember = false
							app.AllowDecember = false
							app.AllowYearNow = false
							app.AllowYearLast = false
							app.AllowYearNext = false
							app.AllowToday = false
							app.AllowYesterday = false
							app.AllowFirstOfMonth = false
							ctx.Consume()
						},
					}),
					toggleTheme(app),
				},
			}),
		},
	})
}

func allowedYearsGroup(app *App) gui.View {
	return borderedGroup("Allowed years", []gui.View{
		gui.Text(gui.TextCfg{Text: "Examples"}),
		gui.Checkbox(gui.CheckboxCfg{
			ID:       "year_now",
			Label:    "This year",
			Selected: app.AllowYearNow,
			OnClick: func(ctx gui.EventCtx) {
				year := state(ctx.Window)
				year.AllowYearNow = !year.AllowYearNow
				ctx.Consume()
			},
		}),
		gui.Checkbox(gui.CheckboxCfg{
			ID:       "year_last",
			Label:    "Last year",
			Selected: app.AllowYearLast,
			OnClick: func(ctx gui.EventCtx) {
				year := state(ctx.Window)
				year.AllowYearLast = !year.AllowYearLast
				ctx.Consume()
			},
		}),
		gui.Checkbox(gui.CheckboxCfg{
			ID:       "year_next",
			Label:    "Next year",
			Selected: app.AllowYearNext,
			OnClick: func(ctx gui.EventCtx) {
				year := state(ctx.Window)
				year.AllowYearNext = !year.AllowYearNext
				ctx.Consume()
			},
		}),
	})
}

func allowedDatesGroup(app *App) gui.View {
	return borderedGroup("Allowed dates", []gui.View{
		gui.Text(gui.TextCfg{Text: "Examples"}),
		gui.Checkbox(gui.CheckboxCfg{
			ID:       "tdy",
			Label:    "Today",
			Selected: app.AllowToday,
			OnClick: func(ctx gui.EventCtx) {
				date := state(ctx.Window)
				date.AllowToday = !date.AllowToday
				ctx.Consume()
			},
		}),
		gui.Checkbox(gui.CheckboxCfg{
			ID:       "ydy",
			Label:    "Yesterday",
			Selected: app.AllowYesterday,
			OnClick: func(ctx gui.EventCtx) {
				date := state(ctx.Window)
				date.AllowYesterday = !date.AllowYesterday
				ctx.Consume()
			},
		}),
		gui.Checkbox(gui.CheckboxCfg{
			ID:       "fdy",
			Label:    "First of month",
			Selected: app.AllowFirstOfMonth,
			OnClick: func(ctx gui.EventCtx) {
				date := state(ctx.Window)
				date.AllowFirstOfMonth = !date.AllowFirstOfMonth
				ctx.Consume()
			},
		}),
	})
}

func toggleTheme(app *App) gui.View {
	return gui.Checkbox(gui.CheckboxCfg{
		ID:           "date_picker_options_toggle_theme",
		TextSelect:   gui.IconMoon,
		TextUnselect: gui.IconSunnyO,
		TextStyle:    gui.CurrentTheme().TextStyleIconMedium,
		Padding:      gui.PaddingSmall,

		Selected: app.LightTheme,
		OnClick: func(ctx gui.EventCtx) {
			app := state(ctx.Window)
			app.LightTheme = !app.LightTheme
			if app.LightTheme {
				ctx.Window.SetTheme(gui.ThemeLight)
			} else {
				ctx.Window.SetTheme(gui.ThemeDark)
			}
			ctx.Consume()
		},
	})
}

func borderedGroup(title string, content []gui.View) gui.View {
	theme := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Title:      title,
		TitleBG:    theme.ColorBackground,
		SizeBorder: gui.BorderThin,
		MinWidth:   200,
		Padding:    theme.Cfg.PaddingLarge,

		Content: content,
	})
}

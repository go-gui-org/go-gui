package main

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-gui-org/go-gui/gui"
)

func demoInput(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	app := appState(w)

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Accessibility: supports IME composition, keyboard tab focus, masked input, multiline editing, built-in labels, and read-only fields.",
				TextStyle: t.TextStyleBody,
				Mode:      gui.TextModeWrap,
			}),
			gui.Switch(gui.SwitchCfg{
				ID:       "input-spell-check",
				Label:    "Spell Check",
				Selected: app.InputSpellCheck,
				OnClick: func(ctx gui.EventCtx) {
					appState(ctx.Window).InputSpellCheck = !appState(ctx.Window).InputSpellCheck
				},
			}),
			labeledRow(t, "Text", gui.Input(gui.InputCfg{
				ID:          "input-text",
				Sizing:      gui.FillFit,
				Text:        app.InputText,
				Placeholder: "Enter text...",
				SpellCheck:  app.InputSpellCheck,
				OnTextChanged: func(s string, ctx gui.EventCtx) {
					appState(ctx.Window).InputText = s
				},
			})),
			labeledRow(t, "Password", gui.Input(gui.InputCfg{
				ID:          "input-password",
				Sizing:      gui.FillFit,
				Text:        app.InputPassword,
				Placeholder: "Enter password...",
				IsPassword:  true,
				OnTextChanged: func(s string, ctx gui.EventCtx) {
					appState(ctx.Window).InputPassword = s
				},
			})),
			labeledRow(t, "Phone", gui.Input(gui.InputCfg{
				ID:          "input-phone",
				Sizing:      gui.FillFit,
				Text:        app.InputPhone,
				Placeholder: "(555) 000-0000",
				MaskPreset:  gui.MaskPhoneUS,
				OnTextChanged: func(s string, ctx gui.EventCtx) {
					appState(ctx.Window).InputPhone = s
				},
			})),
			labeledRow(t, "Expiry", gui.Input(gui.InputCfg{
				ID:          "input-expiry",
				Sizing:      gui.FillFit,
				Text:        app.InputExpiry,
				Placeholder: "MM/YY",
				MaskPreset:  gui.MaskExpiryMMYY,
				OnTextChanged: func(s string, ctx gui.EventCtx) {
					appState(ctx.Window).InputExpiry = s
				},
			})),
			// Label is the field's own label: it stacks above the field
			// and names it for assistive tech, with no wrapper row.
			gui.Input(gui.InputCfg{
				ID:          "input-commit",
				Label:       "Name",
				Sizing:      gui.FillFit,
				Text:        app.InputCommitText,
				Placeholder: "Type, then press Enter or Tab away...",
				OnTextChanged: func(s string, ctx gui.EventCtx) {
					appState(ctx.Window).InputCommitText = s
				},
				// Runs before OnTextCommit. The trimmed text also goes
				// back through OnTextChanged, so the field shows it.
				PostCommitNormalize: func(s string, _ gui.InputCommitReason) string {
					return strings.TrimSpace(s)
				},
				// Enter or focus lost. A blur commit runs after the
				// frame, so it uses ctx.Window only (ctx.Layout is nil).
				OnTextCommit: func(s string, reason gui.InputCommitReason, ctx gui.EventCtx) {
					st := appState(ctx.Window)
					st.InputCommitted = s
					st.InputCommitReason = reason
					st.InputCommitSeen = true
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      inputCommitLine(app),
				TextStyle: t.TextStyleSecondary,
				Mode:      gui.TextModeWrap,
			}),
			labeledRow(t, "Read-only", gui.Input(inputReadOnlyCfg(app))),
			labeledRow(t, "Multiline", gui.Input(gui.InputCfg{
				ID:          "input-multi",
				Sizing:      gui.FillFit,
				Text:        app.InputMultiline,
				Placeholder: "Multiple lines...",
				Mode:        gui.InputMultiline,
				Height:      90,
				SpellCheck:  app.InputSpellCheck,
				// A note field: 10,000 characters are plenty. The
				// default budget is 1,048,576.
				MaxLength: 10_000,
				OnTextChanged: func(s string, ctx gui.EventCtx) {
					st := appState(ctx.Window)
					st.InputMultiline = s
					st.InputPasteNotice = ""
				},
				// A paste that would take the field past MaxLength is
				// refused whole; tell the user why.
				OnPasteRejected: func(text string, ctx gui.EventCtx) {
					appState(ctx.Window).InputPasteNotice = fmt.Sprintf(
						"Paste refused: %d characters do not fit in this field.",
						utf8.RuneCountInString(text))
				},
			})),
			gui.Text(gui.TextCfg{
				Text:      app.InputPasteNotice,
				TextStyle: t.TextStyleError,
				Mode:      gui.TextModeWrap,
				Invisible: app.InputPasteNotice == "",
			}),
			labeledRow(t, "Large text", gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Spacing:    gui.SpacingSmall,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					// No MaxLength: the default budget holds a large
					// paste, and only the lines in view are shaped.
					gui.Input(gui.InputCfg{
						ID:          "input-large",
						Sizing:      gui.FillFixed,
						Height:      160,
						Text:        app.InputLarge,
						Placeholder: "Paste a large text, or fill it below...",
						Mode:        gui.InputMultiline,
						Scrollable:  true,
						OnTextChanged: func(s string, ctx gui.EventCtx) {
							appState(ctx.Window).InputLarge = s
						},
					}),
					gui.Row(gui.ContainerCfg{
						Sizing:     gui.FillFit,
						Spacing:    gui.SpacingSmall,
						Padding:    gui.NoPadding,
						SizeBorder: gui.NoBorder,
						VAlign:     gui.VAlignMiddle,
						Content: []gui.View{
							gui.Button(gui.ButtonCfg{
								ID:      "input-large-fill",
								Content: []gui.View{gui.Text(gui.TextCfg{Text: "Fill with 100 KB", TextStyle: t.TextStyleBody})},
								OnClick: func(ctx gui.EventCtx) {
									appState(ctx.Window).InputLarge = largeSampleText()
									ctx.Consume()
								},
							}),
							gui.Text(gui.TextCfg{
								Text: fmt.Sprintf("%d characters",
									utf8.RuneCountInString(app.InputLarge)),
								TextStyle: t.TextStyleSecondary,
							}),
						},
					}),
				},
			})),
		},
	})
}

// inputReadOnlyCfg builds the Read-only field. ReadOnly keeps focus,
// selection and copy, and blocks every edit. OnTextChanged is wired
// only to show that it never fires: typing and paste leave the value
// alone. The row caption beside the field does not name it for
// assistive tech, and it has no Placeholder, so it sets A11YLabel.
func inputReadOnlyCfg(app *ShowcaseApp) gui.InputCfg {
	return gui.InputCfg{
		ID:       "input-read-only",
		A11YCfg:  gui.A11YCfg{A11YLabel: "Read-only"},
		Sizing:   gui.FillFit,
		Text:     app.InputReadOnly,
		ReadOnly: true,
		OnTextChanged: func(s string, ctx gui.EventCtx) {
			appState(ctx.Window).InputReadOnly = s
		},
	}
}

// inputCommitLine describes the Commit field's last OnTextCommit.
func inputCommitLine(app *ShowcaseApp) string {
	if !app.InputCommitSeen {
		return "Nothing committed yet."
	}
	how := "on Enter"
	if app.InputCommitReason == gui.InputCommitBlur {
		how = "on focus lost"
	}
	return fmt.Sprintf("Committed %q %s", app.InputCommitted, how)
}

// largeSampleText returns about 100 KB of numbered lines for the Large
// text field: enough to pass the 10,240-byte layout budget of one glyph
// shape many times over. Only the last line mixes scripts, and it ends
// in Latin. When every line ended in Arabic, deleting a line break drew
// the next line's number to the left of the Arabic: digits that follow
// Arabic text join its run (Unicode bidi rule W2). That is correct,
// but it looked like a bug.
func largeSampleText() string {
	var b strings.Builder
	i := 1
	for ; b.Len() < 100_000; i++ {
		fmt.Fprintf(&b, "%04d  The quick brown fox jumps over the lazy dog.\n", i)
	}
	fmt.Fprintf(&b, "%04d  Mixed scripts: \u00c9t\u00e9, "+
		"\u65e5\u672c\u8a9e\u306e\u30c6\u30ad\u30b9\u30c8, "+
		"\u0645\u0631\u062d\u0628\u0627, \U0001F389 and back to Latin.\n", i)
	return b.String()
}

func demoNumericInput(w *gui.Window) gui.View {
	app := appState(w)
	if !app.NumericPageSeen {
		app.NumericPageSeen = true
		// A field reads its Text by the locale's rules, so an app writes a
		// stored number with the locale of the moment it shows the field.
		dollars := gui.CurrentLocale()
		dollars.Currency = gui.CurrencyFormat{Symbol: "$", Decimals: 2}
		app.NumericCurrencyText = dollars.FormatCurrency(1234.5)
		app.NumericPercentText = dollars.FormatNumber(12.5, 2, 2) + "%"
	}
	titleStyle := gui.CurrentTheme().TextStyleTitleSmall
	bodyStyle := gui.CurrentTheme().TextStyleBody

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: "Always English (en-US)", TextStyle: titleStyle}),
			gui.NumericInput(gui.NumericInputCfg{
				ID:       "num-en",
				Text:     app.NumericENText,
				Value:    app.NumericENValue,
				Decimals: 2,
				Number:   gui.LocaleEnUS.Number,
				Min:      gui.Some(0.0),
				Max:      gui.Some(10000.0),
				Width:    220,
				Sizing:   gui.FixedFit,
				OnTextChanged: func(text string, ctx gui.EventCtx) {
					appState(ctx.Window).NumericENText = text
				},
				OnValueCommit: func(value gui.Opt[float64], text string, ctx gui.EventCtx) {
					app := appState(ctx.Window)
					app.NumericENValue = value
					app.NumericENText = text
				},
			}),
			gui.Text(gui.TextCfg{Text: "Committed: " + numericValueText(app.NumericENValue), TextStyle: bodyStyle}),

			gui.Text(gui.TextCfg{Text: "Always German (de-DE)", TextStyle: titleStyle}),
			gui.NumericInput(gui.NumericInputCfg{
				ID:       "num-de",
				Text:     app.NumericDEText,
				Value:    app.NumericDEValue,
				Decimals: 2,
				Number:   gui.LocaleDeDE.Number,
				Min:      gui.Some(0.0),
				Max:      gui.Some(10000.0),
				Width:    220,
				Sizing:   gui.FixedFit,
				OnTextChanged: func(text string, ctx gui.EventCtx) {
					appState(ctx.Window).NumericDEText = text
				},
				OnValueCommit: func(value gui.Opt[float64], text string, ctx gui.EventCtx) {
					app := appState(ctx.Window)
					app.NumericDEValue = value
					app.NumericDEText = text
				},
			}),
			gui.Text(gui.TextCfg{Text: "Committed: " + numericValueText(app.NumericDEValue), TextStyle: bodyStyle}),

			gui.Text(gui.TextCfg{Text: "Currency mode (separators of the locale)", TextStyle: titleStyle}),
			gui.NumericInput(gui.NumericInputCfg{
				ID:       "num-currency",
				Text:     app.NumericCurrencyText,
				Value:    app.NumericCurrencyValue,
				Mode:     gui.NumericCurrency,
				Decimals: 2,
				Min:      gui.Some(0.0),
				Max:      gui.Some(10000.0),
				Width:    220,
				Sizing:   gui.FixedFit,
				OnTextChanged: func(text string, ctx gui.EventCtx) {
					appState(ctx.Window).NumericCurrencyText = text
				},
				OnValueCommit: func(value gui.Opt[float64], text string, ctx gui.EventCtx) {
					app := appState(ctx.Window)
					app.NumericCurrencyValue = value
					app.NumericCurrencyText = text
				},
			}),
			gui.Text(gui.TextCfg{Text: "Committed: " + numericValueText(app.NumericCurrencyValue), TextStyle: bodyStyle}),

			gui.Text(gui.TextCfg{Text: "Percent mode (ratio value)", TextStyle: titleStyle}),
			gui.NumericInput(gui.NumericInputCfg{
				ID:       "num-percent",
				Text:     app.NumericPercentText,
				Value:    app.NumericPercentValue,
				Mode:     gui.NumericPercent,
				Decimals: 2,
				Min:      gui.Some(0.0),
				Max:      gui.Some(1.0),
				Width:    220,
				Sizing:   gui.FixedFit,
				OnTextChanged: func(text string, ctx gui.EventCtx) {
					appState(ctx.Window).NumericPercentText = text
				},
				OnValueCommit: func(value gui.Opt[float64], text string, ctx gui.EventCtx) {
					app := appState(ctx.Window)
					app.NumericPercentValue = value
					app.NumericPercentText = text
				},
			}),
			gui.Text(gui.TextCfg{Text: "Committed ratio: " + numericValueText(app.NumericPercentValue), TextStyle: bodyStyle}),

			gui.Text(gui.TextCfg{Text: "Plain", TextStyle: titleStyle}),
			gui.NumericInput(gui.NumericInputCfg{
				ID:       "num-plain",
				Text:     app.NumericPlainText,
				Value:    app.NumericPlainValue,
				Decimals: 0,
				StepCfg: gui.NumericStepCfg{
					ShowButtons: false,
				},
				Width:  220,
				Sizing: gui.FixedFit,
				OnTextChanged: func(text string, ctx gui.EventCtx) {
					appState(ctx.Window).NumericPlainText = text
				},
				OnValueCommit: func(value gui.Opt[float64], text string, ctx gui.EventCtx) {
					app := appState(ctx.Window)
					app.NumericPlainValue = value
					app.NumericPlainText = text
				},
			}),
			gui.Text(gui.TextCfg{Text: "Committed: " + numericValueText(app.NumericPlainValue), TextStyle: bodyStyle}),
		},
	})
}

func demoColorPicker(w *gui.Window) gui.View {
	app := appState(w)
	c := app.ColorPickerColor
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Switch(gui.SwitchCfg{
				ID:       "color-picker-hsl",
				Label:    "Show HSL",
				Selected: app.ColorPickerHSL,
				OnClick: func(ctx gui.EventCtx) {
					a := appState(ctx.Window)
					a.ColorPickerHSL = !a.ColorPickerHSL
				},
			}),
			gui.ColorPicker(gui.ColorPickerCfg{
				ID:      "color-picker",
				Color:   c,
				ShowHSL: app.ColorPickerHSL,
				OnColorChange: func(color gui.Color, ctx gui.EventCtx) {
					appState(ctx.Window).ColorPickerColor = color
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      fmt.Sprintf("RGBA(%d, %d, %d, %d)", c.R, c.G, c.B, c.A),
				TextStyle: gui.CurrentTheme().TextStyleBody,
			}),
			// The composite control above and the loose components
			// below edit different values, so a rule between them says
			// where one demo ends and the next begins.
			line(),
			demoColorComponents(app),
		},
	})
}

// demoColorComponents shows the pieces gui.ColorPicker is built from,
// driven by one HSLA in app state. Each control writes the whole value
// and reads it back, so they stay in sync with no state of their own.
func demoColorComponents(app *ShowcaseApp) gui.View {
	set := func(v gui.HSLA, ctx gui.EventCtx) {
		appState(ctx.Window).ColorHSLA = v
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Composable components",
				TextStyle: gui.CurrentTheme().TextStyleBodyLarge,
			}),
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FitFit,
				Padding: gui.NoPadding,
				Spacing: gui.SpacingMedium,
				Content: []gui.View{
					gui.ColorPlane(gui.ColorPlaneCfg{
						ID:       "color-parts-plane",
						Value:    app.ColorHSLA,
						Size:     120,
						OnChange: set,
					}),
					gui.ColorWheel(gui.ColorWheelCfg{
						ID:       "color-parts-wheel",
						Value:    app.ColorHSLA,
						Size:     120,
						OnChange: set,
					}),
					gui.ColorSwatch(gui.ColorSwatchCfg{
						ID:     "color-parts-swatch",
						Color:  app.ColorHSLA.Color(),
						Width:  64,
						Height: 120,
					}),
				},
			}),
			gui.ColorChannelSlider(gui.ColorChannelSliderCfg{
				ID:       "color-parts-hue",
				Channel:  gui.ChannelHue,
				Value:    app.ColorHSLA,
				Width:    320,
				OnChange: set,
			}),
			gui.ColorChannelSlider(gui.ColorChannelSliderCfg{
				ID:       "color-parts-alpha",
				Channel:  gui.ChannelAlpha,
				Value:    app.ColorHSLA,
				Width:    320,
				OnChange: set,
			}),
			gui.Text(gui.TextCfg{
				Text:      app.ColorHSLA.String(),
				TextStyle: gui.CurrentTheme().TextStyleBody,
			}),
		},
	})
}

// demoColorFields shows gui.ColorFields on its own. Both blocks edit the
// one HSLA in app state, so a change in either shows in the other. The
// fields keep no color: OnChange writes the value back, and Value reads it.
func demoColorFields(w *gui.Window) gui.View {
	app := appState(w)
	set := func(v gui.HSLA, ctx gui.EventCtx) {
		appState(ctx.Window).ColorHSLA = v
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Hex, RGBA and HSL with a swatch",
				TextStyle: gui.CurrentTheme().TextStyleBodyLarge,
			}),
			gui.ColorFields(gui.ColorFieldsCfg{
				ID:         "color-fields-full",
				Value:      app.ColorHSLA,
				ShowHSL:    true,
				ShowSwatch: true,
				OnChange:   set,
			}),
			line(),
			gui.Text(gui.TextCfg{
				Text:      "RGBA only (HideHex)",
				TextStyle: gui.CurrentTheme().TextStyleBodyLarge,
			}),
			gui.ColorFields(gui.ColorFieldsCfg{
				ID:       "color-fields-rgba",
				Value:    app.ColorHSLA,
				HideHex:  true,
				OnChange: set,
			}),
			gui.Text(gui.TextCfg{
				Text:      app.ColorHSLA.String(),
				TextStyle: gui.CurrentTheme().TextStyleBody,
			}),
		},
	})
}

func demoDatePicker(w *gui.Window) gui.View {
	app := appState(w)
	selected := "none"
	if len(app.DatePickerDates) > 0 {
		loc := gui.CurrentLocale()
		parts := make([]string, 0, len(app.DatePickerDates))
		for _, date := range app.DatePickerDates {
			parts = append(parts, loc.FormatDate(date, loc.Date.ShortDate))
		}
		selected = strings.Join(parts, ", ")
	}

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FitFit,
				SizeBorder: gui.NoBorder,
				Padding:    gui.NoPadding,
				Content: []gui.View{
					gui.DatePicker(gui.DatePickerCfg{
						ID:             "date-picker",
						Dates:          app.DatePickerDates,
						SelectMultiple: true,
						OnSelect: func(dates []time.Time, ctx gui.EventCtx) {
							appState(ctx.Window).DatePickerDates = append([]time.Time(nil), dates...)
						},
					}),
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      "Selected: " + selected,
				Mode:      gui.TextModeWrap,
				TextStyle: gui.CurrentTheme().TextStyleBodySmall}),
		},
	})
}

func demoDatePickerRoller(w *gui.Window) gui.View {
	app := appState(w)
	loc := gui.CurrentLocale()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.DatePickerRoller(gui.DatePickerRollerCfg{
				ID:           "date-roller",
				Focusable:    true,
				SelectedDate: app.RollerDate,
				OnChange: func(date time.Time, ctx gui.EventCtx) {
					appState(ctx.Window).RollerDate = date
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      "Selected: " + loc.FormatDate(app.RollerDate, loc.Date.LongDate),
				TextStyle: gui.CurrentTheme().TextStyleBody,
			}),
		},
	})
}

func demoInputDate(w *gui.Window) gui.View {
	app := appState(w)
	loc := gui.CurrentLocale()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FitFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.InputDate(gui.InputDateCfg{
				ID:          "input-date",
				Date:        app.InputDate,
				Placeholder: "Pick a date",
				Sizing:      gui.FillFit,
				OnSelect: func(dates []time.Time, ctx gui.EventCtx) {
					if len(dates) == 0 {
						return
					}
					appState(ctx.Window).InputDate = dates[0]
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      "Selected: " + loc.FormatDate(app.InputDate, loc.Date.ShortDate),
				TextStyle: gui.CurrentTheme().TextStyleBody,
			}),
			// The same date through a field-level DateFormat. The
			// format drives the text, the mask, the placeholder and
			// the parse, so this field types day-first (issue #578).
			gui.InputDate(gui.InputDateCfg{
				ID:         "input-date-fmt",
				Label:      "DateFormat: \"DD.MM.YYYY\"",
				Date:       app.InputDate,
				DateFormat: "DD.MM.YYYY",
				Sizing:     gui.FillFit,
				OnSelect: func(dates []time.Time, ctx gui.EventCtx) {
					if len(dates) == 0 {
						return
					}
					appState(ctx.Window).InputDate = dates[0]
				},
			}),
		},
	})
}

func demoForms(w *gui.Window) gui.View {
	app := appState(w)
	form := &app.Form

	// Register fields each frame so the form runtime tracks them. The
	// form finds each field's widget by its ID and validates on edit,
	// on blur and on submit by itself.
	gui.FormRegisterFieldByID(w, showcaseFormID, usernameAdapterCfg(form.Username))
	gui.FormRegisterFieldByID(w, showcaseFormID, emailAdapterCfg(form.Email))
	gui.FormRegisterFieldByID(w, showcaseFormID, ageAdapterCfg(form.AgeText))
	gui.FormRegisterFieldByID(w, showcaseFormID, passwordAdapterCfg(form.Password))
	gui.FormRegisterFieldByID(w, showcaseFormID, confirmAdapterCfg(form.Confirm))

	summary := w.FormSummary(showcaseFormID)
	pending := w.FormPendingState(showcaseFormID)
	pendingText := ""
	if len(pending.FieldIDs) > 0 {
		pendingText = "Validating: " + strings.Join(pending.FieldIDs, ", ")
	}

	return gui.Form(gui.FormCfg{
		ID:      showcaseFormID,
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		OnSubmit: func(e gui.FormSubmitEvent, ctx gui.EventCtx) {
			app := appState(ctx.Window)
			// The password is submitted but never echoed.
			app.Form.SubmitMessage = fmt.Sprintf(
				"Submitted username=%s, email=%s, age=%s (password not shown)",
				strings.TrimSpace(e.Values["username"]),
				strings.TrimSpace(e.Values["email"]),
				strings.TrimSpace(e.Values["age"]))
		},
		OnReset: func(e gui.FormResetEvent, ctx gui.EventCtx) {
			app := appState(ctx.Window)
			app.Form.Username = e.Values["username"]
			app.Form.Email = e.Values["email"]
			app.Form.AgeText = e.Values["age"]
			app.Form.AgeValue = gui.Opt[float64]{}
			app.Form.Password = e.Values["password"]
			app.Form.Confirm = e.Values["confirm"]
			app.Form.SubmitMessage = "Form reset"
		},
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Tab out of a field to check it. Enter in a field submits.",
				TextStyle: gui.CurrentTheme().TextStyleSecondary,
			}),
			// Each widget's ID is its field's FieldID, so the form
			// can find it. The callbacks only store the value.
			showcaseFormRow("Username", gui.Input(gui.InputCfg{
				ID:          "username",
				Width:       260,
				Sizing:      gui.FixedFit,
				Text:        form.Username,
				Placeholder: "username",
				OnTextChanged: func(s string, ctx gui.EventCtx) {
					appState(ctx.Window).Form.Username = s
				},
			})),
			showcaseFormFieldState(w, "username"),
			showcaseFormFieldIssues(w, "username"),

			showcaseFormRow("Email", gui.Input(gui.InputCfg{
				ID:          "email",
				Width:       260,
				Sizing:      gui.FixedFit,
				Text:        form.Email,
				Placeholder: "user@example.com",
				OnTextChanged: func(s string, ctx gui.EventCtx) {
					appState(ctx.Window).Form.Email = s
				},
			})),
			showcaseFormFieldState(w, "email"),
			showcaseFormFieldIssues(w, "email"),

			showcaseFormRow("Age", gui.NumericInput(gui.NumericInputCfg{
				ID:       "age",
				A11YCfg:  gui.A11YCfg{A11YLabel: "Age"},
				Width:    120,
				Sizing:   gui.FixedFit,
				Decimals: 0,
				Min:      gui.Some(0.0),
				Max:      gui.Some(120.0),
				Text:     form.AgeText,
				Value:    form.AgeValue,
				OnTextChanged: func(text string, ctx gui.EventCtx) {
					appState(ctx.Window).Form.AgeText = text
				},
				OnValueCommit: func(value gui.Opt[float64], text string, ctx gui.EventCtx) {
					app := appState(ctx.Window)
					app.Form.AgeValue = value
					app.Form.AgeText = text
				},
			})),
			showcaseFormFieldState(w, "age"),
			showcaseFormFieldIssues(w, "age"),

			showcaseFormRow("Password", gui.Input(gui.InputCfg{
				ID:         "password",
				A11YCfg:    gui.A11YCfg{A11YLabel: "Password"},
				Width:      260,
				Sizing:     gui.FixedFit,
				Text:       form.Password,
				IsPassword: true,
				OnTextChanged: func(s string, ctx gui.EventCtx) {
					appState(ctx.Window).Form.Password = s
				},
			})),
			showcaseFormFieldIssues(w, "password"),

			showcaseFormRow("Confirm", gui.Input(gui.InputCfg{
				ID:         "confirm",
				A11YCfg:    gui.A11YCfg{A11YLabel: "Confirm password"},
				Width:      260,
				Sizing:     gui.FixedFit,
				Text:       form.Confirm,
				IsPassword: true,
				OnTextChanged: func(s string, ctx gui.EventCtx) {
					appState(ctx.Window).Form.Confirm = s
				},
			})),
			showcaseFormFieldIssues(w, "confirm"),

			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Padding: gui.NoPadding,
				Spacing: gui.SpacingMedium,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID:      "showcase-form-submit",
						Content: []gui.View{gui.Text(gui.TextCfg{Text: gui.CurrentLocale().StrSubmit, TextStyle: gui.CurrentTheme().TextStyleTitleSmall})},
						OnClick: func(ctx gui.EventCtx) {
							gui.FormRequestSubmit(ctx.Window, showcaseFormID)
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID:      "showcase-form-reset",
						Content: []gui.View{gui.Text(gui.TextCfg{Text: gui.CurrentLocale().StrReset, TextStyle: gui.CurrentTheme().TextStyleBody})},
						OnClick: func(ctx gui.EventCtx) {
							gui.FormRequestReset(ctx.Window, showcaseFormID)
						},
					}),
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      fmt.Sprintf("Validation summary: invalid=%d, pending=%d", summary.InvalidCount, summary.PendingCount),
				TextStyle: gui.CurrentTheme().TextStyleBody,
			}),
			gui.Text(gui.TextCfg{Text: pendingText, TextStyle: gui.CurrentTheme().TextStyleBody}),
			gui.Text(gui.TextCfg{
				Text: func() string {
					if form.SubmitMessage != "" {
						return form.SubmitMessage
					}
					return "Submit form to view committed values"
				}(),
				TextStyle: gui.CurrentTheme().TextStyleBody,
			}),
		},
	})
}

func labeledRow(t gui.Theme, label string, content gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingSmall,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		VAlign:     gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      label,
				TextStyle: t.TextStyleTitleSmall,
				MinWidth:  80,
				Sizing:    gui.FixedFit,
			}),
			content,
		},
	})
}

func showcaseFormRow(label string, field gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Padding: gui.NoPadding,
		Spacing: gui.SpacingSmall,
		VAlign:  gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      label,
				TextStyle: gui.CurrentTheme().TextStyleBody,
				MinWidth:  90,
				Sizing:    gui.FixedFit,
			}),
			field,
		},
	})
}

func showcaseFormFieldState(w *gui.Window, fieldID string) gui.View {
	fs, ok := w.FormFieldState(showcaseFormID, fieldID)
	text := fieldID + ": (not registered)"
	if ok {
		text = fmt.Sprintf("%s: touched=%t, dirty=%t, pending=%t",
			fieldID, fs.Touched, fs.Dirty, fs.Pending)
	}
	return gui.Text(gui.TextCfg{
		Text:      text,
		TextStyle: gui.CurrentTheme().TextStyleBody,
	})
}

func showcaseFormFieldIssues(w *gui.Window, fieldID string) gui.View {
	issues := w.FormFieldErrors(showcaseFormID, fieldID)
	if len(issues) == 0 {
		return nil
	}
	msgs := make([]string, len(issues))
	for i, issue := range issues {
		msgs[i] = issue.Msg
	}
	return gui.Text(gui.TextCfg{
		Text:      fieldID + ": " + strings.Join(msgs, "; "),
		TextStyle: gui.CurrentTheme().TextStyleError,
	})
}

func numericValueText(value gui.Opt[float64]) string {
	v, ok := value.Value()
	if !ok {
		return "none"
	}
	return fmt.Sprintf("%.2f", v)
}

package gui

import (
	"fmt"
	"time"

	"github.com/go-gui-org/go-gui/gui/internal/datefmt"
)

// InputDateCfg configures a date input with dropdown calendar.
type InputDateCfg struct {
	// Label names this field. Empty renders exactly as before: no
	// wrapper and no extra shape. Set, it stacks above the field in
	// the theme's label role, and fills A11YLabel when that is unset.
	// See gui/field_label.go for the convention and why it is one.
	Label string
	// TextStyle styles the date text in the field. Unset takes the
	// theme's field text style.
	TextStyle TextStyle
	// PlaceholderStyle styles the placeholder text. Zero
	// takes the font, size and spacing of TextStyle. Your own text color
	// keeps its hue at the theme's placeholder alpha; the theme's text
	// color, or none, takes the theme's placeholder color.
	PlaceholderStyle TextStyle
	// Date is the selected date for single selection. It applies
	// only when Dates is empty. The field is controlled: changing
	// Date replaces the field text, and OnSelect reports the new
	// selection after a pick or a typed commit.
	Date time.Time
	// OnSelect runs after a calendar pick or a typed date commits,
	// with the selected dates: one normally, several with
	// SelectMultiple. Store the result and pass it back as Dates
	// (or Date for a single selection).
	OnSelect    func([]time.Time, EventCtx)
	ID          string `gui:"auto"`
	Placeholder string
	// DateFormat spells the date the field shows, masks and parses,
	// in the locale token language: YYYY, MM, M, DD, D and literal
	// separators — "DD.MM.YYYY", "YYYY-MM-DD". Unset takes the
	// active locale's short date, which is what every field did
	// before issue #578. Month-name tokens (MMM, MMMM), a 2-digit
	// year (YY) and time tokens (HH, mm, ss) are rejected: the
	// field is a masked numeric entry, so a text month could be
	// displayed but never typed back, and the parse only reads
	// YYYY, MM, M, DD, D.
	DateFormat string
	// OnKeyDown receives the keys the date field does not use itself,
	// pressed in its text field. An open calendar's first Escape
	// closes the calendar and does not reach it. With the calendar
	// closed, Escape first drops a date typed but not yet committed,
	// then reaches it. Enter is the text field's own: see OnEnter.
	OnKeyDown func(EventCtx)
	// OnEnter runs on Enter in the text field, after a typed date is
	// committed through OnSelect.
	OnEnter func(EventCtx)

	A11YCfg
	// Dates is the selected dates. It takes precedence over Date.
	// With more than one date the field shows a localized count
	// ("3 dates selected") in place of date text. Controlled like
	// Date: OnSelect reports changes.
	Dates []time.Time
	// AllowedWeekdays, AllowedMonths, AllowedYears and
	// AllowedDates restrict which days can be picked or typed.
	// When a list is non-empty, a day must match every stated list
	// (and MinDate, MaxDate and DateDisabled). An empty list
	// imposes no restriction.
	AllowedWeekdays []DatePickerWeekdays
	AllowedMonths   []DatePickerMonths
	AllowedYears    []int
	AllowedDates    []time.Time
	// MinDate and MaxDate bound the days that can be picked or typed,
	// as on DatePickerCfg: inclusive, by calendar day, zero is open.
	// exportaudit:keep — caller-facing config (issue #1497)
	MinDate time.Time
	// exportaudit:keep — caller-facing config (issue #1497)
	MaxDate time.Time
	// DateDisabled disables each day for which it returns true, as on
	// DatePickerCfg. Typed text that names a disabled day is refused,
	// as a malformed date is. It runs during layout under the frame
	// lock: do not call Window APIs from it, and do not block.
	// exportaudit:keep — caller-facing config (issue #1497)
	DateDisabled func(time.Time) bool
	// DayStyle restyles single days of the calendar, as on
	// DatePickerCfg. It runs during layout under the frame lock: do
	// not call Window APIs from it, and do not block.
	// exportaudit:keep — caller-facing config (issue #1497)
	DayStyle   func(day time.Time, st DatePickerDayState) DatePickerDayStyle
	Padding    Padding
	SizeBorder Border
	// CellSpacing gaps the day cells. Unset takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	CellSpacing Spacing
	Radius      Radius
	// RadiusBorder rounds the calendar frame. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusBorder Radius
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	Width         float32
	Height        float32
	MinWidth      float32
	MaxWidth      float32
	// NoMinWidthFloor keeps the theme's field minimum width
	// (Theme.SizeFieldMinWidth) off a date field with no MinWidth or
	// Width, as InputCfg.NoMinWidthFloor does for an Input. For a field
	// that must fit a narrow fixed box, such as a data grid cell editor.
	NoMinWidthFloor bool
	Color           Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors      ColorSet
	ColorSelect Color
	// ColorTextOnSelect is the text color drawn over the selected
	// day's fill. Unset takes the theme's.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorTextOnSelect Color
	Sizing            Sizing
	// WeekdaysLen sets the weekday header label length: one
	// letter, three letters, or the full name. Zero takes
	// one-letter labels.
	WeekdaysLen DatePickerWeekdayLen
	Disabled    bool
	Invisible   bool
	// SelectMultiple lets the calendar toggle several dates.
	// OnSelect then receives all of them, and the field shows a
	// count instead of date text while more than one is selected.
	SelectMultiple bool
	// HideTodayIndicator turns off the border drawn around today's cell,
	// which is otherwise on. Named for the opt-out because the indicator is
	// the default: a calendar that does not mark today is the rare choice
	// (issue #504).
	HideTodayIndicator bool
	// FirstDayOfWeek is the weekday of the first column, such as
	// Some(time.Monday). Unset takes the locale's.
	FirstDayOfWeek Opt[time.Weekday]
	// ShowAdjacentMonths fills the grid's leading and trailing cells with
	// the neighboring months' days, which is otherwise off. Named for the
	// opt-in because the plain grid is the default (issue #504).
	ShowAdjacentMonths bool

	// ReadOnly blocks date edits while the field stays focusable and
	// selectable, mirroring InputCfg.ReadOnly. Typing is blocked on the
	// inner Input and the calendar popup is gated shut so it cannot
	// change the date. Distinct from Disabled, which removes interaction
	// entirely.
	ReadOnly bool
}

type inputDateView struct {
	cfg InputDateCfg
}

// InputDate creates a date input field with a dropdown calendar.
func InputDate(cfg InputDateCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go. Also with FocusDisabled: the inner field and the
	// calendar button take IDs scoped by this one, so two ID-less
	// copies would otherwise both claim "input" and "calendar".
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("inputdate")
			return InputDate(autoCfg)
		})
	}
	// Invisible maps to the singleton before the label wraps:
	// labelledField does not read Invisible, so a hidden field would
	// still draw its label above an empty slot (#1549).
	// The check sits after the auto-ID branch on purpose: a hidden
	// field with no ID must still take its count, or hiding it would
	// renumber every later field of its kind and move their state.
	if cfg.Invisible {
		return invisibleContainerView()
	}
	applyInputDateDefaults(&cfg)
	requireDateFormat("InputDate", cfg.DateFormat)
	cfg.A11YLabel = a11yProseLabel(cfg.A11YLabel, cfg.Label)
	return labelledField(
		cfg.Label, cfg.TextStyle, HAlignLeft, cfg.Sizing,
		&inputDateView{cfg: cfg})
}

func (idv *inputDateView) GenerateLayout(w *Window) Layout {
	cfg := &idv.cfg

	// Resolve once, here: every state key and every inner ID below is
	// built from cfgID, and only generation time knows the ID scope the
	// field sits in. A resolve in the InputDate factory would be a
	// no-op — the factory runs before generateViewLayout descends the
	// View tree, so the scope stack is still empty there. See issue
	// #518.
	cfgID := w.EffID(cfg.ID)
	// One resolve per frame: display, mask, parse and placeholder all
	// read this, and re-deriving it at each site is how they drift.
	format := inputDateFormat(cfg)
	// A read-only date field never opens the calendar popup, closing
	// the picker's OnSelect mutation path structurally regardless of any
	// stored open state.
	isOpen := StateReadOr(w, nsInputDate, cfgID, false) && !cfg.ReadOnly

	// Format date for display.
	dates := cfg.Dates
	if len(dates) == 0 && !cfg.Date.IsZero() {
		dates = []time.Time{cfg.Date}
	}

	dateText := ""
	if len(dates) == 1 {
		dateText = CurrentLocale().FormatDate(dates[0], format)
	} else if len(dates) > 1 {
		loc := CurrentLocale()
		dateText = fmt.Sprintf(loc.StrDatesSelected, loc.FormatInt(len(dates)))
	}

	// Sync editable text with external date. Only overwrite
	// user text when the external date actually changes.
	sm := StateMap[string, string](w, nsInputDateText, capModerate)
	// Default "": absent entry means no edit text cached yet.
	editText := sm.GetOr(cfgID, "")
	syncKey := ScopeID(cfgID, "sync")
	// Default "": absent entry means no prior sync occurred.
	lastSync := sm.GetOr(syncKey, "")
	// A date the app clears syncs too, so the field does not keep the
	// old text. An empty date that was never synced matches the
	// absent entry and leaves text typed into an empty field alone.
	if dateText != lastSync {
		sm.Set(cfgID, dateText)
		sm.Set(syncKey, dateText)
		editText = dateText
	}

	// The date an opening calendar shows: the field's, or today.
	openAt := w.Now()
	if len(dates) > 0 && !dates[0].IsZero() {
		openAt = dates[0]
	}

	var content []View

	// Date text + calendar icon button.
	content = append(content,
		Row(ContainerCfg{
			Sizing:     FillFit,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Spacing:    SpacingSmall,
			VAlign:     VAlignMiddle,
			Content: []View{
				inputDateTextField(cfg, cfgID, format, editText, dateText, openAt),
				Button(ButtonCfg{
					// Namespaced by the field's ID: a form can hold
					// several date inputs.
					ID:       ScopeID(cfgID, "calendar"),
					A11YCfg:  A11YCfg{A11YLabel: CurrentLocale().StrDatePicker},
					Disabled: cfg.Disabled || cfg.ReadOnly,
					// The opt-out covers the whole control, not
					// only the text field.
					FocusDisabled: cfg.FocusDisabled,
					// With one date the field takes Down and Alt+Down,
					// so the icon is no tab stop of its own. A
					// multi-date field shows plain text, which leaves
					// the icon as the only way in (#1470). While the
					// icon does hold focus it stays in the tab order,
					// or Tab would start over at the window's first
					// stop.
					focusSkip: len(cfg.Dates) <= 1 &&
						!w.IsFocus(ScopeID(cfgID, "calendar")),
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					// The icon font's calendar, not the 📅 emoji: a color
					// emoji ignores the theme's text color and was the only
					// one among the control icons. In the icon role, the
					// button centres it on its own ink like any glyph.
					Content: []View{Text(TextCfg{
						Text:      IconCalendar,
						TextStyle: inputDateIconStyle(cfg.TextStyle),
					})},
					OnClick: func(ctx EventCtx) {
						inputDateToggle(cfgID,
							inputDateOpenAt(cfgID, format, openAt, ctx.Window), ctx.Window)
						// Open with focus: without focus in the field,
						// the blur dismiss would close the calendar the
						// next frame (#1212).
						if !cfg.FocusDisabled &&
							StateReadOr(ctx.Window, nsInputDate, cfgID, false) {
							inputDateFocusOnOpen(cfgID, ctx)
						}
						// Consumed for a FocusDisabled field, whose
						// button does not mark the press handled by
						// taking focus (as in Select, #1183).
						ctx.Consume()
					},
				}),
			},
		}),
	)

	// Floating date picker with click-outside-to-close backdrop.
	if isOpen {
		content = append(content, Column(ContainerCfg{
			Float:      true,
			Sizing:     FillFill,
			Color:      ColorTransparent,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			OnClick: func(ctx EventCtx) {
				inputDateClose(cfgID, ctx.Window)
			},
		}))
		content = append(content, Column(ContainerCfg{
			Float:       true,
			FloatAnchor: FloatBottomLeft,
			FloatTieOff: FloatTopLeft,
			Padding:     NoPadding,
			SizeBorder:  NoBorder,
			// Elevation rides the floating wrapper rather than
			// DatePicker itself, because a DatePicker placed inline in
			// a form is not a popover and must stay flat. The wrapper
			// exists only on the open-popup path, so it is the one
			// place the distinction is already made. Radius matches the
			// picker's so the shadow follows its corners.
			Shadow:       defaultDatePickerStyle.Shadow,
			Radius:       RadiusPx(defaultDatePickerStyle.Radius),
			FloatOffsetY: -cfg.SizeBorder.Or(0),
			// The popup floats over the form; a click inside it is the
			// popup's, not that of the field it is covering.
			OnClick: func(ctx EventCtx) {
				ctx.Consume()
			},
			Content: []View{
				DatePicker(DatePickerCfg{
					ID: ScopeID(cfgID, "picker"),
					// The opt-out covers the calendar too: a picker
					// that took focus would hold it inside a field
					// that skips the blur dismiss, so the calendar
					// would stay open once focus left it (#1212).
					FocusDisabled:      cfg.FocusDisabled,
					Dates:              dates,
					AllowedWeekdays:    cfg.AllowedWeekdays,
					AllowedMonths:      cfg.AllowedMonths,
					AllowedYears:       cfg.AllowedYears,
					AllowedDates:       cfg.AllowedDates,
					MinDate:            cfg.MinDate,
					MaxDate:            cfg.MaxDate,
					DateDisabled:       cfg.DateDisabled,
					DayStyle:           cfg.DayStyle,
					WeekdaysLen:        cfg.WeekdaysLen,
					TextStyle:          cfg.TextStyle,
					Color:              cfg.Colors.Base,
					Colors:             ColorSet{Hover: cfg.Colors.Hover, Click: cfg.Colors.Click, Focus: cfg.Colors.Focus, Border: cfg.Colors.Border, BorderFocus: cfg.Colors.BorderFocus},
					ColorSelect:        cfg.ColorSelect,
					ColorTextOnSelect:  cfg.ColorTextOnSelect,
					SizeBorder:         cfg.SizeBorder,
					CellSpacing:        cfg.CellSpacing,
					Radius:             cfg.Radius,
					RadiusBorder:       cfg.RadiusBorder,
					SelectMultiple:     cfg.SelectMultiple,
					HideTodayIndicator: cfg.HideTodayIndicator,
					FirstDayOfWeek:     cfg.FirstDayOfWeek,
					ShowAdjacentMonths: cfg.ShowAdjacentMonths,
					OnSelect: func(dates []time.Time, ctx EventCtx) {
						inputDateClose(cfgID, ctx.Window)
						// A FocusDisabled field leaves focus with the
						// widget that holds it, as Select does (#1183).
						if !cfg.FocusDisabled {
							inputDateFocusAfterPick(cfgID, len(dates), ctx)
						}
						if cfg.OnSelect != nil {
							cfg.OnSelect(dates, EventCtx{nil, ctx.Event, ctx.Window})
						}
					},
				}),
			},
		}))
	}

	col := Column(ContainerCfg{
		ID:        cfg.ID,
		Focusable: !cfg.FocusDisabled,
		// The field as a whole is no tab stop of its own: Tab goes
		// straight to the text field (#1470). While it holds focus,
		// from SetFocus or a press on its padding, it stays in the tab
		// order, so that Tab moves on from here.
		FocusSkip: !w.IsFocus(cfgID),
		A11YRole:  AccessRoleDateField,
		A11YState: a11yReadOnlyState(cfg.ReadOnly),
		A11YCfg: A11YCfg{
			A11YLabel:       a11yProseLabel(cfg.A11YLabel, CurrentLocale().StrDateInput),
			A11YDescription: cfg.A11YDescription,
		},
		Color:       cfg.Colors.Base,
		ColorBorder: cfg.Colors.Border,
		SizeBorder:  cfg.SizeBorder,
		Radius:      cfg.RadiusBorder,
		Padding:     cfg.Padding,
		Sizing:      cfg.Sizing,
		Width:       cfg.Width,
		Height:      cfg.Height,
		MinWidth:    cfg.MinWidth,
		MaxWidth:    cfg.MaxWidth,
		// A field taller than its line shows the date in the middle.
		VAlign:    VAlignMiddle,
		Disabled:  cfg.Disabled,
		Invisible: cfg.Invisible,
		Content:   content,
		// An open calendar closes once focus leaves the field, so a
		// second date field's calendar does not open over this one
		// (#1212). The backdrop covers only the field, not the window.
		AmendLayout: dropdownBlurAmend(cfgID, isOpen,
			textFocusRingAmend(len(cfg.Dates) <= 1,
				Color{}, cfg.Colors.BorderFocus), inputDateClose),
	})
	return generateViewLayout(col, w)
}

// inputDateTextField returns an Input for single/no dates (editable)
// or a Text for multi-select display (StrDatesSelected). dateText is
// the text shown, which may be typed and not yet committed;
// dateOwnText is the field's own date as text.
func inputDateTextField(
	cfg *InputDateCfg, cfgID, format string,
	dateText, dateOwnText string, openAt time.Time,
) View {
	if len(cfg.Dates) > 1 {
		return Text(TextCfg{
			Text:      dateText,
			TextStyle: cfg.TextStyle,
			Sizing:    FillFit,
		})
	}
	// Escape puts back own. A commit before the next frame moves it to
	// the committed date, so an Escape after it drops nothing; the next
	// frame starts again from the field's date.
	own := dateOwnText
	return Input(InputCfg{
		ID: ScopeID(cfgID, "input"),
		// InputDate focus is default-on; propagate FocusDisabled
		// intent to the inner Input.
		FocusDisabled: cfg.FocusDisabled,
		ReadOnly:      cfg.ReadOnly,
		Text:          dateText,
		Placeholder:   inputDatePlaceholder(cfg, format),
		Mask:          datefmt.MaskPattern(format),
		// The mask admits digits and separators only, so the reserved
		// descent is provably empty and the date can be centred on its
		// ink rather than on its line box (issue #346).
		opticalDigitCenter: true,
		Keyboard:           KeyboardNumber, // the mask inserts the separators
		OnEnter:            cfg.OnEnter,
		TextStyle:          cfg.TextStyle,
		PlaceholderStyle:   cfg.PlaceholderStyle,
		Sizing:             FillFit,
		NoMinWidthFloor:    true,
		SizeBorder:         NoBorder,
		Padding:            NoPadding,
		Color:              ColorTransparent,
		Disabled:           cfg.Disabled,
		OnTextChanged: func(s string, ctx EventCtx) {
			sm := StateMap[string, string](ctx.Window, nsInputDateText, capModerate)
			sm.Set(cfgID, s)
		},
		OnTextCommit: func(text string, _ InputCommitReason, ctx EventCtx) {
			// A read-only inner Input still fires OnTextCommit on Enter
			// (text unchanged); do not surface it as a date selection.
			if cfg.ReadOnly {
				return
			}
			if text == "" {
				own = ""
				if cfg.OnSelect != nil {
					cfg.OnSelect(nil, EventCtx{nil, nil, ctx.Window})
				}
				ctx.Window.InvalidateLayout()
				return
			}
			t, err := datefmt.Parse(text, format)
			if err != nil || inputDateIsDisabled(t, cfg) {
				return
			}
			own = CurrentLocale().FormatDate(t, format)
			if cfg.OnSelect != nil {
				cfg.OnSelect([]time.Time{t}, EventCtx{nil, nil, ctx.Window})
			}
			ctx.Window.InvalidateLayout()
		},
		OnKeyDown: func(ctx EventCtx) {
			inputDateTextKeyDown(cfg, cfgID, format, own, openAt, ctx)
			if cfg.OnKeyDown != nil && !ctx.Event.IsHandled {
				cfg.OnKeyDown(ctx)
			}
		},
	})
}

// inputDateIsDisabled reports whether the calendar would refuse t:
// typed text must not reach a day a click cannot (#1497). The rules
// are copied into a DatePickerCfg so one function decides for both.
// It runs on commit only, not per frame. datefmt.Parse returns UTC
// midnight; the predicate is promised the local day, as the grid's
// cells pass it, so the day is moved to local first.
func inputDateIsDisabled(t time.Time, cfg *InputDateCfg) bool {
	local := datePickerLocalDay(t)
	// A day the zone skipped whole builds as the day after. The rules
	// would check that day while OnSelect got the typed one: refuse it,
	// as the grid disables its cell.
	if local.Day() != t.Day() {
		return true
	}
	return datePickerIsDisabled(local, &DatePickerCfg{
		AllowedWeekdays: cfg.AllowedWeekdays,
		AllowedMonths:   cfg.AllowedMonths,
		AllowedYears:    cfg.AllowedYears,
		AllowedDates:    cfg.AllowedDates,
		MinDate:         cfg.MinDate,
		MaxDate:         cfg.MaxDate,
		DateDisabled:    cfg.DateDisabled,
	})
}

func inputDatePlaceholder(cfg *InputDateCfg, format string) string {
	if cfg.Placeholder != "" {
		return cfg.Placeholder
	}
	return format
}

// inputDateOpenAt is the date an opening calendar shows. Text typed in
// the field counts before it is committed: the open moves focus and so
// commits it, and a calendar left on the older date would write that
// back on the next pick. Text that still matches the last date synced
// from the app is no edit and gives fallback, as does text that does
// not parse.
func inputDateOpenAt(
	id, format string, fallback time.Time, w *Window,
) time.Time {
	text := StateReadOr(w, nsInputDateText, id, "")
	if text == StateReadOr(w, nsInputDateText, ScopeID(id, "sync"), "") {
		return fallback
	}
	if t, err := datefmt.Parse(text, format); err == nil {
		return t
	}
	return fallback
}

func inputDateToggle(id string, at time.Time, w *Window) {
	sm := StateMap[string, bool](w, nsInputDate, capModerate)
	// Default false: absent entry means picker is closed.
	cur := sm.GetOr(id, false)
	// One calendar open at a time, as Select keeps one list open. A
	// FocusDisabled field skips the blur dismiss, so its calendar
	// would otherwise stay open under the next one (#1212).
	inputDateSettleFocus(w)
	sm.Clear()
	if !cur {
		sm.Set(id, true)
		inputDatePickerReset(id, at, w)
	}
	w.InvalidateLayout()
}

// inputDatePickerReset makes an opening calendar show the day grid of
// the month that holds at, with the keyboard cursor on that day. The
// picker keeps its state across a close, so without this a reopened
// calendar shows the month last browsed, which can be far from the
// field's date (#1470), or a month and year roller that was left up: a
// close with no press, such as a blur from the keyboard, does not put
// it away (#1212). Reset at the one open path rather than at the many
// close paths. The state is written even before the picker's first
// frame, whose own default knows nothing of typed text.
func inputDatePickerReset(id string, at time.Time, w *Window) {
	StateMap[string, datePickerState](w, nsDatePicker, capModerate).Set(
		ScopeID(id, "picker"), datePickerState{
			ViewMonth: int(at.Month()),
			ViewYear:  at.Year(),
			FocusDay:  at.Day(),
		})
}

func inputDateClose(id string, w *Window) {
	// Deleted, not set false, as selectClose does: an absent entry
	// reads as closed, and an empty map lets fixupPopupMaps skip its
	// per-frame walk.
	StateMap[string, bool](w, nsInputDate, capModerate).Delete(id)
	w.InvalidateLayout()
}

// inputDateEscape closes the open calendar that holds focus, on an
// Escape no widget handled, and puts focus back on what opened it.
// Keys go only to the focused shape, and inside an open
// calendar focus can sit on the calendar button, the picker or any of
// its day, header and roller buttons, so a handler on each would be
// needed otherwise (#1212). The text field's own Escape and the
// roller's run first and handle the key.
func inputDateEscape(w *Window, e *Event) {
	sm := StateMapRead[string, bool](w, nsInputDate)
	if sm == nil || sm.Len() == 0 {
		return
	}
	focus := w.FocusID()
	openID := ""
	sm.Range(func(id string, isOpen bool) bool {
		if isOpen && targetWithin(focus, id) {
			openID = id
			return false
		}
		return true
	})
	if openID == "" {
		return
	}
	// With the roller up, focus can sit on its done button, which has
	// no Escape of its own: the first Escape closes only the roller,
	// as it does from the picker, and focus goes to the picker rather
	// than stay on the done button that leaves with it.
	if pickerID := ScopeID(openID, "picker"); datePickerRollerOpen(pickerID, w) {
		datePickerRollerDismiss(pickerID, w)
		e.IsHandled = true
		return
	}
	inputDateClose(openID, w)
	inputDateFocusOpener(openID, w)
	e.IsHandled = true
}

// inputDateFocusOnOpen places focus after the calendar button opened
// the calendar (#1470). A mouse press goes to the text field, so that
// focus does not rest on an icon that Tab skips. A keyboard or
// accessibility press goes to the day grid, the one shape whose arrow
// keys move the cursor: keys do not bubble from the button. So does a
// touch press, because focus on the field raises the soft keyboard
// over the calendar. A multi-date field has no text field: a mouse
// press keeps focus on its button. The layout read here is the one
// from before the open, which already holds the field.
func inputDateFocusOnOpen(id string, ctx EventCtx) {
	w := ctx.Window
	if !inputDatePointerEvent(ctx.Event) || ctx.Event.fromTouch {
		w.SetFocus(ScopeID(id, "picker"))
		return
	}
	inputDateFocusOpener(id, w)
}

// inputDateFocusAfterPick settles focus once a pick closes the
// calendar. The picked day held focus and goes away with the calendar;
// left there, the window's focus repair would move focus to the first
// tab stop in the window (#1212). A pointer pick clears focus. Any
// other pick returns it to what opened the calendar, so the user keeps their
// place in the form: Enter on the grid (key down), Space on a day
// button (its click fires on key up) and a screen reader's press,
// which arrives as a mouse down marked a11yPress.
// A pick that leaves more than one date turns the text field into
// plain text, so there focus goes to the button.
func inputDateFocusAfterPick(id string, picked int, ctx EventCtx) {
	if inputDatePointerEvent(ctx.Event) {
		ctx.Window.ClearFocus()
		return
	}
	if picked > 1 {
		ctx.Window.SetFocus(ScopeID(id, "calendar"))
		return
	}
	inputDateFocusOpener(id, ctx.Window)
}

// inputDatePointerEvent reports whether e is a mouse or touch press. A
// screen reader's press arrives as a mouse down marked a11yPress and
// counts as a keyboard action, as do a key down (Enter) and a key up
// (a button's Space click fires on release).
func inputDatePointerEvent(e *Event) bool {
	if e == nil || e.a11yPress {
		return false
	}
	switch e.Type {
	case EventMouseDown, EventMouseUp,
		EventTouchesBegan, EventTouchesEnded:
		return true
	}
	return false
}

// inputDateFocusOpener gives focus back to the field that opened the
// calendar: the text field, or the calendar button of a multi-date
// field, which has none (#1470). A FocusDisabled field's picker still
// takes focus, but neither of these does: there, focus is cleared
// rather than left on an ID no focusable shape claims.
func inputDateFocusOpener(id string, w *Window) {
	for _, part := range [...]string{"input", "calendar"} {
		partID := ScopeID(id, part)
		if ly, ok := w.layout.findByID(partID); ok && ly.Shape.canTakeFocus() {
			w.SetFocus(partID)
			return
		}
	}
	w.ClearFocus()
}

// inputDateSettleFocus settles focus before every open calendar
// closes: on the window's blur (dismissFieldPopups), and when another
// calendar opens (inputDateToggle) from a FocusDisabled field's button,
// which takes no focus of its own. Focus inside an open calendar's
// picker would be left on a shape that leaves the tree, and the
// window's focus repair would move it to the first tab stop in the
// window; it goes back to what opened the calendar instead (#1212). Focus
// on the text field or the button stays where it is. Event path only:
// it takes the window lock through SetFocus.
func inputDateSettleFocus(w *Window) {
	sm := StateMapRead[string, bool](w, nsInputDate)
	if sm == nil || sm.Len() == 0 {
		return
	}
	focus := w.FocusID()
	openID := ""
	sm.Range(func(id string, isOpen bool) bool {
		if isOpen && targetWithin(focus, ScopeID(id, "picker")) {
			openID = id
			return false
		}
		return true
	})
	if openID != "" {
		inputDateFocusOpener(openID, w)
	}
}

// inputDatePressOutside closes the open calendar when a press lands
// outside its field. The blur dismiss covers a press that moves focus
// out, and the unhandled-press cleanup a press nothing takes. A press
// that another widget handles without moving focus out of the field
// falls between them: an Input pressed beside a FocusDisabled field,
// whose calendar never holds focus, or a FocusDisabled button pressed
// beside any field (#1212). The hit test maps a press in the floating
// calendar back to its field, as it does for hover and press state.
// Runs before the press walk, so a press that opens another calendar
// still opens it, and at touch-down, before a scrollable can hold the
// press and drop it on a pan. x and y are window coordinates. Event
// path only: settling focus takes the window lock through SetFocus.
func inputDatePressOutside(w *Window, x, y float32) {
	sm := StateMapRead[string, bool](w, nsInputDate)
	if sm == nil || sm.Len() == 0 {
		return
	}
	target := interactionTargetAt(w.layout.Children, x, y, w)
	openID := ""
	sm.Range(func(id string, isOpen bool) bool {
		if isOpen && !targetWithin(target, id) {
			openID = id
			return false
		}
		return true
	})
	if openID == "" {
		return
	}
	inputDateSettleFocus(w)
	inputDateClose(openID, w)
}

func applyInputDateDefaults(cfg *InputDateCfg) {
	d := &defaultDatePickerStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.ColorSelect.IsSet() {
		cfg.ColorSelect = d.ColorSelect
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = guiTheme.PaddingField
	}
	sizeBorder := cfg.SizeBorder.Or(d.SizeBorder)
	cellSpacing := cfg.CellSpacing.Or(d.cellSpacing)
	radius := cfg.Radius.Or(d.Radius)
	radiusBorder := cfg.RadiusBorder.Or(d.radiusBorder)
	cfg.SizeBorder = BorderPx(sizeBorder)
	cfg.CellSpacing = SpacingPx(cellSpacing)
	cfg.Radius = RadiusPx(radius)
	cfg.RadiusBorder = RadiusPx(radiusBorder)
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = d.TextStyle
	}
	if !cfg.NoMinWidthFloor {
		cfg.MinWidth = fieldMinWidth(cfg.MinWidth, cfg.Width)
	}
	if cfg.PlaceholderStyle == (TextStyle{}) {
		cfg.PlaceholderStyle = fieldPlaceholderStyle(
			cfg.TextStyle, guiTheme.TextStylePlaceholder)
	}
}

// inputDateIconStyle is the icon role at the field's text size and
// color, so the glyph matches the date beside it.
func inputDateIconStyle(field TextStyle) TextStyle {
	icon := guiTheme.TextStyleIconMedium
	icon.Size = field.Size
	icon.Color = field.Color
	return icon
}

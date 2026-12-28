package gui

import (
	"strconv"
	"time"
)

// DatePickerRollerDisplayMode controls which drums are shown.
// exportaudit:keep — caller-facing config (issue #372)
type DatePickerRollerDisplayMode uint8

// DatePickerRollerDisplayMode constants.
const (
	// exportaudit:keep — caller-facing config (issue #372)
	RollerDayMonthYear DatePickerRollerDisplayMode = iota // DD MMM YYYY
	// exportaudit:keep — caller-facing config (issue #372)
	RollerMonthDayYear // MMM DD YYYY
	// exportaudit:keep — caller-facing config (issue #372)
	RollerMonthYear // MMM YYYY
	// exportaudit:keep — caller-facing config (issue #372)
	RollerYearOnly // YYYY
)

// DatePickerRollerCfg configures a roller-style date picker.
type DatePickerRollerCfg struct {
	// TextStyle styles the drum rows. The middle row is 2 points larger,
	// and the others fade with their distance from it.
	TextStyle TextStyle
	// SelectedDate is the date the drums show. The app owns it. Zero is
	// today.
	SelectedDate time.Time
	// OnChange runs with the new date when the user rolls a drum, clicks
	// a row, scrolls the wheel over a drum, or presses a key. It does not
	// change SelectedDate: set it in the callback. A move that would leave
	// MinYear..MaxYear does not call it. The EventCtx has no Layout and a
	// nil Event.
	OnChange func(time.Time, EventCtx)
	ID       string `gui:"auto"`
	A11YCfg
	// MinYear clamps the year drum's lower bound. Zero takes 1900.
	// exportaudit:keep — caller-facing config (issue #372)
	MinYear int
	// MaxYear clamps the year drum's upper bound. Zero takes 2100.
	// exportaudit:keep — caller-facing config (issue #372)
	MaxYear int
	// VisibleItems is the number of rows shown in a drum. An even value is
	// raised by one so a middle row exists. Zero takes 3.
	// exportaudit:keep — caller-facing config (issue #372)
	VisibleItems int
	// Padding insets the drums from the border. Unset takes the theme
	// default.
	Padding Padding
	// SizeBorder and Radius style the frame around the drums. Unset takes
	// the theme default.
	SizeBorder Border
	Radius     Radius
	// Focusable lets the roller take focus, with an ID, so the keys work.
	// It is off unless set. Clicking the roller focuses it.
	Focusable bool
	// ItemHeight is one drum row's height. Zero takes 24.
	// exportaudit:keep — caller-facing config (issue #372)
	ItemHeight float32
	// RowSpacing gaps the rows inside a drum. Unset takes the theme
	// default container spacing; NoSpacing stacks the rows edge to
	// edge, which is what the date picker's overlay card wants.
	// exportaudit:keep — caller-facing config
	RowSpacing Spacing
	// MinWidth and MaxWidth bound the roller's width.
	MinWidth float32
	MaxWidth float32
	// WidthDay/WidthMonth/WidthYear size the three drums. Zero
	// takes the defaults.
	// exportaudit:keep — caller-facing config (issue #372)
	WidthDay float32
	// exportaudit:keep — caller-facing config (issue #372)
	WidthMonth float32
	// exportaudit:keep — caller-facing config (issue #372)
	WidthYear float32
	// Color and ColorBorder are the fill and border of the roller.
	Color       Color
	ColorBorder Color
	// ColorBorderFocus replaces ColorBorder while the roller shows its
	// focus cue: it has focus and the last input was a key (#1720). It
	// needs Focusable.
	ColorBorderFocus Color
	// DisplayMode picks which drums are shown.
	// exportaudit:keep — caller-facing config (issue #372)
	DisplayMode DatePickerRollerDisplayMode
	// LongMonths renders full month names ("January") instead of
	// "Jan".
	// exportaudit:keep — caller-facing config (issue #372)
	LongMonths bool
	// WrapYear wraps the year drum from MaxYear to MinYear and back. The
	// day and month drums always wrap.
	// exportaudit:keep — caller-facing config (issue #372)
	WrapYear bool
}

type datePickerRollerView struct {
	cfg DatePickerRollerCfg
}

// DatePickerRoller creates a roller-style date picker view.
func DatePickerRoller(cfg DatePickerRollerCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("datepickerroller")
			return DatePickerRoller(autoCfg)
		})
	}
	applyRollerDefaults(&cfg)
	return &datePickerRollerView{cfg: cfg}
}

func (rv *datePickerRollerView) GenerateLayout(w *Window) Layout {
	cfg := &rv.cfg

	// One resolved identity for every key below; see (*Window).EffID.
	cfg.ID = w.EffID(cfg.ID)
	// No date given: open on today by the window clock, so TestStep and
	// the time-travel pin move it as they move the date picker (#1262).
	// The factory has no window, so this default lives here.
	if cfg.SelectedDate.IsZero() {
		cfg.SelectedDate = w.Now()
	}
	sel := cfg.SelectedDate

	specs := rollerDrumSpecs(cfg, sel)
	drumNames := make([]string, len(specs))
	drums := make([]View, len(specs))
	for i, s := range specs {
		drumNames[i] = s.name
		drums[i] = rollerDrum(cfg, s.name, s.value,
			s.minVal, s.maxVal, s.format, s.width, s.wrap)
	}

	onChange := cfg.OnChange
	minYear := cfg.MinYear
	maxYear := cfg.MaxYear
	selectedDate := cfg.SelectedDate
	mode := cfg.DisplayMode
	wrapYear := cfg.WrapYear

	return generateViewLayout(container(ContainerCfg{
		ID:        cfg.ID,
		Focusable: cfg.Focusable,
		A11YRole:  AccessRoleDateField,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yProseLabel(cfg.A11YLabel, CurrentLocale().StrDateRoller),
			A11YDescription: cfg.A11YDescription,
		},
		Color:       cfg.Color,
		ColorBorder: cfg.ColorBorder,
		SizeBorder:  cfg.SizeBorder,
		Radius:      cfg.Radius,
		MinWidth:    cfg.MinWidth,
		MaxWidth:    cfg.MaxWidth,
		Padding:     cfg.Padding,
		Spacing:     SpacingSmall,
		HAlign:      HAlignCenter,
		VAlign:      VAlignMiddle,
		axis:        axisLeftToRight,
		OnKeyDown: func(ctx EventCtx) {
			rollerOnKeyDown(onChange, selectedDate,
				minYear, maxYear, ctx.Event, ctx.Window, mode, wrapYear)
		},
		OnClick: func(ctx EventCtx) {
			if cfg.Focusable {
				ctx.Window.SetFocus(cfg.ID)
			}
		},
		AmendLayout: func(ctx EventCtx) {
			if cfg.Focusable && ctx.Window.focusCue(cfg.ID) {
				ctx.Layout.Shape.ColorBorder = cfg.ColorBorderFocus
			}
			ctx.Layout.Shape.events.OnMouseScroll = func(ctx EventCtx) {
				dy := ctx.Event.ScrollY
				// Zero (horizontal-only or phase events) and
				// non-finite deltas never move the drum. They are not
				// consumed either, so an enclosing scroller still
				// gets them.
				if dy == 0 || !f32IsFinite(dy) {
					return
				}
				ctx.Consume()
				if onChange == nil {
					return
				}
				delta := 1
				if dy > 0 {
					delta = -1
				}
				// Dispatch hands the callback shape-relative
				// coordinates (callRelative), but the drums carry
				// arranged absolute positions, so translate back
				// before hit-testing — without this no drum ever
				// matches and the wheel silently does nothing.
				mx := ctx.Event.MouseX + ctx.Layout.Shape.X
				my := ctx.Event.MouseY + ctx.Layout.Shape.Y
				for i, child := range ctx.Layout.Children {
					if i < len(drumNames) &&
						child.Shape.PointInShape(mx, my) {
						// A discrete wheel steps once per event, sign
						// only. A precise source (trackpad,
						// smooth-scroll mouse, momentum) sends many
						// small events per gesture, so those add up
						// until one notch's worth is reached. This
						// runs after the hit-test, so an event over a
						// gap or the padding spends nothing, and the
						// total is kept per drum.
						if ctx.Event.ScrollPrecise &&
							!wheelAccumulate(ctx.Window,
								wheelKey{ctx.Layout.Shape.idKey(), drumNames[i]},
								dy) {
							return
						}
						rollerDrumAdjust(drumNames[i],
							delta, selectedDate,
							minYear, maxYear, onChange, ctx.Window, wrapYear)
						return
					}
				}
			}
		},
		Content: drums,
	}), w)
}

type drumSpec struct {
	name   string
	value  int
	minVal int
	maxVal int
	format func(int) string
	width  float32
	wrap   bool
}

func rollerDrumSpecs(
	cfg *DatePickerRollerCfg, sel time.Time,
) []drumSpec {
	day := drumSpec{"day", sel.Day(), 1,
		datePickerDaysInMonth(int(sel.Month()), sel.Year()),
		rollerDayFormat, cfg.WidthDay, true}
	month := drumSpec{"month", int(sel.Month()), 1, 12,
		rollerMonthFormat(cfg.LongMonths), cfg.WidthMonth, true}
	year := drumSpec{"year", sel.Year(),
		cfg.MinYear, cfg.MaxYear,
		rollerYearFormat, cfg.WidthYear, cfg.WrapYear}

	switch cfg.DisplayMode {
	case RollerMonthDayYear:
		return []drumSpec{month, day, year}
	case RollerMonthYear:
		return []drumSpec{month, year}
	case RollerYearOnly:
		return []drumSpec{year}
	default: // RollerDayMonthYear
		return []drumSpec{day, month, year}
	}
}

// rollerDrum builds a single drum column showing visibleItems.
func rollerDrum(
	cfg *DatePickerRollerCfg, name string,
	value, minVal, maxVal int,
	format func(int) string, drumWidth float32,
	wrap bool,
) View {
	vis := cfg.VisibleItems
	half := vis / 2
	ts := cfg.TextStyle
	onChange := cfg.OnChange
	selectedDate := cfg.SelectedDate
	minYear := cfg.MinYear
	maxYear := cfg.MaxYear

	items := make([]View, 0, vis)
	for i := range vis {
		offset := i - half
		v := value + offset

		if wrap {
			v = wrapRange(v, minVal, maxVal)
		}

		label := format(v)
		if v < minVal || v > maxVal {
			label = " "
		}

		itemTS := ts
		if offset == 0 {
			// The drum's center item pops one optical step above the
			// rest. It tracks the configured style rather than a fixed
			// rung, and the ladder's own rungs are non-uniform (+2 at
			// the small end, +4 above medium), so no named step equals
			// this at every size — the +2 is deliberate drum emphasis,
			// not a type step (issue #335 §2).
			itemTS.Size = ts.Size + 2 // ergonomics-audit:visual
		} else {
			dist := offset
			if dist < 0 {
				dist = -dist
			}
			// Audit §1.2: the roller distance ramp is exempt from the
			// dimming roles — it is a ramp, not a de-emphasis.
			alpha := uint8(150) // ergonomics-audit:visual
			if dist > 1 {
				alpha = 80
			}
			itemTS.Color = RGBA(
				ts.Color.R, ts.Color.G, ts.Color.B, alpha)
		}

		centeredTS := itemTS
		centeredTS.Align = TextAlignCenter
		itemCfg := ContainerCfg{
			Width:   drumWidth,
			Height:  cfg.ItemHeight,
			Padding: NoPadding,
			HAlign:  HAlignCenter,
			VAlign:  VAlignMiddle,
			Content: []View{
				Text(TextCfg{
					Text:      label,
					TextStyle: centeredTS,
					Sizing:    FillFit,
				}),
			},
		}
		itemClickable := offset != 0 && (v >= minVal && v <= maxVal || wrap)
		if itemClickable {
			clickDelta := offset
			itemCfg.OnClick = func(ctx EventCtx) {
				rollerDrumAdjust(name, clickDelta,
					selectedDate, minYear, maxYear,
					onChange, ctx.Window, wrap)
			}
		}
		items = append(items, Row(itemCfg))
	}

	return Column(ContainerCfg{
		Width:   drumWidth,
		Padding: NoPadding,
		Spacing: cfg.RowSpacing,
		Content: items,
	})
}

func rollerDrumAdjust(
	name string, delta int, sel time.Time,
	minYear, maxYear int,
	onChange func(time.Time, EventCtx), w *Window,
	wrapYear bool,
) {
	switch name {
	case "day":
		rollerAdjustDay(delta, sel, minYear, maxYear, onChange, w)
	case "month":
		rollerAdjustMonth(delta, sel, minYear, maxYear, onChange, w)
	case "year":
		rollerAdjustYear(delta, sel, minYear, maxYear, onChange, w, wrapYear)
	}
}

// rollerOnKeyDown handles keyboard navigation for the roller.
func rollerOnKeyDown(
	onChange func(time.Time, EventCtx),
	sel time.Time, minYear, maxYear int,
	e *Event, w *Window,
	mode DatePickerRollerDisplayMode,
	wrapYear bool,
) {
	if onChange == nil {
		return
	}
	switch {
	case e.Modifiers == ModNone && e.KeyCode == KeyUp:
		switch mode {
		case RollerYearOnly:
			rollerAdjustYear(-1, sel, minYear, maxYear, onChange, w, wrapYear)
		case RollerMonthYear:
			rollerAdjustMonth(-1, sel, minYear, maxYear, onChange, w)
		default:
			rollerAdjustDay(-1, sel, minYear, maxYear, onChange, w)
		}
		e.IsHandled = true
	case e.Modifiers == ModNone && e.KeyCode == KeyDown:
		switch mode {
		case RollerYearOnly:
			rollerAdjustYear(1, sel, minYear, maxYear, onChange, w, wrapYear)
		case RollerMonthYear:
			rollerAdjustMonth(1, sel, minYear, maxYear, onChange, w)
		default:
			rollerAdjustDay(1, sel, minYear, maxYear, onChange, w)
		}
		e.IsHandled = true
	case e.Modifiers == ModShift && e.KeyCode == KeyUp:
		rollerAdjustYear(-1, sel, minYear, maxYear, onChange, w, wrapYear)
		e.IsHandled = true
	case e.Modifiers == ModShift && e.KeyCode == KeyDown:
		rollerAdjustYear(1, sel, minYear, maxYear, onChange, w, wrapYear)
		e.IsHandled = true
	case e.Modifiers == ModAlt && e.KeyCode == KeyUp:
		rollerAdjustMonth(-1, sel, minYear, maxYear, onChange, w)
		e.IsHandled = true
	case e.Modifiers == ModAlt && e.KeyCode == KeyDown:
		rollerAdjustMonth(1, sel, minYear, maxYear, onChange, w)
		e.IsHandled = true
	}
}

func rollerAdjustDay(
	delta int, sel time.Time,
	minYear, maxYear int,
	onChange func(time.Time, EventCtx), w *Window,
) {
	if onChange == nil {
		return
	}
	newDate := sel.AddDate(0, 0, delta)
	if newDate.Year() < minYear || newDate.Year() > maxYear {
		return
	}
	onChange(newDate, EventCtx{nil, nil, w})
}

func rollerAdjustMonth(
	delta int, sel time.Time,
	minYear, maxYear int,
	onChange func(time.Time, EventCtx), w *Window,
) {
	if onChange == nil {
		return
	}
	// Explicitly calculate to handle month-end clamping (e.g. Jan 31 -> Feb 28).
	y, m, d := sel.Date()
	nm := int(m) + delta
	ny := y
	for nm < 1 {
		nm += 12
		ny--
	}
	for nm > 12 {
		nm -= 12
		ny++
	}

	if ny < minYear || ny > maxYear {
		return
	}

	dim := datePickerDaysInMonth(nm, ny)
	nd := min(d, dim)
	newDate := time.Date(ny, time.Month(nm), nd,
		sel.Hour(), sel.Minute(), sel.Second(), sel.Nanosecond(),
		sel.Location())
	onChange(newDate, EventCtx{nil, nil, w})
}

func rollerAdjustYear(
	delta int, sel time.Time,
	minYear, maxYear int,
	onChange func(time.Time, EventCtx), w *Window,
	wrap bool,
) {
	if onChange == nil {
		return
	}
	newYear := sel.Year() + delta
	if wrap {
		newYear = wrapRange(newYear, minYear, maxYear)
	} else if newYear < minYear || newYear > maxYear {
		return
	}
	dim := datePickerDaysInMonth(int(sel.Month()), newYear)
	day := min(sel.Day(), dim)
	newDate := time.Date(newYear, sel.Month(), day,
		sel.Hour(), sel.Minute(), sel.Second(), sel.Nanosecond(),
		sel.Location())
	onChange(newDate, EventCtx{nil, nil, w})
}

func rollerDayFormat(v int) string {
	if v >= 1 && v <= 9 {
		return "0" + strconv.Itoa(v)
	}
	return strconv.Itoa(v)
}
func rollerYearFormat(v int) string { return strconv.Itoa(v) }

func rollerMonthFormat(long bool) func(int) string {
	return func(v int) string {
		idx := v - 1
		if idx < 0 || idx >= 12 {
			return ""
		}
		if long {
			return CurrentLocale().MonthsFull[idx]
		}
		return CurrentLocale().MonthsShort[idx]
	}
}

// wrapRange wraps v into [lo, hi] using modular arithmetic.
func wrapRange(v, lo, hi int) int {
	span := hi - lo + 1
	for v < lo {
		v += span
	}
	for v > hi {
		v -= span
	}
	return v
}

func applyRollerDefaults(cfg *DatePickerRollerCfg) {
	if cfg.MinYear == 0 {
		cfg.MinYear = 1900
	}
	if cfg.MaxYear == 0 {
		cfg.MaxYear = 2100
	}
	if cfg.MinYear > cfg.MaxYear {
		cfg.MinYear, cfg.MaxYear = cfg.MaxYear, cfg.MinYear
	}
	if cfg.ItemHeight == 0 {
		cfg.ItemHeight = 24
	}
	if cfg.VisibleItems == 0 {
		cfg.VisibleItems = 3
	}
	if cfg.VisibleItems%2 == 0 {
		cfg.VisibleItems++
	}
	if cfg.WidthDay == 0 {
		cfg.WidthDay = 40
	}
	if cfg.WidthMonth == 0 {
		if cfg.LongMonths {
			cfg.WidthMonth = 100
		} else {
			cfg.WidthMonth = 64
		}
	}
	if cfg.WidthYear == 0 {
		cfg.WidthYear = 52
	}
	if !cfg.Color.IsSet() {
		cfg.Color = guiTheme.ColorBackground
	}
	d := &defaultDatePickerStyle
	if !cfg.ColorBorder.IsSet() {
		cfg.ColorBorder = d.Colors.Border
	}
	if !cfg.ColorBorderFocus.IsSet() {
		cfg.ColorBorderFocus = d.Colors.BorderFocus
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = BorderPx(d.SizeBorder)
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = RadiusPx(d.radiusBorder)
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = guiTheme.PaddingSmall
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = defaultTextStyle
	}
}

package datagrid

import (
	"slices"

	gg "github.com/go-gui-org/go-gui/gui"
)

// The small buttons of the header, toolbar and pagers: reorder, pin and the
// shared glyph button.

func dataGridReorderControls(cfg *DataGridCfg, col GridColumnCfg) gg.View {
	onColumnOrderChange := cfg.OnColumnOrderChange
	baseOrder, _ := dataGridColumnOrderAndMap(cfg.Columns, cfg.ColumnOrder)
	hidden := cfg.HiddenColumnIDs
	colID := col.ID
	gridID := cfg.ID
	leftArrow := "\u25C0"  // ◀
	rightArrow := "\u25B6" // ▶
	if cfg.rtl() {
		leftArrow, rightArrow = rightArrow, leftArrow
	}

	reorderCB := func(delta int) func(*gg.Event, *gg.Window) {
		return func(e *gg.Event, w *gg.Window) {
			dataGridForgetClicks(gridID, w)
			if onColumnOrderChange == nil {
				e.IsHandled = true
				return
			}
			nextOrder := dataGridColumnOrderMove(baseOrder, colID, delta, hidden)
			if len(nextOrder) == len(baseOrder) && slices.Equal(nextOrder, baseOrder) {
				e.IsHandled = true
				return
			}
			onColumnOrderChange(nextOrder, gg.EventCtx{Layout: nil, Event: e, Window: w})
			e.IsHandled = true
		}
	}

	// Left and right are directions on screen, so under RTL the names
	// swap with the arrows.
	loc := gg.CurrentLocale()
	leftName, rightName := loc.StrMoveColumnLeft, loc.StrMoveColumnRight
	if cfg.rtl() {
		leftName, rightName = rightName, leftName
	}

	return gg.Row(gg.ContainerCfg{
		Padding:    gg.NoPadding,
		SizeBorder: gg.NoBorder,
		Spacing:    gg.SpacingPx(dataGridHeaderReorderSpacing),
		Width:      dataGridHeaderControlsWidth(true, false),
		Sizing:     gg.FixedFill,
		Content: []gg.View{
			dataGridOrderButton(gg.ScopeID(cfg.ID, dataGridReorderLeftScope, colID), leftArrow, leftName, cfg.TextStyleHeader, cfg.ColorsHeader.Hover, cfg.sounds.selection, reorderCB(-1)),
			dataGridOrderButton(gg.ScopeID(cfg.ID, dataGridReorderRightScope, colID), rightArrow, rightName, cfg.TextStyleHeader, cfg.ColorsHeader.Hover, cfg.sounds.selection, reorderCB(1)),
		},
	})
}

func dataGridOrderButton(id, label, name string, baseStyle gg.TextStyle, hoverColor gg.Color, cue gg.SoundCue, cb func(*gg.Event, *gg.Window)) gg.View {
	return dataGridIndicatorButton(id, label, name, baseStyle, hoverColor, false, dataGridHeaderControlWidth, cue,
		func(ctx gg.EventCtx) {
			cb(ctx.Event, ctx.Window)
		})
}

// dataGridIndicatorButton builds one header/toolbar control.
//
// id is a parameter rather than derived from label because label is a
// locale string (gg.CurrentLocale().StrAdd and friends). An ID that
// tracked the label would change identity on a locale switch, moving
// the button's focus and per-widget state with it.
// name is what a screen reader says for a label that is only a glyph
// (#1657). Empty for a text label, which names itself.
// cue is a parameter rather than read from a Cfg here: this helper is
// shared by the header, the toolbar and both pagers, and each of those
// already knows which role its control takes (issue #467).
func dataGridIndicatorButton(id, label, name string, baseStyle gg.TextStyle, hoverColor gg.Color, disabled bool, width float32, cue gg.SoundCue, onClick func(gg.EventCtx)) gg.View {
	sizing := gg.FitFill
	if width > 0 {
		sizing = gg.FixedFill
	}
	return gg.Button(gg.ButtonCfg{
		ID:         id,
		A11YCfg:    gg.A11YCfg{A11YLabel: name},
		Width:      width,
		Sizing:     sizing,
		Padding:    gg.NoPadding,
		SizeBorder: gg.NoBorder,
		Radius:     gg.NoRadius,
		Color:      gg.ColorTransparent,
		Colors:     gg.ColorSet{Base: gg.ColorTransparent, Hover: hoverColor, Click: hoverColor, Focus: gg.ColorTransparent, Border: gg.ColorTransparent, BorderFocus: gg.ColorTransparent},
		Disabled:   disabled,
		// SoundDisabled as well as Sound: gg.ButtonCfg resolves its
		// own precedence, and a resolved gg.SoundNone reads there as
		// "unset" and falls back to the theme. Saying both makes
		// silence stick (issue #467).
		Sound:         cue,
		SoundDisabled: cue == gg.SoundNone,
		// Wrapped rather than passed through: every toolbar control
		// sits inside the focusable grid, which takes focus on any
		// click that reaches it. The consume-class pre-mark stops that
		// today; consuming here keeps it stopped if spec §4.3b removes
		// the pre-mark, and does it once for all eight controls.
		OnClick: func(ctx gg.EventCtx) {
			onClick(ctx)
			ctx.Consume()
		},
		Content: []gg.View{
			gg.Text(gg.TextCfg{
				Text:      label,
				Mode:      gg.TextModeSingleLine,
				TextStyle: dataGridIndicatorTextStyle(baseStyle),
			}),
		},
	})
}

func dataGridPinControl(cfg *DataGridCfg, col GridColumnCfg) gg.View {
	leftArrow := "\u21A4"  // ↤
	rightArrow := "\u21A6" // ↦
	// A left-pinned column is at the start of the row, on the right
	// under RTL.
	if cfg.rtl() {
		leftArrow, rightArrow = rightArrow, leftArrow
	}
	// The name says what the next press does, not the state shown.
	var name string
	loc := gg.CurrentLocale()
	switch dataGridColumnNextPin(col.Pin) {
	case GridColumnPinNone:
		name = loc.StrUnpinColumn
	case GridColumnPinLeft:
		name = loc.StrPinColumnLeft
		if cfg.rtl() {
			name = loc.StrPinColumnRight
		}
	case GridColumnPinRight:
		name = loc.StrPinColumnRight
		if cfg.rtl() {
			name = loc.StrPinColumnLeft
		}
	}
	var label string
	switch col.Pin {
	case GridColumnPinNone:
		label = "\u2022" // •
	case GridColumnPinLeft:
		label = leftArrow
	case GridColumnPinRight:
		label = rightArrow
	}
	onColumnPinChange := cfg.OnColumnPinChange
	colID := col.ID
	colPin := col.Pin
	gridID := cfg.ID

	return dataGridIndicatorButton(gg.ScopeID(cfg.ID, dataGridPinScope, col.ID), label, name, cfg.TextStyleHeader, cfg.ColorsHeader.Hover,
		false, dataGridHeaderControlWidth, cfg.sounds.selection, func(ctx gg.EventCtx) {
			dataGridForgetClicks(gridID, ctx.Window)
			if onColumnPinChange == nil {
				return
			}
			nextPin := dataGridColumnNextPin(colPin)
			onColumnPinChange(colID, nextPin, ctx)
			ctx.Consume()
		})
}

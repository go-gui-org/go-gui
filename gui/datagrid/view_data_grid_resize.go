package datagrid

import (
	"math"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Column resize handle (#1474). A column's handle sits on its end
// border: one zone at the end of its header cell and one at the start
// of the next, so the pointer finds the border from either side.

// dataGridHeaderZones is where a header cell's resize zones go. zone is
// each zone's width, from the cell's outer edge: it covers the cell's
// border, the divider, as well. leadGap and trailGap keep the rest of
// the padding on a side with a zone; keepLeft and keepRight are the
// padding on a side without one.
type dataGridHeaderZones struct {
	zone, leadGap, trailGap float32
	keepLeft, keepRight     float32
}

// dataGridHeaderZoneLayout fits a header cell's resize zones into the
// cell. A zone is the border plus dataGridResizeZone wide, so the
// divider between two cells is part of the handle, and the zones of
// two neighbouring cells meet on it. In a cell too narrow for that, the
// room goes to the zones first, then to the padding on a side without
// a zone, then to the gaps, so the end zone always stays inside the
// cell's clip.
func dataGridHeaderZoneLayout(width, border float32, pad gg.Padding, lead, trail bool) dataGridHeaderZones {
	z := dataGridHeaderZones{keepLeft: pad.Left, keepRight: pad.Right}
	n := 0
	room := width
	if lead {
		n++
		z.keepLeft = 0
		z.leadGap = max(pad.Left-dataGridResizeZone, 0)
	} else {
		room -= border
	}
	if trail {
		n++
		z.keepRight = 0
		z.trailGap = max(pad.Right-dataGridResizeZone, 0)
	} else {
		room -= border
	}
	if n == 0 {
		return z
	}
	room = max(room, 0)
	z.zone = min(border+dataGridResizeZone, room/float32(n))
	room -= float32(n) * z.zone
	z.keepLeft, z.keepRight = dataGridFitPair(z.keepLeft, z.keepRight, room)
	room -= z.keepLeft + z.keepRight
	if z.zone < border+dataGridResizeZone {
		z.leadGap, z.trailGap = 0, 0
	}
	z.leadGap, z.trailGap = dataGridFitPair(z.leadGap, z.trailGap, room)
	return z
}

// dataGridHeaderCellPads gives a header cell's padding and the room
// each side takes from the cell's width, border included; the
// controls fit in what is left.
func dataGridHeaderCellPads(pad gg.Padding, border float32, z dataGridHeaderZones, lead, trail bool) (cellPad, contentPad gg.Padding) {
	cellPad = pad
	cellPad.Left, cellPad.Right = z.keepLeft, z.keepRight
	contentPad = cellPad
	contentPad.Left += border
	contentPad.Right += border
	if lead {
		cellPad.Left = -border
		contentPad.Left = z.zone + z.leadGap
	}
	if trail {
		cellPad.Right = -border
		contentPad.Right = z.zone + z.trailGap
	}
	return cellPad, contentPad
}

// dataGridFitPair scales a and b down, in whole pixels, so they fit in
// room.
func dataGridFitPair(a, b, room float32) (float32, float32) {
	if a+b <= room {
		return a, b
	}
	if room <= 0 {
		return 0, 0
	}
	scale := room / (a + b)
	return float32(math.Floor(float64(a * scale))), float32(math.Floor(float64(b * scale)))
}

// dataGridHeaderGap keeps a header cell's padding where a resize zone
// took the padding's place and the padding is the wider.
func dataGridHeaderGap(width float32) gg.View {
	return gg.Row(gg.ContainerCfg{
		Width:      width,
		Sizing:     gg.FixedFill,
		Padding:    gg.NoPadding,
		SizeBorder: gg.NoBorder,
	})
}

// dataGridResizeHandle is one zone of column col's resize handle: the
// zone at the end of col's cell, or, with lead, the one at the start of
// the next cell. Both resize col. Only the zone in col's cell paints
// ColorsResize, so an app's strip shows as one strip against the border,
// not two halves with the border line between. shown says the pointer is
// on col's handle, which is when that zone paints ColorsResize.Base.
func dataGridResizeHandle(cfg *DataGridCfg, col GridColumnCfg, width, zone float32, id string, lead, shown bool, resizingColID string) gg.View {
	gridID := cfg.ID
	columns := cfg.Columns
	rows := cfg.Rows
	textStyleHeader := cfg.TextStyleHeader
	textStyle := cfg.TextStyle
	paddingCell := cfg.PaddingCell.Or(gg.PaddingNone)
	resizeSet := cfg.ColorsResize
	if lead {
		resizeSet = gg.ColorSet{Base: gg.ColorTransparent, Click: gg.ColorTransparent}
	}

	disabled := cfg.Disabled

	// The handle's resting color follows the resize state, not hover:
	// an active drag holds a mouse lock, so layoutHover bails
	// (gui/layout_pipeline.go:64) and the OnHover active-color branch
	// below cannot fire. dataGridActiveResizeColID is read at
	// generation time each frame, so this paints the active color for
	// the whole drag and reverts on release or cancel.
	handleColor := gg.ColorTransparent
	if shown {
		handleColor = resizeSet.Base
	}
	if resizingColID == col.ID {
		handleColor = resizeSet.Click
	}

	return gg.Row(gg.ContainerCfg{
		ID:         id,
		Width:      zone,
		Sizing:     gg.FixedFill,
		Padding:    gg.NoPadding,
		SizeBorder: gg.NoBorder,
		Radius:     gg.NoRadius, // square against the border
		Color:      handleColor,
		OnClick: func(ctx gg.EventCtx) {
			if disabled {
				// A disabled handle must not eat the click
				return
			}
			startX := ctx.Layout.Shape.X + ctx.Event.MouseX
			dataGridStartResize(gridID, width, rows, textStyleHeader, textStyle, paddingCell, col, columns, startX, ctx.Event, ctx.Window)
			// Starting a resize is the click; the header cell it sits
			// on must not also sort.
			ctx.Consume()
		},
		OnHover: func(ctx gg.EventCtx) {
			if disabled {
				return
			}
			// A drag that began elsewhere does not resize, so the
			// handle shows neither the resize cursor nor a strip.
			if ctx.Event.MouseButton == gg.MouseLeft && !ctx.Window.IsPressed(id) {
				ctx.Layout.Shape.Color = gg.ColorTransparent
				return
			}
			ctx.Window.SetMouseCursorEW()
			if ctx.Event.MouseButton == gg.MouseLeft {
				ctx.Layout.Shape.Color = resizeSet.Click
			} else {
				ctx.Layout.Shape.Color = resizeSet.Base
			}
		},
		Content: []gg.View{
			gg.Rectangle(gg.RectangleCfg{
				Width:  1,
				Height: 1,
				Sizing: gg.FillFill,
				Color:  gg.ColorTransparent,
			}),
		},
	})
}

// dataGridHoveredZone finds the resize zone under the pointer. cellColID
// is the column whose cell holds it, which counts as hovered, and
// handleColID the column the zone resizes. Both are "" off the zones.
// The zone IDs are absolute, so a pointer on one hovers no cell, also
// when it comes straight onto the zone from outside the header. The
// scope check comes first, so a pointer elsewhere composes no column ID.
func dataGridHoveredZone(w *gg.Window, gridID string, columns []GridColumnCfg) (cellColID, handleColID string) {
	if w.IsHovered(gg.ScopeID(gridID, dataGridResizeScope)) {
		for i := range columns {
			if w.IsHovered(gg.ScopeID(gridID, dataGridResizeScope, columns[i].ID)) {
				return columns[i].ID, dataGridHandleUnlessPressedElsewhere(w, gridID, columns[i].ID)
			}
		}
	}
	if w.IsHovered(gg.ScopeID(gridID, dataGridResizeLeadScope)) {
		for i := 0; i+1 < len(columns); i++ {
			if w.IsHovered(gg.ScopeID(gridID, dataGridResizeLeadScope, columns[i].ID)) {
				return columns[i+1].ID, dataGridHandleUnlessPressedElsewhere(w, gridID, columns[i].ID)
			}
		}
	}
	return "", ""
}

// dataGridHandleUnlessPressedElsewhere is colID, or "" while a press
// that began elsewhere in the grid is held: that drag does not resize,
// so the handle it crosses paints no strip. The zone's OnHover keeps
// the resize cursor off for a press from anywhere.
func dataGridHandleUnlessPressedElsewhere(w *gg.Window, gridID, colID string) string {
	if w.IsPressed(gridID) &&
		!w.IsPressed(gg.ScopeID(gridID, dataGridResizeScope, colID)) &&
		!w.IsPressed(gg.ScopeID(gridID, dataGridResizeLeadScope, colID)) {
		return ""
	}
	return colID
}

package datagrid

import (
	"cmp"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	gg "github.com/go-gui-org/go-gui/gui"
)

// gridQuerySignature returns a stable FNV-1a 64-bit hash of
// the query state. Filters are sorted by col_id for order
// independence.
func gridQuerySignature(query GridQueryState) uint64 {
	h := gg.Fnv64Offset
	h = gg.Fnv64Str(h, query.QuickFilter)
	h = gg.Fnv64Byte(h, '|')
	h = gg.Fnv64Byte(h, 's')
	for _, s := range query.Sorts {
		h = gg.Fnv64Byte(h, 0x1e)
		h = gg.Fnv64Str(h, s.ColID)
		if s.Dir == GridSortDesc {
			h = gg.Fnv64Byte(h, 'd')
		} else {
			h = gg.Fnv64Byte(h, 'a')
		}
	}
	h = gg.Fnv64Byte(h, '|')
	h = gg.Fnv64Byte(h, 'f')
	filters := query.Filters
	if len(filters) <= 1 {
		for _, f := range filters {
			h = gridHashFilter(h, f)
		}
		return h
	}
	idxs := make([]int, len(filters))
	for i := range idxs {
		idxs[i] = i
	}
	slices.SortFunc(idxs, func(a, b int) int {
		fa, fb := filters[a], filters[b]
		if c := cmp.Compare(fa.ColID, fb.ColID); c != 0 {
			return c
		}
		if c := cmp.Compare(fa.Op, fb.Op); c != 0 {
			return c
		}
		return cmp.Compare(fa.Value, fb.Value)
	})
	for _, i := range idxs {
		h = gridHashFilter(h, filters[i])
	}
	return h
}

// zeroPadHex16 formats a uint64 as a zero-padded 16-char
// lowercase hex string, equivalent to fmt.Sprintf("%016x", v).
func zeroPadHex16(v uint64) string {
	s := strconv.FormatUint(v, 16)
	const pad = "0000000000000000" // 16 zeros
	if len(s) < 16 {
		s = pad[:16-len(s)] + s
	}
	return s
}

func gridHashFilter(h uint64, f GridFilter) uint64 {
	hash := gg.Fnv64Byte(h, 0x1e)
	hash = gg.Fnv64Str(hash, f.ColID)
	hash = gg.Fnv64Byte(hash, 0x1f)
	hash = gg.Fnv64Str(hash, f.Op)
	hash = gg.Fnv64Byte(hash, 0x1f)
	hash = gg.Fnv64Str(hash, f.Value)
	return hash
}

// dataGridSourceApplyCreate adds newRows and returns them with the IDs
// they got.
func dataGridSourceApplyCreate(rows *[]GridRow, newRows []GridRow) ([]GridRow, error) {
	if len(newRows) == 0 {
		return nil, nil
	}
	existing := make(map[string]bool, len(*rows))
	for idx, row := range *rows {
		existing[dataGridRowID(row, idx)] = true
	}
	created := make([]GridRow, 0, len(newRows))
	for _, row := range newRows {
		nextID, err := dataGridSourceNextCreateRowID(
			*rows, existing, row.ID)
		if err != nil {
			return nil, err
		}
		cells := make(map[string]string, len(row.Cells))
		maps.Copy(cells, row.Cells)
		nextRow := GridRow{ID: nextID, Cells: cells}
		*rows = append(*rows, nextRow)
		existing[nextID] = true
		created = append(created, nextRow)
	}
	return created, nil
}

// dataGridSourceApplyEdits writes the changed cells into rows. A row
// gets a new cell map: the old one may still be in a page the grid
// shows.
func dataGridSourceApplyEdits(rows []GridRow, edits []GridCellEdit) error {
	if len(edits) == 0 {
		return nil
	}
	rowIdx := make(map[string]int, len(rows))
	for idx, row := range rows {
		rowIdx[dataGridRowID(row, idx)] = idx
	}
	for _, edit := range edits {
		if edit.ColID == "" {
			return fmt.Errorf("grid: edit of row %q has no column", edit.RowID)
		}
		idx, ok := rowIdx[edit.RowID]
		if !ok {
			return fmt.Errorf("grid: row %q not found", edit.RowID)
		}
		cells := make(map[string]string, len(rows[idx].Cells)+1)
		maps.Copy(cells, rows[idx].Cells)
		cells[edit.ColID] = edit.Value
		rows[idx].Cells = cells
	}
	return nil
}

func dataGridSourceApplyDelete(rows *[]GridRow, rowIDs []string) {
	if len(rowIDs) == 0 {
		return
	}
	gone := make(map[string]bool, len(rowIDs))
	for _, id := range rowIDs {
		gone[id] = true
	}
	kept := make([]GridRow, 0, len(*rows))
	for idx, row := range *rows {
		if !gone[dataGridRowID(row, idx)] {
			kept = append(kept, row)
		}
	}
	*rows = kept
}

// dataGridRowID is in view_data_grid.go (auto-hash fallback).

func dataGridSourceNextCreateRowID(
	rows []GridRow, existing map[string]bool, preferredID string,
) (string, error) {
	id := strings.TrimSpace(preferredID)
	if id != "" && !existing[id] {
		return id, nil
	}
	maxID := len(rows) + 1000
	next := len(rows) + 1
	for next <= maxID {
		candidate := strconv.Itoa(next)
		if !existing[candidate] {
			return candidate, nil
		}
		next++
	}
	// Numeric range exhausted; try random hex IDs.
	for range 10 {
		var buf [8]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return "", fmt.Errorf(
				"grid: random id generation failed: %w", err)
		}
		candidate := fmt.Sprintf("__gen_%016x",
			binary.BigEndian.Uint64(buf[:]))
		if !existing[candidate] {
			return candidate, nil
		}
	}
	return "", errors.New("grid: unable to generate unique row id")
}

package datagrid

import (
	"slices"
	"testing"
)

// The quick filter and every op of the filter row ignore case for all
// letters, not only for A–Z (#1542).
func TestInMemoryFilterIgnoresCase(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource([]GridRow{
		{ID: "Ä", Cells: map[string]string{"name": "Äpfel"}},
		{ID: "ä", Cells: map[string]string{"name": "äpfel"}},
		{ID: "A", Cells: map[string]string{"name": "Apfel"}},
		{ID: "R", Cells: map[string]string{"name": "Rote ÄPFEL, reif"}},
		{ID: "М", Cells: map[string]string{"name": "МОСКВА"}},
		{ID: "Ο", Cells: map[string]string{"name": "ΟΔΟΣ"}},
	})
	both := []string{"Ä", "ä"}
	all := []string{"Ä", "ä", "R"}
	for _, c := range []struct {
		op, text string
		want     []string
	}{
		{"quick", "äp", all},
		{"quick", "Äp", all},
		{"quick", "AP", []string{"A"}},
		{"quick", "москва", []string{"М"}},
		{"quick", "οδος", []string{"Ο"}},
		{"contains", "ÄPF", all},
		{"equals", "äPFEL", both},
		{"equals", "äpfe", nil},
		{"starts_with", "äp", both},
		{"starts_with", "ap", []string{"A"}},
		{"ends_with", "äPFEL", both},
		{"ends_with", "ОСКВА", []string{"М"}},
		{"ends_with", "оскв", nil},
	} {
		q := GridQueryState{Filters: []GridFilter{{ColID: "name", Op: c.op, Value: c.text}}}
		if c.op == "quick" {
			q = GridQueryState{QuickFilter: c.text}
		}
		res, err := src.FetchData(GridDataRequest{Query: q, Page: GridOffsetPageReq{EndIndex: 10}})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, r := range res.Rows {
			got = append(got, r.ID)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s %q finds %q, want %q", c.op, c.text, got, c.want)
		}
	}
}

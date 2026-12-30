package gui_test

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// doc:snippet-begin select-option-detail
//
// Quoted by the Select and Combobox guides.

// runtimeOptions are options with a hint at the far end of each row.
func runtimeOptions() []gui.SelectOption {
	return []gui.SelectOption{
		{Label: "Go", Value: "go", Detail: "compiled"},
		{Label: "Python", Value: "python", Detail: "interpreted"},
	}
}

// doc:snippet-end select-option-detail

func TestRuntimeOptionsHaveDetails(t *testing.T) {
	for _, o := range runtimeOptions() {
		if o.Detail == "" {
			t.Errorf("%q has no detail", o.Label)
		}
	}
}

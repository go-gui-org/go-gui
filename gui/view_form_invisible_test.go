package gui

import (
	"fmt"
	"testing"
)

// Form and VirtualList generate their children themselves, after they
// build their own container. The container read Invisible, but the
// children were appended to it anyway, so a hidden Form drew its fields
// and a hidden VirtualList drew its rows (#1534).

// TestInvisibleFormAndListAreThePlaceholder checks that a hidden Form
// and a hidden VirtualList generate the invisible placeholder and
// nothing under it.
func TestInvisibleFormAndListAreThePlaceholder(t *testing.T) {
	content := []View{Input(InputCfg{ID: "email"})}
	slot := func(FormSummaryState) View { return Text(TextCfg{Text: "summary"}) }
	row := func(int, float32) View { return Text(TextCfg{Text: "row"}) }
	cases := []struct {
		name string
		view View
	}{
		{"Form", Form(FormCfg{
			ID: "f", Invisible: true, Content: content, SummarySlot: slot})},
		{"Form without ID", Form(FormCfg{ // requiredid:ignore — the ID-less case
			Invisible: true, Content: content})},
		{"VirtualList", VirtualList(VirtualListCfg{
			ID: "l", Invisible: true, ItemCount: 3, Height: 100, ItemView: row})},
		{"VirtualList without ID", VirtualList(VirtualListCfg{
			Invisible: true, ItemCount: 3, Height: 100, ItemView: row})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			layout := generateViewLayout(tc.view, newTestWindow())
			if n := len(layout.Children); n != 0 {
				t.Errorf("hidden, but generated %d children", n)
			}
			// The placeholder is disabled and overdraw, so it takes no
			// focus and no space (invisibleContainerView).
			if !layout.Shape.Disabled || !layout.Shape.OverDraw {
				t.Error("not the invisible placeholder")
			}
		})
	}
}

// TestInvisibleVirtualListKeepsAutoIDCount checks that a hidden list with
// no ID still takes its auto-ID count. Otherwise the next list would be
// renumbered when the first one hides, and lose its scroll offset
// (#1549 is the same rule for input fields).
func TestInvisibleVirtualListKeepsAutoIDCount(t *testing.T) {
	list := func(invisible bool) View {
		return VirtualList(VirtualListCfg{
			Invisible: invisible, ItemCount: 1, Height: 50,
			ItemView: func(int, float32) View { return Text(TextCfg{Text: "row"}) },
		})
	}
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill, Content: []View{list(true), list(false)}})
	})
	if len(w.ResolveID("~virtuallist1")) != 1 ||
		len(w.ResolveID("~virtuallist0")) != 0 {
		t.Errorf("IDs = %v, want only ~virtuallist1", w.EffectiveIDs())
	}
}

// TestHiddenFormKeepsStateAndRequests checks what the Forms guide says
// about a hidden form: its fields keep their state, and a submit asked
// for while it is hidden runs when it shows again.
func TestHiddenFormKeepsStateAndRequests(t *testing.T) {
	hidden, submits := false, 0
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(w *Window) View {
		FormRegisterFieldByID(w, "f", FormFieldAdapterCfg{
			FieldID: "email", Value: "ann"})
		return Form(FormCfg{
			ID: "f", Invisible: hidden,
			OnSubmit: func(FormSubmitEvent, EventCtx) { submits++ },
			Content:  []View{Input(InputCfg{ID: "email", Text: "ann"})},
		})
	})
	FormRequestSubmit(w, "f")
	w.TestRender(nil)
	if submits != 1 {
		t.Fatalf("visible form: OnSubmit ran %d times, want 1", submits)
	}

	hidden = true
	w.TestRender(nil)
	if ids := w.ResolveID("email"); len(ids) != 0 {
		t.Errorf("hidden form still has its field: %v", ids)
	}
	FormRequestSubmit(w, "f")
	w.TestRender(nil)
	w.TestRender(nil)
	if submits != 1 {
		t.Errorf("hidden form submitted: OnSubmit ran %d times, want 1", submits)
	}
	if fs, ok := w.FormFieldState("f", "email"); !ok || !fs.Touched {
		t.Errorf("hidden form lost its field state: ok=%v %+v", ok, fs)
	}

	hidden = false
	w.TestRender(nil)
	if fs, ok := w.FormFieldState("f", "email"); !ok || !fs.Touched {
		t.Errorf("shown form lost its field state: ok=%v %+v", ok, fs)
	}
	if submits != 2 {
		t.Errorf("after showing: OnSubmit ran %d times, want 2", submits)
	}
}

// TestDisabledFormDropsRequests checks that a Disabled form validates
// nothing and drops a submit or reset request instead of keeping it for
// later.
func TestDisabledFormDropsRequests(t *testing.T) {
	disabled, calls, runs := true, 0, 0
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(w *Window) View {
		FormRegisterFieldByID(w, "f", FormFieldAdapterCfg{
			FieldID: "email", Value: "ann",
			SyncValidators: []FormSyncValidator{
				func(FormFieldSnapshot, FormSnapshot) []FormIssue {
					runs++
					return nil
				}},
		})
		return Form(FormCfg{
			ID: "f", Disabled: disabled,
			OnSubmit: func(FormSubmitEvent, EventCtx) { calls++ },
			OnReset:  func(FormResetEvent, EventCtx) { calls++ },
			Content:  []View{Input(InputCfg{ID: "email", Text: "ann"})},
		})
	})
	FormRequestSubmit(w, "f")
	FormRequestReset(w, "f")
	w.TestRender(nil)
	disabled = false
	w.TestRender(nil)
	w.TestRender(nil)
	if calls != 0 || runs != 0 {
		t.Errorf("disabled form: %d callbacks and %d validator runs, want 0 and 0",
			calls, runs)
	}
}

// TestHiddenFormStateSurvivesFullCache checks that a hidden form marks its
// state as used in each frame. The window keeps the state of capModerate
// forms and drops an unused one first, so an unmarked hidden form would
// lose its touched state and a waiting submit to newer forms (#1596
// review). The app here registers the field only while the form shows.
func TestHiddenFormStateSurvivesFullCache(t *testing.T) {
	hidden, frame, submits := false, 0, 0
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(w *Window) View {
		if !hidden {
			FormRegisterFieldByID(w, "f", FormFieldAdapterCfg{
				FieldID: "email", Value: "ann"})
		}
		content := []View{Form(FormCfg{
			ID: "f", Invisible: hidden,
			OnSubmit: func(FormSubmitEvent, EventCtx) { submits++ },
			Content:  []View{Input(InputCfg{ID: "email", Text: "ann"})},
		})}
		if hidden {
			// A new form in each frame, enough to fill the cache twice.
			frame++
			content = append(content, Form(FormCfg{ID: fmt.Sprintf("new%d", frame)}))
		}
		return Column(ContainerCfg{Content: content})
	})
	FormRequestSubmit(w, "f")
	w.TestRender(nil)

	hidden = true
	w.TestRender(nil)
	FormRequestSubmit(w, "f")
	for range 2 * capModerate {
		w.TestRender(nil)
	}
	if fs, ok := w.FormFieldState("f", "email"); !ok || !fs.Touched {
		t.Errorf("hidden form lost its field state: ok=%v %+v", ok, fs)
	}
	hidden = false
	w.TestRender(nil)
	if submits != 2 {
		t.Errorf("OnSubmit ran %d times, want 2: the waiting submit was lost",
			submits)
	}
}

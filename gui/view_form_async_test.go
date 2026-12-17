package gui

import (
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// Async validators and submit (#1257 review). An async result is reused
// while its field's value is unchanged; a submit that only waits for a
// running check goes ahead, or is rejected, when the check returns; a
// value change stops a running check and cancels a waiting submit.

type asyncApp struct{ Name string }

// asyncForm builds a form "f" with one field "name" and the given async
// validator, and counts OnSubmit calls.
func asyncForm(
	t *testing.T, value string, val FormAsyncValidator, submits *int,
) (*Window, *asyncApp) {
	t.Helper()
	app := &asyncApp{Name: value}
	w := NewTestWindow(t, WindowCfg{State: app})
	w.TestRender(func(w *Window) View {
		a := State[asyncApp](w)
		FormRegisterFieldByID(w, "f", FormFieldAdapterCfg{
			FieldID: "name", Value: a.Name,
			AsyncValidators: []FormAsyncValidator{val},
		})
		return Form(FormCfg{
			ID:       "f",
			OnSubmit: func(FormSubmitEvent, EventCtx) { *submits++ },
			Content:  []View{Input(InputCfg{ID: "name", Text: a.Name})},
		})
	})
	return w, app
}

// asyncSettle runs frames, with the queued commands that carry async
// results, until form "f" has nothing pending or a deadline passes.
func asyncSettle(t *testing.T, w *Window) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		w.flushCommands()
		w.TestRender(nil)
		if !w.FormSummary("f").Pending {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("async validation did not finish")
}

// gatedValidator blocks until release is closed, counts its runs and
// reports "taken" for the value "admin".
func gatedValidator(release <-chan struct{}, runs *atomic.Int32) FormAsyncValidator {
	return func(f FormFieldSnapshot, _ FormSnapshot, _ *GridAbortSignal) []FormIssue {
		runs.Add(1)
		<-release
		if f.Value == "admin" {
			return []FormIssue{{Msg: "taken: " + f.Value}}
		}
		return nil
	}
}

// Before, every submit restarted the check and the default refused a
// pending submit, so OnSubmit never ran.
func TestFormSubmitWithAsyncValidator(t *testing.T) {
	var runs atomic.Int32
	quick := func(FormFieldSnapshot, FormSnapshot, *GridAbortSignal) []FormIssue {
		runs.Add(1)
		return nil
	}
	submits := 0
	w, _ := asyncForm(t, "ann", quick, &submits)
	for i := 1; i <= 2; i++ {
		FormRequestSubmit(w, "f")
		w.TestRender(nil)
		asyncSettle(t, w)
		if submits != i {
			t.Fatalf("submit %d: OnSubmit ran %d times, want %d", i, submits, i)
		}
	}
	if n := runs.Load(); n != 1 {
		t.Errorf("async validator ran %d times for one value, want 1", n)
	}
}

func TestFormSubmitWaitsForRunningCheck(t *testing.T) {
	for _, tt := range []struct {
		value       string
		wantSubmits int
		wantIssues  int
	}{
		{"ann", 1, 0},
		{"admin", 0, 1},
	} {
		t.Run(tt.value, func(t *testing.T) {
			release := make(chan struct{})
			var runs atomic.Int32
			submits := 0
			w, _ := asyncForm(t, tt.value, gatedValidator(release, &runs), &submits)
			FormRequestSubmit(w, "f")
			w.TestRender(nil)
			w.TestRender(nil)
			if submits != 0 || !formRuntimeRead(w, "f").submitWaiting {
				t.Fatalf("while the check runs: OnSubmit=%d waiting=%v; "+
					"want 0, true", submits, formRuntimeRead(w, "f").submitWaiting)
			}
			close(release)
			asyncSettle(t, w)
			w.TestRender(nil)
			issues := w.FormFieldErrors("f", "name")
			if submits != tt.wantSubmits || len(issues) != tt.wantIssues ||
				formRuntimeRead(w, "f").submitWaiting {
				t.Fatalf("after the check: OnSubmit=%d issues=%v waiting=%v; "+
					"want %d, %d issues, false", submits, issues,
					formRuntimeRead(w, "f").submitWaiting,
					tt.wantSubmits, tt.wantIssues)
			}
		})
	}
}

// A value change while a check runs stops it, so its result for the
// old value never lands. A submit waiting for that check starts over:
// it checks the new value, then goes ahead.
//
// Two things keep the old result out, and the test checks each one
// directly instead of waiting for a goroutine: the old check's signal
// is aborted, so its goroutine drops the result instead of queuing it;
// and a result that was queued anyway carries the old run's
// controller, so formApplyAsyncResult ignores it.
func TestFormValueChangeStopsRunningCheck(t *testing.T) {
	// One gate per value: the new value's check can return while the
	// old one is still held.
	gates := map[string]chan struct{}{
		"admin":  make(chan struct{}),
		"xadmin": make(chan struct{}),
	}
	t.Cleanup(func() { close(gates["admin"]) })
	oldSignal := make(chan *GridAbortSignal, 1)
	val := func(f FormFieldSnapshot, _ FormSnapshot, signal *GridAbortSignal) []FormIssue {
		if f.Value == "admin" {
			oldSignal <- signal
		}
		<-gates[f.Value]
		if f.Value == "admin" {
			return []FormIssue{{Msg: "taken: admin"}}
		}
		return nil
	}
	submits := 0
	w, app := asyncForm(t, "admin", val, &submits)
	FormRequestSubmit(w, "f")
	w.TestRender(nil)
	var signal *GridAbortSignal
	select {
	case signal = <-oldSignal:
	case <-time.After(2 * time.Second):
		t.Fatal("the old check never started")
	}
	firstRun := formRuntimeRead(w, "f").fields["name"].activeAbort

	app.Name = "xadmin"
	w.TestRender(nil)
	field := formRuntimeRead(w, "f").fields["name"]
	if field.activeAbort == firstRun || field.asyncFor != "xadmin" ||
		!formRuntimeRead(w, "f").submitWaiting {
		t.Fatalf("after the change: check for %q (new run: %v), "+
			"waiting=%v; want a new check of %q and a waiting submit",
			field.asyncFor, field.activeAbort != firstRun,
			formRuntimeRead(w, "f").submitWaiting, "xadmin")
	}
	if !signal.IsAborted() {
		t.Fatal("the old check's signal is not aborted; its goroutine " +
			"would queue a result for the old value")
	}
	// The new value's check passes: the submit goes ahead.
	close(gates["xadmin"])
	asyncSettle(t, w)
	w.TestRender(nil)
	if submits != 1 {
		t.Fatalf("after the new check: OnSubmit=%d, want 1", submits)
	}
	// The old check's result, had it been queued, arrives now. It must
	// not reach the field.
	formApplyAsyncResult(w, "f", "name", firstRun,
		[]FormIssue{{Msg: "taken: admin"}})
	w.TestRender(nil)
	fs, _ := w.FormFieldState("f", "name")
	if len(fs.Errors) != 0 || submits != 1 {
		t.Fatalf("value=%q errors=%v OnSubmit=%d; the old check's result "+
			"landed, want no errors and still one submit",
			fs.Value, fs.Errors, submits)
	}
}

// Clicking a submit button moves focus out of the field in the same
// event, and the field commits its text one pass later (NumericInput
// clamps -5 to 0). The submit waits for that commit, so OnSubmit gets
// the committed value, with or without an async validator.
func TestFormSubmitAfterBlurCommit(t *testing.T) {
	quick := func(FormFieldSnapshot, FormSnapshot, *GridAbortSignal) []FormIssue {
		return nil
	}
	for _, withAsync := range []bool{false, true} {
		name := "sync only"
		if withAsync {
			name = "with async validator"
		}
		t.Run(name, func(t *testing.T) {
			type st struct{ Age string }
			var submitted []string
			w := NewTestWindow(t, WindowCfg{State: &st{}})
			w.TestRender(func(w *Window) View {
				a := State[st](w)
				cfg := FormFieldAdapterCfg{FieldID: "age", Value: a.Age}
				if withAsync {
					cfg.AsyncValidators = []FormAsyncValidator{quick}
				}
				FormRegisterFieldByID(w, "f", cfg)
				return Form(FormCfg{
					ID: "f",
					OnSubmit: func(e FormSubmitEvent, _ EventCtx) {
						submitted = append(submitted, e.Values["age"])
					},
					Content: []View{
						NumericInput(NumericInputCfg{
							ID: "age", Text: a.Age, Min: Some(0.0),
							OnTextChanged: func(s string, ctx EventCtx) {
								State[st](ctx.Window).Age = s
							},
							OnValueCommit: func(_ Opt[float64], s string, ctx EventCtx) {
								State[st](ctx.Window).Age = s
							},
						}),
						Button(ButtonCfg{
							ID:      "go",
							Content: []View{Text(TextCfg{Text: "Go"})},
							OnClick: func(ctx EventCtx) {
								FormRequestSubmit(ctx.Window, "f")
								ctx.Consume()
							},
						}),
					},
				})
			})
			age := ScopeID(formLayoutID("f"), "age")
			if err := w.TestType(age, "-5"); err != nil {
				t.Fatal(err)
			}
			if err := w.TestClick(ScopeID(formLayoutID("f"), "go")); err != nil {
				t.Fatal(err)
			}
			asyncSettle(t, w)
			w.TestRender(nil)
			if len(submitted) != 1 || submitted[0] != "0" {
				t.Fatalf("OnSubmit got %v, want one submit of the committed %q",
					submitted, "0")
			}
		})
	}
}

// While a submit waits for async validators, every frame asks whether
// it can be decided. That question must not allocate, even when a field
// has issues (a warning here) whose summary would build a map.
func TestFormWaitingSubmitDoesNotAllocate(t *testing.T) {
	w := newTestWindow()
	state := formRuntime(w, "f")
	formApplyCfg(w, "f", FormCfg{ID: "f"})
	field := &formFieldRuntime{
		pending:    true,
		syncErrors: []FormIssue{{Msg: "advice", Kind: FormIssueWarning}},
	}
	state.fields["name"] = field
	state.submitWaiting = true
	allocs := testing.AllocsPerRun(100, func() {
		if formFinishSubmit(w, "f", state, nil, soundCues{}) {
			t.Fatal("a pending field must keep the submit waiting")
		}
	})
	if allocs != 0 {
		t.Fatalf("a waiting submit allocated %.0f times per frame, want 0", allocs)
	}
}

// Validating a field again with an unchanged value reuses the async
// result; a new value asks again.
func TestFormAsyncResultReusedForSameValue(t *testing.T) {
	var runs atomic.Int32
	quick := func(FormFieldSnapshot, FormSnapshot, *GridAbortSignal) []FormIssue {
		runs.Add(1)
		return nil
	}
	w := newTestWindow()
	cfg := FormFieldAdapterCfg{
		FieldID: "name", Value: "ann",
		AsyncValidators: []FormAsyncValidator{quick},
	}
	waitRuns := func(n int32) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for runs.Load() < n && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		// A further, unwanted run would show by now.
		time.Sleep(20 * time.Millisecond)
	}

	FormRegisterFieldByID(w, "f", cfg)
	formOnFieldEventByID(w, "f", cfg, FormTriggerBlur)
	// Let the first check run before anything can stop it.
	waitRuns(1)
	formOnFieldEventByID(w, "f", cfg, FormTriggerSubmit)
	waitRuns(1)
	if n := runs.Load(); n != 1 {
		t.Fatalf("submit with an unchanged value: %d runs, want 1", n)
	}
	cfg.Value = "bob"
	formOnFieldEventByID(w, "f", cfg, FormTriggerBlur)
	waitRuns(2)
	if n := runs.Load(); n != 2 {
		t.Fatalf("after a new value: %d runs, want 2", n)
	}
}

// A field can be dropped and registered again while its check runs: the
// form's state is evicted, or the view skips the field for one frame.
// The new field starts a run of its own. The result of the run from
// before the drop must not count as the result of the new one (#1597):
// the new value would pass as checked, and a waiting submit would send
// it.
func TestFormLateResultAfterStateDropped(t *testing.T) {
	const formID, fieldID = "f", "name"

	// queued waits until the old run's result is in the command queue.
	queued := func(t *testing.T, w *Window) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for w.pendingCommandCount() == 0 {
			if time.Now().After(deadline) {
				t.Fatal("the check queued no result")
			}
			time.Sleep(time.Millisecond)
		}
	}

	for _, tt := range []struct {
		name string
		// queuedFirst has the old result in the queue before the drop.
		// formCleanupStale aborts a run that is still going, and that
		// run then queues nothing.
		queuedFirst bool
		drop        func(w *Window)
	}{
		{"form evicted", false, func(w *Window) {
			for i := range capModerate {
				formRuntime(w, "other"+strconv.Itoa(i))
			}
		}},
		{"field missing for one frame", true, func(w *Window) {
			// The first call ends the frame that registered the field,
			// the second one a frame that did not.
			formCleanupStale(w, formID)
			formCleanupStale(w, formID)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// "ann" is free, "admin" is taken. One gate per value, so
			// the old check can return while the new one is held.
			gates := map[string]chan struct{}{
				"ann":   make(chan struct{}),
				"admin": make(chan struct{}),
			}
			started := make(chan struct{}, 2)
			val := func(f FormFieldSnapshot, _ FormSnapshot, _ *GridAbortSignal) []FormIssue {
				started <- struct{}{}
				<-gates[f.Value]
				if f.Value == "admin" {
					return []FormIssue{{Msg: "taken"}}
				}
				return nil
			}
			w := newTestWindow()
			submits := 0
			pass := func() {
				formProcessRequests(w, formID,
					func(FormSubmitEvent, EventCtx) { submits++ }, nil, soundCues{})
			}
			submit := func(value string) {
				t.Helper()
				formApplyCfg(w, formID, FormCfg{ID: formID})
				FormRegisterFieldByID(w, formID, FormFieldAdapterCfg{
					FieldID: fieldID, Value: value,
					AsyncValidators: []FormAsyncValidator{val},
				})
				FormRequestSubmit(w, formID)
				pass()
				select {
				case <-started:
				case <-time.After(2 * time.Second):
					t.Fatalf("the check of %q never started", value)
				}
			}

			submit("ann")
			if tt.queuedFirst {
				close(gates["ann"])
				queued(t, w)
			}
			tt.drop(w)
			if _, ok := w.FormFieldState(formID, fieldID); ok {
				t.Fatal("the field was not dropped; the test checks nothing")
			}
			submit("admin")
			if !tt.queuedFirst {
				close(gates["ann"])
				queued(t, w)
			}

			w.flushCommands()
			pass()
			fs, _ := w.FormFieldState(formID, fieldID)
			if !fs.Pending || len(fs.Errors) != 0 || submits != 0 {
				t.Errorf("the old result landed on the new field: "+
					"pending=%v errors=%v OnSubmit=%d; want true, none, 0",
					fs.Pending, fs.Errors, submits)
			}

			// The new field's own result still lands, and rejects.
			close(gates["admin"])
			queued(t, w)
			w.flushCommands()
			pass()
			fs, _ = w.FormFieldState(formID, fieldID)
			if fs.Pending || len(fs.Errors) != 1 || submits != 0 {
				t.Errorf("after the new check: pending=%v errors=%v "+
					"OnSubmit=%d; want false, one error, 0",
					fs.Pending, fs.Errors, submits)
			}
		})
	}
}

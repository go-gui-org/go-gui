package gui

import "time"

// FrameTimings holds per-frame pipeline stage durations.
// exportaudit:keep — collides with the window's frameTimings state field
type FrameTimings struct {
	ViewGen       time.Duration
	LayoutArrange time.Duration
	RenderBuild   time.Duration
}

// QueueCommand adds a command to the window's atomic command queue.
// Commands execute on the main thread during the next frame update.
// Preferred way to update UI state from other threads.
func (w *Window) QueueCommand(cb func(*Window)) {
	if cb == nil {
		return
	}
	w.queueCommand(queuedCommand{
		kind:     queuedCommandWindowFn,
		windowFn: cb,
	})
	w.wakeMain()
}

// QueueValueCommand queues a value callback for execution on the main thread.
func (w *Window) queueValueCommand(cb func(float32, *Window), value float32) {
	if cb == nil {
		return
	}
	w.queueCommand(queuedCommand{
		kind:    queuedCommandValueFn,
		valueFn: cb,
		value:   value,
	})
	w.wakeMain()
}

// QueueAnimateCommand queues an Animate callback for execution on the main thread.
func (w *Window) queueAnimateCommand(cb func(*Animate, *Window), a *Animate) {
	if cb == nil {
		return
	}
	w.queueCommand(queuedCommand{
		kind:      queuedCommandAnimateFn,
		animateFn: cb,
		animate:   a,
	})
	w.wakeMain()
}

func (w *Window) queueCommand(cmd queuedCommand) {
	w.commandsMu.Lock()
	w.reclaimCommandScratch()
	w.commands = append(w.commands, cmd)
	w.commandsMu.Unlock()
}

func (w *Window) queueCommandsBatch(cmds []queuedCommand) {
	if len(cmds) == 0 {
		return
	}
	w.commandsMu.Lock()
	w.reclaimCommandScratch()
	w.commands = append(w.commands, cmds...)
	w.commandsMu.Unlock()
}

// pendingCommandCount reports the number of queued commands.
// It is a test seam: async tests wait for a queued completion
// through it instead of reaching into the queue fields, so the
// lock discipline stays with the queue implementation.
func (w *Window) pendingCommandCount() int {
	w.commandsMu.Lock()
	defer w.commandsMu.Unlock()
	return len(w.commands)
}

// reclaimCommandScratch reclaims the scratch buffer when the main
// command slice is nil. Caller must hold commandsMu.
func (w *Window) reclaimCommandScratch() {
	if w.commands == nil && cap(w.commandScratch) > 0 {
		w.commands = w.commandScratch[:0]
		w.commandScratch = nil
	}
}

// flushCommands executes all pending commands and reports whether any
// ran. Called by the main loop at frame start, and by the Test* helpers'
// settle, which needs the report: a command such as SetFocus changes
// what the frame shows without setting a refresh flag.
func (w *Window) flushCommands() bool {
	w.commandsMu.Lock()
	if len(w.commands) == 0 {
		w.commandsMu.Unlock()
		return false
	}
	// Swap to avoid holding lock during execution. toRun's backing
	// array must NOT be recycled into commandScratch yet: writers
	// reclaim the scratch buffer (reclaimCommandScratch) and would
	// append into the array while the loop below still reads it.
	toRun := w.commands
	w.commands = w.commandScratch[:0]
	w.commandScratch = nil
	w.commandsMu.Unlock()

	for i := range toRun {
		cmd := toRun[i]
		switch cmd.kind {
		case queuedCommandWindowFn:
			if cmd.windowFn != nil {
				cmd.windowFn(w)
			}
		case queuedCommandValueFn:
			if cmd.valueFn != nil {
				cmd.valueFn(cmd.value, w)
			}
		case queuedCommandAnimateFn:
			if cmd.animateFn != nil {
				cmd.animateFn(cmd.animate, w)
			}
		}
	}

	// Iteration done — toRun's backing is safe to hand out for
	// reuse now (unless a nested flush already installed one).
	w.commandsMu.Lock()
	if w.commandScratch == nil {
		w.commandScratch = toRun[:0]
	}
	w.commandsMu.Unlock()
	return true
}

// markLayoutRefresh requests a full layout rebuild next frame and records
// why (refresh_reason.go). Overrides any pending render-only refresh: the
// full pass clears the render bits with the rest.
//
// Setting the flag is not the whole request: a public entry point must also
// call wakeMain, because backends block indefinitely when FrameFn reports
// nothing to draw and a flag alone is only read the next time something else
// wakes the loop. Frame-thread sites (svg, command queue, testing hooks)
// correctly do not wake — the loop is already running.
func (w *Window) markLayoutRefresh(r refreshReason) {
	w.refresh.Or(uint32(r & refreshLayoutMask))
}

// markRenderOnlyRefresh requests a renderer-only rebuild from the
// existing layout tree and records why. A pending full layout refresh
// wins: the bit stays set and the full pass clears it.
func (w *Window) markRenderOnlyRefresh(r refreshReason) {
	w.refresh.Or(uint32(r & refreshRenderMask))
}

// InvalidateLayout marks the window's layout as stale, so the next frame
// rebuilds it. It does no work itself — [Window.Update] is what rebuilds.
//
// Safe to call from any goroutine: it wakes the backend's idle loop, so a
// refresh requested off the frame thread is painted promptly rather than
// whenever the next input event happens to arrive. Callers mutating window
// state alongside it still need the window lock; this only schedules the
// frame.
func (w *Window) InvalidateLayout() {
	w.markLayoutRefresh(refreshInvalidate)
	w.wakeMain()
}

// InvalidateRender marks the window's renderers as stale without invalidating
// the layout tree: the next frame rebuilds the render commands from the
// arranged tree it already has. A pending [Window.InvalidateLayout] wins.
//
// Safe to call from OnHover/OnMouseLeave callbacks, and from any goroutine —
// like InvalidateLayout it wakes the backend's idle loop.
func (w *Window) InvalidateRender() {
	w.markRenderOnlyRefresh(refreshRender)
	w.wakeMain()
}

// UpdateWindow marks the window as needing a full layout update.
//
// Deprecated: use [Window.InvalidateLayout]. The old name promised synchronous
// work this never did — it only sets a flag for the next frame.
//
// exportaudit:keep — deprecated forwarder; siblings migrate on their own schedule
func (w *Window) UpdateWindow() { w.InvalidateLayout() }

// RequestRedraw marks the window for a render-only refresh.
//
// Deprecated: use [Window.InvalidateRender], which names what went stale.
//
// exportaudit:keep — deprecated forwarder; siblings migrate on their own schedule
func (w *Window) RequestRedraw() { w.InvalidateRender() }

// SetView sets the view generator and triggers a full refresh.
func (w *Window) SetView(gen func(*Window) View) {
	w.lockForAPI("SetView")
	defer w.mu.Unlock()
	w.viewState.registry.Clear()
	// A new view has no shape the held press could still belong to.
	w.viewState.pressTargetID = ""
	w.viewState.keyPressTargetID = ""
	w.wheelLatchClear()
	w.viewGenerator = gen
	w.markLayoutRefresh(refreshView)
	// Under w.mu, which is deliberate: a wake only posts to the platform's
	// event queue and takes no window lock, so it cannot re-enter.
	w.wakeMain()
}

// UpdateView sets the view generator and triggers a full refresh.
//
// Deprecated: use [Window.SetView], which pairs with [Window.SetTheme] and
// reads correctly at the dominant OnInit call site.
//
// exportaudit:keep — deprecated forwarder; siblings migrate on their own schedule
func (w *Window) UpdateView(gen func(*Window) View) { w.SetView(gen) }

// FrameFn is called by the backend each frame. It flushes
// queued commands and rebuilds layout/renderers as needed.
// Returns true when the renderers changed — rebuilt, or patched in
// place by the caret blink — and the backend should call renderFrame.
func (w *Window) FrameFn() bool {
	w.frameCount++
	// The backend presented the previous frame before calling again, and
	// its present waits for the display (#1018). Pulse the animation loop
	// now, so it ticks once for each frame the display shows.
	if w.presentedLast {
		w.presentedLast = false
		w.pulseAnimationFrame()
	}
	// Before anything reads theme state this frame: make this window's
	// theme the installed one. Also covers the backend's clear-color
	// read, which happens right after FrameFn on the same thread.
	w.installTheme()
	// Before the queued commands: a background apply still in the queue
	// then finds nothing left to write (#1388).
	w.stepScrollSmoothSync()
	w.flushCommands()
	// An occluded window (issue #943) runs its commands so app callbacks
	// keep their timing, but builds and presents nothing. The refresh
	// flags stay set; show marks a full refresh anyway.
	if w.occluded.Load() {
		return false
	}
	var rebuilt bool
	// Two passes, not one: Update ends by running the callbacks the
	// frame pass deferred (window_deferred.go). A blur commit that
	// writes state or moves focus changes what the frame must show,
	// and neither marks a refresh flag, so the flush's own report is
	// what re-arms the loop — the pass re-runs whenever any callback
	// ran. A callback-driven re-run is a full Update, never a
	// render-only pass: the callback may have changed state the layout
	// tree encodes. ran doubles as the re-run's trigger: it holds the
	// previous pass's flush report until the pass overwrites it.
	// Bounded at two — a view that dirties itself every pass is a bug
	// the frame loop must not amplify into a spin; the next FrameFn
	// picks it up anyway.
	ran := false
	for pass := 0; pass < 2 &&
		(ran || w.refreshPending()); pass++ {
		if w.layoutPending() || ran {
			if ran {
				w.markLayoutRefresh(refreshDeferred)
			}
			ran = w.Update()
		} else {
			ran = w.updateRenderOnly()
		}
		rebuilt = true
	}
	// A blink tick can patch the caret renderer in place (issue
	// #404); the list changed without a rebuild, but the backend
	// must still present. A pass that ran subsumes the patch.
	rebuilt = rebuilt || w.renderersDirty
	w.renderersDirty = false
	w.initA11y()
	w.syncA11y()
	w.presentedLast = rebuilt
	return rebuilt
}

// PumpFrame runs one frame from a *nested* platform runloop — a modal
// dialog, menu tracking, live resize — where the backend's own event loop
// is blocked and would otherwise deliver no frames at all. Same work as
// FrameFn (flush queued commands, rebuild layout/renderers) and the same
// return value: true when the backend should follow with renderFrame.
//
// Two guards make it safe to call from that re-entrant position:
//
//   - w.pumping rejects a pump nested inside another pump.
//   - The TryLock probe rejects the frame when some caller further up the
//     stack already owns w.mu — e.g. an event handler that opened the
//     modal dialog from inside Update. Blocking there would deadlock the
//     main thread, and skipping costs nothing: the next timer tick retries.
//
// Main-thread only, like FrameFn.
func (w *Window) PumpFrame() bool {
	if w.pumping {
		return false
	}
	// Probe only — the lock is released immediately. On the main thread the
	// sole possible holder is our own call stack, so a successful TryLock
	// means FrameFn's own w.mu.Lock cannot deadlock.
	if !w.mu.TryLock() {
		return false
	}
	w.mu.Unlock()

	w.pumping = true
	defer func() { w.pumping = false }()
	return w.FrameFn()
}

// Update performs a full layout rebuild and re-renders, then runs the
// app callbacks the pass deferred. It reports whether any deferred
// callback ran.
//
// The split is load-bearing, not cosmetic: updateLocked holds w.mu
// across layoutArrange and buildRenderers, and both reach app code.
// Running that code inside the lock deadlocks the main thread the
// moment it calls back into the window (issue #394), so library code
// raises it with deferCallback and it runs here, with nothing held.
// See window_deferred.go.
//
// The bool matters because those callbacks run after the renderers were
// built: a callback that writes state or moves focus is absent from
// this pass's output, so the caller must re-run (FrameFn re-checks
// after each pass) or the frame stays stale until the next event.
func (w *Window) Update() bool {
	w.updateLocked()
	return w.flushDeferredCallbacks()
}

func (w *Window) updateLocked() {
	// Repeated from FrameFn because tests drive Update directly.
	// Idempotent: a no-op when this window's theme is already installed.
	w.installTheme()
	w.mu.Lock()
	w.inFramePass.Store(true)
	defer w.inFramePass.Store(false)
	w.noteRefresh(w.takeLayoutRefresh(), true)
	// Every full layout rebuild may have changed a11y-visible state
	// (labels, geometry, roles, live values). Mark the tree dirty so
	// syncA11y pushes once the throttle allows (issue #407).
	w.a11y.dirty = true

	if w.viewGenerator == nil {
		w.mu.Unlock()
		return
	}

	if inspectorSupported && w.inspectorEnabled {
		if w.inspectorPropsCache == nil {
			w.inspectorPropsCache = make(map[string]inspectorNodeProps)
		} else {
			clear(w.inspectorPropsCache)
		}
		selected := inspectorSelectedPath(w)
		w.inspectorTreeCache = inspectorBuildTreeNodes(
			w, &w.layout, selected, w.inspectorPropsCache)
	}

	if len(w.layout.Children) > 0 {
		w.scratch.layerLayouts.put(w.layout.Children)
	}

	t := w.Config.Timings
	var t0, t1, t2 time.Time
	if t {
		t0 = time.Now()
	}

	w.scratch.resetViewPools()
	w.viewPass++
	// Auto-ID counters restart with each frame so one widget gets one
	// leaf every frame. Overlays generated later in arrange continue
	// the same counters; see resetAutoIDs.
	w.resetAutoIDs()

	// Release w.mu during View generation so the animation goroutine
	// (which holds w.animMu, not w.mu) can tick. View functions
	// access scratch pools (frame-scoped, single-goroutine), atomic
	// inputCursorOn, and animations (guarded by w.animMu).
	w.mu.Unlock()
	view := w.generateRootView()
	rootLayout := generateViewLayout(view, w)
	w.mu.Lock()
	defer w.mu.Unlock()

	// The root layout has no parent to Fill against, so a FillFill
	// root would otherwise collapse to content size. Pin each Fill
	// axis to the window dimension via min=max so the intuitive
	// spelling (Sizing: FillFill, no Width/Height) fills the window
	// and tracks resize automatically. Constraining min=max (rather
	// than seeding Width/Height) is robust to the fit pass, which
	// accumulates on the main axis, and the subsequent fill pass still
	// distributes the remaining space to any Fill children.
	ensureLayoutShape(&rootLayout)
	if rootLayout.Shape.Sizing.Width == SizingFill {
		rootLayout.Shape.MinWidth = float32(w.windowWidth)
		rootLayout.Shape.MaxWidth = float32(w.windowWidth)
	}
	if rootLayout.Shape.Sizing.Height == SizingFill {
		// The height above the soft keyboard, not the window height:
		// a field or button at the bottom of a FillFill view stays
		// visible while the keyboard is up (issue #1109).
		h := w.layoutRect().Height
		rootLayout.Shape.MinHeight = h
		rootLayout.Shape.MaxHeight = h
	}

	if t {
		t1 = time.Now()
	}

	layers := layoutArrange(&rootLayout, w)
	if t {
		t2 = time.Now()
	}

	w.layout = composeLayout(layers, w)
	sweepTextBlocks(w)
	// Repair focus before anything reads it: a widget disabled or
	// removed since the last frame cannot keep holding it. Runs under
	// w.mu, ahead of the debug audit and renderer build, so neither
	// sees the dead ID.
	//
	// The reveal pass (issue #1109) saw the focus as it was before the
	// repair. A repaired focus was never laid out as focused, so it is
	// recorded as unseen and the next frame reveals it.
	revealFocusID := w.FocusID()
	w.fixupFocusLocked()
	// Repair held pointer state against the same tree: a press on a
	// widget that just lost eligibility, a popup with no field, a
	// drag under a new modal (#691).
	w.fixupInteractionLocked()
	w.endRevealFrame(revealFocusID)
	// Dev-mode identity checks. One atomic load when the gate is off.
	w.debugAudit(&w.layout)
	w.buildRenderers(w.Config.BgColor, w.windowRect())
	if t {
		t3 := time.Now()
		w.frameTimings = FrameTimings{
			ViewGen:       t1.Sub(t0),
			LayoutArrange: t2.Sub(t1),
			RenderBuild:   t3.Sub(t2),
		}
	}
}

// generateRootView runs the window's view function inside a generation
// depth bracket. The root view function is generation too, so a resolve
// made in its body is correctly timed and must not be reported as a
// depth-zero call. generateViewLayout already defers its own decrement
// so a panic in a child cannot leak genDepth; this call site has to do
// the same, or a panic here leaves genDepth at 1 forever (issue #689).
func (w *Window) generateRootView() View {
	// A view function that panicked inside a container skipped the
	// restores in appendChildViews. The root view function runs before
	// generateViewLayout's own reset, and it can call w.EffID and
	// w.TextDir, so clear both scopes here first (#1515).
	w.viewState.idScope = ""
	w.viewState.textDir = TextDirAuto
	w.viewState.genDepth++
	defer func() { w.viewState.genDepth-- }()
	return w.viewGenerator(w)
}

// updateRenderOnly rebuilds renderers from the existing layout, then
// runs whatever the render pass deferred. Reports whether any deferred
// callback ran — same contract as Update. buildRenderers reaches app
// code the same way the full pass does (syncIMEEditContext, the caret
// rect report), so it needs the same treatment — see Update.
func (w *Window) updateRenderOnly() bool {
	w.renderOnlyLocked()
	return w.flushDeferredCallbacks()
}

func (w *Window) renderOnlyLocked() {
	w.mu.Lock()
	w.inFramePass.Store(true)
	defer w.inFramePass.Store(false)
	defer w.mu.Unlock()
	w.noteRefresh(w.takeRenderRefresh(), false)
	w.renderOnlyPass = true
	defer func() { w.renderOnlyPass = false }()
	// A TransformFn may have moved a host: re-place the floats from the
	// refreshed matrices before drawing, so they track it with no layout.
	layoutReattachFloats(w)
	w.buildRenderers(w.Config.BgColor, w.windowRect())
}

// composeLayout wraps layer layouts into a single root.
func composeLayout(layers []Layout, w *Window) Layout {
	// The root clip is required, not cosmetic. Pointer dispatch skips any
	// subtree whose shapeClip does not contain the pointer, so a root with an
	// empty clip would receive no mouse events at all.
	windowClip := w.windowRect()
	return Layout{
		Shape: w.allocShape(Shape{
			Width:     float32(w.windowWidth),
			Height:    float32(w.windowHeight),
			shapeClip: windowClip,
		}),
		Children: layers,
	}
}

// buildRenderers resets and rebuilds the render command list.
func (w *Window) buildRenderers(bgColor Color, clip drawClip) {
	w.renderers = w.renderers[:0]
	w.renderPass++
	// The caret's renderer index is only valid within the list just
	// built; the blink toggle re-records on every rebuild (issue #404).
	w.caretCmd = caretCmdState{}
	w.scratch.resetRenderPools()
	// The arranged tree is the only place that says whether the
	// focused widget is editable, so the platform input method is
	// switched here rather than at focus time (gui/ime_context.go).
	// The caret-blink animation is gated on the same tree — an ID
	// alone cannot say whether a widget draws a caret (issue #403).
	// One walk serves both gates.
	w.syncIMECaretState()
	w.shaderAnimateDrawn = false
	renderLayout(&w.layout, bgColor, clip, w)
	w.syncShaderAnimation()
	w.syncPixelSurfaces()
	if inspectorSupported && w.inspectorEnabled {
		inspectorInjectWireframe(w)
	}
}

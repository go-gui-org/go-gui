package gui

// eventHandlers holds optional event callback fields.
type eventHandlers struct {
	// One rule for all of these: the callback must call ctx.Consume()
	// to stop propagation. Until v0.55.0 the five below were
	// "consume-class" and dispatch marked their events handled before
	// the callback ran; that split is gone.
	OnChar      func(EventCtx)
	OnClick     func(EventCtx)
	OnMouseUp   func(EventCtx)
	OnMouseDown func(EventCtx)
	OnGesture   func(EventCtx)
	OnFileDrop  func(EventCtx)

	OnKeyDown     func(EventCtx)
	OnKeyUp       func(EventCtx)
	OnMouseMove   func(EventCtx)
	OnMouseScroll func(EventCtx)
	OnHover       func(EventCtx)
	OnMouseLeave  func(EventCtx)
	onIMECommit   func(string, EventCtx)

	// No originating event — ctx.Event is nil in these.
	onScroll    func(EventCtx)
	AmendLayout func(EventCtx)

	OnDraw func(*DrawContext)
	// versionFn is DrawCanvasCfg.VersionFn (here, not on Shape, to keep Shape small).
	versionFn func() uint64
	// scrollLinkX is ContainerCfg.ScrollLinkX: the key of the scroll
	// container whose X offset this one follows (scroll_link.go). Here,
	// not on Shape, to keep Shape small.
	scrollLinkX string
	// scrollExtentX and scrollExtentMin are the ContainerCfg fields of
	// the same name (scroll_window.go). Here, not on Shape, to keep
	// Shape small.
	scrollExtentX, scrollExtentMin float32
	// fitWidth is ContainerCfg.FitWidth (fitWidthHint). Here, not on
	// Shape, to keep Shape small.
	fitWidth float32
	// fitOverMin is ContainerCfg.fitOverMin.
	fitOverMin bool
	// scrollWindow is ContainerCfg.scrollWindow.
	scrollWindow bool
	// inkScrollX is ContainerCfg.inkScrollX: the container scrolls
	// sideways only to reach ink painted past the right edge of a text
	// box, so its X offset is never mirrored (scrollMirrorsX).
	inkScrollX bool

	// Click filters — set by widget factories to avoid the per-frame
	// closure allocation a wrapper callback would cost.
	clickButton  clickFilter // limits which mouse button fires OnClick
	clickOnSpace bool        // fire OnClick on spacebar via OnChar dispatch
	clickOnEnter bool        // fire OnClick on Enter key via OnKeyDown dispatch

	// noPressFocus keeps a focusable shape in the Tab order while a press
	// does not focus it, so the keyboard can reach a control that must not
	// take the caret on a click. Set by the Markdown copy buttons (#1655).
	// Here, not on Shape, to keep Shape small.
	noPressFocus bool

	amendOnRender bool       // ContainerCfg.amendOnRender
	hoverStatic   bool       // ContainerCfg.hoverStatic
	hover         HoverStyle // ContainerCfg.Hover, painted before OnHover
	pointerAmend  bool       // ContainerCfg.pointerAmend

	// sizer sizes and places the children after the sizing passes. Set
	// by setLayoutSizer; see layoutSizer.
	sizer layoutSizer

	// acceptsTextInput is ContainerCfg.AcceptsTextInput: the shape is
	// an editable text area with no TextChunk, so the IME gate
	// (shapeIsIMEEditTarget) cannot see that from TC. It lives here,
	// not on Shape, to keep Shape small; a container that takes text
	// has an OnChar anyway, so its events are already allocated.
	acceptsTextInput bool

	// soundCue is the cue dispatch emits when this shape's OnClick
	// fires. Resolved at generation time from the theme and the
	// widget's Cfg, and stored here rather than in a closure for the
	// same reason as the flags above (issue #446). SoundNone = silent.
	soundCue SoundCue

	// scrollbar is the settings of the stock scrollbar this shape is the
	// bar or thumb of, or of the hook scrollbar this shape is the bar of
	// (read by scrollbarIdle), nil otherwise. The stock handlers are shared
	// funcs that read it here rather than closures each holding a copy,
	// which cost four allocations per bar per frame. It points into the
	// scrollbarView, which lives as long as the layout built from it.
	scrollbar *ScrollbarCfg

	// rowClick is the click target of a list-like row (Listbox, Tree,
	// listCore), nil otherwise. The rows share the OnClick func
	// rowOnClick, which reads it here, for the same reason as
	// scrollbar: a closure per row cost one allocation per visible row
	// per frame. See row_click.go.
	rowClick *rowClick
}

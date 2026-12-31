package gui

// WindowDecoration selects the native window frame drawn around a window.
// Set it once through WindowCfg.Decorations; the frame style is fixed at
// creation and cannot change afterwards.
type WindowDecoration uint8

// WindowDecoration constants. The zero value keeps the platform's
// standard frame, so an unset field never changes today's behavior.
const (
	// DecorationDefault keeps the standard title bar and border.
	DecorationDefault WindowDecoration = iota
	// DecorationHiddenTitlebar lets the content run the full height of
	// the window, so the app draws its own header where the title bar
	// was. On macOS the window controls stay and float over the
	// content. On Windows, X11 and Wayland the OS controls cannot stay,
	// so the app draws them with WindowControls. Nothing moves the
	// window from the OS side either — the caption is gone on Windows
	// and the whole frame on X11 and Wayland — so the app's header must
	// set OnMouseDown to TitlebarPress. Window.TitlebarArea tells the app how tall
	// the strip is and where the controls are.
	// WindowCfg.TitlebarHeight sets that height.
	// Web, iOS and Android have no title bar and ignore it.
	DecorationHiddenTitlebar
	// DecorationNone removes the frame entirely: no title bar, no
	// border, no window controls. The window then has nothing the user
	// can grab, so pair it with TitlebarPress (and, on Windows and
	// X11, Window.StartWindowResize) to keep it movable.
	DecorationNone
)

// WindowEdge names the edge or corner a client-driven resize pulls.
// Values match the _NET_WM_MOVERESIZE direction codes so the X11
// backend can pass them straight through.
type WindowEdge uint8

// WindowEdge constants, ordered clockwise from the top-left corner.
const (
	EdgeTopLeft WindowEdge = iota
	EdgeTop
	EdgeTopRight
	EdgeRight
	EdgeBottomRight
	EdgeBottom
	EdgeBottomLeft
	EdgeLeft
)

// StartWindowDrag hands the window over to the OS window-move loop,
// which then owns the pointer until the user releases the button.
// For the shape that acts as a title bar, use TitlebarPress, which also
// maximizes on a double-click. Call StartWindowDrag from an OnMouseDown
// handler for a drag that must never maximize, such as on an overlay.
//
// No-op when no native platform is set (tests) or on backends without
// a window manager (web, iOS, Android).
func (w *Window) StartWindowDrag() {
	if w.nativePlatform != nil {
		w.nativePlatform.StartWindowDrag()
	}
}

// titlebarPress is the last press TitlebarPress took as the start of a
// double-click. A zero seq means there is none.
type titlebarPress struct {
	seq  uint64 // Event.PressSeq of that press
	x, y int    // Window.Position at that press
}

// TitlebarPress is the OnMouseDown handler for the shape that stands in for
// the title bar of a DecorationHiddenTitlebar or DecorationNone window. A left
// press starts a window move, as StartWindowDrag does. The second press of a
// double-click maximizes or restores the window in its place, unless the
// window is FixedSize or fullscreen. Other buttons are not consumed.
//
//	gui.Row(gui.ContainerCfg{OnMouseDown: gui.TitlebarPress, ...})
//
// Both presses of the double-click must reach the handler: fast clicks on a
// child of the bar that turns disabled do not maximize the window. A press
// after a quick drag does not maximize either, because the window has moved.
// Wayland reports no window position, so there a drag, release and new press
// within the double-click time can maximize.
func TitlebarPress(ctx EventCtx) {
	w, e := ctx.Window, ctx.Event
	if w == nil || e == nil || e.MouseButton != MouseLeft {
		return
	}
	ctx.Consume()
	last := &w.viewState.titlebarPress
	x, y, ok := w.Position()
	// ClickCount alone is not enough: it counts presses on any target, and
	// on some backends it compares positions inside the window, which a
	// drag does not change. So the window must also be where it was, within
	// the click radius. The position is in OS desktop units, so on a scaled
	// display the tolerance is smaller than for the pointer, never larger.
	dx, dy := float32(x-last.x), float32(y-last.y)
	moved := ok && dx*dx+dy*dy > clickRunRadius*clickRunRadius
	if doubleClickAfter(e, last.seq) && !moved &&
		!w.Config.FixedSize && !w.IsFullscreen() {
		// Forgotten, so a third fast press does not toggle back.
		*last = titlebarPress{}
		windowControlToggleMaximize(w)
		return
	}
	// Read before the drag, which can move the window before it returns.
	*last = titlebarPress{seq: e.PressSeq, x: x, y: y}
	w.StartWindowDrag()
}

// StartWindowResize hands the window over to the OS resize loop for the
// given edge or corner. Call it from an OnMouseDown handler on a resize
// grip drawn by the app.
//
// macOS needs no grip: a borderless window keeps AppKit's own edge
// resize, so this is a no-op there. Also a no-op when no native
// platform is set, and on web, iOS and Android.
func (w *Window) StartWindowResize(edge WindowEdge) {
	if w.nativePlatform != nil {
		w.nativePlatform.StartWindowResize(edge)
	}
}

// defaultTitlebarHeight is the strip height, in logical pixels, for a
// backend with no native title bar metric.
const defaultTitlebarHeight float32 = 32

// TitlebarArea describes the strip a DecorationHiddenTitlebar window
// leaves for the app's own header. All sizes are logical pixels.
type TitlebarArea struct {
	// Height is the height of the strip the app draws its header in:
	// WindowCfg.TitlebarHeight, or the platform's own height.
	Height float32
	// LeadingInset is the width reserved at the left edge. On macOS
	// the traffic lights sit there, and the value already counts a
	// small gap past them, so content can start at the inset with no
	// spacing of its own added. In a right-to-left macOS app the
	// buttons are at the right, and TrailingInset holds this width.
	LeadingInset float32
	// TrailingInset is the width reserved at the right edge.
	TrailingInset float32
	// NativeControls is true when the OS draws the window controls
	// over the content. When false the app shows WindowControls.
	NativeControls bool
	// ClientResize is true when gui resizes the window from its
	// edges, because the OS frame that did it is gone (X11, Wayland).
	ClientResize bool
}

// TitlebarArea reports the title bar strip of a window made with
// DecorationHiddenTitlebar, so the app can lay out its own header.
//
// It returns the zero value for every other decoration, in
// fullscreen, on a nil window, and on a backend with no title bar to
// report (web, iOS, Android; a software-rendered window reports what
// its platform reports). Call it while building the view: the answer
// changes with fullscreen.
func (w *Window) TitlebarArea() TitlebarArea {
	if w == nil || w.Config.Decorations != DecorationHiddenTitlebar ||
		w.IsFullscreen() {
		return TitlebarArea{}
	}
	h, ok := w.nativePlatform.(nativeTitlebar)
	if !ok {
		return TitlebarArea{}
	}
	area := h.TitlebarArea()
	if want := w.Config.TitlebarHeight; want > 0 && f32IsFinite(want) {
		area.Height = want
	}
	// The test is !(> 0), so a NaN height takes the default too, not a
	// place in app layout math.
	if !(area.Height > 0) {
		area.Height = defaultTitlebarHeight
	}
	return area
}

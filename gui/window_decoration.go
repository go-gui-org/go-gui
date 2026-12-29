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
	// call StartWindowDrag. Window.TitlebarArea tells the app how tall
	// the strip is and where the controls are.
	// WindowCfg.TitlebarHeight sets that height.
	// Web, iOS and Android have no title bar and ignore it.
	DecorationHiddenTitlebar
	// DecorationNone removes the frame entirely: no title bar, no
	// border, no window controls. The window then has nothing the user
	// can grab, so pair it with Window.StartWindowDrag (and, on
	// Windows and X11, Window.StartWindowResize) to keep it movable.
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
// Call it from an OnMouseDown handler on the shape that acts as the
// title bar of a DecorationNone window.
//
// No-op when no native platform is set (tests) or on backends without
// a window manager (web, iOS, Android).
func (w *Window) StartWindowDrag() {
	if w.nativePlatform != nil {
		w.nativePlatform.StartWindowDrag()
	}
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

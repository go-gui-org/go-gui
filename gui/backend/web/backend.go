//go:build js && wasm

// Package web provides a Canvas2D-based backend for go-gui
// running in the browser via WebAssembly.
package web

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"math"
	"sync"
	"syscall/js"

	"github.com/go-gui-org/go-glyph"
	glyphweb "github.com/go-gui-org/go-glyph/backend/web"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/devscale"
	"github.com/go-gui-org/go-gui/gui/backend/internal/homography"
	"github.com/go-gui-org/go-gui/gui/backend/internal/memtex"
	"github.com/go-gui-org/go-gui/gui/backend/internal/surfacecache"
	"github.com/go-gui-org/go-gui/gui/backend/internal/texcache"
	"github.com/go-gui-org/go-gui/gui/svg"
)

// Backend is the Canvas2D/WASM backend for go-gui.
type Backend struct {
	// win is the one window this backend serves — the browser window
	// IS the application window here. Held so draw paths that resolve
	// a theme default (custom-shader fallback) can name the window
	// instead of reading the frame-scoped theme cache.
	win       *gui.Window
	canvas    js.Value
	ctx2d     js.Value
	glyphBack *glyphweb.Backend
	textSys   *glyph.TextSystem
	shaders   *customShaderRenderer
	dpiScale  float32
	width     int

	// textErrLogged warns once for a persistent DrawText failure
	// instead of spamming stderr every frame.
	textErrLogged bool
	height        int

	normBuf []gui.GradientStop
	// imgCache holds the Image element per path, URL or data URL, bounded
	// by count and by decoded bytes (#1239).
	imgCache texcache.Cache[string, webImage]
	// memCanvases holds a canvas per drawn mem: image, apart from the
	// Image elements in imgCache; memSweep says when to check them
	// against gui's registry (#1230).
	memCanvases  texcache.Cache[string, memCanvas]
	memSweep     memtex.Sweeper
	surfaces     surfacecache.Cache[surfaceCanvas]
	failedImages map[string]struct{}
	clipStack    []clipRegion
	// brackets are the open rotation and filter brackets, and
	// stateDepth the save() calls rebuildClipStack made: the clip
	// stack and the brackets are replayed together.
	brackets   []stateBracket
	stateDepth int
	// clipDirty: the 2D context's clip lags clipStack (the WebGL path
	// applies rect clips lazily, see drawClip).
	clipDirty  bool
	lastCursor gui.MouseCursor

	// xfCur is the canvas transform the open rotation and view
	// transform brackets compose to. xfView composes the view
	// transforms and rotations, and xfH the true matrices they stand
	// in for.
	// xfPersp is set while a bracket with perspective is open, so
	// xfView matches xfH only near one point. xfStack holds the state
	// from before each bracket (draw_transform.go).
	xfCur   affine
	xfView  affine
	xfH     homography.Mat
	xfPersp bool
	xfStack []xfSaved

	textPathPlacements []glyph.GlyphPlacement

	// tris is the shared vertex buffer and JS path helper for
	// triangle meshes (draw_tris.go).
	tris triMesh

	// svgMode, paths and gl: how SVG meshes are drawn, the Path2D
	// cache and the WebGL2 path (draw_path2d.go, draw_webgl.go).
	svgMode svgMode
	paths   pathCache
	gl      glSvg

	// gcs samples runtime metrics for the bench hook (bench_hook.go).
	gcs *gcSampler

	// redrawPending asks the next animation frame to paint even when
	// FrameFn reports no change. The loop skips idle frames, so any
	// change the gui package cannot see — an image that finished
	// loading, a font arriving, a restored canvas — must call
	// requestRedraw or it stays off screen until the next input.
	//
	// Animated images (GIF, APNG, SMIL SVG in an <img>) show one
	// frame and do not animate: go-gui does not support them on any
	// backend, and repainting every frame just in case would bring
	// back the idle cost this gate removes.
	redrawPending bool
	// imgSettled is the shared onload/onerror handler for Image
	// elements; it sets redrawPending.
	imgSettled js.Func

	canvasLeft float64 // cached getBoundingClientRect().left
	canvasTop  float64 // cached getBoundingClientRect().top

	lastPasteText string
	colorBuf      []byte
	colorCache    [colorCacheSize]colorCacheEntry
	colorCacheLen int
	colorCacheIdx int
	callbacks     []js.Func // prevent GC of registered callbacks
	// fullscreen enters and leaves fullscreen; the touch listeners
	// hold a request made at touch-down for the touchend (#1171).
	fullscreen *pageFullscreen

	hasRoundRect bool // Canvas2D roundRect support (missing on Safari <15.4)
}

type clipKind uint8

const (
	clipKindRect clipKind = iota
	clipKindStencil
)

type clipRegion struct {
	kind   clipKind
	x, y   float32
	w, h   float32
	radius float32
	// level is len(brackets) when a stencil clip began: it is replayed
	// under the brackets that were open then.
	level int
	// xf is the canvas transform the clip path is drawn with. A rect
	// clip is a window rect, as a GPU scissor is, so it is the
	// identity. A stencil clip goes through the transform in effect
	// when it opened, as a GPU stencil quad goes through the MVP.
	// Under perspective a rect clip is drawn in the view's frame too
	// (rectClip). win is a rect clip's window rect, as gui sent it.
	xf  affine
	win [4]float32
}

// stateBracket is an open rotation or filter bracket.
type stateBracket struct {
	rotate bool
	angle  float32 // degrees
	cx, cy float32
	// blurPx is a filter bracket's blur in bitmap pixels. It is set when
	// the bracket opens, so that a replay (rebuildClipStack) under an
	// inner transform does not change it.
	blurPx float64
}

// Run initializes the web backend and runs the event/render
// loop. Blocks forever. A startup failure opens an alert and
// panics; call RunE for the error-returning variant.
func Run(w *gui.Window) {
	if err := RunE(w); err != nil {
		// The alert is Run's alone: a page user sees why nothing drew.
		// RunE's caller reports the error its own way (#1706).
		js.Global().Call("alert", errors.Unwrap(err).Error())
		panic(fmt.Sprintf("web: %v", err))
	}
}

// RunE initializes the web backend and runs the event/render
// loop. Blocks forever. Returns an error instead of panicking
// so embedders and tests can handle init failures.
func RunE(w *gui.Window) error {
	b, err := newBackend(w)
	if err != nil {
		return fmt.Errorf("web: %w", err)
	}
	b.run(w)
	return nil
}

func newBackend(w *gui.Window) (*Backend, error) {
	doc := js.Global().Get("document")
	canvas := doc.Call("getElementById", "go-gui-canvas")
	if canvas.IsNull() || canvas.IsUndefined() {
		return nil, errors.New("go-gui: canvas #go-gui-canvas not found")
	}

	canvas.Set("tabIndex", 0)

	// Compute DPI scale.
	dpr := js.Global().Get("devicePixelRatio")
	dpiScale := float32(1.0)
	if !dpr.IsUndefined() && !dpr.IsNull() {
		dpiScale = float32(dpr.Float())
	}
	// GOGUI_DEVICE_SCALE replaces devicePixelRatio (#971). sizeCanvas
	// derives the CSS box from the backing store at this scale, so the box
	// stays within one pixel of the viewport and the browser resamples the
	// canvas like a display of that density.
	dpiScale = devscale.Apply(dpiScale)

	// Size canvas to fill the browser viewport. Config Width/Height
	// are ignored — the browser window IS the application window.
	cssW := js.Global().Get("innerWidth").Int()
	cssH := js.Global().Get("innerHeight").Int()
	// Guard against iPadOS Safari returning 0 during split-screen
	// transitions or on-screen keyboard appearance.
	if cssW <= 0 {
		cssW = 800
	}
	if cssH <= 0 {
		cssH = 600
	}

	sizeCanvas(canvas, cssW, cssH, dpiScale)

	ctx2d := canvas.Call("getContext", "2d")
	// A canvas that already holds a context of another type answers null. The
	// calls below would panic, and RunE promises an error (#1706).
	if ctx2d.IsNull() || ctx2d.IsUndefined() {
		return nil, errors.New("go-gui: canvas #go-gui-canvas has no 2d context")
	}

	// Detect Canvas2D roundRect support. Safari added it in 15.4
	// (March 2022); older versions need an arcTo fallback.
	hasRR := ctx2d.Get("roundRect").Type() == js.TypeFunction

	// Scale context for HiDPI.
	if dpiScale != 1.0 {
		ctx2d.Call("scale", float64(dpiScale), float64(dpiScale))
	}

	// Initialize glyph web backend. Pass dpiScale=1 so glyph
	// works in logical (CSS) pixels. The canvas transform handles
	// scaling to physical pixels for HiDPI sharpness.
	glyphBack := glyphweb.New(canvas, 1.0)
	textSys, err := glyph.NewTextSystem(glyphBack)
	if err != nil {
		return nil, fmt.Errorf("go-gui: text system init failed: %w", err)
	}

	b := &Backend{
		win:          w,
		canvas:       canvas,
		ctx2d:        ctx2d,
		glyphBack:    glyphBack,
		textSys:      textSys,
		dpiScale:     dpiScale,
		width:        cssW,
		height:       cssH,
		imgCache:     newImageCache(w.Config.MaxTextureBytes),
		memCanvases:  newMemCanvasCache(),
		failedImages: make(map[string]struct{}),
		hasRoundRect: hasRR,
	}
	b.shaders = newCustomShaderRenderer(doc, &b.callbacks, b.requestRedraw)
	gui.SetWindowRendersShaders(w, b.shaders != nil)
	b.tris.fill = newTriPathFn()
	b.initSvgMode()
	b.watchRedrawSources(doc, canvas)

	// Load embedded icon font via JS FontFace API. Text drawn before
	// it arrives used a fallback face, so repaint once it lands.
	loadIconFont(gui.IconFontData, b.requestRedraw)

	b.updateCanvasRect()

	// Cmd or Ctrl shortcuts, from the OS the browser runs on (#969).
	setKeyBinding()

	// Inject interfaces into Window.
	w.SetTextMeasurer(&textMeasurer{textSys: textSys})
	w.SetSvgParser(svg.New())
	clipCatchFn := js.FuncOf(
		func(_ js.Value, _ []js.Value) any {
			return nil
		})
	b.callbacks = append(b.callbacks, clipCatchFn)
	w.SetClipboardFn(func(text string) {
		nav := js.Global().Get("navigator")
		cb := nav.Get("clipboard")
		if !cb.IsUndefined() && !cb.IsNull() {
			cb.Call("writeText", text).
				Call("catch", clipCatchFn)
		}
	})
	w.SetClipboardGetFn(func() string {
		return b.lastPasteText
	})
	b.fullscreen = newPageFullscreen(doc,
		js.Global().Get("navigator"), &b.callbacks)
	w.SetNativePlatform(&nativePlatform{
		doc:        doc,
		canvas:     canvas,
		fullscreen: b.fullscreen,
		wakeLock: newPageWakeLock(js.Global().Get("navigator"), doc,
			&b.callbacks),
	})

	return b, nil
}

func (b *Backend) run(w *gui.Window) {
	defer w.WindowCleanup()
	defer b.surfaces.Clear()

	// requestAnimationFrame runs at the display rate, and the browser
	// composites the canvas no faster, so VSyncOff cannot be honored.
	if w.Config.VSyncOff {
		w.DebugWindowVSync("VSyncOff requested but the web backend paces frames with requestAnimationFrame")
	}

	if w.Config.OnInit != nil {
		w.Config.OnInit(w)
	}

	b.registerEvents(w)
	b.canvas.Call("focus")

	// Sync Window dimensions with the actual canvas size.
	// NewWindow sets windowWidth/Height from Config, which may
	// differ from the browser viewport.
	w.EventFn(&gui.Event{
		Type:         gui.EventResized,
		WindowWidth:  b.width,
		WindowHeight: b.height,
	})

	hook := benchHook()

	// requestAnimationFrame render loop.
	var renderFunc js.Func
	renderFunc = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("web: render panic: %v", r)
				// The canvas may be half drawn. Paint it again on
				// the next frame instead of leaving it on screen.
				b.requestRedraw()
				// Keep the loop alive so a transient error
				// doesn't kill the entire WASM instance.
				js.Global().Call("requestAnimationFrame",
					renderFunc)
			}
		}()
		// Paint only when something changed. The canvas keeps its
		// pixels between frames, so an idle frame costs nothing
		// instead of a full Canvas2D redraw. Native backends gate
		// renderFrame on FrameFn the same way.
		var painted bool
		if hook.Type() == js.TypeFunction {
			painted = b.timedFrame(w, hook)
		} else {
			painted = b.paintIfNeeded(w.FrameFn(), func() { b.renderFrame(w) })
		}
		if !painted && b.svgMode == svgModeWebGL {
			b.idleFrameSvgGL()
		}

		// Update cursor.
		mc := w.MouseCursorState()
		if mc != b.lastCursor {
			b.lastCursor = mc
			css, ok := cursorCSS[mc]
			if !ok {
				css = "default"
			}
			b.canvas.Get("style").Set("cursor", css)
		}

		js.Global().Call("requestAnimationFrame", renderFunc)
		return nil
	})
	b.callbacks = append(b.callbacks, renderFunc)
	js.Global().Call("requestAnimationFrame", renderFunc)

	// Block forever.
	select {}
}

func (b *Backend) renderFrame(w *gui.Window) {
	// Zero Color (transparent black) falls through to theme
	// default — not distinguishable from unset.
	bg := w.FrameBackground()
	b.glyphBack.BeginFrame(
		float32(bg.R)/255, float32(bg.G)/255,
		float32(bg.B)/255, float32(bg.A)/255)

	// BeginFrame resets the canvas transform to identity.
	// Re-apply DPI scale so all drawing uses logical coordinates
	// that map to physical pixels via the transform.
	if b.dpiScale != 1.0 {
		b.ctx2d.Call("setTransform",
			float64(b.dpiScale), 0, 0,
			float64(b.dpiScale), 0, 0)
	}

	b.resetTransforms()

	// Reset clip depth.
	for b.stateDepth > 0 {
		b.ctx2d.Call("restore")
		b.stateDepth--
	}
	b.clipStack = nil
	b.brackets = b.brackets[:0]
	b.clipDirty = false

	if b.svgMode == svgModeWebGL {
		b.beginFrameSvgGL()
	}

	withWindowRenderLock(w, func() {
		// Layout snaps line widths to this scale, so a new one
		// makes the layout stale (#1436).
		if w.BackingScale != b.dpiScale {
			w.BackingScale = b.dpiScale
			w.InvalidateLayout()
		}
		b.renderersDraw(w)
	})

	b.textSys.Commit()
	b.glyphBack.EndFrame()
	switch b.svgMode {
	case svgModePath2D:
		b.endFramePaths()
	case svgModeWebGL:
		b.endFrameSvgGL()
		if b.paths.ok() {
			b.endFramePaths()
		}
	}
}

// withWindowRenderLock keeps the renderer list stable while a backend
// consumes it; w is the *gui.Window. Rendering may panic on a browser
// exception; the outer animation-frame recovery can only repaint if
// the window lock is released while the panic unwinds.
func withWindowRenderLock(w sync.Locker, draw func()) {
	w.Lock()
	defer w.Unlock()
	draw()
}

// watchRedrawSources hooks the browser events that change what the
// canvas should show without the gui package knowing, so the idle
// frame gate still repaints for them.
func (b *Backend) watchRedrawSources(doc, canvas js.Value) {
	// Shared onload/onerror handler for Image elements.
	b.imgSettled = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		b.requestRedraw()
		return nil
	})
	b.callbacks = append(b.callbacks, b.imgSettled)

	// A face the page declares with CSS @font-face can arrive after
	// the first paint. Repaint when any font load finishes.
	b.onEvent(doc.Get("fonts"), "loadingdone", b.requestRedraw)

	// Chrome may drop a 2D canvas's backing store while the tab is
	// in the background and restore it blank. Repaint when it does.
	b.onEvent(canvas, "contextrestored", b.requestRedraw)
}

// requestRedraw makes the next animation frame paint even if
// FrameFn reports no change.
func (b *Backend) requestRedraw() { b.redrawPending = true }

// needsPaint reports whether this animation frame must paint: the
// gui package changed the frame, or something outside it asked.
func (b *Backend) needsPaint(changed bool) bool {
	return changed || b.redrawPending
}

// paintIfNeeded runs paint when needsPaint says so, and reports whether
// it did. The request is cleared BEFORE the paint: a requestRedraw made
// while paint runs is for a later frame and must stand. A panic inside
// paint loses nothing, because the render loop's recover asks again.
func (b *Backend) paintIfNeeded(changed bool, paint func()) bool {
	if !b.needsPaint(changed) {
		return false
	}
	b.redrawPending = false
	paint()
	return true
}

// onEvent registers fn for a DOM event on target and keeps the
// callback alive for the life of the backend. A missing target (no
// document.fonts on an old browser) is skipped.
func (b *Backend) onEvent(target js.Value, name string, fn func()) {
	if target.Type() != js.TypeObject {
		return
	}
	cb := js.FuncOf(func(_ js.Value, _ []js.Value) any {
		fn()
		return nil
	})
	b.callbacks = append(b.callbacks, cb)
	target.Call("addEventListener", name, cb)
}

// updateCanvasRect caches the canvas bounding rect to avoid
// a DOM layout query on every touch event.
func (b *Backend) updateCanvasRect() {
	rect := b.canvas.Call("getBoundingClientRect")
	b.canvasLeft = rect.Get("left").Float()
	b.canvasTop = rect.Get("top").Float()
}

// sizeCanvas sets the backing store and the CSS box of the canvas for a
// viewport of cssW x cssH at scale dpr. The backing store holds a whole number
// of device pixels. The CSS box is derived from that number, not from the
// viewport, so it is usually a fractional px value. The browser then draws the
// backing store 1:1. When the two differ, even by a fraction of a pixel, the
// browser resamples the frame and 1 px borders change thickness (#1434).
//
// The box differs from the viewport by half a device pixel at most, so layout
// and mouse mapping keep the integer viewport size.
func sizeCanvas(canvas js.Value, cssW, cssH int, dpr float32) {
	scale := float64(dpr)
	physW := math.Round(float64(cssW) * scale)
	physH := math.Round(float64(cssH) * scale)
	canvas.Set("width", int(physW))
	canvas.Set("height", int(physH))
	style := canvas.Get("style")
	style.Set("width", ftoaGeneral(physW/scale)+"px")
	style.Set("height", ftoaGeneral(physH/scale)+"px")
}

func (b *Backend) resizeCanvas(cssW, cssH int) {
	// Guard against transient 0-dimension reports on iPadOS
	// Safari (split-screen transitions, keyboard appearance).
	if cssW <= 0 || cssH <= 0 {
		return
	}
	// Re-read devicePixelRatio — it may change when the window
	// moves between displays with different DPI.
	dpr := js.Global().Get("devicePixelRatio")
	if !dpr.IsUndefined() && !dpr.IsNull() {
		b.dpiScale = float32(dpr.Float())
	}
	b.dpiScale = devscale.Apply(b.dpiScale)
	b.width = cssW
	b.height = cssH
	sizeCanvas(b.canvas, cssW, cssH, b.dpiScale)
	// Setting the size clears the canvas. The resize event that
	// follows can be dropped (unfocused or frozen window), so ask
	// for the repaint here.
	b.requestRedraw()
	// Re-apply DPI scale after resize resets transform.
	if b.dpiScale != 1.0 {
		b.ctx2d.Call("setTransform",
			float64(b.dpiScale), 0, 0,
			float64(b.dpiScale), 0, 0)
	}
	b.updateCanvasRect()
}

// loadIconFont loads the embedded icon font via the JS FontFace
// API. Converts TTF bytes to a base64 data URL.
func loadIconFont(data []byte, onLoaded func()) {
	if len(data) == 0 {
		return
	}
	b64 := base64.StdEncoding.EncodeToString(data)
	src := "url(data:font/truetype;base64," + b64 + ")"

	ff := js.Global().Get("FontFace").New(gui.IconFontName, src)
	promise := ff.Call("load")
	var thenFn, catchFn js.Func
	thenFn = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		js.Global().Get("document").Get("fonts").Call("add", ff)
		onLoaded()
		thenFn.Release()
		catchFn.Release()
		return nil
	})
	catchFn = js.FuncOf(func(_ js.Value, args []js.Value) any {
		log.Printf("web: icon font load failed: %v",
			args[0].String())
		thenFn.Release()
		catchFn.Release()
		return nil
	})
	promise.Call("then", thenFn)
	promise.Call("catch", catchFn)
}

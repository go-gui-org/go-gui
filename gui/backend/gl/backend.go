//go:build !js && !darwin && !android

// Package gl provides an OpenGL 3.3 backend for go-gui.
//
// Windowing, GL-context creation, and the event loop are
// platform-specific and selected by build tag: native X11+EGL on Linux
// (platform_x11.go), native Win32+WGL on Windows (platform_win32.go).
// The rendering pipeline in this and the other shared files
// (draw.go, pipeline.go, buffers.go, textures.go, rotation.go,
// text.go) is pure OpenGL and platform-agnostic.
package gl

import (
	"log"
	"math"
	"os"
	"sync"

	"github.com/go-gui-org/go-glyph"
	gogl "github.com/go-gui-org/go-gui/gui/backend/internal/glbind"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/gpu"
	"github.com/go-gui-org/go-gui/gui/backend/internal/imgpath"
	"github.com/go-gui-org/go-gui/gui/backend/internal/memtex"
	"github.com/go-gui-org/go-gui/gui/backend/internal/surfacecache"
	"github.com/go-gui-org/go-gui/gui/backend/internal/tempfont"
	"github.com/go-gui-org/go-gui/gui/backend/internal/texcache"
	"github.com/go-gui-org/go-gui/gui/svg"
)

// Backend is the OpenGL 3.3 backend for go-gui. Platform-specific
// windowing state lives in plat (platformState), defined per platform.
type Backend struct {
	plat platformState

	pipelines pipelineSet

	textures texcache.Cache[string, glTexture]
	// memSweep says when an image has left gui's registry, so textures
	// uploaded from it are checked and the stale ones deleted (#1230).
	memSweep memtex.Sweeper
	surfaces surfacecache.Cache[glTexture]
	// channels holds the planes custom shaders read (gui.Shader.Surface);
	// transparentTex stands in for a channel with no plane.
	channels       surfacecache.Cache[glChannels]
	transparentTex glTexture
	imagePathCache texcache.Cache[string, string]
	textSys        *glyph.TextSystem
	// measurer is the window's text measurer. drawFrame flushes its pending
	// hinting change once this window's GL context is current (#1334).
	measurer          *textMeasurer
	filterColorMatrix *[16]float32

	glyphBack    *glyphBackend
	iconFontPath string

	// textErrLogged warns once for a persistent DrawText failure
	// instead of spamming stderr every frame.
	textErrLogged bool

	mvpStack [][16]float32

	textPathPlacements []glyph.GlyphPlacement
	// svgVerts is the queued SVG run (#895): drawSvg appends,
	// flushSvg draws and empties it. svgFlushes counts those draws
	// for the batching tests.
	svgVerts   []gpu.Vertex
	normBuf    []gui.GradientStop
	sampledBuf []gui.GradientStop

	allowedImageRoots []string
	svgCap            int
	svgFlushes        int
	filterLayer       int
	maxImageBytes     int64
	maxImagePixels    int64
	mvp               [16]float32

	dpiScale float32
	physW    int32
	physH    int32

	// opaqueAlpha makes finishFrameAlpha set the window's alpha to 1 after
	// each frame. Set for an opaque Wayland window, whose buffer carries
	// the alpha channel to the compositor (#1121).
	opaqueAlpha bool

	// Previous logical mouse position, for MouseDX/DY deltas.
	lastMouseX    float32
	lastMouseY    float32
	haveLastMouse bool

	quadVAO uint32
	quadVBO uint32
	quadIBO uint32

	// Reusable buffers.
	svgVAO        uint32
	svgVBO        uint32
	filterFBO     uint32
	filterStencil uint32
	filterTexA    uint32
	filterTexB    uint32
	filterW       int32
	filterH       int32
	filterBlur    float32

	// Antialiasing (#823), see msaa.go. msaaSamples is 1 when the driver
	// gives no usable multisampled framebuffer. filterMSAA is true between
	// beginFilter and endFilter while the filter content goes to msaaFilter.
	msaaMain    msaaTarget
	msaaFilter  msaaTarget
	msaaSamples int32
	filterMSAA  bool

	// scissorOn mirrors GL_SCISSOR_TEST, so a mid-frame resolve can lift the
	// scissor for its blit and put it back.
	scissorOn bool

	customOnce sync.Once

	// dmabuf imports frames lent by gui.PixelSurface.UpdateDMABuf; nil
	// when this window cannot (#1326). retired holds the imported frames
	// it stopped drawing until the GPU has finished reading them.
	// importOnce logs the first refused import, and importRefused marks
	// one for drawFrame, which then reports that the window does not
	// import (reportRefusedImport).
	dmabuf        dmabufImporter
	retired       frameRetirer
	importOnce    sync.Once
	importRefused bool
}

// mouseDelta returns the logical-point movement since the previous
// mouse position and records the new position. The first call after
// a window gains the pointer returns (0, 0) so no phantom jump is
// reported. GL backends emit motion events without native deltas, so
// this reconstructs MouseDX/DY (needed for scrollbar-thumb dragging).
func (b *Backend) mouseDelta(x, y float32) (dx, dy float32) {
	if b.haveLastMouse {
		dx, dy = x-b.lastMouseX, y-b.lastMouseY
	}
	b.lastMouseX, b.lastMouseY = x, y
	b.haveLastMouse = true
	return dx, dy
}

// initCaches initializes the platform-neutral caches and image
// limits from the window config.
func (b *Backend) initCaches(cfg gui.WindowCfg) {
	b.textures = newGLTexCacheLRU(128, cfg.MaxTextureBytes)
	b.imagePathCache = texcache.New[string, string](1024, nil)
	b.maxImageBytes = cfg.MaxImageBytes
	b.maxImagePixels = cfg.MaxImagePixels
	b.allowedImageRoots = imgpath.NormalizeRoots(cfg.AllowedImageRoots)
}

// initPipelinesFunc and newTextSystemFunc are seams for the tests that
// tell a pipeline failure apart from a text-system failure.
var (
	initPipelinesFunc = (*Backend).initPipelines
	newTextSystemFunc = glyph.NewTextSystem
)

// pipelineInitError marks an initGLResources failure to build the
// built-in pipelines: the context is current but cannot compile or link
// the backend's shaders. The Windows New reports it as a GPU-context
// failure (#1310); a text-system failure stays a plain error.
type pipelineInitError struct{ err error }

func (e *pipelineInitError) Error() string { return e.err.Error() }

func (e *pipelineInitError) Unwrap() error { return e.err }

// prepareGLResources is the part of initGLResources that can fail: GL
// state, the pipelines, the buffers and the text system. b.physW, b.physH,
// and b.dpiScale must be set before calling. The GL context must already be
// current. The Windows New calls it and attachGLWindow itself, and commits
// its renderer choice between them (renderer_pick_win32.go).
func (b *Backend) prepareGLResources() error {
	b.surfaces.SetRelease(b.deleteSurfaceTexture)
	b.channels.SetRelease(b.deleteChannels)
	gogl.Enable(gogl.BLEND)
	blendToWindow()
	gogl.Disable(gogl.DEPTH_TEST)
	gogl.Disable(gogl.CULL_FACE)
	gogl.Viewport(0, 0, b.physW, b.physH)

	if err := initPipelinesFunc(b); err != nil {
		return &pipelineInitError{err: err}
	}
	b.initMSAA()
	b.initQuadBuffers()
	b.initSvgBuffers()
	b.updateProjection()

	b.glyphBack = newGlyphBackend(b.dpiScale)
	textSys, err := newTextSystemFunc(b.glyphBack)
	if err != nil {
		return err
	}
	b.textSys = textSys

	// Load embedded icon font. File must persist because FontConfig
	// registers the path; FreeType reads it lazily.
	if data := gui.IconFontData; len(data) > 0 {
		tmp, ferr := tempfont.Write("go_gui_feathericon", data)
		if ferr != nil {
			log.Printf("gl: write icon font: %v", ferr)
		} else if aerr := textSys.AddFontFile(tmp); aerr != nil {
			log.Printf("gl: load icon font: %v", aerr)
			_ = os.Remove(tmp)
		} else {
			b.iconFontPath = tmp
		}
	}
	gui.LoadAppFonts(textSys, "gl")
	return nil
}

// attachGLWindow is the rest of initGLResources, which cannot fail: it
// wires the injected interfaces onto w. SetNativePlatform can run
// application code (an OnSystemAppearance hook, for one), which may open a
// window and leave that window's context current, so every GL call here
// comes before it.
//
// prepareGLResources runs app code too: a font that fails to load is logged,
// and a log writer may change the current context. So the window's context is
// made current again first. This does not make it safe to open a window from
// that writer: a second line logged there blocks on the log mutex.
func (b *Backend) attachGLWindow(w *gui.Window) {
	b.plat.makeCurrent()
	b.transparentTex = createTexture(1, 1, []byte{0, 0, 0, 0})
	b.retired = frameRetirer{fence: glFence, check: glCheck, wait: glWait, finish: gogl.Finish, deleteSync: gogl.DeleteSync}
	// dmabufImporter reads the context's extensions, so it is a GL call.
	b.dmabuf = b.plat.dmabufImporter()
	b.measurer = &textMeasurer{textSys: b.textSys}
	w.SetTextMeasurer(b.measurer)
	w.SetSvgParser(svg.New())
	w.SetNativePlatform(&nativePlatform{b: b})
	// Queues the first check, which stores the list EventScreensChanged
	// compares with.
	gui.DispatchScreensChanged(w)
	gui.SetWindowRendersShaders(w, true)
	gui.SetWindowImportsDMABuf(w, b.dmabuf != nil)
}

// destroyGLResources releases all GL and glyph resources. Safe to
// call with partially-initialized state. Makes this window's GL
// context current first: each window owns an unshared context, and
// the deletes below would otherwise land on whichever context was
// current last — usually another window's, whose same-numbered
// objects would be freed instead (#921). plat.destroy then releases
// the context, as before.
func (b *Backend) destroyGLResources() {
	b.plat.makeCurrent()
	b.textures.DestroyAll()
	b.surfaces.Clear()
	b.channels.Clear()
	// The imported frames go back to their producers only once the GPU
	// is done; a nil wait means GL was never set up.
	if b.retired.wait != nil {
		b.retired.drain()
	}
	b.deleteSurfaceTexture(b.transparentTex)
	b.transparentTex = glTexture{}
	b.destroyPipelines()
	if b.quadVAO != 0 {
		gogl.DeleteVertexArrays(1, &b.quadVAO)
	}
	if b.quadVBO != 0 {
		gogl.DeleteBuffers(1, &b.quadVBO)
	}
	if b.quadIBO != 0 {
		gogl.DeleteBuffers(1, &b.quadIBO)
	}
	if b.svgVAO != 0 {
		gogl.DeleteVertexArrays(1, &b.svgVAO)
	}
	if b.svgVBO != 0 {
		gogl.DeleteBuffers(1, &b.svgVBO)
	}
	b.destroyFilterFBO()
	b.destroyMSAA()
	if b.glyphBack != nil {
		b.glyphBack.destroy()
	}
	if b.textSys != nil {
		b.textSys.Free()
	}
	if b.iconFontPath != "" {
		_ = os.Remove(b.iconFontPath)
		b.iconFontPath = ""
	}
}

// renderFrame clears the screen, draws the current layout, and swaps
// buffers. Makes this window's GL context current first.
func (b *Backend) renderFrame(w *gui.Window) {
	b.drawFrame(w)
	b.plat.swap()
}

// drawFrame is renderFrame up to the swap. Tests call it to read back the
// window, whose contents are undefined after a swap.
func (b *Backend) drawFrame(w *gui.Window) {
	b.plat.makeCurrent()
	b.measurer.flushHinting()
	bg := w.FrameBackground()
	// The compositor reads the buffer of a Transparent window as premultiplied
	// alpha, so a translucent background must be scaled by its own alpha
	// (#1663). An opaque window keeps the straight color: its alpha is
	// discarded (see WindowCfg.BgColor), and scaling would darken it.
	rgbScale := float32(1.0 / 255.0)
	if w.Config.Transparent {
		rgbScale *= float32(bg.A) / 255.0
	}
	gogl.ClearColor(
		float32(bg.R)*rgbScale,
		float32(bg.G)*rgbScale,
		float32(bg.B)*rgbScale,
		float32(bg.A)/255.0,
	)
	gogl.Disable(gogl.SCISSOR_TEST)
	b.scissorOn = false
	b.beginMainPass()
	gogl.Clear(gogl.COLOR_BUFFER_BIT | gogl.STENCIL_BUFFER_BIT)

	w.Lock()
	// Layout snaps line widths to this scale, so a new one
	// makes the layout stale (#1436).
	if w.BackingScale != b.dpiScale {
		w.BackingScale = b.dpiScale
		w.InvalidateLayout()
	}
	b.renderersDraw(w)
	w.Unlock()
	// A retired frame goes back once its fence signals, which a later
	// frame's poll sees; an idle window must still draw that frame.
	if b.retired.pending() {
		w.InvalidateRender()
	}
	b.reportRefusedImport(w)

	b.textSys.Commit()
	b.endMainPass(0)
	b.finishFrameAlpha()
}

// reportRefusedImport turns Window.ImportsDMABuf off once the driver has
// refused a frame's DMA-BUFs. A producer checks the flag and sends its
// next frames with UpdatePlanes, so a layout this driver cannot import
// costs one transparent frame, not a blank video. The layout is rebuilt,
// as for any change of a capability views read. Imports are still tried,
// for a producer that ignores the flag.
func (b *Backend) reportRefusedImport(w *gui.Window) {
	if !b.importRefused {
		return
	}
	b.importRefused = false
	if w.ImportsDMABuf() {
		gui.SetWindowImportsDMABuf(w, false)
		w.InvalidateLayout()
	}
}

// blendToWindow sets the blend function for draws into the window. Color is
// source-over with straight source colors. Alpha takes the source at full
// weight, so the buffer ends up premultiplied, as a compositor reads it: a
// translucent draw over an opaque pixel leaves alpha at 1. With SRC_ALPHA for
// alpha too, it would leave a² + (1-a), and the desktop would show through the
// shadows, anti-aliased edges and text of a Transparent window.
func blendToWindow() {
	gogl.BlendFuncSeparate(gogl.SRC_ALPHA, gogl.ONE_MINUS_SRC_ALPHA,
		gogl.ONE, gogl.ONE_MINUS_SRC_ALPHA)
}

// blendToFilterLayer sets the blend function for the filter textures. The
// filter shaders read them back and composite them with SRC_ALPHA, and the
// strength of a glow depends on the alpha this leaves there.
func blendToFilterLayer() {
	gogl.BlendFuncSeparate(gogl.SRC_ALPHA, gogl.ONE_MINUS_SRC_ALPHA,
		gogl.SRC_ALPHA, gogl.ONE_MINUS_SRC_ALPHA)
}

// finishFrameAlpha sets the alpha of every pixel in the window to 1 when
// opaqueAlpha is set. A pixel that no opaque draw covered, such as one under a
// translucent root, has alpha below 1. On X11 the window visual has no alpha, so
// the value is dropped. A Wayland buffer keeps it: the compositor or a
// screenshot then shows the desktop, or black, through anti-aliased edges,
// text and translucent borders (#1121). The clear writes only the alpha
// channel and allocates nothing.
func (b *Backend) finishFrameAlpha() {
	if !b.opaqueAlpha {
		return
	}
	gogl.BindFramebuffer(gogl.FRAMEBUFFER, 0)
	gogl.Disable(gogl.SCISSOR_TEST)
	b.scissorOn = false
	gogl.ColorMask(false, false, false, true)
	gogl.ClearColor(0, 0, 0, 1)
	gogl.Clear(gogl.COLOR_BUFFER_BIT)
	gogl.ColorMask(true, true, true, true)
}

// handleResize refreshes the drawable size and DPI scale from the
// platform window and updates the viewport and projection.
func (b *Backend) handleResize() {
	b.physW, b.physH = b.plat.drawableSize()
	b.applyDPIScale(b.plat.dpiScale())
	gogl.Viewport(0, 0, b.physW, b.physH)
	b.updateProjection()
}

// applyDPIScale adopts a new device scale for the whole backend. Text
// needs both halves: glyphBack.dpiScale places the quads, and the text
// system shapes and rasterizes at the new density. Without the second
// half a window moved to a differently scaled monitor keeps rendering
// glyphs at the density of the monitor it was created on, so text drifts
// out of the boxes laid out for it.
func (b *Backend) applyDPIScale(s float32) {
	if b == nil {
		return
	}
	// Guard against NaN/Inf/zero/negative and absurd scales that would
	// make the glyph rasterizer allocate excessively or divide by zero.
	// Plausible desktop scales are ~0.5-5.0; cap at 8.
	if s != s || math.IsInf(float64(s), 0) || s <= 0 || s > 8 {
		// An implausible value means the platform DPI query failed.
		// Keeping the old scale beats adopting a broken one, but the
		// symptom is mis-sized text with no trace of the cause, so
		// leave evidence when the dev gate is on.
		if gui.DebugEnabled() {
			log.Printf("gl: rejected implausible dpi scale %v", s)
		}
		return
	}
	if s == b.dpiScale {
		return
	}
	b.dpiScale = s
	if b.glyphBack != nil {
		b.glyphBack.dpiScale = s
	}
	if b.textSys != nil {
		b.textSys.SetDPIScale(s)
	}
}

func (b *Backend) updateProjection() {
	gpu.Ortho(&b.mvp,
		0, float32(b.physW),
		float32(b.physH), 0,
		-1, 1)
}

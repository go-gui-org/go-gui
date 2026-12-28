package gui

import (
	"fmt"
	"log"
	"os"
	"strings"
	"unicode/utf8"
)

// ImageCfg configures an image view.
type ImageCfg struct {
	// OnClick runs on a left click on the image. The image takes no
	// focus.
	OnClick     func(EventCtx)
	clickButton clickFilter // left-click filter; avoids a wrapper closure
	// OnHover runs in each layout pass while the pointer is over the
	// image. MouseX and MouseY on its event are shape-local.
	OnHover func(EventCtx)
	ID      string

	// Src names the image: a file path (native backends; the browser has no
	// file system), an http(s) URL (downloaded in the background), a "data:"
	// URL (web backend only; other backends treat it as a path), or a "mem:"
	// source returned by RegisterEncodedImage or UseImage. A path ending in
	// .svg is drawn as an Svg. Files decode as PNG, JPEG or GIF, or any
	// format whose decoder the app imports; a URL download accepts PNG, JPEG
	// and SVG only.
	Src string

	// Surface shows mutable owned pixels instead of Src, for video
	// frames and other images that change every frame. A non-nil Surface
	// takes precedence, including after it closes (no file is loaded).
	Surface *PixelSurface

	// Accessibility
	A11YCfg

	// Opacity scales the alpha of the image, from 0 to 1. Unset is 1.
	Opacity Opt[float32]
	// Width and Height are the size in points. 0 or less is 100. The
	// image is drawn to that box, so set both to keep its shape.
	Width  float32
	Height float32
	// MinWidth to MaxHeight bound the box.
	MinWidth  float32
	MaxWidth  float32
	MinHeight float32
	MaxHeight float32
	BgColor   Color // opaque fill drawn behind image (e.g. white for mermaid PNGs)

	// Radius rounds the corners of the image and of the BgColor fill.
	// Unset is square: an image takes no theme default. The drawn
	// radius is limited to half the shorter side. In a rounded Clip
	// container the larger of the two radii applies. A remote SVG
	// ignores it, and PDF print draws square corners.
	Radius Radius

	// Filter sets how the image's texels are sampled when it is drawn
	// at a size other than its own. The zero value, ImageFilterLinear,
	// gives a smooth result. ImageFilterNearest keeps hard pixel edges
	// for pixel art and small sprites. A remote SVG ignores it, because
	// vector output has no texels. PDF print keeps the hard edges by
	// repeating each pixel before it embeds the image (#1069).
	Filter ImageFilter

	// Invisible takes no space and draws nothing.
	Invisible bool

	// Sound overrides the theme's click cue for this instance.
	// SoundNone (the zero value) takes Theme.Sounds.Click, which is
	// itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses this image's sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}

// imageView implements View for image rendering.
type imageView struct {
	cfg ImageCfg
}

// Image creates a new image view. Supports local paths and remote
// http/https URLs. Remote images are cached locally.
func Image(cfg ImageCfg) View {
	if cfg.Invisible {
		return invisibleContainerView()
	}
	cfg.clickButton = clickLeftOnly
	return &imageView{cfg: cfg}
}

func (iv *imageView) GenerateLayout(w *Window) Layout {
	c := &iv.cfg
	imagePath := c.Src
	if c.Surface == nil && isHTTPURL(c.Src) {
		imagePath = resolveImageSrc(w, c.Src)
		if imagePath == "" {
			return downloadingPlaceholder(c, w)
		}
		if strings.HasSuffix(strings.ToLower(imagePath), ".svg") {
			// Forward the identity, interaction and assistive
			// fields SvgCfg can carry. SvgCfg has no OnHover,
			// Opacity, BgColor, Radius or min/max sizing, so a
			// remote SVG still loses those; widening SvgCfg is a
			// separate API change.
			sv := &svgView{cfg: SvgCfg{
				OnClick:       c.OnClick,
				ID:            c.ID,
				FileName:      imagePath,
				A11YCfg:       c.A11YCfg,
				Width:         c.Width,
				Height:        c.Height,
				Sound:         c.Sound,
				SoundDisabled: c.SoundDisabled,
			}}
			return sv.GenerateLayout(w)
		}
	}

	// Data URLs are passed directly to the backend renderer
	// (used by WASM for embedded image assets). mem: sources name a
	// buffer in the in-memory registry, so there is no path to stat.
	if c.Surface == nil && !isDataURL(c.Src) && !isMemImage(c.Src) {
		if err := ValidateImagePath(imagePath); err != nil {
			warnImageOnce(w, c.Src, err)
			return errorTextLayout(c.Src, w)
		}
		if _, err := os.Stat(imagePath); err != nil {
			warnImageOnce(w, c.Src, err)
			return errorTextLayout(c.Src, w)
		}
	}

	width := c.Width
	height := c.Height
	if width <= 0 {
		width = 100
	}
	if height <= 0 {
		height = 100
	}

	// The guard stays keyed on the callbacks, not widened to include
	// the cue: playShapeSound only runs on the OnClick path, so a cue
	// with no OnClick could never fire and the record would be
	// allocated for nothing (issue #467).
	var events *eventHandlers
	if c.OnClick != nil || c.OnHover != nil {
		events = w.allocEventHandlers(eventHandlers{
			OnClick:     c.OnClick,
			clickButton: c.clickButton,
			OnHover:     c.OnHover,
			soundCue: resolveSoundCue(
				guiTheme.Sounds.Click, c.Sound, c.SoundDisabled),
		})
	}
	layout := Layout{
		Shape: w.allocShape(Shape{
			shapeType: shapeImage,
			ID:        c.ID,
			A11YRole:  AccessRoleImage,
			a11Y:      c.a11yInfo(w, c.ID),
			Resource:  imagePath,
			Color:     c.BgColor,
			Opacity:   c.Opacity.Get(1.0),
			Radius:    c.Radius.Or(0),
			Width:     width,
			MinWidth:  c.MinWidth,
			MaxWidth:  c.MaxWidth,
			Height:    height,
			MinHeight: c.MinHeight,
			MaxHeight: c.MaxHeight,
			events:    events,
			// imageFilter holds Filter until renderImage puts it on the
			// RenderCmd.
			imageFilter: c.Filter,
		}),
	}
	if c.Surface != nil {
		layout.Shape.fx = w.allocEffects(shapeEffects{imageSurface: c.Surface})
	}
	applyFixedSizingConstraints(layout.Shape)
	return layout
}

// downloadingPlaceholder returns a neutral rectangle shown while a
// remote image download is in flight.
func downloadingPlaceholder(c *ImageCfg, w *Window) Layout {
	width := c.Width
	if width <= 0 {
		width = 100
	}
	height := c.Height
	if height <= 0 {
		height = 100
	}
	layout := Layout{
		Shape: w.allocShape(Shape{
			shapeType: shapeRectangle,
			ID:        c.ID,
			Width:     width,
			Height:    height,
			Color:     guiTheme.ColorBackground,
			Opacity:   c.Opacity.Get(1.0),
			Radius:    c.Radius.Or(0),
		}),
	}
	applyFixedSizingConstraints(layout.Shape)
	return layout
}

// warnImageOnce logs an unusable image source once per window so a
// missing file does not spam the log on every frame. The full
// error is kept (it names the reason); only the framed UI text is
// truncated.
func warnImageOnce(w *Window, src string, err error) {
	warned := StateMap[string, bool](w, nsImageWarned, capImageCache)
	if warned.Contains(src) {
		return
	}
	warned.Set(src, true)
	log.Printf("image: %v", err)
}

// errorTextLayout returns a magenta "[missing: src]" text layout.
// The source is truncated so a long path cannot bloat layout and
// measurement every frame.
func errorTextLayout(src string, w *Window) Layout {
	ts := guiTheme.TextStyleDef
	ts.Color = magenta
	tv := Text(TextCfg{
		Text:      fmt.Sprintf("[missing: %s]", truncateSrc(src)),
		TextStyle: ts,
	})
	return tv.GenerateLayout(w)
}

// truncateSrc caps a source string for logs and placeholder text.
// The cut lands on a rune boundary so a multibyte character
// cannot split into invalid UTF-8 in the framed UI text.
func truncateSrc(src string) string {
	const maxSrcLen = 80
	if len(src) <= maxSrcLen {
		return src
	}
	end := maxSrcLen
	for end > 0 && !utf8.ValidString(src[:end]) {
		end--
	}
	return src[:end] + "…"
}

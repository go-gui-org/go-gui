// The catalog's gliding selection. A childless "pill" sits in a Stack under
// the list, and an AmendLayout hook moves it to the selected row after
// arrange. The list measures its rows and builds only those in view, so the
// position is read from the arranged row and not computed from row heights.
//
// A second childless shape sits under the pill. It keeps the hover fill on a
// clicked row until the pill arrives. The row cannot draw that fill itself:
// rows draw above the pill and an opaque fill would hide it. Stack order,
// bottom first: hover fill, pill, list.

package main

import (
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	catalogPillID        = "showcase-cat-pill"
	catalogHoverID       = "showcase-cat-hover"
	catalogGlideAnimID   = "showcase-cat-glide"
	catalogGlideDuration = 200 * time.Millisecond
)

// catalogGlide is the pill's state. Y values are measured from the top of the
// list content, not the window, so a scroll moves the pill with its row.
type catalogGlide struct {
	selected string
	// rowID is the selected row's ID, built once per selection so that the
	// AmendLayout hook does not allocate.
	rowID string
	// query and group are the filter the rows were last built with.
	query, group string
	// gen numbers the glides. A replaced tween can have a value already
	// queued, and this is how that value is told apart.
	gen uint32
	// from is where the current glide started, last is where the pill was
	// drawn most recently.
	from, last float32
	// t is the glide's progress, 0 to 1.
	t float32
	// drawn says that last holds a real position. Without it there is
	// nothing to glide from.
	drawn bool
	// hovered says that the pointer was on the row when the glide started.
	// It holds for the whole glide, so that a pointer that leaves does not
	// make the fill flicker.
	hovered bool
}

// catalogRowID is the effective ID of an entry's row button.
func catalogRowID(entryID string) string {
	return gui.ScopeID("showcase", "cat", entryID)
}

// catalogGlideUpdate runs while the view builds. It starts a glide when the
// selection has changed, and ends one when the filter has moved the rows.
func catalogGlideUpdate(w *gui.Window, app *ShowcaseApp) {
	g := &app.CatalogGlide
	// A new filter rearranges the rows, so a start point from before it
	// means nothing.
	filtered := g.query != app.NavQuery || g.group != app.SelectedGroup
	g.query, g.group = app.NavQuery, app.SelectedGroup
	if filtered {
		// The amend hook sets drawn again if it still has the row.
		g.drawn = false
	}
	changed := g.selected != app.SelectedComponent
	// An unchanged selection matters only to a glide in progress, which a new
	// filter or reduced motion ends.
	if !changed && (g.t >= 1 || !filtered && !catalogReducedMotion(w)) {
		return
	}
	if changed {
		g.selected = app.SelectedComponent
		g.rowID = catalogRowID(g.selected)
	}
	g.gen++
	if filtered || !g.drawn || catalogReducedMotion(w) {
		w.AnimationRemove(catalogGlideAnimID)
		g.t = 1
		return
	}
	// A change during a glide starts from the pill's current place.
	g.from, g.t = g.last, 0
	g.hovered = w.IsHovered(g.rowID)
	tween := gui.NewTweenAnimation(catalogGlideAnimID, 0, 1,
		catalogGlideValue(g.gen))
	tween.Duration = catalogGlideDuration
	w.AnimationAdd(tween)
}

// catalogGlideValue is the tween callback of glide number gen.
func catalogGlideValue(gen uint32) func(float32, *gui.Window) {
	return func(v float32, w *gui.Window) {
		if g := &appState(w).CatalogGlide; g.gen == gen {
			g.t = v
		}
	}
}

// catalogReducedMotion reports the system's reduced motion preference. A
// backend that cannot read it does not implement the method.
func catalogReducedMotion(w *gui.Window) bool {
	p, ok := w.NativePlatformBackend().(interface{ PrefersReducedMotion() bool })
	return ok && p.PrefersReducedMotion()
}

// catalogGlideStack puts the hover fill and the pill under the list. They come
// first, so every label draws above them.
func catalogGlideStack(list gui.View) gui.View {
	t := gui.CurrentTheme()
	return gui.Stack(gui.ContainerCfg{
		Sizing:      gui.FillFill,
		Clip:        true,
		Padding:     gui.NoPadding,
		SizeBorder:  gui.NoBorder,
		AmendLayout: catalogGlideAmend,
		Content: []gui.View{
			gui.Column(gui.ContainerCfg{
				ID:         catalogHoverID,
				Sizing:     gui.FixedFixed,
				Color:      gui.ColorTransparent,
				Radius:     gui.RadiusSmall,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
			}),
			gui.Column(gui.ContainerCfg{
				ID:         catalogPillID,
				Sizing:     gui.FixedFixed,
				Color:      t.ColorActive,
				Radius:     gui.RadiusSmall,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
			}),
			list,
		},
	})
}

// catalogGlideAmend places the pill and the hover fill. It runs under the frame lock, so it
// writes only shape fields and app state.
func catalogGlideAmend(ctx gui.EventCtx) {
	if len(ctx.Layout.Children) < 3 {
		return
	}
	hover := ctx.Layout.Children[0].Shape
	pill := ctx.Layout.Children[1].Shape
	list := &ctx.Layout.Children[2]
	app := appState(ctx.Window)
	g := &app.CatalogGlide
	row := catalogSelectedRow(list, g.rowID)
	if row == nil {
		// Scrolled away or filtered out.
		pill.Color = gui.ColorTransparent
		return
	}
	// The list's first child (the lead spacer, or row 0) is at the top of
	// the content, wherever the scroll has put it.
	top := list.Children[0].Shape.Y
	y := row.Y - top
	if g.t < 1 {
		y = g.from + (y-g.from)*g.t
	}
	g.last, g.drawn = y, true
	pill.X, pill.Y = row.X, top+y
	pill.Width, pill.Height = row.Width, row.Height
	// The shape is built transparent, so it needs a write only to show.
	if g.t < 1 && g.hovered {
		hover.X, hover.Y = row.X, row.Y
		hover.Width, hover.Height = row.Width, row.Height
		hover.Color = ctx.Window.Theme().ColorHover
	}
}

// catalogSelectedRow returns the row button with the given ID, or nil when
// the list did not build it. It walks the two known levels (row wrapper, then
// button): a miss is normal here, and FindByID reports misses in debug mode.
func catalogSelectedRow(list *gui.Layout, id string) *gui.Shape {
	for i := range list.Children {
		kids := list.Children[i].Children
		if len(kids) > 0 && kids[0].Shape.ID == id {
			return kids[0].Shape
		}
	}
	return nil
}

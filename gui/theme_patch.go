package gui

import (
	"fmt"
	"maps"
	"reflect"
)

// Per-widget theme overrides (issue #754).
//
// An app cannot say "all buttons use radius 2" with ThemeCfg tokens:
// tokens affect every widget, and a Cfg value on each call site breaks
// the rule that a call site never states a visual value. The patch is
// the middle case: it lives in the theme, like every other override.
//
// A patch holds geometry only (padding, border, radius). Colors stay
// with WithColors. Each field is unset by default: Border, Radius and
// Padding all flag themselves, so unset is their zero value. The patch
// applies once, at build time, to the private styles ThemeMaker owns. Frames read the styles, never the
// patch, so the steady state costs nothing.
//
// Patches ride the ext slot, so every rebuild path carries them with
// no extra field: WithPadding, WithBorders and AdjustFontSize assign
// ext across the rebuild and then re-apply the stored patches. A value
// stored here is immutable like any ext value: it holds no pointer or
// alias to caller memory.

// ButtonPatch overrides the geometry of every button variant.
// The four variant styles share one geometry, so one patch moves all
// of them together.
//
// exportaudit:keep — per-widget override surface (issue #754).
type ButtonPatch struct {
	Padding    Padding
	SizeBorder Border
	Radius     Radius
}

// InputPatch overrides the geometry of text inputs. SizeBorder also sets
// the default border of DataGrid filter-row inputs unless the grid sets
// SizeBorderFilter itself.
//
// exportaudit:keep — per-widget override surface (issue #754).
type InputPatch struct {
	Padding    Padding
	SizeBorder Border
	Radius     Radius
}

// SelectPatch overrides the geometry of select dropdowns.
//
// exportaudit:keep — per-widget override surface (issue #754).
type SelectPatch struct {
	Padding    Padding
	SizeBorder Border
	Radius     Radius
}

// DialogPatch overrides the geometry of dialogs.
//
// exportaudit:keep — per-widget override surface (issue #754).
type DialogPatch struct {
	Padding    Padding
	SizeBorder Border
	Radius     Radius
}

// ContainerPatch overrides the geometry of containers.
//
// exportaudit:keep — per-widget override surface (issue #754).
type ContainerPatch struct {
	Padding    Padding
	SizeBorder Border
	Radius     Radius
}

// MenuPatch overrides the geometry of every menu surface: the menubar's
// dropdowns, ContextMenu, the built-in Input Cut/Copy/Paste menu and
// the overflow panel. They all fill from one theme style, so one patch
// moves them together (issue #1445). A field on MenubarCfg or
// ContextMenuCfg still wins for that one instance.
//
// Colors stay with WithColors. Text style follows ThemeCfg. Padding and
// Radius touch popup panes only; the menubar strip keeps its own. SizeBorder
// is one shared width: the strip and its dropdown panes use the same value,
// so it moves the strip's border too.
//
// exportaudit:keep — per-widget override surface (issue #1445).
type MenuPatch struct {
	// Padding is the inset of a menu pane.
	Padding Padding
	// PaddingMenuItem is the inset of each item.
	PaddingMenuItem Padding
	// SizeBorder is the border width of panes and of the menubar strip.
	SizeBorder Border
	// Radius rounds a menu pane.
	Radius Radius
	// RadiusMenuItem rounds each item.
	RadiusMenuItem Radius
	// SpacingItems is the gap between items.
	//
	// exportaudit:keep — per-widget override surface (issue #1445).
	SpacingItems Spacing
}

// With returns t carrying patch for one widget class. The result has
// a fresh theme id. A patch of the same type replaces the stored one
// and restores the original values of fields the replacement omits.
// A patch of another type coexists with it. Any other type panics:
// an ignored patch would look applied while it changed nothing.
//
// A NaN, infinite or negative length in the patch becomes 0 before it
// is stored, so a bad computed value cannot reach layout or render.
//
// exportaudit:keep — per-widget override surface (issue #754).
func (t Theme) With(patch any) Theme {
	switch p := patch.(type) {
	case ButtonPatch:
		return withWidgetPatch(t, ButtonPatch(patchGeometry(p).sanitized()), applyButtonPatch)
	case InputPatch:
		return withWidgetPatch(t, InputPatch(patchGeometry(p).sanitized()), applyInputPatch)
	case SelectPatch:
		return withWidgetPatch(t, SelectPatch(patchGeometry(p).sanitized()), applySelectPatch)
	case DialogPatch:
		return withWidgetPatch(t, DialogPatch(patchGeometry(p).sanitized()), applyDialogPatch)
	case ContainerPatch:
		return withWidgetPatch(t, ContainerPatch(patchGeometry(p).sanitized()), applyContainerPatch)
	case MenuPatch:
		return withWidgetPatch(t, p.sanitized(), applyMenuPatch)
	default:
		// %T names the wrong type, so the panic points at the misspelled
		// override instead of only saying that one exists.
		panic(fmt.Sprintf("gui: Theme.With: unknown patch type %T", patch))
	}
}

// widgetPatchRestore stores the original values for one patch type.
// The functions capture values and take the theme to edit as an argument,
// so derived themes can share the records without sharing writable styles.
type widgetPatchRestore[P any] struct {
	fields []func(*Theme)
}

func withWidgetPatch[P any](t Theme, p P, apply func(*patchApplication, P)) Theme {
	if old, ok := patchFor[widgetPatchRestore[P]](&t); ok {
		for _, restore := range old.fields {
			restore(&t)
		}
	}
	t = WithExt(t, p)
	recordWidgetPatch(&t, p, apply)
	return t
}

// recordWidgetPatch applies p and records its original field values in
// an extension map owned by t.
func recordWidgetPatch[P any](t *Theme, p P, apply func(*patchApplication, P)) {
	a := patchApplication{theme: t}
	apply(&a, p)
	t.ext[reflect.TypeFor[widgetPatchRestore[P]]()] = widgetPatchRestore[P]{fields: a.restore}
}

// patchFor reads the stored patch of type T without copying the
// theme. Ext would copy ~12 KB per call; this reads the map only.
func patchFor[T any](t *Theme) (T, bool) {
	var zero T
	if len(t.ext) == 0 {
		return zero, false
	}
	stored, found := t.ext[reflect.TypeFor[T]()]
	if !found {
		return zero, false
	}
	typed, matched := stored.(T)
	if !matched {
		return zero, false
	}
	return typed, true
}

// applyWidgetPatches re-applies every stored patch to a rebuilt
// theme. Rebuild paths (WithPadding, WithBorders, AdjustFontSize)
// construct fresh styles from the Cfg and then carry ext across, so
// the map arrives but the styles do not reflect it until this runs.
func applyWidgetPatches(t *Theme) {
	if len(t.ext) == 0 {
		return
	}
	// ThemeMaker has already built fresh styles. Capture their geometry
	// for any future replacements, without changing the source theme's map.
	t.ext = maps.Clone(t.ext)
	replayWidgetPatch(t, applyButtonPatch)
	replayWidgetPatch(t, applyInputPatch)
	replayWidgetPatch(t, applySelectPatch)
	replayWidgetPatch(t, applyDialogPatch)
	replayWidgetPatch(t, applyContainerPatch)
	replayWidgetPatch(t, applyMenuPatch)
}

func replayWidgetPatch[P any](t *Theme, apply func(*patchApplication, P)) {
	if p, ok := patchFor[P](t); ok {
		recordWidgetPatch(t, p, apply)
	}
}

// patchGeometry is the field set the five geometry patch types share
// (MenuPatch has more fields and reuses it by hand). The five have
// identical fields, so each converts to this one and a single sanitize
// and apply serve all of them. A field added to
// one patch type and not the others breaks the conversion at compile
// time, which is the wanted failure.
type patchGeometry struct {
	Padding    Padding
	SizeBorder Border
	Radius     Radius
}

// sanitized returns g with every set length made finite and
// non-negative. Unset fields stay unset.
func (g patchGeometry) sanitized() patchGeometry {
	if g.Padding.IsSet() {
		g.Padding = NewPadding(patchLength(g.Padding.Top),
			patchLength(g.Padding.Right), patchLength(g.Padding.Bottom),
			patchLength(g.Padding.Left))
	}
	// Only a fixed px can be bad. A role (BorderThin, RadiusSmall, …)
	// resolves against the patched theme's own ladder in apply.
	if g.SizeBorder.IsSet() && !g.SizeBorder.thin {
		g.SizeBorder = BorderPx(patchLength(g.SizeBorder.px))
	}
	if g.Radius.IsSet() && g.Radius.role == radiusRoleNone {
		g.Radius = RadiusPx(patchLength(g.Radius.px))
	}
	return g
}

// patchLength maps a NaN, infinite or negative length to 0.
func patchLength(v float32) float32 {
	if !f32IsFinite(v) || v < 0 {
		return 0
	}
	return v
}

type patchApplication struct {
	theme   *Theme
	restore []func(*Theme)
}

func setPatchedField[V any](a *patchApplication, field func(*Theme) *V, value V) {
	target := field(a.theme)
	original := *target
	*target = value
	a.restore = append(a.restore, func(t *Theme) { *field(t) = original })
}

type geometryFields struct {
	padding    *Padding
	sizeBorder *float32
	radius     *float32
}

// apply resolves each set field against the theme being built and
// records the value to restore if a later patch omits that field.
func (g patchGeometry) apply(a *patchApplication, fields func(*Theme) geometryFields) {
	if g.Padding.IsSet() {
		setPatchedField(a, func(t *Theme) *Padding { return fields(t).padding }, g.Padding)
	}
	if g.SizeBorder.IsSet() {
		setPatchedField(a, func(t *Theme) *float32 { return fields(t).sizeBorder }, g.SizeBorder.resolve(a.theme))
	}
	if g.Radius.IsSet() {
		setPatchedField(a, func(t *Theme) *float32 { return fields(t).radius }, g.Radius.resolve(a.theme))
	}
}

// applyButtonPatch moves all four button variants together: they share
// one geometry.
func applyButtonPatch(a *patchApplication, p ButtonPatch) {
	g := patchGeometry(p)
	g.apply(a, func(t *Theme) geometryFields {
		return geometryFields{&t.buttonStyle.Padding, &t.buttonStyle.SizeBorder, &t.buttonStyle.Radius}
	})
	g.apply(a, func(t *Theme) geometryFields {
		return geometryFields{&t.buttonStylePrimary.Padding, &t.buttonStylePrimary.SizeBorder, &t.buttonStylePrimary.Radius}
	})
	g.apply(a, func(t *Theme) geometryFields {
		return geometryFields{&t.buttonStyleGhost.Padding, &t.buttonStyleGhost.SizeBorder, &t.buttonStyleGhost.Radius}
	})
	g.apply(a, func(t *Theme) geometryFields {
		return geometryFields{&t.buttonStyleDanger.Padding, &t.buttonStyleDanger.SizeBorder, &t.buttonStyleDanger.Radius}
	})
}

// applyInputPatch moves inputStyle and keeps DataGridStyle.SizeBorderFilter
// in step with SizeBorder so a DataGrid's filter row matches every other
// input unless the grid sets SizeBorderFilter itself (issue #1507).
func applyInputPatch(a *patchApplication, p InputPatch) {
	patchGeometry(p).apply(a, func(t *Theme) geometryFields {
		return geometryFields{&t.inputStyle.Padding, &t.inputStyle.SizeBorder, &t.inputStyle.Radius}
	})
	if p.SizeBorder.IsSet() {
		setPatchedField(a, func(t *Theme) *float32 { return &t.dataGridStyle.SizeBorderFilter }, a.theme.inputStyle.SizeBorder)
	}
}

func applySelectPatch(a *patchApplication, p SelectPatch) {
	patchGeometry(p).apply(a, func(t *Theme) geometryFields {
		return geometryFields{&t.selectStyle.Padding, &t.selectStyle.SizeBorder, &t.selectStyle.Radius}
	})
}

func applyDialogPatch(a *patchApplication, p DialogPatch) {
	patchGeometry(p).apply(a, func(t *Theme) geometryFields {
		return geometryFields{&t.dialogStyle.Padding, &t.dialogStyle.SizeBorder, &t.dialogStyle.Radius}
	})
}

func applyContainerPatch(a *patchApplication, p ContainerPatch) {
	patchGeometry(p).apply(a, func(t *Theme) geometryFields {
		return geometryFields{&t.containerStyle.Padding, &t.containerStyle.SizeBorder, &t.containerStyle.Radius}
	})
}

// sanitized returns p with every set length made finite and
// non-negative. MenuPatch has more fields than patchGeometry, so it
// cannot convert to it. It reuses patchGeometry for the shared three
// and handles the rest here.
func (p MenuPatch) sanitized() MenuPatch {
	g := patchGeometry{
		Padding: p.Padding, SizeBorder: p.SizeBorder, Radius: p.Radius,
	}.sanitized()
	p.Padding, p.SizeBorder, p.Radius = g.Padding, g.SizeBorder, g.Radius
	if p.PaddingMenuItem.IsSet() {
		pi := p.PaddingMenuItem
		p.PaddingMenuItem = NewPadding(patchLength(pi.Top),
			patchLength(pi.Right), patchLength(pi.Bottom), patchLength(pi.Left))
	}
	if p.RadiusMenuItem.IsSet() && p.RadiusMenuItem.role == radiusRoleNone {
		p.RadiusMenuItem = RadiusPx(patchLength(p.RadiusMenuItem.px))
	}
	if p.SpacingItems.IsSet() && p.SpacingItems.role == spacingRoleNone {
		p.SpacingItems = SpacingPx(patchLength(p.SpacingItems.px))
	}
	return p
}

// applyMenuPatch writes each set field into the shared menu style.
// Radius and Padding target the pane (radiusSubmenu, paddingSubmenu),
// which is what a popup menu and a submenu draw. The bar's own
// Padding and radiusBorder are left alone. SizeBorder is shared with
// the bar: a Menubar passes one border width to its strip and its panes.
func applyMenuPatch(a *patchApplication, p MenuPatch) {
	g := patchGeometry{Padding: p.Padding, SizeBorder: p.SizeBorder, Radius: p.Radius}
	g.apply(a, func(t *Theme) geometryFields {
		return geometryFields{&t.menubarStyle.paddingSubmenu, &t.menubarStyle.SizeBorder, &t.menubarStyle.radiusSubmenu}
	})
	if p.PaddingMenuItem.IsSet() {
		setPatchedField(a, func(t *Theme) *Padding { return &t.menubarStyle.paddingMenuItem }, p.PaddingMenuItem)
	}
	if p.RadiusMenuItem.IsSet() {
		setPatchedField(a, func(t *Theme) *float32 { return &t.menubarStyle.radiusMenuItem }, p.RadiusMenuItem.resolve(a.theme))
	}
	if p.SpacingItems.IsSet() {
		setPatchedField(a, func(t *Theme) *float32 { return &t.menubarStyle.spacingSubmenu }, p.SpacingItems.resolve(a.theme))
	}
}

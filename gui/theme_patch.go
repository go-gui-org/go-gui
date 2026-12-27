package gui

import "fmt"

// Per-widget theme overrides (issue #754).
//
// An app cannot say "all buttons use radius 2" with ThemeCfg tokens:
// tokens affect every widget, and a Cfg value on each call site breaks
// the rule that a call site never states a visual value. The patch is
// the middle case: it lives in the theme, like every other override.
//
// A patch holds geometry only (padding, border, radius). Colors stay
// with WithColors. Each field is unset by default: Border, Radius and
// Padding all flag themselves, so unset is their zero value.
//
// With stores a patch as the matching setting of ThemeCfg (Button,
// Input, …), and ThemeMaker applies it to the private styles. Frames
// read the styles, never the patch, so the steady state costs nothing.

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

// With returns a new theme with the settings of one widget class
// replaced by patch: a field that patch leaves unset goes back to the
// theme's value. Any other type panics: an ignored patch would look
// applied while it changed nothing. WithChanges sets the same settings,
// several at a time.
//
// exportaudit:keep — per-widget override surface (issue #754).
func (t Theme) With(patch any) Theme {
	return t.WithChanges(func(c *ThemeCfg) {
		switch p := patch.(type) {
		case ButtonPatch:
			c.Button = WidgetShape(p)
		case InputPatch:
			c.Input = WidgetShape(p)
		case SelectPatch:
			c.Select = WidgetShape(p)
		case DialogPatch:
			c.Dialog = WidgetShape(p)
		case ContainerPatch:
			c.Container = WidgetShape(p)
		case MenuPatch:
			c.Menu = MenuShape(p)
		default:
			// %T names the wrong type, so the panic points at the
			// misspelled override instead of only saying that one exists.
			panic(fmt.Sprintf("gui: Theme.With: unknown patch type %T", patch))
		}
	})
}

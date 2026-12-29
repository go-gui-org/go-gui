package gui

import "fmt"

// StateRegistry stores per-widget BoundedMap instances keyed by
// namespace string.
//
// Concurrency: StateMap reads and writes registry.maps without
// holding w.mu. This is safe because all callers execute on the
// main goroutine — during GenerateLayout (under w.mu), AmendLayout
// (under w.mu), and OnValue animation callbacks (dispatched via
// flushCommands on the main goroutine, before FrameFn acquires
// w.mu). The animation loop goroutine only enqueues OnValue
// callbacks; it never calls StateMap directly.
type stateRegistry struct {
	maps map[string]any
}

// StateMap returns (or lazily creates) a *BoundedMap[K, V] for the
// given namespace.
//
// One namespace holds one value type: reusing ns with other K or V
// panics naming the namespace and both types, like State[T] does.
// Keep ns a package-level constant; a caller-built string (for
// example from user input) that collides on one ns with two types
// panics.
//
// maxSize bounds the map; maxSize <= 0 leaves it unbounded (see
// NewBoundedMap). Pass a positive capacity tier (capFew and
// friends); an unbounded registry map grows without limit.
//
// A full map evicts the oldest inserted entry not used in the current
// view pass: Get, GetOr and Set stamp the window's view pass on an
// entry, so state a widget on screen reads every frame stays while an
// unused entry exists (see BoundedMap).
//
// SAFETY: main-goroutine only (see StateRegistry doc).
func StateMap[K comparable, V any](w *Window, ns string, maxSize int) *BoundedMap[K, V] {
	if ptr, found := w.viewState.registry.maps[ns]; found {
		return registryMapAs[K, V](ptr, "StateMap", ns)
	}
	m := NewBoundedMap[K, V](maxSize)
	// &w.viewPass stays valid: w is a pointer and the field is not moved.
	m.pass = &w.viewPass
	if w.viewState.registry.maps == nil {
		w.viewState.registry.maps = make(map[string]any)
	}
	w.viewState.registry.maps[ns] = m
	return m
}

// registryMapAs asserts a registry entry to *BoundedMap[K, V]. A
// mismatch panics naming the caller, the namespace and both types,
// so a namespace reused with other K or V is easy to find.
func registryMapAs[K comparable, V any](ptr any, fn, ns string) *BoundedMap[K, V] {
	typed, typeOK := ptr.(*BoundedMap[K, V])
	if !typeOK {
		var want *BoundedMap[K, V]
		panic(fmt.Sprintf("gui: %s namespace %q holds %T, not %T",
			fn, ns, ptr, want))
	}
	return typed
}

// StateMapRead returns a *BoundedMap[K, V] for read-only access.
// Returns nil if namespace not initialized. Panics on a type
// mismatch like StateMap does.
// SAFETY: main-goroutine only (see StateRegistry doc).
func StateMapRead[K comparable, V any](w *Window, ns string) *BoundedMap[K, V] {
	if ptr, found := w.viewState.registry.maps[ns]; found {
		return registryMapAs[K, V](ptr, "StateMapRead", ns)
	}
	return nil
}

// StateReadOr returns the value for key in namespace, or defaultVal
// if not found.
func StateReadOr[K comparable, V any](w *Window, ns string, key K, defaultVal V) V {
	sm := StateMapRead[K, V](w, ns)
	if sm == nil {
		return defaultVal
	}
	v, ok := sm.Get(key)
	if !ok {
		return defaultVal
	}
	return v
}

// Hot-namespace cached accessors. These bypass the StateRegistry's
// map[string]any lookup + type assertion for namespaces that are
// accessed per-shape in the layout pipeline. See §5 in
// docs/specs/perf-optimizations.md.

// lazyBoundedMap returns *pp, creating it via NewBoundedMap[K, V](cap)
// if nil. Eliminates the repeated lazy-init boilerplate across
// hot-namespace accessors.
// SAFETY: main-goroutine only (see StateRegistry doc).
func lazyBoundedMap[K comparable, V any](pp **BoundedMap[K, V], cap int) *BoundedMap[K, V] {
	if *pp == nil {
		*pp = NewBoundedMap[K, V](cap)
	}
	return *pp
}

// lazyStateMap is lazyBoundedMap for a hot namespace that holds widget
// state. It gives the map the window's view pass, so a full map evicts
// the oldest entry not used this pass, as StateMap maps do (#1263). Memos such
// as idJoinCache stay on lazyBoundedMap: FIFO, with no stamp to write.
// SAFETY: main-goroutine only (see StateRegistry doc).
func lazyStateMap[K comparable, V any](w *Window, pp **BoundedMap[K, V], cap int) *BoundedMap[K, V] {
	if *pp == nil {
		*pp = NewBoundedMap[K, V](cap)
		(*pp).pass = &w.viewPass
	}
	return *pp
}

func (w *Window) hoverInside() *BoundedMap[string, uint64] {
	return lazyStateMap(w, &w.hoverInsideMap, capModerate)
}

// ScrollX returns the horizontal scroll state map keyed by the
// scrollable's ID. Used by external packages that need to read scroll
// position for virtualization.
// SAFETY: main-goroutine only (see StateRegistry doc).
func (w *Window) ScrollX() *BoundedMap[string, float32] {
	return lazyStateMap(w, &w.scrollXMap, capScroll)
}

// ScrollY returns the vertical scroll state map keyed by the
// scrollable's ID. Used by external packages that need to read scroll
// position for virtualization.
// SAFETY: main-goroutine only (see StateRegistry doc).
func (w *Window) ScrollY() *BoundedMap[string, float32] {
	return lazyStateMap(w, &w.scrollYMap, capScroll)
}

func (w *Window) scrollX() *BoundedMap[string, float32] {
	return w.ScrollX()
}

func (w *Window) scrollY() *BoundedMap[string, float32] {
	return w.ScrollY()
}

func (w *Window) overflow() *BoundedMap[string, int] {
	return lazyStateMap(w, &w.overflowMap, capModerate)
}

// scrollXRead returns the cached scroll-x map, or nil if it hasn't
// been created yet. Matches StateMapRead semantics for cold paths
// that must not lazily allocate.
func (w *Window) scrollXRead() *BoundedMap[string, float32] {
	return w.scrollXMap
}

// scrollYRead returns the cached scroll-y map, or nil if it hasn't
// been created yet.
func (w *Window) scrollYRead() *BoundedMap[string, float32] {
	return w.scrollYMap
}

// clearHotMaps nils out the cached BoundedMap pointers so they are
// recreated on next access. Call alongside registry.Clear().
func (w *Window) clearHotMaps() {
	w.idJoinCache = nil
	w.hoverInsideMap = nil
	w.scrollXMap = nil
	w.scrollYMap = nil
	w.overflowMap = nil
	w.scrollSmoothReset()
}

// RequireID panics if id is empty. Use in stateful widget factories
// whose internal state is keyed by cfg.ID in StateMap and that cannot
// take a generated leaf. The gui widgets no longer call it for their
// own Cfg.ID: an empty ID gets an auto leaf instead (#881).
func RequireID(widget, id string) {
	if id == "" {
		panic("gui: " + widget + " requires a non-empty Cfg.ID")
	}
}

// Clear drops all registry references.
func (r *stateRegistry) Clear() {
	clear(r.maps)
}

// ClearNamespace drops all entries in a single namespace.
func (r *stateRegistry) clearNamespace(ns string) {
	delete(r.maps, ns)
}

// entryCount returns the number of entries in the BoundedMap
// for the given namespace, or 0 if not found.
func (r *stateRegistry) entryCount(ns string) int {
	type lenner interface{ Len() int }
	if l, ok := r.maps[ns].(lenner); ok {
		return l.Len()
	}
	return 0
}

// Namespace constants for internal gui state maps.
const (
	nsOverflow            = "gui.overflow"
	nsScrollX             = "gui.scroll.x"
	nsScrollY             = "gui.scroll.y"
	nsSelect              = "gui.select"
	nsInput               = "gui.input"
	nsTextBlock           = "gui.text.block"
	nsAnonTextBlock       = "gui.text.block.anon"
	nsInputFocus          = "gui.input.focus"
	nsSelectHL            = "gui.select.highlight"
	nsSelectTypeahead     = "gui.select.typeahead"
	nsListboxFocus        = "gui.listbox.focus"
	nsListboxCache        = "gui.listbox.cache"
	nsListHeights         = "gui.list.heights"
	nsVirtualListFocus    = "gui.virtual_list.focus"
	nsProgress            = "gui.progress"
	nsSidebar             = "gui.sidebar"
	nsCombobox            = "gui.combobox"
	nsComboboxQuery       = "gui.combobox.query"
	nsComboboxHighlight   = "gui.combobox.highlight"
	nsComboboxItems       = "gui.combobox.items"
	nsCmdPalette          = "gui.cmd_palette"
	nsCmdPaletteQuery     = "gui.cmd_palette.query"
	nsCmdPaletteHighlight = "gui.cmd_palette.highlight"
	nsCmdPaletteItems     = "gui.cmd_palette.items"
	nsTreeExpanded        = "gui.tree.expanded"
	nsTreeFocus           = "gui.tree.focus"
	nsTreeLazy            = "gui.tree.lazy"
	nsInspector           = "gui.inspector"
	nsInspectorWidth      = "gui.inspector.w"
	nsDrawCanvas          = "gui.draw_canvas"
	nsMenu                = "gui.menu"
	nsDatePicker          = "gui.date_picker"
	nsColorPicker         = "gui.color_picker"
	nsSliderPress         = "gui.slider.press"
	nsScrollbarLook       = "gui.scrollbar.look"
	nsSplitterDrag        = "gui.splitter.drag"
	nsInputDate           = "gui.input_date"
	nsInputDateText       = "gui.input_date.text"
	nsNumericText         = "gui.numeric_input.text"
	nsImageResolved       = "gui.image.resolved"
	nsImageWarned         = "gui.image.warned"
	nsSvgCache            = "gui.svg_cache"
	nsSvgDimCache         = "gui.svg_dim_cache"
	nsSvgSrcHash          = "gui.svg_src_hash"
	nsSvgAnimSeen         = "gui.svg_anim_seen"
	nsSvgErrWarned        = "gui.svg.err_warned"
	nsOpticalOffset       = "gui.optical_offset"
	nsInkTop              = "gui.ink_top"
	nsDragReorder         = "gui.drag_reorder"
	nsDragReorderIDsMeta  = "gui.drag_reorder.ids_meta"
	nsTableColWidths      = "gui.table.col_widths"
	nsTableFocus          = "gui.table.focus"
	nsTableFlex           = "gui.table.flex"
	nsTableFlexCount      = "gui.table.flex.count"
	nsTableAnchor         = "gui.table.anchor"
	nsDockDrag            = "gui.dock_drag"
	nsContextMenu         = "gui.context_menu"
	nsContextMenuFocus    = "gui.context_menu.focus"
	nsPopover             = "gui.popover"
	nsRtfLinkMenu         = "gui.rtf_link_menu"
	nsForm                = "gui.form"
	nsSpellCheck          = "gui.spell_check"
	nsSkeleton            = "gui.skeleton"
	nsTextAnim            = "gui.text_anim"
	nsContentTransition   = "gui.content_transition"
	nsMathSpinner         = "gui.math_spinner"
	nsWheelAccum          = "gui.wheel.accum"
	nsThinkingOrb         = "gui.thinking_orb"
	nsAnimIDs             = "gui.anim_ids"
	nsHoverInside         = "gui.hover.inside"
	nsHoverLift           = "gui.hover_lift"
	nsFlipPanel           = "gui.flip_panel"
	nsMdSel               = "gui.markdown.sel"
	nsMdBlocks            = "gui.markdown.blocks"
	nsMdSelSig            = "gui.markdown.sel_sig"
)

// Capacity tiers.
const (
	capFew      = 20
	capModerate = 50
	capMany     = 100
	capScroll   = 200
	// capTableFlex bounds the flex state of tables. Past it the tables of
	// a pass evict each other and do not flex, so it is far above what a
	// screen holds. An entry is small.
	capTableFlex = 4096
	// capTextBlocks bounds the chunked text layouts kept across frames:
	// one per identified text shape, so a screen of labels stays all
	// hits while a longer list recomputes what does not fit, as it did
	// before the cache.
	capTextBlocks = 256
	// capAnonTextBlocks bounds the blocks of text shapes with no
	// identity (nsAnonTextBlock): one per distinct text, width and style
	// on screen. A long non-virtualized column of paragraphs holds more
	// of them than a screen of identified labels, so the cap is larger.
	// Past it, what does not fit is shaped again each frame, as it was
	// before the cache (#1389).
	capAnonTextBlocks = 1024
	capImageCache     = 500
	// capIDJoin bounds the ID-join memo. Sized well above the number of
	// distinct identities a normal screen holds so the common frame is
	// all hits; a bigger frame simply recomputes what does not fit.
	capIDJoin = 512
	// capNumericText bounds the text formats NumericInput remembers. A
	// field that loses its entry can read its number wrong after a
	// language switch, so the cap is well above the fields of one window.
	capNumericText = 1024
)

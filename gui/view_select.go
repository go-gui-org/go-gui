package gui

import (
	"slices"
	"strings"
)

const selectDropdownMaxH float32 = 200

// selectSubheaderPrefix marks an Items string as a section subheader.
// Typed Options do not read it: a Label is shown as written, and
// NewSelectSubheading makes a subheader on that path (issue #809).
const selectSubheaderPrefix = "---"

// SelectOption is one entry of a Select or Combobox list. Label is the
// text the user sees; Value is what Selected, Value and OnSelect carry,
// so app state can hold a stable key ("typescript_node") and not the
// display text ("TypeScript (Node.js)").
type SelectOption struct {
	Label string
	Value string
	// Icon draws before the label in the dropdown row of a Select or a
	// Combobox. The zero value draws none. Unset fields take the row
	// text's size and color in the theme icon family (#1476).
	Icon IconCfg
	// Detail is a hint drawn at the far end of the dropdown row, in the
	// secondary text role. The closed field does not show it, and
	// type-ahead and the Combobox filter match the Label only. A detail that
	// does not fit is clipped.
	Detail string
	// isSubheading marks a section header row. It is unexported so the
	// only way to make one is NewSelectSubheading, the same rule as
	// ListboxOption.
	isSubheading bool
}

// NewSelectOption creates a SelectOption.
func NewSelectOption(label, value string) SelectOption {
	return SelectOption{Label: label, Value: value}
}

// NewSelectSubheading creates a section header row. It cannot be
// selected, and the arrow keys skip it.
func NewSelectSubheading(label string) SelectOption {
	return SelectOption{Label: label, isSubheading: true}
}

// optionCount is the number of rows: len(Items) when Items is set,
// else len(Options). Items is read in place and never copied into a
// []SelectOption, so a string list costs no allocation per frame and
// has no length cap, as the old Options []string path had none.
func (cfg *SelectCfg) optionCount() int {
	if len(cfg.Items) > 0 {
		return len(cfg.Items)
	}
	return len(cfg.Options)
}

// optionAt returns row i as a SelectOption, by value. An Items string
// is both label and value; a "---" prefix makes a subheader with the
// prefix removed. A bare "---" keeps its text, so the header is not
// blank. Typed Options are returned as written.
func (cfg *SelectCfg) optionAt(i int) SelectOption {
	if len(cfg.Items) == 0 {
		return cfg.Options[i]
	}
	item := cfg.Items[i]
	if label, ok := strings.CutPrefix(item, selectSubheaderPrefix); ok {
		if label == "" {
			label = item
		}
		return SelectOption{Label: label, isSubheading: true}
	}
	return SelectOption{Label: item, Value: item}
}

// selectShownLabel is the text shown for one selected value: its
// option's label, or the value itself when no option holds it. The
// fallback keeps a value that is not in the list visible (the data
// grid edits such cells). An unmatched "" shows nothing.
func (cfg *SelectCfg) selectShownLabel(value string) string {
	for i := range cfg.optionCount() {
		opt := cfg.optionAt(i)
		if !opt.isSubheading && opt.Value == value {
			return opt.Label
		}
	}
	return value
}

// fieldText is what the closed field shows for the selected values:
// their labels, comma-joined, skipping any that show as "". One value
// returns its label without an allocation. "" means no selection, so
// the caller shows the placeholder. A matched option with an empty
// value ("None") is a real selection and shows its label.
func (cfg *SelectCfg) fieldText() string {
	if len(cfg.Selected) == 1 {
		return cfg.selectShownLabel(cfg.Selected[0])
	}
	var b strings.Builder
	for _, v := range cfg.Selected {
		label := cfg.selectShownLabel(v)
		if label == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		b.WriteString(label)
	}
	return b.String()
}

// SelectCfg configures a select (dropdown) view.
type SelectCfg struct {
	// Label names this field. Empty renders exactly as before: no
	// wrapper and no extra shape. Set, it stacks above the field in
	// the theme's label role, and fills A11YLabel when that is unset.
	// See gui/field_label.go for the convention and why it is one.
	Label string
	// TextStyle styles the field text and the option rows. Zero takes the
	// theme default.
	TextStyle TextStyle
	// SubheadingStyle styles the subheader rows (NewSelectSubheading,
	// or an Items string with the "---" prefix). Zero takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	SubheadingStyle TextStyle
	// PlaceholderStyle styles the Placeholder text. Zero
	// takes the font, size and spacing of TextStyle. Your own text color
	// keeps its hue at the theme's placeholder alpha; the theme's text
	// color, or none, takes the theme's placeholder color.
	PlaceholderStyle TextStyle
	// OnSelect runs with the new list of selected Values when the user
	// picks an option, by click or by Enter on the highlighted row. A
	// single select reports that one Value and closes the list. With
	// SelectMultiple, a pick on a selected option removes it, one on any
	// other adds it, and the list stays open. The select keeps no
	// selection: pass the result back as Selected. Without OnSelect, a
	// pick does nothing. The EventCtx has no Layout.
	OnSelect func([]string, EventCtx)
	ID       string `gui:"auto"`
	// Placeholder is shown in the field while nothing is selected.
	Placeholder string
	// OnKeyDown receives the keys the select does not use itself:
	// Escape while the list is closed, for one. An open list's first
	// Escape closes the list and does not reach it.
	OnKeyDown func(EventCtx)

	A11YCfg
	// Selected holds the Value of each selected option.
	Selected []string
	// Items is a convenience field for simple string lists. Each
	// string becomes a SelectOption with Label==Value; a "---" prefix
	// makes a subheader. When set, Items takes precedence over Options.
	Items []string
	// Options lists the choices as label/value pairs. The field and
	// the dropdown show Label; Selected and OnSelect carry Value.
	Options []SelectOption
	// FloatZIndex orders the dropdown against other floats.
	FloatZIndex int
	// Padding insets the field text. Unset takes the theme default.
	Padding Padding
	// SizeBorder and Radius style the field's frame. Unset takes the
	// theme default.
	SizeBorder Border
	// Shadow draws a box shadow around the field. Nil draws none. The
	// pointer is passed as is, and the focus glow is drawn over it.
	// exportaudit:keep — caller-facing config (issue #1748)
	Shadow *BoxShadow
	Radius Radius
	// MinWidth and MaxWidth bound the field's width. With no MinWidth the
	// field is at least Theme.SizeFieldMinWidth wide; see NoMinWidthFloor.
	MinWidth float32
	MaxWidth float32
	// NoMinWidthFloor keeps the theme's field minimum width
	// (Theme.SizeFieldMinWidth) off a select with no MinWidth, as
	// InputCfg.NoMinWidthFloor does for an Input. For a select that
	// must fit a narrow fixed box, such as a data grid cell editor.
	NoMinWidthFloor bool
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	// Color is the field's resting fill. See Colors.
	Color Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors ColorSet
	// ColorSelect, when set, is the fill behind the highlighted option
	// row, in place of the theme's wash. ColorSelectSubtle below wins
	// over it. Unset keeps the theme's wash.
	ColorSelect Color
	// ColorSelectSubtle is the tint behind the highlighted option
	// row — the wash, never the full accent slab; focus is the ring,
	// not a second fill (visual-refresh §4.3). Unset takes the
	// theme's.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorSelectSubtle Color
	// Sizing is the field's size mode.
	Sizing Sizing
	// SelectMultiple lets the user select more than one option. The field
	// shows the selected labels joined with commas.
	SelectMultiple bool
	// NoWrap clips the field text to one line instead of wrapping. It
	// matters for multi-select, where the joined labels can be long. Zero
	// allows wrapping.
	// exportaudit:keep — caller-facing config (issue #372)
	NoWrap bool
	// Disabled stops the field from opening and taking input.
	Disabled bool
	// Invisible drops the select: it takes no space and draws nothing.
	Invisible bool

	// Sound overrides the theme's toggle (the field) and selection (an option) cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role,
	// which is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses both the field's and the options' sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool

	// noFocusRing drops the theme's focus glow from the field. Set only
	// by InputGroup, which draws focus on its own frame (#820).
	noFocusRing bool

	// list holds the sizes of the dropdown in the theme that builds it.
	// Set by GenerateLayout for the key handler, which runs later, when
	// the theme of a Themed subtree is gone.
	list selectListGeom
}

// selectView implements View for select (dropdown).
type selectView struct {
	cfg SelectCfg
}

// Select creates a select (dropdown) view.
//
// Use Select to pick one or many values from a fixed list, with
// optional subheadings to group it (SelectMultiple, NewSelectSubheading).
// Use Combobox instead to pick one value by typing to filter the list.
//
// Typing letters while a Select has focus moves the highlight to the next
// option whose label starts with them (type-ahead, #1582). While the
// list is open, keys typed within a second of each other build a longer
// prefix; a pause or a close starts a new search. A closed Select opens
// on a match and ignores a key that matches nothing. Type-ahead moves the highlight only: it does not
// filter the list or change the selection. Enter or a click picks the
// highlighted option.
func Select(cfg SelectCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go. Also with FocusDisabled: the dropdown takes an ID
	// scoped by this one, so two ID-less copies would otherwise both
	// claim "dropdown".
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("select")
			return Select(autoCfg)
		})
	}
	// Invisible maps to the singleton before the label wraps: the
	// factory used to build the containerView directly and bypass
	// container()'s invisible mapping, so a hidden field kept a
	// focusable shape with parked focus and live hover (#691).
	// The check sits after the auto-ID branch on purpose: a hidden
	// field with no ID must still take its count, or hiding it would
	// renumber every later field of its kind and move their state.
	if cfg.Invisible {
		return invisibleContainerView()
	}
	applySelectDefaults(&cfg)
	cfg.A11YLabel = a11yProseLabel(cfg.A11YLabel, cfg.Label)
	return labelledField(
		cfg.Label, cfg.TextStyle, HAlignLeft, cfg.Sizing,
		&selectView{cfg: cfg})
}

func (sv *selectView) GenerateLayout(w *Window) Layout {
	cfg := &sv.cfg
	cfg.list = selectListGeomFor(cfg, &guiTheme)
	dn := &defaultSelectStyle
	sizeBorder := cfg.SizeBorder.Or(dn.SizeBorder)
	radius := cfg.Radius.Or(dn.Radius)
	// Open/highlight state is keyed by the widget's effective ID, so two
	// selects written with the same leaf under different ID-bearing
	// panels do not share one dropdown. The dropdown itself is a child
	// of this widget's container, so its shape carries the plain
	// "dropdown" leaf and the framework joins it to the same string.
	id := w.EffID(cfg.ID)
	isOpen := StateReadOr(w, nsSelect, id, false)
	dropdownScrollID := ScopeID(id, "dropdown")
	colors := cfg.Colors

	// Empty is judged on the shown text, not on Selected[0]: an option
	// with an empty value ("None") is a real selection, and an
	// unmatched "" first in a multi-select must not hide the rest.
	selectedText := cfg.fieldText()
	empty := selectedText == ""
	clip := cfg.SelectMultiple && cfg.NoWrap

	txt := cfg.Placeholder
	if !empty {
		txt = selectedText
	}
	txtStyle := cfg.PlaceholderStyle
	if !empty {
		txtStyle = cfg.TextStyle
	}
	wrapMode := TextModeSingleLine
	if cfg.SelectMultiple && !cfg.NoWrap {
		wrapMode = TextModeWrap
	}

	// A wrapping multi-select is excluded from the optical correction:
	// its label is a block whose lines after the first are placed by the
	// text layout, so there is no single centred line to correct. Same
	// exclusion Input makes for multiline. The single-line label carries
	// the amend on its own wrapper below.
	label := Text(TextCfg{
		Text:      txt,
		TextStyle: txtStyle,
		Mode:      wrapMode,
	})

	content := make([]View, 0, 4)
	if wrapMode == TextModeSingleLine {
		// The label sits in a clipping fill Row, not directly in the
		// field. A single-line Text pins its MinWidth to the measured
		// string, so a value wider than MaxWidth cannot shrink and used
		// to push the arrow out past the border. A Clip container drops
		// its children's MinWidth floor (layoutWidths), so this wrapper
		// shrinks to what the arrow leaves and clips the overflow. It
		// fills the free space too, which is what the spacer Row did.
		content = append(content, Row(ContainerCfg{
			Sizing:  FillFit,
			Padding: NoPadding,
			// Scaffolding, not a box: a theme border here would add its
			// own inset and grow the field.
			SizeBorder:  NoBorder,
			Clip:        true,
			AmendLayout: selectLabelAmend,
			Content:     []View{label},
		}))
	} else {
		// Wrapping label: it is a block, and its height — not its width
		// — is what has to give, so it stays a direct child with the
		// spacer beside it.
		content = append(content,
			label,
			Row(ContainerCfg{
				Sizing:  FitFill,
				Padding: NoPadding,
			}),
		)
	}
	content = append(content, disclosureArrow(isOpen, cfg.TextStyle))

	if isOpen {
		highlightedIdx := StateReadOr(
			w, nsSelectHL, id, 0)
		n := cfg.optionCount()
		options := make([]View, 0, n)
		// Every icon takes the width of the widest one, so the labels
		// line up (#1520).
		iconWidth := selectIconColumn(cfg, w)
		for i := range n {
			option := cfg.optionAt(i)
			if option.isSubheading {
				options = append(options,
					selectSubHeaderView(cfg, option.Label))
			} else {
				options = append(options,
					selectOptionView(cfg, id, option, i,
						i == highlightedIdx, iconWidth))
			}
		}
		content = append(content, Column(ContainerCfg{
			// Composed from the resolved ID, not a relative leaf: an
			// auto-ID select opens no scope (#881), so "dropdown"
			// alone would collide between two ID-less selects and
			// miss the scroll key above.
			ID:          dropdownScrollID,
			Shadow:      dn.Shadow,
			SizeBorder:  BorderPx(sizeBorder),
			Radius:      RadiusPx(radius),
			ColorBorder: colors.Border,
			Color:       colors.Base,
			MinHeight:   50,
			MaxHeight:   selectDropdownMaxH,
			MinWidth:    cfg.MinWidth,
			MaxWidth:    cfg.MaxWidth,
			Float:       true,
			// At least as wide as the field, like a native combobox
			// (#1155).
			floatMinAnchorWidth: true,
			FloatAutoFlip:       true,
			FloatAnchor:         FloatBottomLeft,
			FloatTieOff:         FloatTopLeft,
			FloatOffsetY:        -sizeBorder,
			FloatZIndex:         cfg.FloatZIndex,
			Scrollable:          true,
			Padding:             cfg.list.padding,
			Spacing:             NoSpacing,
			Content:             options,
			// The panel owns the pointer over it; see popupPanelOnHover.
			hoverStatic: true,
			OnHover:     popupPanelOnHover,
		}))
	}

	// Build the outer row layout directly.
	// Two cues, two roles. Clicking the field opens or closes the
	// dropdown, so it names what the click is about to do; clicking an
	// option picks one of several, so it is a selection (issue #467).
	fieldThemeCue := guiTheme.Sounds.ToggleOn
	if isOpen {
		fieldThemeCue = guiTheme.Sounds.ToggleOff
	}
	fieldSound := resolveSoundCue(
		fieldThemeCue, cfg.Sound, cfg.SoundDisabled)

	ccfg := ContainerCfg{
		ID:        cfg.ID,
		Focusable: !cfg.FocusDisabled,
		Clip:      clip,
		A11YRole:  AccessRoleCombobox,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yProseLabel(cfg.A11YLabel, cfg.Placeholder),
			A11YDescription: cfg.A11YDescription,
		},
		Color:       colors.Base,
		ColorBorder: colors.Border,
		SizeBorder:  BorderPx(sizeBorder),
		Radius:      RadiusPx(radius),
		Shadow:      cfg.Shadow,
		Padding:     cfg.Padding,
		Sizing:      cfg.Sizing,
		MinWidth:    cfg.MinWidth,
		MaxWidth:    cfg.MaxWidth,
		Disabled:    cfg.Disabled,
		Invisible:   cfg.Invisible,
		axis:        axisLeftToRight,
		VAlign:      VAlignMiddle,
		// The label takes the optical correction on its own wrapper
		// above (issue #346); the arrow is wrapped in its own row and
		// carries its own nudge. Nothing here is a direct text child,
		// so the field itself only draws the focus ring.
		// The field has no hover pass, so the focus fill it paints is
		// exactly pick({focused}) plus the ring. An open dropdown
		// closes when focus leaves the field (#1181).
		AmendLayout: dropdownBlurAmend(id, isOpen,
			selectFocusAmend(colors, cfg.noFocusRing), selectClose),
		Sound:     fieldSound,
		OnKeyDown: makeSelectOnKeyDown(&sv.cfg, id, dropdownScrollID),
		// Type-ahead (#1582): typed characters move the highlight.
		OnChar: makeSelectOnChar(&sv.cfg, id, dropdownScrollID),
		OnClick: func(ctx EventCtx) {
			// Consumed, or a FocusDisabled field, which takes no focus
			// to mark the press handled, has its open undone by the
			// window's unhandled-press cleanup in the same press, and
			// the press blurs the focused widget (#1183).
			ctx.Consume()
			ss := StateMap[string, bool](
				ctx.Window, nsSelect, capModerate)
			// Default false: absent entry means "not selected", toggle correct.
			cur := ss.GetOr(id, false)
			ss.Clear()
			if !cur {
				ss.Set(id, true)
				sh := StateMap[string, int](
					ctx.Window, nsSelectHL, capModerate)
				sh.Set(id, selectInitialHighlight(cfg))
				selectTypeaheadClear(id, ctx.Window)
				// Open with focus, as Combobox does. An accessibility
				// press runs OnClick without the press walk's focus
				// take, and the blur dismiss would close an unfocused
				// list the next frame (#1181).
				if !cfg.FocusDisabled {
					ctx.Window.SetFocus(id)
				}
			}
		},
	}
	ccfg.clickButton = clickLeftOnly
	return generateViewLayout(&containerView{
		cfg:     ccfg,
		content: content,
	}, w)
}

// selectClose closes the dropdown of the select keyed by id.
func selectClose(id string, w *Window) {
	StateMap[string, bool](w, nsSelect, capModerate).Delete(id)
	w.InvalidateLayout()
}

// selectLabelAmend centres the closed-field label on the face's cap
// band, then grows the clipping wrapper by the applied shift. The
// shift moves the text box down past the wrapper's bottom, and the
// wrapper must clip (so a value wider than MaxWidth cannot push the
// arrow out), which cut the descender of labels like "Cogs". Growing
// the wrapper keeps the text inside the clip rect cut after this pass,
// while the field's own height is unchanged: the growth lands in the
// field's padding.
func selectLabelAmend(ctx EventCtx) {
	layout := ctx.Layout
	if layout == nil || layout.Shape == nil || len(layout.Children) == 0 {
		return
	}
	// The wrapper holds exactly one child, the label, so no per-frame
	// allocation to track the shift.
	txt := layout.Children[0].Shape
	if txt == nil {
		OpticalCenterLabelText(ctx)
		return
	}
	before := txt.Y
	OpticalCenterLabelText(ctx)
	if shift := txt.Y - before; shift > 0 {
		layout.Shape.Height += shift
	}
}

// selectOptionView builds a single option row.
func selectOptionView(
	cfg *SelectCfg, id string, option SelectOption, index int,
	highlighted bool, iconWidth float32,
) View {
	selectMultiple := cfg.SelectMultiple
	onSelect := cfg.OnSelect
	selectArray := cfg.Selected
	// The row fill goes through pick, so the order is the one every
	// widget uses and is not written here by hand (#741, #747). The
	// keyboard highlight is the focus state, the pointer the hover
	// state; both paint the subtle wash, not the full accent slab
	// (visual-refresh §4.3), so the label and check mark stay in the
	// body text color — a tint needs no paired foreground.
	// Selected stays unset: selection is a check mark, not a fill.
	rowColors := ColorSet{
		Base:  ColorTransparent,
		Hover: cfg.ColorSelectSubtle,
		Focus: cfg.ColorSelectSubtle,
	}
	optColor, _ := rowColors.pick(stateFlags{focused: highlighted})
	// Computed here, not in OnHover: the closure then holds one
	// Color, not the whole set.
	optHoverColor, _ := rowColors.pick(stateFlags{
		focused: highlighted, hovered: true,
	})

	checkColor := ColorTransparent
	value := option.Value
	if slices.Contains(cfg.Selected, value) {
		checkColor = cfg.TextStyle.Color
	}

	optionSound := resolveSoundCue(
		guiTheme.Sounds.Selection, cfg.Sound, cfg.SoundDisabled)

	content := []View{
		Row(ContainerCfg{
			Padding: PadVH(2, 0), // ergonomics-audit:spacing — checkmark optical nudge
			Content: selectOptionContent(cfg, option, checkColor, iconWidth),
		}),
	}
	// A row with no detail keeps the one child.
	if option.Detail != "" {
		// Unset on purpose: the label row sets no border, so it takes the
		// theme's, and the two texts must reserve the same.
		var themeBorder Border
		content = append(content, rowDetailView(option.Detail,
			themedRole(cfg.TextStyle, guiTheme.TextStyleSecondary),
			PadVH(2, 0), themeBorder)) // ergonomics-audit:spacing — same as the label row
	}

	return Row(ContainerCfg{
		Color:   optColor,
		Padding: NewPadding(0, guiTheme.PaddingSmall.Right, 0, 1),
		Sizing:  FillFit,
		Sound:   optionSound,
		Content: content,
		OnClick: func(ctx EventCtx) {
			ctx.Consume()
			if onSelect == nil {
				return
			}
			ss := StateMap[string, bool](
				ctx.Window, nsSelect, capModerate)
			var s []string
			if selectMultiple {
				s = listboxNextSelectedIDs(
					selectArray, value, true)
			} else {
				ss.Clear()
				s = []string{value}
			}
			onSelect(s, EventCtx{nil, ctx.Event, ctx.Window})
		},
		// Paints and records the option, never the position (#973).
		hoverStatic: true,
		OnHover: func(ctx EventCtx) {
			ctx.Window.setMouseCursor(CursorPointingHand)
			// Hover paints the same subtle wash as the keyboard
			// highlight (visual-refresh §4.3); hover wins over
			// focus in pick, and both slots hold the wash.
			ctx.Layout.Shape.Color = optHoverColor
			sh := StateMap[string, int](
				ctx.Window, nsSelectHL, capModerate)
			// Default 0: absent entry gets zero index, checked immediately.
			cur := sh.GetOr(id, 0)
			if cur != index {
				sh.Set(id, index)
				// Generation painted the old highlight, and option rows
				// carry no ID, so no hover-target change rebuilds. Without
				// this the old row keeps its wash beside this one (#1004).
				ctx.Window.InvalidateLayout()
			}
		},
	})
}

// selectIconColumn returns the width of the widest option icon, or 0
// when no option has an icon. A section heading draws no icon, so it
// is not measured.
func selectIconColumn(cfg *SelectCfg, w *Window) float32 {
	iconBase := textIconStyle(cfg.TextStyle)
	var widest float32
	for i := range cfg.optionCount() {
		option := cfg.optionAt(i)
		if option.isSubheading || option.Icon.isZero() {
			continue
		}
		widest = max(widest, iconSlotWidth(option.Icon, iconBase, w))
	}
	return widest
}

// selectOptionContent is an option row's check mark, optional icon
// and label. The icon sits between the check and the label, in the
// theme icon family at the label's size and color (#1476). iconWidth
// is the icon column (selectIconColumn): every icon takes it, and an
// option with no icon keeps it empty, so the labels line up (#1520).
func selectOptionContent(
	cfg *SelectCfg, option SelectOption, checkColor Color,
	iconWidth float32,
) []View {
	check := Text(TextCfg{
		Text: "✓",
		TextStyle: TextStyle{
			Color: checkColor,
			Size:  cfg.TextStyle.Size,
		},
	})
	label := Text(TextCfg{
		Text:      option.Label,
		TextStyle: cfg.TextStyle,
	})
	if option.Icon.isZero() {
		if iconWidth > 0 {
			return []View{check, iconColumnSpacer(iconWidth), label}
		}
		return []View{check, label}
	}
	return []View{check,
		iconSlot(option.Icon, textIconStyle(cfg.TextStyle), iconWidth), label}
}

// selectSubHeaderView builds a section header row. The heading uses the
// same two Rows and left padding as selectOptionView, so its text starts
// where the option labels start, with any theme border width. The rows
// also reserve the same space below the heading as above the next label,
// which keeps the rule centred between the two (#1463).
func selectSubHeaderView(cfg *SelectCfg, label string) View {
	return Column(ContainerCfg{
		Padding:    NewPadding(guiTheme.PaddingSmall.Top, 0, 0, 0),
		Sizing:     FillFit,
		Spacing:    NoSpacing,
		SizeBorder: NoBorder,
		Content: []View{
			Row(ContainerCfg{
				Padding: NewPadding(0, guiTheme.PaddingSmall.Right, 0, 1),
				Sizing:  FillFit,
				Content: []View{
					Row(ContainerCfg{
						Padding: PadVH(2, 0), // ergonomics-audit:spacing — same as selectOptionView
						// Keep a smaller heading's bottom at the row bottom,
						// so the option-sized check adds space above it, not
						// between it and the rule.
						VAlign: VAlignBottom,
						Content: []View{
							// An unseen check mark keeps the option indent.
							Text(TextCfg{
								Text: "✓",
								TextStyle: TextStyle{
									Color: ColorTransparent,
									Size:  cfg.TextStyle.Size,
								},
							}),
							Text(TextCfg{
								Text:      label,
								TextStyle: cfg.SubheadingStyle,
							}),
						},
					}),
				},
			}),
			// A divider, so the theme's separator color: the text color
			// drew a full-contrast line across the dropdown.
			Separator(SeparatorCfg{
				Inset: NewPadding(PadXSmall, guiTheme.PaddingMedium.Right,
					PadXSmall, guiTheme.PaddingMedium.Left),
			}),
		},
	})
}

// selectInitialHighlight returns the index of the option holding the
// first selected value, or 0 if none match.
func selectInitialHighlight(cfg *SelectCfg) int {
	return max(selectSelectedIndex(cfg), 0)
}

// selectSelectedIndex returns the index of the option holding the first
// selected value, or -1 if none match. Type-ahead needs the -1: with no
// selection its search must start at row 0, not after it.
func selectSelectedIndex(cfg *SelectCfg) int {
	if len(cfg.Selected) > 0 {
		for i := range cfg.optionCount() {
			opt := cfg.optionAt(i)
			if !opt.isSubheading && opt.Value == cfg.Selected[0] {
				return i
			}
		}
	}
	return -1
}

func applySelectDefaults(cfg *SelectCfg) {
	d := &defaultSelectStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	// A caller-set ColorSelect is an explicit override and wins over
	// the theme's wash (subtleSlot). Resolved before the theme fill
	// below, so IsSet still tells caller-set from theme-set.
	subtleSlot(&cfg.ColorSelectSubtle, cfg.ColorSelect, d.ColorSelectSubtle)
	if !cfg.ColorSelect.IsSet() {
		cfg.ColorSelect = d.ColorSelect
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = d.Padding
	}
	if cfg.MinWidth == 0 && !cfg.NoMinWidthFloor {
		cfg.MinWidth = d.MinWidth
	}
	if cfg.MaxWidth == 0 {
		cfg.MaxWidth = d.MaxWidth
	}

	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = d.textStyleNormal
	}
	if cfg.SubheadingStyle == (TextStyle{}) {
		cfg.SubheadingStyle = d.subheadingStyle
	}
	if cfg.PlaceholderStyle == (TextStyle{}) {
		cfg.PlaceholderStyle = fieldPlaceholderStyle(
			cfg.TextStyle, d.PlaceholderStyle)
	}
}

// selectFocusAmend is the field's focus appearance: the focus fill and
// border, plus the theme's ring unless noFocusRing drops it.
func selectFocusAmend(colors ColorSet, noFocusRing bool) func(EventCtx) {
	if noFocusRing {
		return focusRingAmendRing(colors.Focus, colors.BorderFocus, nil)
	}
	return focusRingAmend(colors.Focus, colors.BorderFocus)
}

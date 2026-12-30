package main

import (
	"strconv"

	"github.com/go-gui-org/go-gui/gui"
)

// Sizes that several views share.
const (
	controlHeight = 32
	pillHeight    = 22
	dotSize       = 8
)

// ui is what the views draw with during one frame: the installed theme
// and its extra colors, the app state and the size of the window.
type ui struct {
	gui.Theme
	palette
	quiet         gui.TextStyle // small text in the secondary color
	app           *App
	w             *gui.Window
	width, height float32
}

// newUI is for view generation, where gui.CurrentTheme follows a
// gui.Themed subtree.
func newUI(w *gui.Window) *ui { return newUIWith(w, gui.CurrentTheme()) }

// newUIWith is for event handlers, which pass w.Theme().
func newUIWith(w *gui.Window, theme gui.Theme) *ui {
	width, height := w.WindowSize()
	extra, _ := gui.Ext[palette](theme)
	return &ui{
		Theme:   theme,
		palette: extra,
		quiet:   tint(theme.TextStyleBodySmall, theme.TextStyleSecondary.Color),
		app:     gui.State[App](w),
		w:       w,
		width:   float32(width),
		height:  float32(height),
	}
}

// act is a click handler that runs do and consumes the click.
func act(do func(*gui.Window)) func(gui.EventCtx) {
	return func(ctx gui.EventCtx) {
		do(ctx.Window)
		ctx.Consume()
	}
}

// bare is c without the border, padding and gap that a container takes
// from the theme. What c names stays.
func bare(c gui.ContainerCfg) gui.ContainerCfg {
	if !c.SizeBorder.IsSet() {
		c.SizeBorder = gui.NoBorder
	}
	if !c.Padding.IsSet() {
		c.Padding = gui.NoPadding
	}
	if !c.Spacing.IsSet() {
		c.Spacing = gui.NoSpacing
	}
	return c
}

// line is the config of a row whose views are centered on each other.
func line(c gui.ContainerCfg) gui.ContainerCfg {
	c.VAlign = gui.VAlignMiddle
	c.AmendLayout = gui.OpticalCenterLabelText
	return bare(c)
}

// row takes the whole width.
func row(spacing gui.Spacing, views ...gui.View) gui.View {
	return gui.Row(line(gui.ContainerCfg{
		Sizing: gui.FillFit, Spacing: spacing, Content: views,
	}))
}

// hug is a row that is only as wide as its views.
func hug(spacing gui.Spacing, views ...gui.View) gui.View {
	return gui.Row(line(gui.ContainerCfg{Spacing: spacing, Content: views}))
}

// fixed is a row with a width of its own.
func fixed(width float32, views ...gui.View) gui.View {
	return gui.Row(line(gui.ContainerCfg{
		Width: width, Sizing: gui.FixedFit, Content: views,
	}))
}

// column takes the whole width.
func column(spacing gui.Spacing, views ...gui.View) gui.View {
	return gui.Column(bare(gui.ContainerCfg{
		Sizing: gui.FillFit, Spacing: spacing, Content: views,
	}))
}

// inset is a column with the padding of a card.
func (u *ui) inset(spacing gui.Spacing, views ...gui.View) gui.View {
	return gui.Column(bare(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Padding: u.PaddingMedium,
		Spacing: spacing,
		Content: views,
	}))
}

// centered puts v in the middle of a box.
func centered(width, height float32, v gui.View) gui.View {
	return gui.Row(line(gui.ContainerCfg{
		Width:   width,
		Height:  height,
		Sizing:  gui.FixedFixed,
		HAlign:  gui.HAlignCenter,
		Content: []gui.View{v},
	}))
}

// at places v inside a gui.Canvas.
func at(x, y float32, v gui.View) gui.View {
	return gui.Row(bare(gui.ContainerCfg{X: x, Y: y, Content: []gui.View{v}}))
}

// outdent lets v stand out of its container, so that the text of a
// button without a frame lines up with the text around it.
func outdent(left, right float32, v gui.View) gui.View {
	return gui.Row(bare(gui.ContainerCfg{
		Padding: gui.NewPadding(0, -right, 0, -left),
		Content: []gui.View{v},
	}))
}

// space takes the room that the other views of a row or column leave.
func space() gui.View {
	return gui.Row(bare(gui.ContainerCfg{Sizing: gui.FillFill}))
}

func rule() gui.View { return gui.Separator(gui.SeparatorCfg{}) }

func label(text string, style gui.TextStyle) gui.View {
	return gui.Text(gui.TextCfg{Text: text, TextStyle: style})
}

// cut is a label that takes the room there is and ends in an ellipsis.
func cut(text string, style gui.TextStyle) gui.View {
	return gui.Text(gui.TextCfg{Text: text, TextStyle: style, Ellipsis: true})
}

// tint is style in another color.
func tint(style gui.TextStyle, c gui.Color) gui.TextStyle {
	style.Color = c
	return style
}

// twoLines is a name with a quieter line below it.
func (u *ui) twoLines(name, sub string) gui.View {
	return column(gui.SpacingTight,
		cut(name, u.TextStyleTitleSmall), cut(sub, u.quiet))
}

// card is a panel with a hairline border and a soft shadow.
func (u *ui) card(views ...gui.View) gui.ContainerCfg {
	return gui.ContainerCfg{
		Sizing:       gui.FillFit,
		Color:        u.ColorPanel,
		ColorBorder:  u.ColorBorder,
		SizeBorder:   gui.BorderThin,
		Radius:       gui.RadiusLarge,
		Shadow:       u.shadow(),
		Padding:      gui.NoPadding,
		Spacing:      gui.NoSpacing,
		Clip:         true,
		ClipContents: true,
		Content:      views,
	}
}

func (u *ui) shadow() *gui.BoxShadow {
	return &gui.BoxShadow{Color: u.shade, OffsetY: 1, BlurRadius: 3}
}

// sheet is a card with a title and parts with rules between them. end is
// at the right of the title and may be nil.
func (u *ui) sheet(title string, end gui.View, parts ...gui.View) gui.ContainerCfg {
	head := []gui.View{label(title, u.TextStyleTitleSmall), space()}
	if end != nil {
		head = append(head, end)
	}
	views := []gui.View{u.listRow(48, head...)}
	for _, part := range parts {
		views = append(views, rule(), part)
	}
	return u.card(views...)
}

// listRow is a row of a sheet.
func (u *ui) listRow(height float32, views ...gui.View) gui.View {
	return gui.Row(line(gui.ContainerCfg{
		Height:  height,
		Sizing:  gui.FillFixed,
		Padding: gui.PadVH(0, u.PaddingMedium.Left),
		Spacing: gui.SpacingMedium,
		Content: views,
	}))
}

// cardPair puts two cards of the same height next to each other, or
// below each other where the room is small.
func (u *ui) cardPair(room float32, left, right gui.ContainerCfg) gui.View {
	if room < twoCards {
		return column(gui.SpacingLarge, gui.Column(left), gui.Column(right))
	}
	left.Sizing, right.Sizing = gui.FillFill, gui.FillFill
	return gui.Row(bare(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingLarge,
		Content: []gui.View{gui.Column(left), gui.Column(right)},
	}))
}

// tone is what a badge or an icon says about its subject.
type tone int

const (
	toneNone tone = iota
	toneGood
	toneWarn
	toneBad
	toneQuiet
	toneAccent
)

// tone returns the colors of the text and of the area behind it.
func (u *ui) tone(t tone) (text, area gui.Color) {
	switch t {
	case toneGood:
		return u.TextStyleSuccess.Color, u.ColorSuccessSubtle
	case toneWarn:
		return u.TextStyleWarning.Color, u.ColorWarningSubtle
	case toneBad:
		return u.TextStyleError.Color, u.ColorErrorSubtle
	case toneQuiet:
		return u.TextStyleSecondary.Color, u.ColorActive
	case toneAccent:
		return u.TextStyleLink.Color, u.ColorAccentSubtle
	default:
		return u.TextStyleBody.Color, u.ColorActive
	}
}

// edge is the hairline around an area, in the color of its text.
func edge(text gui.Color) gui.Color { return text.WithOpacity(0.16) }

// pill is a small tinted area with a hairline border.
func (u *ui) pill(text, area gui.Color, views ...gui.View) gui.View {
	return gui.Row(line(gui.ContainerCfg{
		Height:      pillHeight,
		Sizing:      gui.FitFixed,
		Color:       area,
		ColorBorder: edge(text),
		SizeBorder:  gui.BorderThin,
		Radius:      gui.RadiusSmall,
		Padding:     gui.PadVH(0, u.PaddingSmall.Left),
		Spacing:     gui.SpacingSmall,
		Content:     views,
	}))
}

// badge is a bordered gui.Badge. A tone with a status takes the tinted
// form of its variant.
func (u *ui) badge(text string, t tone) gui.View {
	cfg := gui.BadgeCfg{
		Label:      text,
		TextStyle:  u.TextStyleBodySmall.Bold(),
		SizeBorder: gui.BorderThin,
		Fill:       gui.BadgeFillTinted,
	}
	switch t {
	case toneGood:
		cfg.Variant = gui.BadgeSuccess
	case toneWarn:
		cfg.Variant = gui.BadgeWarning
	case toneBad:
		cfg.Variant = gui.BadgeError
	case toneAccent:
		cfg.Variant = gui.BadgeInfo
	default:
		// No status to tint: a solid badge in the colors of the tone.
		cfg.Fill = gui.BadgeFillSolid
		cfg.TextStyle.Color, cfg.Color = u.tone(t)
		return gui.Badge(cfg)
	}
	// An unset text color lets the badge adjust the label to read on the
	// tint.
	cfg.TextStyle.Color = gui.Color{}
	return gui.Badge(cfg)
}

// tile is an icon on a tinted square.
func (u *ui) tile(path string, size float32, t tone) gui.View {
	fg, area := u.tone(t)
	return gui.Row(line(gui.ContainerCfg{
		Width:       size,
		Height:      size,
		Sizing:      gui.FixedFixed,
		Color:       area,
		ColorBorder: edge(fg),
		SizeBorder:  gui.BorderThin,
		Radius:      gui.RadiusSmall,
		HAlign:      gui.HAlignCenter,
		Content:     []gui.View{icon(path, size*0.6, fg)},
	}))
}

// block is a filled box of a chart with slightly rounded corners.
func block(width, height float32, c gui.Color) gui.View {
	return gui.Row(bare(gui.ContainerCfg{
		Width:  width,
		Height: height,
		Sizing: gui.FixedFixed,
		Color:  c,
		Radius: gui.RadiusPx(min(width, height) / 6),
	}))
}

func dot(c gui.Color) gui.View {
	return gui.Row(bare(gui.ContainerCfg{
		Width:  dotSize,
		Height: dotSize,
		Sizing: gui.FixedFixed,
		Color:  c,
		Radius: gui.RadiusPx(dotSize / 2),
	}))
}

// tagRow shows as many tags as fit in width, and how many more there are.
func (u *ui) tagRow(names []string, width float32) gui.View {
	const more = 40 // room for the pill that counts the rest
	style := u.TextStyleBodySmall
	frame := 2*u.PaddingSmall.Left + dotSize + u.SpacingSmall
	var views []gui.View
	for i, name := range names {
		need := u.textWidth(name, style) + frame
		reserve := float32(0)
		if i < len(names)-1 {
			reserve = more + u.SpacingTight
		}
		if need+reserve > width {
			rest := "+" + strconv.Itoa(len(names)-i)
			views = append(views, u.pill(u.neutral, u.ColorActive, label(rest, style)))
			break
		}
		width -= need + u.SpacingTight
		c := u.tagColor(name)
		views = append(views, u.pill(c, u.ColorActive, dot(c), label(name, style)))
	}
	return hug(gui.SpacingTight, views...)
}

func (u *ui) textWidth(text string, style gui.TextStyle) float32 {
	if m := u.w.TextMeasurer(); m != nil {
		return m.TextWidth(text, style)
	}
	return float32(len(text)) * style.Size / 2 // in a test without fonts
}

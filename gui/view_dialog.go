package gui

import "cmp"

// DialogType identifies the kind of dialog.
type DialogType uint8

// DialogType constants.
const (
	DialogMessage DialogType = iota
	DialogConfirm
	DialogPrompt
	DialogCustom
	// DialogAlert is a message dialog with a severity icon (AlertLevel)
	// beside the title and one OK button. Window.Alert builds one.
	DialogAlert
	// DialogDrawer is a panel on one window edge. Window.Drawer builds one.
	DialogDrawer
)

// DialogButton identifies which button of a confirm dialog receives
// initial keyboard focus. The zero value (DialogButtonNo) keeps the safe
// default for destructive actions.
// exportaudit:keep — caller-facing config (issue #372)
type DialogButton uint8

// DialogButton constants.
const (
	// exportaudit:keep — caller-facing config (issue #372)
	DialogButtonNo DialogButton = iota
	// exportaudit:keep — caller-facing config (issue #372)
	DialogButtonYes
)

const dialogBaseFocusID = "__gui_dialog__"

// DialogCfg configures a modal dialog.
type DialogCfg struct {
	// TitleTextStyle styles the dialog title. Zero takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	TitleTextStyle TextStyle
	// TextStyle styles the body text. Zero takes the theme default.
	TextStyle TextStyle

	// OnOkYes runs after the OK button of a DialogMessage, or the Yes
	// button of a DialogConfirm, closes the dialog. The dialog is
	// already dismissed when it runs.
	OnOkYes func(*Window)
	// OnCancelNo runs after the No button of a DialogConfirm or the
	// Cancel button of a DialogPrompt closes the dialog. Escape runs it
	// too, for every dialog type, unless EscapeDisabled is set, so
	// a DialogMessage with no cancel button still calls it.
	OnCancelNo func(*Window)
	// OnReply runs with the text of a DialogPrompt after OK closes the
	// dialog. OK is disabled while the text is empty.
	OnReply func(string, *Window)

	Title string

	// OkYesLabel names the confirm button: OK of a DialogMessage,
	// DialogAlert or DialogPrompt, and Yes of a DialogConfirm. Empty
	// takes the current locale's string. DialogCustom and DialogDrawer
	// ignore it.
	OkYesLabel string
	// CancelNoLabel names the other button: No of a DialogConfirm and
	// Cancel of a DialogPrompt. Empty takes the current locale's string.
	// The other types have no such button and ignore it.
	CancelNoLabel string

	// Body is the message. It is drawn for every type but DialogCustom.
	// Ctrl+C (Cmd+C on macOS) copies it, for every type including
	// DialogCustom.
	Body string
	// Reply is the starting text of a DialogPrompt.
	Reply string
	ID    string

	// CustomView builds the body of a DialogCustom dialog. The dialog
	// calls it on every frame while it shows, so content that reads
	// window state (State[T](w)) stays current.
	CustomView func(*Window) View

	// Padding insets the content from the border. Unset takes the theme
	// default.
	Padding Padding
	// SizeBorder is the border width. Unset takes the theme default.
	SizeBorder Border

	// MinWidth and MaxWidth default to the theme's dialogStyle bounds.
	// A MinWidth above the theme MaxWidth raises the max to match when
	// MaxWidth is unset. Both are ignored when Width is set (issue #708).
	MinWidth Opt[float32]
	MaxWidth Opt[float32]

	// Radius rounds the dialog's corners. Unset takes the theme default.
	Radius Radius

	// Width, when positive, fixes the dialog width. Zero sizes the
	// width to the content, within MinWidth and MaxWidth.
	Width float32
	// Height, when positive, fixes the dialog height. Content taller
	// than Height is not clipped, so give tall custom content its own
	// scroll container. Zero sizes the height to the content.
	Height float32
	// MinHeight and MaxHeight bound the height when Height is zero.
	MinHeight float32
	MaxHeight float32

	// FocusID is the ID of the widget that gets keyboard focus when
	// the dialog opens. The dialog moves focus back to it when
	// something outside the dialog takes focus.
	//
	// The built-in types give this ID to their own control: the OK
	// or No button, or the prompt's input (DefaultButton can pick
	// Yes instead). Leave it empty there unless the app needs to
	// name that control.
	//
	// For DialogCustom, set it to the ID of a focusable widget in
	// CustomView, spelled as that widget's Cfg spells it. That works
	// when no container with an ID sits between the widget and the
	// dialog. When FocusID is empty or names no widget that can take
	// focus (a disabled one counts as none, and so does one on the
	// turned-away face of a FlipPanel), focus goes to the dialog's
	// first tab stop, or to no widget when the dialog has none
	// (#1242).
	FocusID    string
	oldFocusID string
	// Color and ColorBorder are the fill and border of the dialog. Unset
	// takes the theme default.
	Color       Color
	ColorBorder Color
	// DialogType picks the body. The zero value is DialogMessage.
	DialogType DialogType
	// AlignButtons places the button row. The zero value, HAlignStart,
	// takes the theme default.
	AlignButtons HorizontalAlign // ergonomics-audit:opt-plain — zero (HAlignStart) is the natural default; no distinct unset behavior

	// OkYesVariant styles the confirm button, the one OkYesLabel names.
	// ButtonDanger marks a destructive action. The zero value is the
	// plain button. The other button stays plain.
	OkYesVariant ButtonVariant

	// DefaultButton selects which confirm-dialog button gets initial
	// keyboard focus (so Enter/Space activate it). Defaults to
	// DialogButtonNo, preserving the safe default for destructive
	// actions. Ignored for non-confirm dialog types.
	// exportaudit:keep — caller-facing config (issue #372)
	DefaultButton DialogButton

	// Sound overrides the theme's click cue for every dialog button.
	// SoundNone (the zero value) takes Theme.Sounds.Click, which is
	// itself silent unless the app opted in (issue #446). All five
	// buttons take the same role: dismissing a dialog is an
	// activation, not a rejection (issue #467).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses this dialog's sounds — every button and
	// the open cue — regardless of the theme and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool

	// EscapeDisabled stops the Escape key from closing the dialog.
	// Set it for progress dialogs that close only with
	// DialogDismiss (issue #909).
	// exportaudit:keep — caller-facing config (issue #909)
	EscapeDisabled bool

	// ClickOutsideDismiss closes the dialog on a left click or a tap
	// outside it, and then runs OnCancelNo, as Escape does. It is off by
	// default, because a stray click would cancel a prompt and lose the
	// typed text. A press on a dropdown, a menu or a toast above the
	// dialog is not outside. It is independent of EscapeDisabled.
	// Window.Drawer ignores it: see DrawerCfg.ClickOutsideDisabled.
	// exportaudit:keep — caller-facing config (issue #1724)
	ClickOutsideDismiss bool

	// CurtainColor dims the window behind the dialog. Unset paints no
	// curtain, which keeps every existing dialog as it was. Window.Alert
	// sets the theme backdrop color. The curtain only paints: a press
	// outside the dialog reaches nothing under it, with or without one.
	// What such a press does is set by ClickOutsideDismiss.
	CurtainColor Color

	// AlertLevel picks the icon and its color for a DialogAlert. The zero
	// value is AlertInfo. Other dialog types ignore it.
	AlertLevel NativeAlertLevel

	// unexported
	visible bool
	// drawer fields, set by Window.Drawer for a DialogDrawer.
	drawerEdge     DrawerEdge
	drawerSize     float32
	curtainDismiss bool
	onCurtain      func(*Window)
	// drawerHidden is how far the panel is off its edge: 1 hidden, 0 at rest,
	// which is the zero value. drawerSeq names this drawer, so a slide that
	// outlives it cannot move or close a later dialog. drawerClosing is set
	// while the exit slide runs. drawerStill marks a drawer with no slide
	// (reduced motion): it closes at once.
	drawerHidden  float32
	drawerSeq     uint64
	drawerClosing bool
	drawerStill   bool
	// interactionCut is set once fixupInteractionLocked has ended the
	// gestures and popups begun under this dialog. Dialog stores a fresh
	// cfg, so each dialog shown gets its own cut, and state started
	// inside the dialog is left alone after that (issue #810).
	interactionCut bool
	// fileBrowser marks the in-window file browser's dialog (#831), so
	// showFileBrowser can tell whether it still holds the slot after
	// Dialog has run a replaced browser's OnDone.
	fileBrowser bool
}

// dialogViewGenerator builds the dialog overlay view from cfg.
func dialogViewGenerator(cfg DialogCfg) View {
	applyDialogDefaults(&cfg)
	if cfg.DialogType == DialogDrawer {
		return drawerView(cfg)
	}
	dn := &defaultDialogStyle
	sizeBorder := cfg.SizeBorder.Or(dn.SizeBorder)
	radius := cfg.Radius.Or(dn.Radius)
	minWidth, maxWidth, sizing := dialogSizing(&cfg, dn)

	var content []View

	// Title. An alert puts its severity icon in front of it.
	switch {
	case cfg.DialogType == DialogAlert:
		content = append(content, alertHeader(cfg))
	case cfg.Title != "":
		content = append(content, Text(TextCfg{
			Text:      cfg.Title,
			TextStyle: cfg.TitleTextStyle,
		}))
	}

	// Body (unless custom).
	if cfg.DialogType != DialogCustom && cfg.Body != "" {
		content = append(content, Text(TextCfg{
			Text:      cfg.Body,
			TextStyle: cfg.TextStyle,
			Mode:      TextModeWrap,
		}))
	}

	// Type-specific content.
	switch cfg.DialogType {
	case DialogMessage, DialogAlert:
		content = append(content, messageView(cfg))
	case DialogConfirm:
		content = append(content, confirmView(cfg))
	case DialogPrompt:
		content = append(content, promptView(cfg)...)
	case DialogCustom:
		// w.dialogCfg keeps this cfg for the life of the dialog, so views
		// held in it are frozen. ViewFunc defers the CustomView call to
		// layout generation, which runs each frame and reads live state.
		if cfg.CustomView != nil {
			content = append(content, ViewFunc(cfg.CustomView))
		}
	}

	return Column(ContainerCfg{
		ID:          reservedDialogID,
		Color:       cfg.Color,
		ColorBorder: cfg.ColorBorder,
		SizeBorder:  BorderPx(sizeBorder),
		Radius:      RadiusPx(radius),
		BlurRadius:  dn.BlurRadius,
		Shadow:      dn.Shadow,
		Padding:     cfg.Padding,
		Sizing:      sizing,
		Width:       cfg.Width,
		Height:      cfg.Height,
		MinWidth:    minWidth,
		MinHeight:   cfg.MinHeight,
		MaxWidth:    maxWidth,
		MaxHeight:   cfg.MaxHeight,
		Float:       true,
		FloatAnchor: FloatMiddleCenter,
		FloatTieOff: FloatMiddleCenter,
		Spacing:     SpacingMedium,
		OnKeyDown:   dialogKeyDown(cfg),
		A11YRole:    AccessRoleDialog,
		A11YState:   AccessStateModal,
		Content:     content,
	})
}

// dialogSizing resolves the dialog's width bounds and Sizing (issue #708).
//
// A positive Width or Height pins that axis: it is Fixed, not the seed a
// Fit column adds its content to. On a Fixed width the theme's
// MinWidth/MaxWidth are dropped, because applyFixedSizingConstraints pins
// both to Width anyway and a theme default must not trip the debug
// sizing-conflict warning. Bounds the caller states still pass through,
// so a real conflict still warns.
//
// On a Fit width a caller MinWidth above the theme MaxWidth raises the
// max to match. effectiveMinSize lets Max win a conflict, so without this
// the theme's 300 silently beat the caller's own MinWidth.
func dialogSizing(cfg *DialogCfg, dn *dialogStyle) (minWidth, maxWidth float32, sizing Sizing) {
	sizing = FitFit
	if cfg.Width > 0 {
		sizing.Width = SizingFixed
		minWidth = cfg.MinWidth.Get(0)
		maxWidth = cfg.MaxWidth.Get(0)
	} else {
		minWidth = cfg.MinWidth.Get(dn.MinWidth)
		maxWidth = cfg.MaxWidth.Get(dn.MaxWidth)
		if cfg.MinWidth.IsSet() && !cfg.MaxWidth.IsSet() && minWidth > maxWidth {
			maxWidth = minWidth
		}
	}
	if cfg.Height > 0 {
		sizing.Height = SizingFixed
	}
	return minWidth, maxWidth, sizing
}

// messageView returns an OK button row.
func messageView(cfg DialogCfg) View {
	onOkYes := cfg.OnOkYes
	okLabel := cmp.Or(cfg.OkYesLabel, CurrentLocale().StrOK)
	return Row(ContainerCfg{
		Sizing:     FillFit,
		HAlign:     cfg.AlignButtons,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Content: []View{
			Button(ButtonCfg{
				Sound:         cfg.Sound,
				SoundDisabled: cfg.SoundDisabled,
				ID:            cfg.FocusID,
				Variant:       cfg.OkYesVariant,
				Content:       []View{Text(TextCfg{Text: okLabel})},
				OnClick: func(ctx EventCtx) {
					ctx.Window.DialogDismiss()
					if onOkYes != nil {
						onOkYes(ctx.Window)
					}
				},
			}),
		},
	})
}

// confirmView returns Yes/No button row.
func confirmView(cfg DialogCfg) View {
	onOkYes := cfg.OnOkYes
	onCancelNo := cfg.OnCancelNo
	loc := CurrentLocale()
	yesLabel := cmp.Or(cfg.OkYesLabel, loc.StrYes)
	noLabel := cmp.Or(cfg.CancelNoLabel, loc.StrNo)
	return Row(ContainerCfg{
		Sizing:     FillFit,
		HAlign:     cfg.AlignButtons,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    SpacingMedium,
		Content: []View{
			Button(ButtonCfg{
				Sound:         cfg.Sound,
				SoundDisabled: cfg.SoundDisabled,
				ID:            ScopeIDN(cfg.FocusID, "", 1),
				Variant:       cfg.OkYesVariant,
				Content:       []View{Text(TextCfg{Text: yesLabel})},
				OnClick: func(ctx EventCtx) {
					ctx.Window.DialogDismiss()
					if onOkYes != nil {
						onOkYes(ctx.Window)
					}
				},
			}),
			Button(ButtonCfg{
				Sound:         cfg.Sound,
				SoundDisabled: cfg.SoundDisabled,
				ID:            cfg.FocusID,
				Content:       []View{Text(TextCfg{Text: noLabel})},
				OnClick: func(ctx EventCtx) {
					ctx.Window.DialogDismiss()
					if onCancelNo != nil {
						onCancelNo(ctx.Window)
					}
				},
			}),
		},
	})
}

// promptView returns input + OK/Cancel button row.
func promptView(cfg DialogCfg) []View {
	onReply := cfg.OnReply
	onCancelNo := cfg.OnCancelNo
	loc := CurrentLocale()
	okLabel := cmp.Or(cfg.OkYesLabel, loc.StrOK)
	cancelLabel := cmp.Or(cfg.CancelNoLabel, loc.StrCancel)

	var views []View

	views = append(views, Input(InputCfg{
		ID:     cfg.FocusID,
		Text:   cfg.Reply,
		Sizing: FillFit,
		OnTextChanged: func(text string, ctx EventCtx) {
			ctx.Window.dialogCfg.Reply = text
		},
	}))

	views = append(views, Row(ContainerCfg{
		Sizing:     FillFit,
		HAlign:     cfg.AlignButtons,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    SpacingMedium,
		Content: []View{
			Button(ButtonCfg{
				Sound:         cfg.Sound,
				SoundDisabled: cfg.SoundDisabled,
				ID:            ScopeIDN(cfg.FocusID, "", 1),
				Disabled:      len(cfg.Reply) == 0,
				Variant:       cfg.OkYesVariant,
				Content:       []View{Text(TextCfg{Text: okLabel})},
				OnClick: func(ctx EventCtx) {
					reply := ctx.Window.dialogCfg.Reply
					ctx.Window.DialogDismiss()
					if onReply != nil {
						onReply(reply, ctx.Window)
					}
				},
			}),
			Button(ButtonCfg{
				Sound:         cfg.Sound,
				SoundDisabled: cfg.SoundDisabled,
				ID:            ScopeIDN(cfg.FocusID, "", 2),
				Content:       []View{Text(TextCfg{Text: cancelLabel})},
				OnClick: func(ctx EventCtx) {
					ctx.Window.DialogDismiss()
					if onCancelNo != nil {
						onCancelNo(ctx.Window)
					}
				},
			}),
		},
	}))

	return views
}

// dialogKeyDown closes the dialog on Escape, unless EscapeDisabled
// is set. A disabled Escape key stays unhandled, so content in the
// dialog can still use it.
func dialogKeyDown(cfg DialogCfg) func(EventCtx) {
	onCancelNo := cfg.OnCancelNo
	escapeDisabled := cfg.EscapeDisabled
	return func(ctx EventCtx) {
		if ctx.Event.KeyCode == KeyEscape {
			if escapeDisabled {
				return
			}
			// A drawer that is already sliding out has been told once.
			if ctx.Window.dialogClose() && onCancelNo != nil {
				onCancelNo(ctx.Window)
			}
			ctx.Consume()
			return
		}
		if ctx.Event.KeyCode == KeyC &&
			isShortcut(ctx.Event.Modifiers) &&
			cfg.Body != "" {
			ctx.Window.SetClipboard(cfg.Body)
			ctx.Consume()
		}
	}
}

func applyDialogDefaults(cfg *DialogCfg) {
	applyDialogDefaultsFrom(cfg, &defaultDialogStyle)
}

// applyDialogDefaultsFrom fills the unset fields of cfg from d. Dialog runs
// outside generation, so it passes the target window's own dialog style:
// defaultDialogStyle holds whichever window's theme was installed last, and
// a dialog opened for another window would store that window's colors.
func applyDialogDefaultsFrom(cfg *DialogCfg, d *dialogStyle) {
	if !cfg.Color.IsSet() {
		cfg.Color = d.Colors.Base
	}
	if !cfg.ColorBorder.IsSet() {
		cfg.ColorBorder = d.Colors.Border
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = d.Padding
	}
	if cfg.TitleTextStyle == (TextStyle{}) {
		cfg.TitleTextStyle = d.titleTextStyle
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = d.TextStyle
	}
	if cfg.FocusID == "" {
		cfg.FocusID = dialogBaseFocusID
	}
	// The dialog's controls hang off a container carrying
	// reservedDialogID, so a plain-leaf focus ID resolves under it —
	// while SetFocus and retainDialogFocus, which run outside layout
	// generation, would keep passing the bare leaf and focus nothing.
	// Scoping it here makes it absolute, so the shape's identity is
	// exactly this string, and it keeps the ScopeIDN-derived siblings
	// (":1", ":2") in the same namespace instead of a separate one.
	// Idempotent, and it leaves a caller's already-composed ID alone.
	cfg.FocusID = resolveLeaf(reservedDialogID, cfg.FocusID)
	// HAlignStart is 0 (zero value), so explicit HAlignStart cannot be
	// distinguished from unset. Use HAlignLeft for left alignment.
	if cfg.AlignButtons == HAlignStart {
		cfg.AlignButtons = d.AlignButtons
	}
}

// dialogFocusID returns the focus ID of the button that should receive
// initial keyboard focus. For confirm dialogs with DefaultButton set to
// DialogButtonYes, this is the "Yes" button (scoped ":1"); otherwise
// the base focus ID (the "No"/"OK"/input element).
func dialogFocusID(cfg DialogCfg) string {
	if cfg.DialogType == DialogConfirm && cfg.DefaultButton == DialogButtonYes {
		return ScopeIDN(cfg.FocusID, "", 1)
	}
	return cfg.FocusID
}

// Dialog shows a modal dialog.
func (w *Window) Dialog(cfg DialogCfg) {
	// The new dialog takes the one slot. An in-window file browser in
	// it reports DialogCancel, or its OnDone would never run (#831). It
	// is detached now and reports last, once this dialog holds the slot:
	// an OnDone that opens its own dialog then replaces this one, rather
	// than being overwritten by it.
	replaced := w.fileBrowser
	w.fileBrowser = nil
	applyDialogDefaultsFrom(&cfg, &w.themeRef().dialogStyle)
	cfg.visible = true
	// A new dialog always gets its own interaction cut, even when cfg
	// was copied from w.dialogCfg of a dialog already shown.
	cfg.interactionCut = false
	cfg.oldFocusID = w.FocusID()
	w.dialogCfg = cfg
	// The open cue, not cfg.Sound: Sound names the buttons' activation
	// sound. w.Theme() rather than guiTheme — Dialog runs outside
	// generation (issue #469). DialogDismiss stays silent: the button
	// that closed the dialog has already sounded.
	if !cfg.SoundDisabled {
		playSoundCue(w.Theme().Sounds.Open, w)
	}
	// The dialog overlay is built during a full layout pass, so the flag has
	// to be set explicitly: a caller outside the event path (a native menu
	// action, a QueueCommand from a worker) leaves the window otherwise idle,
	// and the render-only frames a blinking cursor produces reuse the existing
	// layout tree — the dialog would stay invisible until an unrelated event
	// forced a rebuild. wakeMain pairs with the flag for the same reason:
	// without it a sleeping backend never learns the flag was set.
	w.markLayoutRefresh(refreshDialog)
	w.wakeMain()
	w.SetFocus(dialogFocusID(cfg))
	fileBrowserReport(w, replaced, DialogCancel, nil)
}

// dialogPressOutside closes a ClickOutsideDismiss dialog on a left press that
// hits nothing in the dialog layer or above it, and reports whether it did. The
// press is consumed, and its release is dropped: with the dialog gone it would
// reach the app shape now under the pointer (a splitter, a canvas).
func (w *Window) dialogPressOutside(e *Event) bool {
	dc := &w.dialogCfg
	// A locked press is the drag's: taking it would leave the lock without
	// its release.
	if !dc.visible || !dc.ClickOutsideDismiss || dc.DialogType == DialogDrawer ||
		e.MouseButton != MouseLeft || w.mouseIsLocked() {
		return false
	}
	// A dialog opened since the last frame is not arranged yet: nothing can
	// be outside a card that has no place. The layer alone does not tell, as
	// a dialog that replaced another still finds the old card there;
	// interactionCut is set by the new dialog's own frame.
	layers := w.layout.Children
	if !dc.interactionCut || dialogLayerIndex(layers) < 0 ||
		layoutAtPoint(layers, e.MouseX, e.MouseY, w) != nil {
		return false
	}
	e.IsHandled = true
	// Read before the close, which clears the cfg.
	onCancelNo := dc.OnCancelNo
	if w.dialogClose() && onCancelNo != nil {
		onCancelNo(w)
	}
	return true
}

// DialogDismiss closes the current dialog.
func (w *Window) DialogDismiss() {
	// A dialog button, or an app's own, closes on the press.
	if w.dialogCfg.visible {
		w.dropDismissPress()
	}
	oldFocus := w.dialogCfg.oldFocusID
	w.dialogCfg = DialogCfg{}
	// Same reasoning as Dialog: without a rebuild the overlay stays on screen
	// after a programmatic dismiss, and without the wake a sleeping backend
	// never learns the flag was set.
	w.markLayoutRefresh(refreshDialog)
	w.wakeMain()
	w.SetFocus(oldFocus)
	// A file browser closed by Escape, its Cancel button or the app
	// reports DialogCancel. Last, so OnDone sees the dialog gone.
	fileBrowserCancel(w)
}

// DialogIsVisible returns true if a dialog is showing — either the
// in-app modal overlay or a native (OS) modal dialog.
func (w *Window) DialogIsVisible() bool {
	return w.dialogCfg.visible || w.nativeDialogVisible
}

// retainDialogFocus keeps keyboard focus inside the modal dialog. A
// focus-claiming widget (one that re-asserts SetFocus on every view
// rebuild, e.g. a terminal that wants keystrokes without a prior click)
// can steal idFocus back from the dialog overlay. Events still route to
// the dialog layer, but with no focused element there Tab/Esc/Enter stop
// working while mouse clicks still land by coordinate. When the current
// focus is not a focusable element within the freshly generated dialog
// subtree, move it to dialogFocusTarget so apps need not guard their
// own SetFocus with DialogIsVisible.
//
// dialog is the dialog's layout for this frame. above holds the layers
// above the dialog — its lifted floats (a Select dropdown, a menu), the
// toasts, the Input context menu and the inspector panel — or nil when
// there are none. Focus on any of them is left alone: a dropdown the
// dialog opened is not an escape from the dialog, and neither is a toast
// button or a dev tool (#811, #819, #1688). Called from layoutArrange
// under w.mu.
func (w *Window) retainDialogFocus(dialog *Layout, above []*Layout) {
	// A malformed/empty dialog layer has no focusable target; leave focus
	// untouched rather than blindly reasserting (which could steal it).
	if dialog == nil || dialog.Shape == nil {
		return
	}
	// Empty focus means nothing is focused, so treat it as escaped.
	// Focus on a shape the walk skips (on a disabled container, or on
	// the turned-away face of a FlipPanel) has escaped too.
	if id := w.FocusID(); id != "" {
		if found, _ := dialogFocusWalk(dialog, id, 0); found {
			return
		}
		for _, ly := range above {
			if ly == nil || ly.Shape == nil {
				continue
			}
			if found, _ := dialogFocusWalk(ly, id, 0); found {
				return
			}
		}
	}
	// A dialog with nothing to focus leaves focus empty. Writing ""
	// over "" again would only bump the focus counter.
	if target := w.dialogFocusTarget(dialog); target != w.FocusID() {
		w.setFocusLocked(target)
	}
}

// dialogFocusTarget returns the ID retainDialogFocus moves focus to:
// the dialog's focus ID when a shape in the dialog can take it, else
// the dialog's first tab stop, else "" for a dialog with no tab stops.
//
// The focus ID names nothing when a DialogCustom body does not set
// FocusID (the default ID belongs to the built-in bodies' buttons), or
// when the app's FocusID is misspelled or disabled. Focusing it anyway
// parked focus on a dead ID, and fixupFocusLocked then moved it every
// frame, back and forth, which also cleared the input selections each
// time (#1242).
func (w *Window) dialogFocusTarget(dialog *Layout) string {
	id := dialogFocusID(w.dialogCfg)
	found, first := dialogFocusWalk(dialog, id, 0)
	if found {
		return id
	}
	return first
}

// dialogFocusWalk reports whether a shape in ly that can hold focus
// has the effective ID id. When it finds none, it also returns the
// first tab stop of ly, or "".
//
// The walk runs before layoutDisables, which turns off every shape
// under a disabled container. It skips such a container's subtree
// itself. Otherwise it would pick a stop that layoutDisables turns off
// later in the frame. fixupFocusLocked would then clear focus, and the
// next frame would set it again (#1242).
//
// It skips an inert subtree (the turned-away face of a FlipPanel) too.
// The FlipPanel takes focus off that face with a queued command, and a
// dialog that focused it again fought the panel every other frame.
func dialogFocusWalk(ly *Layout, id string, depth int) (found bool, first string) {
	if overMaxDepth(depth) {
		return false, ""
	}
	if s := ly.Shape; s != nil {
		if s.Disabled || s.isInert() {
			return false, ""
		}
		if s.canTakeFocus() {
			key := s.idKey()
			if key == id {
				return true, ""
			}
			if !s.FocusSkip {
				first = key
			}
		}
	}
	for i := range ly.Children {
		hit, stop := dialogFocusWalk(&ly.Children[i], id, depth+1)
		if hit {
			return true, ""
		}
		if first == "" {
			first = stop
		}
	}
	return false, first
}

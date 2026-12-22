package gui

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"reflect"
	"strings"
	"sync"
	"time"
)

// NumberFormat defines locale-specific number formatting.
// exportaudit:keep — documented public API (widget_locale.md).
type NumberFormat struct {
	// GroupSizes holds the digit count of the rightmost group and of
	// every group left of it. An unset second size repeats the first:
	// {3} groups 12,345,678 and {3, 2} groups 1,23,45,678.
	GroupSizes [2]int // default {3}
	DecimalSep rune   // default '.'
	GroupSep   rune   // default ','
	MinusSign  rune   // default '-'
	PlusSign   rune   // default '+'
}

// numberFormatDefaults returns en-US number format defaults.
func numberFormatDefaults() NumberFormat {
	return NumberFormat{
		DecimalSep: '.',
		GroupSep:   ',',
		GroupSizes: [2]int{3},
		MinusSign:  '-',
		PlusSign:   '+',
	}
}

// withDefaults returns n with every unset symbol and size taken from
// en-US. A second call changes nothing.
func (n NumberFormat) withDefaults() NumberFormat {
	d := numberFormatDefaults()
	return NumberFormat{
		DecimalSep: cmp.Or(n.DecimalSep, d.DecimalSep),
		GroupSep:   cmp.Or(n.GroupSep, d.GroupSep),
		MinusSign:  cmp.Or(n.MinusSign, d.MinusSign),
		PlusSign:   cmp.Or(n.PlusSign, d.PlusSign),
		GroupSizes: cmp.Or(n.GroupSizes, d.GroupSizes),
	}
}

// grouped reports whether numbers have group separators. A separator
// equal to the decimal one would make the text ambiguous, so there are
// none. n must come from withDefaults.
func (n NumberFormat) grouped() bool { return n.GroupSep != n.DecimalSep }

// DateFormat defines locale-specific date formatting.
// exportaudit:keep — documented public API (widget_locale.md).
type DateFormat struct {
	ShortDate string // "M/D/YYYY"
	LongDate  string // "MMMM D, YYYY"
	// MonthYear is the month-year pattern.
	// exportaudit:keep — documented public API (widget_locale.md).
	MonthYear string
	// FirstDayOfWeek is the day a calendar's week starts on: the first
	// column of DatePicker and of InputDate's calendar. LocaleParse
	// rejects a bundle with a value outside 0 (Sunday) to 6 (Saturday).
	// exportaudit:keep — documented public API (widget_locale.md).
	FirstDayOfWeek time.Weekday
	// exportaudit:keep — documented public API (widget_locale.md).
	Use24H bool
}

// dateFormatDefaults returns en-US date format defaults.
func dateFormatDefaults() DateFormat {
	return DateFormat{
		ShortDate: "M/D/YYYY",
		LongDate:  "MMMM D, YYYY",
		MonthYear: "MMMM YYYY",
	}
}

// CurrencyFormat defines locale-specific currency formatting.
// exportaudit:keep — documented public API (widget_locale.md).
type CurrencyFormat struct {
	Symbol string // "$"
	Code   string // "USD"
	// Position is AffixPrefix or AffixSuffix.
	Position NumericAffixPosition
	Spacing  bool
	// Decimals is the number of fraction digits. Valid range is
	// 0-20; bundles outside it are rejected by LocaleParse.
	Decimals int
}

// currencyFormatDefaults returns en-US currency defaults.
func currencyFormatDefaults() CurrencyFormat {
	return CurrencyFormat{
		Symbol:   "$",
		Code:     "USD",
		Position: AffixPrefix,
		Decimals: 2,
	}
}

// Locale holds locale-specific settings for formatting,
// UI strings, and translations. It is a plain value: a copy shares
// nothing the holder can change.
type Locale struct {

	// translations holds the app's own texts by key. Private, and never
	// written after WithTranslations or LocaleParse made it: that is
	// what makes a copy of a Locale safe to share.
	translations map[string]string

	// Month names (0=Jan..11=Dec).
	// exportaudit:keep — documented public API (widget_locale.md).
	MonthsShort, MonthsFull [12]string

	// Weekday names (0=Sun..6=Sat).
	// exportaudit:keep — documented public API (widget_locale.md).
	WeekdaysShort, WeekdaysMed, WeekdaysFull [7]string

	ID string // "en-US"

	// Dialog button labels. Read by the dialog views; apps read
	// them through CurrentLocale for custom dialogs.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrOK, StrYes, StrNo, StrCancel string

	// CRUD / common actions.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrSave, StrDelete, StrAdd, StrClear, StrSearch string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrFilter, StrJump, StrReset, StrSubmit string

	// Status strings.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrLoading, StrLoadingDiagram, StrSaving, StrSaveFailed string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrSourceChanged, StrLoadError, StrError, StrClean string

	// Link context menu strings.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrOpenLink, StrGoToTarget, StrCopyLink, StrCopied string

	// Text field menu.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrCut, StrCopy, StrPaste, StrSelectAll string

	// StrDatesSelected is what an InputDate with more than one date
	// shows. It is a fmt format with one %s, the number. The number
	// stands apart from the noun, so no language needs plural forms.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrDatesSelected string
	// StrTypeCommand is the placeholder of a CommandPalette.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrTypeCommand string

	// Scrollbar accessibility labels.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrHorizontalScrollbar, StrVerticalScrollbar string

	// Color picker channel labels. StrLightness is HSL's L,
	// distinct from StrValue (HSV's V): different quantities,
	// not translations of one another.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrRed, StrGreen, StrBlue, StrAlpha string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrHue, StrSat, StrValue, StrLightness string

	// The menus and dialogs that a backend builds with the operating
	// system (#1567). StrAboutApp and StrQuitApp take the app's name at
	// %s; a text with no %s shows as it is. StrMenuHelp is the title
	// that marks an app's own Help menu: it stays the last one.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrAboutApp, StrQuitApp, StrMenuEdit, StrMenuWindow, StrMenuHelp string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrClose, StrMinimize, StrZoom, StrBringAllToFront string
	// StrDontSave is the button that closes without saving. StrFiles
	// names the file type filter of an open or save dialog.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrDontSave, StrFiles string

	// Data grid strings.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrColumns, StrSelected, StrDraft, StrDirty string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrMatches, StrPage, StrRows string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrRetry string
	// Names of the group totals, used when a total has no Label.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrCount, StrSum, StrAvg, StrMin, StrMax string

	// Names for screen readers, used when the app sets no A11YLabel.
	// StrColorPlane and StrColorWheel name what the control sets.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrDatePicker, StrDateRoller, StrDateInput string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrColorPicker, StrColorPlane, StrColorWheel, StrHexColor string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrThemePicker, StrSelectAllRows, StrSelectRow string
	// StrStatus names a Badge that is only a dot.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrMoreTabs, StrStatus string
	// Names for buttons that show only a glyph (#1657). Each says what a
	// press does. Left and right are directions on screen.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrPrevMonth, StrNextMonth, StrPrevPage, StrNextPage string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrIncrease, StrDecrease, StrMoreItems string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrMoveColumnLeft, StrMoveColumnRight string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrPinColumnLeft, StrPinColumnRight, StrUnpinColumn string
	// StrFirstPane and StrSecondPane describe which pane a splitter's
	// collapse button acts on.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrCollapse, StrExpand, StrFirstPane, StrSecondPane string
	// ThinkingOrb designs; StrThinking is ThinkingOrbBreathing.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrWorking, StrSearching, StrSolving, StrListening, StrConnecting string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrWeaving, StrComposing, StrThinking, StrShaping string

	// In-window file browser strings. StrReplaceFile and StrNotAFolder
	// are fmt formats: each takes one %s, the file name or the path.
	// exportaudit:keep — documented public API (widget_locale.md).
	StrFileName, StrFolder, StrFilterOrPath, StrHome string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrSortName, StrSortDate, StrSortSize string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrSortAscending, StrSortDescending, StrShowHidden, StrAllFiles string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrRefresh string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrEmptyFolder, StrNoFolders, StrNoMatches, StrNoMatchingFiles string
	// exportaudit:keep — documented public API (widget_locale.md).
	StrReplaceFile, StrBadFileName, StrNotAFolder string

	// exportaudit:keep — documented public API (widget_locale.md).
	Date DateFormat
	// exportaudit:keep — documented public API (widget_locale.md).
	Currency CurrencyFormat

	// exportaudit:keep — documented public API (widget_locale.md).
	Number NumberFormat
	// TextDir is TextDirLTR or TextDirRTL. Bundles without
	// text_dir load as LTR; Auto never escapes a bundle.
	TextDir TextDirection
}

// localeDefaults returns the en-US locale with all defaults.
func localeDefaults() Locale {
	return Locale{
		ID:      "en-US",
		TextDir: TextDirLTR,

		Number:   numberFormatDefaults(),
		Date:     dateFormatDefaults(),
		Currency: currencyFormatDefaults(),

		StrOK:     "OK",
		StrYes:    "Yes",
		StrNo:     "No",
		StrCancel: "Cancel",

		StrSave:   "Save",
		StrDelete: "Delete",
		StrAdd:    "Add",
		StrClear:  "Clear",
		StrSearch: "Search",
		StrFilter: "Filter",
		StrJump:   "Jump",
		StrReset:  "Reset",
		StrSubmit: "Submit",

		StrLoading:        "Loading...",
		StrLoadingDiagram: "Loading diagram...",
		StrSaving:         "Saving...",
		StrSaveFailed:     "Save failed",
		StrSourceChanged:  "Source changed",
		StrLoadError:      "Load error",
		StrError:          "Error",
		StrClean:          "Clean",

		StrOpenLink:   "Open Link",
		StrGoToTarget: "Go to Target",
		StrCopyLink:   "Copy Link",
		StrCopied:     "Copied ✓",

		StrHorizontalScrollbar: "Horizontal scrollbar",
		StrVerticalScrollbar:   "Vertical scrollbar",

		StrRed:   "Red",
		StrGreen: "Green",
		StrBlue:  "Blue",
		StrAlpha: "Alpha",
		StrHue:   "Hue",
		StrSat:   "Sat",
		StrValue: "Value",

		StrLightness: "Lightness",

		StrColumns:  "Columns",
		StrSelected: "Selected",
		StrDraft:    "Draft",
		StrDirty:    "Dirty",
		StrMatches:  "Matches",
		StrPage:     "Page",
		StrRows:     "Rows",

		StrFileName:        "File name",
		StrFolder:          "Folder",
		StrFilterOrPath:    "Filter or path…",
		StrHome:            "Home",
		StrSortName:        "Name",
		StrSortDate:        "Date",
		StrSortSize:        "Size",
		StrSortAscending:   "Ascending",
		StrSortDescending:  "Descending",
		StrShowHidden:      "Hidden",
		StrAllFiles:        "All files",
		StrRefresh:         "Refresh",
		StrEmptyFolder:     "Empty folder",
		StrNoFolders:       "No folders",
		StrNoMatches:       "No matches",
		StrNoMatchingFiles: "No matching files",
		StrReplaceFile:     "%s already exists. Replace it?",
		StrBadFileName:     "Enter a file name, not a path.",
		StrNotAFolder:      "Not a folder: %s",

		StrCut:       "Cut",
		StrCopy:      "Copy",
		StrPaste:     "Paste",
		StrSelectAll: "Select All",

		StrAboutApp:        "About %s",
		StrQuitApp:         "Quit %s",
		StrMenuEdit:        "Edit",
		StrMenuWindow:      "Window",
		StrMenuHelp:        "Help",
		StrClose:           "Close",
		StrMinimize:        "Minimize",
		StrZoom:            "Zoom",
		StrBringAllToFront: "Bring All to Front",
		StrDontSave:        "Don't Save",
		StrFiles:           "Files",

		StrDatesSelected: "Dates selected: %s",
		StrTypeCommand:   "Type a command...",

		StrRetry: "Retry",
		StrCount: "count",
		StrSum:   "sum",
		StrAvg:   "avg",
		StrMin:   "min",
		StrMax:   "max",

		StrDatePicker:    "Date Picker",
		StrDateRoller:    "Date Roller",
		StrDateInput:     "Date Input",
		StrColorPicker:   "Color Picker",
		StrColorPlane:    "Saturation and lightness",
		StrColorWheel:    "Hue and saturation wheel",
		StrHexColor:      "Hex color",
		StrThemePicker:   "Theme Picker",
		StrSelectAllRows: "Select all rows",
		StrSelectRow:     "Select row",
		StrMoreTabs:      "More tabs",
		StrStatus:        "status",

		StrPrevMonth:       "Previous month",
		StrNextMonth:       "Next month",
		StrPrevPage:        "Previous page",
		StrNextPage:        "Next page",
		StrIncrease:        "Increase",
		StrDecrease:        "Decrease",
		StrMoreItems:       "More items",
		StrMoveColumnLeft:  "Move column left",
		StrMoveColumnRight: "Move column right",
		StrPinColumnLeft:   "Pin column left",
		StrPinColumnRight:  "Pin column right",
		StrUnpinColumn:     "Unpin column",
		StrCollapse:        "Collapse",
		StrExpand:          "Expand",
		StrFirstPane:       "First pane",
		StrSecondPane:      "Second pane",

		StrWorking:    "Working…",
		StrSearching:  "Searching…",
		StrSolving:    "Solving…",
		StrListening:  "Listening…",
		StrConnecting: "Connecting…",
		StrWeaving:    "Weaving…",
		StrComposing:  "Composing…",
		StrThinking:   "Thinking…",
		StrShaping:    "Shaping…",

		WeekdaysShort: [7]string{"S", "M", "T", "W", "T", "F", "S"},
		WeekdaysMed:   [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		WeekdaysFull: [7]string{
			"Sunday", "Monday", "Tuesday", "Wednesday",
			"Thursday", "Friday", "Saturday",
		},
		MonthsShort: [12]string{
			"Jan", "Feb", "Mar", "Apr", "May", "Jun",
			"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
		},
		MonthsFull: [12]string{
			"January", "February", "March", "April",
			"May", "June", "July", "August",
			"September", "October", "November", "December",
		},
	}
}

// withDefaults returns l with every unset field taken from en-US: the
// labels, the month and weekday names, the date patterns, the number
// symbols and the group sizes. SetLocale and LocaleRegister call it, so
// a Locale built by hand has no blank label or month name, the same as
// a JSON bundle that omits a key (#1552).
//
// Two fields stay as given. An empty ID must not claim to be en-US. An
// empty currency symbol formats the number alone, and "$" would be the
// wrong currency. FirstDayOfWeek and Use24H have no unset value: their
// zero values are Sunday and a 12-hour clock.
func (l Locale) withDefaults() Locale {
	d := localeDefaults()
	out := l
	// By reflection, so a string field added later cannot be missed.
	fillEmptyStrings(reflect.ValueOf(&out).Elem(), reflect.ValueOf(&d).Elem())
	out.ID, out.Currency = l.ID, l.Currency

	out.Number = l.Number.withDefaults()
	return out
}

// fillEmptyStrings copies each string of src into dst where dst's is
// empty. It walks nested structs and arrays; other kinds stay.
func fillEmptyStrings(dst, src reflect.Value) {
	switch dst.Kind() {
	case reflect.String:
		if dst.Len() == 0 {
			dst.SetString(src.String())
		}
	case reflect.Array:
		for i := range dst.Len() {
			fillEmptyStrings(dst.Index(i), src.Index(i))
		}
	case reflect.Struct:
		for i := range dst.NumField() {
			fillEmptyStrings(dst.Field(i), src.Field(i))
		}
	}
}

// WithTranslations returns l with the app's own texts added: T looks
// them up by key. A key l already has takes the new text. The map is
// copied, so a later change to m has no effect.
// exportaudit:keep — documented public API (widget_locale.md).
func (l Locale) WithTranslations(m map[string]string) Locale {
	merged := make(map[string]string, len(l.translations)+len(m))
	maps.Copy(merged, l.translations)
	maps.Copy(merged, m)
	l.translations = merged
	return l
}

// T returns the app's translation for key, or the key itself when l has
// none.
// exportaudit:keep — documented public API (widget_locale.md).
func (l Locale) T(key string) string {
	if v, ok := l.translations[key]; ok {
		return v
	}
	return key
}

// activeLocale is the app's one locale. CurrentLocale reads it and
// SetLocale writes it, both under activeLocaleMu.
var (
	activeLocaleMu sync.RWMutex
	activeLocale   = localeDefaults()
)

// effectiveTextDir resolves the text direction for a shape: its own
// explicit TextDir, else the nearest ancestor's (Shape.inheritedDir,
// stamped by layoutParents), else the global locale. The locale is read
// here, not stamped, so a shape that never went through the walk still
// resolves the way it did before #1515.
func effectiveTextDir(shape *Shape) TextDirection {
	if shape.TextDir != TextDirAuto {
		return shape.TextDir
	}
	if shape.inheritedDir != TextDirAuto {
		return shape.inheritedDir
	}
	return activeTextDir()
}

// TextDir returns the text direction of the widget being generated: the
// nearest explicit TextDir among its containers, else the global locale's
// direction. It never returns TextDirAuto. A widget that picks a glyph by
// direction (a disclosure arrow, a pager arrow) calls it so that a
// TextDir set on a container reaches it, as the layout does (#1515).
//
// Call it from GenerateLayout. The scope is only live while the
// framework descends the View tree, the same as for [Window.EffID]. A
// call from a widget factory body sees the scope of the factory's
// caller, not of the container the widget ends up in. Outside
// generation, and on a nil Window, it returns the locale's direction.
func (w *Window) TextDir() TextDirection {
	if w != nil && w.viewState.genDepth > 0 &&
		w.viewState.textDir != TextDirAuto {
		return w.viewState.textDir
	}
	return activeTextDir()
}

// activeTextDir returns the global locale's text direction under
// a read lock. A global TextDir of Auto (only possible from a
// hand-built Locale, never from a bundle) resolves to LTR here,
// so no caller handles a third case.
func activeTextDir() TextDirection {
	activeLocaleMu.RLock()
	dir := activeLocale.TextDir
	activeLocaleMu.RUnlock()
	if dir != TextDirRTL {
		return TextDirLTR
	}
	return dir
}

// SetLocale sets the app's locale and redraws every window. A field l
// leaves unset takes its en-US value, except the ID and the currency.
//
// Safe to call from any goroutine. A frame that is running at that
// moment may show both locales; the redraw replaces it.
func SetLocale(l Locale) {
	filled := l.withDefaults()
	activeLocaleMu.Lock()
	activeLocale = filled
	activeLocaleMu.Unlock()
	invalidateAllWindows()
	notifyLocaleChanged()
}

// notifyLocaleChanged tells the backend, which can have texts of the locale
// in a system menu (#1567). A platform with such a menu has a method
// LocaleChanged(). The call goes through the command queue, because a
// system menu belongs to the main thread.
func notifyLocaleChanged() {
	for _, w := range snapshotLiveWindows() {
		w.QueueCommand((*Window).tellLocaleChanged)
	}
}

// tellLocaleChanged gives the platform the current locale. Main thread only.
func (w *Window) tellLocaleChanged() {
	if p, ok := w.nativePlatform.(interface{ LocaleChanged() }); ok {
		p.LocaleChanged()
	}
}

// SetLocaleID sets the app's locale to the registered locale id, as
// SetLocale does. An unknown id is an error and changes nothing.
// exportaudit:keep — public seam for locale switching
func SetLocaleID(id string) error {
	l, ok := LocaleGet(id)
	if !ok {
		return fmt.Errorf("locale not found: %s", id)
	}
	SetLocale(l)
	return nil
}

// CurrentLocale returns the app's locale. The result is a copy that
// shares nothing the caller can change, and the call allocates nothing,
// so a view can read it every frame.
func CurrentLocale() Locale {
	activeLocaleMu.RLock()
	defer activeLocaleMu.RUnlock()
	return activeLocale
}

// LocaleAutoDetect detects the OS locale and sets the global
// locale to the best matching registered locale. Call before
// NewWindow. Falls back to language-prefix match if exact ID
// is not registered.
// exportaudit:keep — documented public API (showcase docs)
func LocaleAutoDetect() {
	id := localeDetect()
	if l, ok := LocaleGet(id); ok {
		SetLocale(l)
		return
	}
	// Try language-only prefix: "de-AT" → match "de-DE".
	if i := strings.IndexByte(id, '-'); i > 0 {
		prefix := id[:i]
		for _, name := range LocaleRegisteredNames() {
			if strings.HasPrefix(name, prefix+"-") {
				if l, ok := LocaleGet(name); ok {
					SetLocale(l)
					return
				}
			}
		}
	}
}

// localeFromEnv returns the BCP 47 locale ID from the POSIX locale
// variables, in their order of precedence, or "en-US" when none is set.
// localeDetect uses it on every platform: as the only source where the
// OS has no locale API, and as the fallback where the API gives nothing.
func localeFromEnv() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(key); v != "" {
			return normalizeLocaleEnv(v)
		}
	}
	return "en-US"
}

// normalizeLocaleEnv normalizes a POSIX locale value like
// "en_US.UTF-8" to BCP 47 "en-US".
func normalizeLocaleEnv(v string) string {
	v = strings.TrimSpace(v)
	// Strip variant suffix ("de_DE@euro" → "de_DE").
	if i := strings.IndexByte(v, '@'); i >= 0 {
		v = v[:i]
	}
	// Strip encoding suffix (.UTF-8, .utf8, etc.).
	if i := strings.IndexByte(v, '.'); i > 0 {
		v = v[:i]
	}
	v = strings.ReplaceAll(v, "_", "-")
	if v == "" || v == "C" || v == "POSIX" {
		return "en-US"
	}
	return v
}

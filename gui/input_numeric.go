package gui

import (
	"math"
	"strconv"
	"strings"
)

// NumericInputMode determines how numeric values are displayed.
type NumericInputMode uint8

// NumericInputMode values.
const (
	NumericNumber NumericInputMode = iota
	NumericCurrency
	NumericPercent
)

// NumericAffixPosition determines prefix/suffix placement.
// exportaudit:keep — documented public API (widget_locale.md).
type NumericAffixPosition uint8

// NumericAffixPosition values.
// exportaudit:keep — documented public API (widget_locale.md).
const (
	AffixPrefix NumericAffixPosition = iota
	AffixSuffix
)

// NumericStepCfg configures stepping interactions.
type NumericStepCfg struct {
	// Step is the amount one step adds or takes away, in the units
	// the field shows (percent points in NumericPercent). Zero,
	// negative, NaN or ±Inf takes 1.
	Step float64
	// ShiftMultiplier scales a step when Shift is held. Zero takes the
	// default (10x).
	// exportaudit:keep — caller-facing config (issue #372)
	ShiftMultiplier float64
	// AltMultiplier scales a step when Alt is held. Zero takes the
	// default (0.1x).
	// exportaudit:keep — caller-facing config (issue #372)
	AltMultiplier float64
	// MouseWheel enables stepping via the mouse wheel over the field.
	// Opt-in, not default-on: a wheel that steps is a wheel that no
	// longer scrolls the page under the pointer, and a numeric field
	// inside a long form is the common case (issue #503).
	// exportaudit:keep — caller-facing config (issue #372)
	MouseWheel bool
	// KeyboardDisabled turns off Up/Down arrow stepping, which is
	// otherwise on: arrow keys are the spinbox convention, so opting
	// out is the rare choice. Named for the opt-out to match the
	// FocusDisabled house style.
	// exportaudit:keep — caller-facing config (issue #372)
	KeyboardDisabled bool
	// ShowButtons draws up and down step buttons at the field's
	// trailing edge. The size fields of NumericInputCfg then size
	// the frame that holds the field and the buttons.
	ShowButtons bool
}

// NumericCurrencyModeCfg defines currency symbol placement.
type NumericCurrencyModeCfg struct {
	// Symbol is the text to show, such as "€". An empty Symbol shows none
	// when Position is set; only the all-zero struct takes "$".
	Symbol string
	// Position puts the symbol before (AffixPrefix) or after (AffixSuffix)
	// the number. The symbol sits against the number with no space.
	Position      NumericAffixPosition
	symbolSpacing bool
}

// NumericPercentModeCfg defines percent symbol placement.
type NumericPercentModeCfg struct {
	// Symbol is the text to show. An empty Symbol shows none when
	// Position is set; only the all-zero struct takes "%".
	Symbol string
	// Position puts the symbol before (AffixPrefix) or after (AffixSuffix)
	// the number. The all-zero struct is a suffix; AffixPrefix with a
	// Symbol is a prefix.
	Position      NumericAffixPosition
	symbolSpacing bool
}

// numericModeCfg is an internal config for mode-aware
// parse/format.
type numericModeCfg struct {
	affix             string
	displayMultiplier float64
	mode              NumericInputMode
	affixPosition     NumericAffixPosition
	affixSpacing      bool
}

func numericStepCfgNormalize(cfg NumericStepCfg) NumericStepCfg {
	// !(x > 0) rather than x <= 0: NaN fails every comparison,
	// so the naive form passes a NaN step through and the field
	// commits "NaN" on the next arrow key (issue #503 made
	// stepping default-on, so every NumericInput is exposed).
	// Inf is likewise unsteppable: it clamps straight to Min/Max.
	step := cfg.Step
	if !(step > 0) || math.IsInf(step, 0) {
		step = 1.0
	}
	shift := cfg.ShiftMultiplier
	if !(shift > 0) || math.IsInf(shift, 0) {
		shift = 10.0
	}
	alt := cfg.AltMultiplier
	if !(alt > 0) || math.IsInf(alt, 0) {
		alt = 0.1
	}
	return NumericStepCfg{
		Step:             step,
		ShiftMultiplier:  shift,
		AltMultiplier:    alt,
		MouseWheel:       cfg.MouseWheel,
		KeyboardDisabled: cfg.KeyboardDisabled,
		ShowButtons:      cfg.ShowButtons,
	}
}

func numericDecimalsClamped(decimals int) int {
	if decimals < 0 {
		return 0
	}
	if decimals > 9 {
		return 9
	}
	return decimals
}

func numericRoundToDecimals(value float64, decimals int) float64 {
	d := numericDecimalsClamped(decimals)
	str := strconv.FormatFloat(value, 'f', d, 64)
	rounded, _ := strconv.ParseFloat(str, 64)
	return rounded
}

// numericIntegerGroupsValid reports whether the integer digits in seg
// are grouped as loc groups them. It groups the bare digits anew and
// compares, so the parser and the formatter cannot disagree.
func numericIntegerGroupsValid(seg string, loc NumberFormat) bool {
	digits := []byte(numericStripGroupSep(seg, loc.GroupSep))
	var sb strings.Builder
	writeGroupedDigits(&sb, digits, loc.GroupSep,
		groupBreaks(nil, len(digits), loc.GroupSizes))
	return sb.String() == seg
}

// numericParse parses a locale-formatted number string.
// loc must come from NumberFormat.withDefaults.
func numericParse(raw string, loc NumberFormat) (float64, bool) {
	if len(raw) == 0 {
		return 0, false
	}
	rs := []rune(raw)
	start := 0
	var normalized []rune
	seenDigit := false
	seenDecimal := false
	prevGroup := false
	sawGroupSep := false
	decimalIndex := -1

	switch rs[0] {
	case loc.MinusSign:
		normalized = append(normalized, '-')
		start = 1
	case loc.PlusSign:
		start = 1
	}
	for i := start; i < len(rs); i++ {
		ch := rs[i]
		if ch >= '0' && ch <= '9' {
			normalized = append(normalized, ch)
			seenDigit = true
			prevGroup = false
			continue
		}
		if ch == loc.DecimalSep {
			if seenDecimal || prevGroup {
				return 0, false
			}
			normalized = append(normalized, '.')
			seenDecimal = true
			prevGroup = false
			decimalIndex = i
			continue
		}
		if loc.grouped() && ch == loc.GroupSep {
			if seenDecimal || !seenDigit || prevGroup {
				return 0, false
			}
			prevGroup = true
			sawGroupSep = true
			continue
		}
		return 0, false
	}
	if !seenDigit || prevGroup {
		return 0, false
	}
	if sawGroupSep {
		intEnd := len(rs)
		if decimalIndex >= 0 {
			intEnd = decimalIndex
		}
		if intEnd < start {
			return 0, false
		}
		intSeg := rs[start:intEnd]
		if len(intSeg) == 0 {
			return 0, false
		}
		if !numericIntegerGroupsValid(string(intSeg), loc) {
			return 0, false
		}
	}
	number, err := strconv.ParseFloat(string(normalized), 64)
	if err != nil {
		return 0, false
	}
	return number, true
}

// numericBounds resolves the clamp interval for optional min and
// max. Unset Opt means unbounded, and so does a non-finite bound:
// NaN fails every comparison, so letting it through silently disables
// that side, and a ±Inf bound past the wrong end (Min=+Inf,
// Max=-Inf) would clamp every value into a number no locale formats.
// An inverted interval swaps, defensively — inverted bounds
// are rejected at construction (requireNumericBounds), so reaching
// here means a bound changed shape after the check.
func numericBounds(minVal, maxVal Opt[float64]) (lo, hi float64) {
	lo = math.Inf(-1)
	hi = math.Inf(1)
	if v, ok := minVal.Value(); ok && numericValueUsable(v) {
		lo = v
	}
	if v, ok := maxVal.Value(); ok && numericValueUsable(v) {
		hi = v
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	return lo, hi
}

// numericClamp clamps value between optional min and max. Unset
// Opt means unbounded, and so does a non-finite bound (see
// numericBounds).
func numericClamp(value float64, minVal, maxVal Opt[float64]) float64 {
	lo, hi := numericBounds(minVal, maxVal)
	if value < lo {
		return lo
	}
	if value > hi {
		return hi
	}
	return value
}

// --- mode-aware functions ---

func numericModeToDisplay(value float64, mc numericModeCfg) float64 {
	return value * mc.displayMultiplier
}

func numericModeFromDisplay(value float64, mc numericModeCfg) float64 {
	if mc.displayMultiplier == 0 {
		return value
	}
	return value / mc.displayMultiplier
}

func numericModeStepDelta(stepDisplay float64, mc numericModeCfg) float64 {
	return numericModeFromDisplay(stepDisplay, mc)
}

func numericStripAffix(raw string, loc NumberFormat, mc numericModeCfg) (string, bool) {
	text := strings.TrimSpace(raw)
	if len(text) == 0 {
		return "", false
	}
	sign := ""
	minus := string(loc.MinusSign)
	plus := string(loc.PlusSign)
	if len(minus) > 0 && strings.HasPrefix(text, minus) {
		sign = minus
		text = strings.TrimLeft(text[len(minus):], " \t")
	} else if len(plus) > 0 && strings.HasPrefix(text, plus) {
		sign = plus
		text = strings.TrimLeft(text[len(plus):], " \t")
	}
	if len(mc.affix) > 0 {
		switch mc.affixPosition {
		default: // AffixPrefix, and any bad value: formatDigits prefixes it
			if strings.HasPrefix(text, mc.affix) {
				text = strings.TrimLeft(text[len(mc.affix):], " \t")
			}
		case AffixSuffix:
			right := strings.TrimRight(text, " \t")
			if strings.HasSuffix(right, mc.affix) {
				right = strings.TrimRight(right[:len(right)-len(mc.affix)], " \t")
				text = right
			}
		}
	}
	text = strings.TrimSpace(text)
	if len(text) == 0 {
		return "", false
	}
	return sign + text, true
}

func numericModeParseValue(raw string, decimals int, loc NumberFormat, mc numericModeCfg) (float64, bool) {
	plain, ok := numericStripAffix(strings.TrimSpace(raw), loc, mc)
	if !ok {
		return 0, false
	}
	parsed, ok := numericParse(plain, loc)
	if !ok {
		return 0, false
	}
	displayValue := numericRoundToDecimals(parsed, decimals)
	return numericModeFromDisplay(displayValue, mc), true
}

func numericModeIsTransientInput(raw string, decimals int, loc NumberFormat, mc numericModeCfg) bool {
	text := strings.TrimSpace(raw)
	if len(text) == 0 {
		return true
	}
	minus := string(loc.MinusSign)
	plus := string(loc.PlusSign)
	if len(minus) > 0 && text == minus {
		return true
	}
	if len(plus) > 0 && text == plus {
		return true
	}
	if len(minus) > 0 && strings.HasPrefix(text, minus) {
		text = strings.TrimLeft(text[len(minus):], " \t")
	} else if len(plus) > 0 && strings.HasPrefix(text, plus) {
		text = strings.TrimLeft(text[len(plus):], " \t")
	}
	if len(text) == 0 {
		return true
	}
	if len(mc.affix) > 0 {
		switch mc.affixPosition {
		default: // AffixPrefix, and any bad value: formatDigits prefixes it
			if text == mc.affix {
				return true
			}
			if strings.HasPrefix(text, mc.affix) {
				text = strings.TrimLeft(text[len(mc.affix):], " \t")
				if len(text) == 0 {
					return true
				}
			}
		case AffixSuffix:
			if text == mc.affix {
				return true
			}
			right := strings.TrimRight(text, " \t")
			if strings.HasSuffix(right, mc.affix) {
				right = strings.TrimRight(
					right[:len(right)-len(mc.affix)], " \t")
				text = right
				if len(text) == 0 {
					return true
				}
			}
		}
	}
	if decimals <= 0 {
		return false
	}
	decSep := string(loc.DecimalSep)
	if len(decSep) == 0 {
		return false
	}
	if text == decSep {
		return true
	}
	if !strings.HasSuffix(text, decSep) {
		return false
	}
	prefix := text[:len(text)-len(decSep)]
	if len(prefix) == 0 {
		return true
	}
	if _, ok := numericParse(prefix, loc); ok {
		return true
	}
	return false
}

func numericModeFormatValue(value float64, decimals int, loc NumberFormat, mc numericModeCfg) string {
	d := numericDecimalsClamped(decimals)
	return formatFloat(numericModeToDisplay(value, mc), d, d, loc, CurrencyFormat{
		Symbol:   mc.affix,
		Position: mc.affixPosition,
		Spacing:  mc.affixSpacing,
	})
}

func numericStepDelta(cfg NumericStepCfg, modifiers Modifier) float64 {
	step := cfg.Step
	if modifiers.Has(ModShift) {
		step *= cfg.ShiftMultiplier
	}
	if modifiers.Has(ModAlt) {
		step *= cfg.AltMultiplier
	}
	if step < 0 {
		return -step
	}
	return step
}

func numericStepSeedMode(text string, value, minVal Opt[float64], decimals int, loc NumberFormat, mc numericModeCfg) float64 {
	// A NaN Value or Min is caller garbage, not a seed: NaN
	// poisons the addition below and the field commits "NaN".
	// ±Inf is garbage too: it formats as "+Inf" ("-+Inf" with a
	// sign), which no locale parses back.
	if v, ok := value.Value(); ok && numericValueUsable(v) {
		return v
	}
	if parsed, ok := numericModeParseValue(text, decimals, loc, mc); ok {
		return parsed
	}
	if v, ok := minVal.Value(); ok && numericValueUsable(v) {
		return v
	}
	return 0.0
}

// numericValueUsable reports whether v is a real seed or commit
// value. NaN poisons the stepping addition and ±Inf has no locale
// rendering (see numericFormatValue), so both count as unset.
func numericValueUsable(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func numericInputCommitResultMode(text string, value, minVal, maxVal Opt[float64], decimals int, locale NumberFormat, mc numericModeCfg) (Opt[float64], string) {
	loc := locale.withDefaults()
	trimmed := strings.TrimSpace(text)
	if len(trimmed) == 0 {
		return Opt[float64]{}, ""
	}
	if parsed, ok := numericModeParseValue(trimmed, decimals, loc, mc); ok {
		clamped := numericClamp(parsed, minVal, maxVal)
		return Some(clamped), numericModeFormatValue(clamped, decimals, loc, mc)
	}
	if v, ok := value.Value(); ok && numericValueUsable(v) {
		clamped := numericClamp(v, minVal, maxVal)
		return Some(clamped), numericModeFormatValue(clamped, decimals, loc, mc)
	}
	return Opt[float64]{}, ""
}

func numericInputStepResultMode(text string, value, minVal, maxVal Opt[float64], decimals int, stepCfg NumericStepCfg, locale NumberFormat, direction float64, modifiers Modifier, mc numericModeCfg) (Opt[float64], string) {
	v, s, _ := numericInputStepResultClamped(text, value, minVal, maxVal, decimals, stepCfg, locale, direction, modifiers, mc)
	return v, s
}

// numericInputStepResultClamped is numericInputStepResultMode plus the
// fact the caller needs to sound a cue: whether the step was refused
// because the value already sat at Min or Max.
//
// Reported here rather than re-derived at the call site, which would
// have to recompute the seed and would drift the moment the stepping
// rule changes (issue #468). Always false for direction == 0, which is
// a commit, not a step.
func numericInputStepResultClamped(text string, value, minVal, maxVal Opt[float64], decimals int, stepCfg NumericStepCfg, locale NumberFormat, direction float64, modifiers Modifier, mc numericModeCfg) (Opt[float64], string, bool) {
	loc := locale.withDefaults()
	if direction == 0 {
		v, s := numericInputCommitResultMode(text, value, minVal, maxVal, decimals, loc, mc)
		return v, s, false
	}
	normalized := numericStepCfgNormalize(stepCfg)
	stepDisplay := numericStepDelta(normalized, modifiers)
	delta := numericModeStepDelta(stepDisplay, mc)
	seed := numericStepSeedMode(text, value, minVal, decimals, loc, mc)
	clamped := numericClamp(seed+(delta*direction), minVal, maxVal)
	// Refused means the value already sat at the bound the step
	// pushes against. Comparing against the seed alone misfires
	// when the step is lost to float precision (1e16 + 1 == 1e16):
	// nothing moved, but the value is interior, not stuck.
	lo, hi := numericBounds(minVal, maxVal)
	atBound := direction > 0 && seed >= hi ||
		direction < 0 && seed <= lo
	return Some(clamped), numericModeFormatValue(clamped, decimals, loc, mc),
		clamped == seed && atBound
}

func numericInputPreCommitTransformMode(current, proposed string, decimals int, locale NumberFormat, mc numericModeCfg) (string, bool) {
	if proposed == current {
		return proposed, true
	}
	trimmed := strings.TrimSpace(proposed)
	if len(trimmed) == 0 {
		return "", true
	}
	loc := locale.withDefaults()
	// Reject decimal separator when no decimals allowed.
	if decimals <= 0 && strings.ContainsRune(trimmed, loc.DecimalSep) {
		return "", false
	}
	// Try parsing as-is first (handles already-valid formatted text).
	if _, ok := numericModeParseValue(trimmed, decimals, loc, mc); ok {
		return proposed, true
	}
	// Strip group separators for lenient editing — allows typing
	// in fields that contain formatted numbers without strict
	// group validation blocking mid-edit keystrokes.
	if loc.grouped() {
		stripped := numericStripGroupSep(trimmed, loc.GroupSep)
		if stripped != trimmed {
			if _, ok := numericModeParseValue(stripped, decimals, loc, mc); ok {
				return proposed, true
			}
		}
	}
	if numericModeIsTransientInput(proposed, decimals, loc, mc) {
		return proposed, true
	}
	// Also check transient with group separators stripped.
	if loc.grouped() {
		stripped := numericStripGroupSep(proposed, loc.GroupSep)
		if stripped != proposed && numericModeIsTransientInput(stripped, decimals, loc, mc) {
			return proposed, true
		}
	}
	return "", false
}

// numericStripGroupSep removes all group separator runes from s.
func numericStripGroupSep(s string, groupSep rune) string {
	return strings.Map(func(r rune) rune {
		if r == groupSep {
			return -1
		}
		return r
	}, s)
}

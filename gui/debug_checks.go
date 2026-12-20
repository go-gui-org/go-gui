package gui

import (
	"strconv"
	"strings"
)

// The internal check identifiers and their mapping to the public
// categories that gate them. Split from debug.go, which holds the
// gate itself, the per-window warn-once state and the frame audit.

// debugCheck identifies one class of finding. Warn-once state is
// keyed by (check, subject), so a window reports each distinct defect
// once rather than at the frame rate.
type debugCheck uint8

const (
	debugCheckDupID debugCheck = iota
	debugCheckFocusNoID
	debugCheckScrollNoID
	debugCheckMouseLeaveNoID
	// debugCheckUnconsumed is the only check that runs from dispatch
	// rather than from the per-frame layout audit; see debug_event.go.
	debugCheckUnconsumed
	// debugCheckListboxNoHeight fires from the listbox view phase
	// rather than from the layout audit; see listboxVisibleRange.
	debugCheckListboxNoHeight
	// debugCheckListHeightsCapped fires from the list height registry
	// when a variable-height list is too large for per-item storage.
	debugCheckListHeightsCapped
	// debugCheckListWidthRatchet fires from the VirtualList measurement
	// hook when the list widens frame after frame with the window
	// standing still; see virtualListNoteWidth.
	debugCheckListWidthRatchet
	// debugCheckUnscopedID reports an identity that has no ID-bearing
	// ancestor, so it is still a window-global name.
	debugCheckUnscopedID
	// debugCheckGradientResampled fires from the GPU backends' draw
	// pass when a fill gradient has more stops than the shader uniform
	// layout can carry.
	debugCheckGradientResampled
	// debugCheckWrapOverflow fires from layoutOverflow when a container
	// sets both Wrap and Overflow; wrap wins and overflow is ignored.
	debugCheckWrapOverflow
	// debugCheckDeferredLoop fires from flushDeferredCallbacks when
	// deferred app callbacks keep re-queueing past the batch bound,
	// and from the Test* helpers' settle when queued commands or
	// callbacks keep the window dirty past maxSettlePasses.
	debugCheckDeferredLoop
	// debugCheckLinkNotOpened fires from rtfOpenLink when a link the
	// user activated does nothing: an unresolved anchor, a relative
	// reference with no base URI, or a platform opener that failed.
	debugCheckLinkNotOpened
	// debugCheckWindowTransparency fires from a backend's window
	// creation when WindowCfg.Transparent could not be honoured.
	debugCheckWindowTransparency
	// debugCheckWindowOpacity fires from a backend when
	// Window.SetWindowOpacity could not be honoured.
	debugCheckWindowOpacity
	// debugCheckWindowVSync fires from a backend's window creation
	// when WindowCfg.VSyncOff could not be honoured.
	debugCheckWindowVSync
	// debugCheckWindowHide fires from Window.Hide on a platform that
	// cannot hide a window (web, iOS, Android, Wayland).
	debugCheckWindowHide
	// debugCheckUnresolvedKey fires from the state-key audit when a
	// StateMap key is a bare leaf that the resolve pass scoped; see
	// debug_state_keys.go.
	debugCheckUnresolvedKey
	// debugCheckEffIDPhase fires from (*Window).EffID when it is called
	// outside layout generation, where the ID scope is empty and the
	// call cannot do its job.
	debugCheckEffIDPhase
	// debugCheckStampDrift fires from resolveFocusOwners when a shape's
	// stamped identity does not match the scope it was arranged under,
	// which is what a shape that skipped layout generation looks like.
	debugCheckStampDrift
	// debugCheckUnknownFocus fires from the frame audit when the
	// window's focus ID names no focusable shape in the frame.
	debugCheckUnknownFocus
	// debugCheckTextAnimNoID fires from applyTextAnim when a TextCfg
	// asks for an animation but carries no ID; the animation and its
	// progress are keyed by identity, so there is nothing to key on.
	debugCheckTextAnimNoID
	// debugCheckGlyphLayoutFallback fires from plainTextBlock
	// when the shaper refuses a text, so the frame falls back to
	// approximate metrics with degraded caret, selection and delete
	// precision.
	debugCheckGlyphLayoutFallback
	// debugCheckTextOverBudget fires from inputAmendLayout when an
	// input's app-set text is past its MaxLength: it shows in full, but
	// every edit that would grow it is refused.
	debugCheckTextOverBudget
	// debugCheckTextGradientDropped fires from plainTextBlock when a
	// gradient or shimmer text is past what one glyph layout can hold:
	// it draws in its plain colour.
	debugCheckTextGradientDropped
	// debugCheckLayoutInvariant fires from layoutPipeline when the
	// arranged tree breaks one of the sizing rules in
	// docs/specs/layout-sizing-rules.md — a child outside a
	// non-clipping parent's bounds, a minimum above its maximum,
	// or a non-finite or negative size.
	debugCheckLayoutInvariant
	// debugCheckFixedSizing fires from view generation when a Fixed
	// axis also states Min or Max, which applyFixedSizingConstraints
	// overwrites with the size (issue #635).
	debugCheckFixedSizing
	// debugCheckInteractiveIDMismatch fires from Interactive and HoverLift
	// when the view the builder returns has a root ID that is not the ID
	// the helper reads state for, so the state never turns true
	// (issue #650).
	debugCheckInteractiveIDMismatch
	// debugCheckInteractiveKeyboard fires from Interactive when the root
	// has OnClick but lacks Focusable, ClickOnSpace or ClickOnEnter, so
	// the custom button does nothing from the keyboard (issue #658).
	debugCheckInteractiveKeyboard
	// debugCheckLowContrast fires from the frame audit when a text role
	// of the window's theme is below its contrast floor (issue #863).
	debugCheckLowContrast
	// debugCheckAutoIDShift fires from the frame audit when the focused
	// auto key is claimed by a different widget than last frame (#881).
	debugCheckAutoIDShift
	// debugCheckAutoIDReserved fires from the frame audit when an app
	// ID starts with the prefix reserved for generated leaves.
	debugCheckAutoIDReserved
	// debugCheckContentTransitionNoID fires from applyContentTransition
	// when a TextCfg asks for a content transition but carries no ID.
	// Its own check, not debugCheckTextAnimNoID: warn-once keys on the
	// check and the text, so a shared check let an ID-less text with
	// both Anim and Transition report only one of them.
	debugCheckContentTransitionNoID
	// debugCheckFormNoID fires from Form's generation when FormCfg.ID
	// is empty: no field can register with the form and it cannot
	// submit (#1257).
	debugCheckFormNoID
	// debugCheckKeepAwake fires from reconcileKeepAwake when the
	// platform could not begin or end the request to keep the display
	// on (#1172).
	debugCheckKeepAwake
	// debugCheckGridConfig fires from a Grid or UniformGrid's generation
	// when its config or a cell's placement is one the layout silently
	// repairs: an unused field, a cell moved into range, overlapping
	// cells, a child with no room (#1579).
	debugCheckGridConfig
)

// checkCategory maps an internal check to the public category that
// gates it. debugWarn consults this so every finding site stays behind
// the mask even when reached outside the gated entry points.
func checkCategory(check debugCheck) DebugCategory {
	switch check {
	case debugCheckDupID:
		return DebugDuplicates
	case debugCheckFocusNoID, debugCheckScrollNoID,
		debugCheckMouseLeaveNoID, debugCheckTextAnimNoID,
		debugCheckContentTransitionNoID, debugCheckFormNoID,
		debugCheckInteractiveIDMismatch, debugCheckInteractiveKeyboard:
		return DebugMissingIDs
	case debugCheckUnconsumed:
		return DebugUnconsumed
	case debugCheckListboxNoHeight, debugCheckListHeightsCapped,
		debugCheckListWidthRatchet:
		return DebugListboxNoHeight
	case debugCheckUnscopedID:
		return DebugUnscopedIDs
	case debugCheckGradientResampled:
		return DebugGradientResampled
	case debugCheckWrapOverflow:
		return DebugWrapOverflow
	case debugCheckDeferredLoop, debugCheckLinkNotOpened:
		return DebugCallbacks
	case debugCheckWindowTransparency, debugCheckWindowOpacity,
		debugCheckWindowVSync, debugCheckWindowHide, debugCheckKeepAwake:
		return DebugWindowDegraded
	case debugCheckUnresolvedKey, debugCheckEffIDPhase:
		return DebugUnresolvedKeys
	case debugCheckStampDrift:
		return DebugStampDrift
	case debugCheckUnknownFocus:
		return DebugUnknownFocus
	case debugCheckGlyphLayoutFallback, debugCheckTextOverBudget,
		debugCheckTextGradientDropped:
		return DebugGlyphLayoutFallback
	case debugCheckLayoutInvariant:
		return DebugLayoutInvariants
	case debugCheckFixedSizing, debugCheckGridConfig:
		return DebugSizing
	case debugCheckLowContrast:
		return DebugLowContrast
	case debugCheckAutoIDShift, debugCheckAutoIDReserved:
		return DebugAutoIDs
	default:
		panic("gui: checkCategory has no category for debugCheck " +
			strconv.Itoa(int(check)))
	}
}

// debugPath renders a tree path as "0/3/1". The root is "root".
func debugPath(path []int) string {
	if len(path) == 0 {
		return "root"
	}
	var b strings.Builder
	for i, n := range path {
		if i > 0 {
			b.WriteByte('/')
		}
		b.WriteString(strconv.Itoa(n))
	}
	return b.String()
}

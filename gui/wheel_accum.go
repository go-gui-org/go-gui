package gui

import "time"

// wheelLines is the scroll distance of one notch in lines (see
// Event.ScrollY). A precise source must add up to this before the
// widget steps one item.
const wheelLines = 3

// wheelEpsilon absorbs float32 rounding so ten events of 0.3
// reach 3.
const wheelEpsilon = 1e-3

// wheelIdle is the pause after which a carried remainder is
// stale. Events inside one gesture or one momentum tail arrive within a
// frame or two, so half a second is a new gesture.
const wheelIdle = 500 * time.Millisecond

// wheelKey names one scrolled target: a widget and, for a composite such
// as the date roller, one of its drums (empty otherwise). Keyed by name, not
// position, so a display mode change cannot pass one drum's remainder to another. A struct key avoids
// building a string per event.
type wheelKey struct {
	id   string
	part string
}

// wheelState is the carried remainder and when it last changed.
type wheelState struct {
	acc float32
	at  time.Time
}

// wheelAccumulate adds a precise scroll delta to the target's
// carried remainder and reports whether one step is due. A change of
// direction, or a pause of wheelIdle, drops the remainder. After
// a step the remainder is clamped below one notch, so a momentum burst
// gives at most one step per event and the drum does not run on. No
// allocation per event.
func wheelAccumulate(w *Window, key wheelKey, dy float32) bool {
	m := StateMap[wheelKey, wheelState](w, nsWheelAccum, capModerate)
	now := w.Now()
	st, _ := m.Get(key)
	acc := st.acc
	if (acc > 0) != (dy > 0) || now.Sub(st.at) > wheelIdle {
		acc = 0
	}
	acc += dy
	mag := acc
	if mag < 0 {
		mag = -mag
	}
	if mag < wheelLines-wheelEpsilon {
		m.Set(key, wheelState{acc, now})
		return false
	}
	// Spend one notch, keep the sub-notch remainder, drop the rest.
	rem := mag - wheelLines
	if rem >= wheelLines-wheelEpsilon {
		rem = 0
	}
	if acc < 0 {
		rem = -rem
	}
	m.Set(key, wheelState{rem, now})
	return true
}

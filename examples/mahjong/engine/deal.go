package engine

// RandSource abstracts random numbers so tests can fix a deal.
// *math/rand/v2.Rand satisfies it.
type RandSource interface {
	IntN(n int) int
}

// dealAttempts bounds how many random play-outs dealSolvable tries
// before it gives up. A failed attempt is one where the random removal
// order strands tiles; on the built-in layouts almost every attempt
// succeeds, so the bound only guards against a pathological layout.
const dealAttempts = 200

// shuffleFaces shuffles fs in place (Fisher-Yates).
func shuffleFaces(fs []Face, rng RandSource) {
	for i := len(fs) - 1; i > 0; i-- {
		j := rng.IntN(i + 1)
		fs[i], fs[j] = fs[j], fs[i]
	}
}

// dealSolvable assigns faces to the slots marked in live so that the
// result can be cleared. faces must form matching pairs (deckPairs).
//
// The method plays the board forward on positions alone: while slots
// remain, pick two random free slots and remove them. Whether a slot is
// free does not depend on faces, so giving each removed pair two matching
// faces turns that removal order into a solution. If the play-out strands
// tiles (fewer than two free slots with tiles left), the attempt is
// thrown away and another one starts.
//
// It writes into out (indexed like live) and returns the removal order
// that clears the board. ok is false when no attempt succeeded; out is
// then unchanged.
func dealSolvable(b *Board, live []bool, faces []Face, out []Face,
	rng RandSource,
) (order [][2]int, ok bool) {
	pairs := deckPairs(faces)
	n := len(live)
	work := make([]bool, n)
	assign := make([]Face, n)
	free := make([]int, 0, n)
	shuffled := make([][2]Face, len(pairs))
	order = make([][2]int, 0, len(pairs))
	for range dealAttempts {
		order = order[:0]
		copy(work, live)
		copy(shuffled, pairs)
		for i := len(shuffled) - 1; i > 0; i-- {
			j := rng.IntN(i + 1)
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		}
		ok = true
		for _, pr := range shuffled {
			free = b.AppendFree(free[:0], work)
			if len(free) < 2 {
				ok = false
				break
			}
			ai := rng.IntN(len(free))
			bi := rng.IntN(len(free) - 1)
			if bi >= ai {
				bi++
			}
			a, c := free[ai], free[bi]
			assign[a], assign[c] = pr[0], pr[1]
			work[a], work[c] = false, false
			order = append(order, [2]int{a, c})
		}
		if ok {
			for i := range live {
				if live[i] {
					out[i] = assign[i]
				}
			}
			return order, true
		}
	}
	return nil, false
}

// dealRandom assigns faces to the live slots in random order, with no
// guarantee that the result can be cleared. It is the fallback when
// dealSolvable gives up.
func dealRandom(live []bool, faces []Face, out []Face, rng RandSource) {
	fs := append([]Face(nil), faces...)
	shuffleFaces(fs, rng)
	k := 0
	for i := range live {
		if live[i] && k < len(fs) {
			out[i] = fs[k]
			k++
		}
	}
}

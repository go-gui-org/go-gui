// Package engine holds the rules of Mahjong Solitaire: tiles, board
// layouts, free-tile detection, dealing, moves, undo and hints. It does not
// import go-gui, so the rules can be tested and reused without a window.
package engine

// Suit groups faces. Flowers and seasons are "bonus" suits: any two tiles
// of the same bonus suit match.
type Suit uint8

// Suits of a Mahjong Solitaire set.
const (
	SuitMan    Suit = iota // characters
	SuitPin                // circles
	SuitSou                // bamboo
	SuitWind               // east, south, west, north
	SuitDragon             // red, green, white
	SuitFlower             // plum, orchid, chrysanthemum, bamboo
	SuitSeason             // spring, summer, autumn, winter
)

// Face is one tile design. The deck holds four copies of each regular
// face and one copy of each flower and season.
type Face uint8

// Faces in atlas order. The order is part of the atlas contract: FaceID
// returns the symbol id in assets/tiles.svg for each value.
const (
	Man1 Face = iota
	Man2
	Man3
	Man4
	Man5
	Man6
	Man7
	Man8
	Man9
	Pin1
	Pin2
	Pin3
	Pin4
	Pin5
	Pin6
	Pin7
	Pin8
	Pin9
	Sou1
	Sou2
	Sou3
	Sou4
	Sou5
	Sou6
	Sou7
	Sou8
	Sou9
	WindEast
	WindSouth
	WindWest
	WindNorth
	DragonRed
	DragonGreen
	DragonWhite
	FlowerPlum
	FlowerOrchid
	FlowerChrysanthemum
	FlowerBamboo
	SeasonSpring
	SeasonSummer
	SeasonAutumn
	SeasonWinter

	// FaceCount is the number of distinct faces.
	FaceCount
)

// DeckSize is the number of tiles in a full Mahjong Solitaire set:
// 34 regular faces × 4 copies + 4 flowers + 4 seasons.
const DeckSize = 144

// faceIDs are the stable atlas symbol ids. They never change once
// published, so saved games or external tools can key on them.
var faceIDs = [FaceCount]string{
	"man-1", "man-2", "man-3", "man-4", "man-5", "man-6", "man-7", "man-8", "man-9",
	"pin-1", "pin-2", "pin-3", "pin-4", "pin-5", "pin-6", "pin-7", "pin-8", "pin-9",
	"sou-1", "sou-2", "sou-3", "sou-4", "sou-5", "sou-6", "sou-7", "sou-8", "sou-9",
	"wind-east", "wind-south", "wind-west", "wind-north",
	"dragon-red", "dragon-green", "dragon-white",
	"flower-plum", "flower-orchid", "flower-chrysanthemum", "flower-bamboo",
	"season-spring", "season-summer", "season-autumn", "season-winter",
}

// faceNames are human-readable names for accessibility labels.
var faceNames = [FaceCount]string{
	"1 of characters", "2 of characters", "3 of characters", "4 of characters",
	"5 of characters", "6 of characters", "7 of characters", "8 of characters",
	"9 of characters",
	"1 of circles", "2 of circles", "3 of circles", "4 of circles", "5 of circles",
	"6 of circles", "7 of circles", "8 of circles", "9 of circles",
	"1 of bamboo", "2 of bamboo", "3 of bamboo", "4 of bamboo", "5 of bamboo",
	"6 of bamboo", "7 of bamboo", "8 of bamboo", "9 of bamboo",
	"east wind", "south wind", "west wind", "north wind",
	"red dragon", "green dragon", "white dragon",
	"plum flower", "orchid flower", "chrysanthemum flower", "bamboo flower",
	"spring season", "summer season", "autumn season", "winter season",
}

// ID returns the stable atlas symbol id of f, for example "man-1".
func (f Face) ID() string {
	if f >= FaceCount {
		return ""
	}
	return faceIDs[f]
}

// Name returns a readable name of f, for example "east wind".
func (f Face) Name() string {
	if f >= FaceCount {
		return ""
	}
	return faceNames[f]
}

// Suit returns the suit f belongs to.
func (f Face) Suit() Suit {
	switch {
	case f <= Man9:
		return SuitMan
	case f <= Pin9:
		return SuitPin
	case f <= Sou9:
		return SuitSou
	case f <= WindNorth:
		return SuitWind
	case f <= DragonWhite:
		return SuitDragon
	case f <= FlowerBamboo:
		return SuitFlower
	default:
		return SuitSeason
	}
}

// IsBonus reports whether f is a flower or a season.
func (f Face) IsBonus() bool {
	s := f.Suit()
	return s == SuitFlower || s == SuitSeason
}

// Matches reports whether two tiles can be removed as a pair. Regular
// faces match only an identical face. Any flower matches any flower and
// any season matches any season.
func Matches(a, b Face) bool {
	if a.IsBonus() || b.IsBonus() {
		return a.Suit() == b.Suit()
	}
	return a == b
}

// matchKey maps a face to its matching class: the face itself for
// regular faces, or the first face of the suit for bonus faces. Two faces
// match exactly when their keys are equal. Hint and pair search use it to
// bucket tiles without a quadratic Matches scan.
func matchKey(f Face) Face {
	switch f.Suit() {
	case SuitFlower:
		return FlowerPlum
	case SuitSeason:
		return SeasonSpring
	}
	return f
}

// Deck returns the 144 tiles of a full set in face order.
func Deck() []Face {
	deck := make([]Face, 0, DeckSize)
	for f := range FaceCount {
		n := 4
		if f.IsBonus() {
			n = 1
		}
		for range n {
			deck = append(deck, f)
		}
	}
	return deck
}

// deckPairs splits a deck into matching pairs. Regular faces pair with
// their own copies; the four flowers form two pairs, as do the seasons.
// The deal places pairs, not single tiles, so every placed pair is a
// legal match.
func deckPairs(deck []Face) [][2]Face {
	byKey := map[Face][]Face{}
	order := make([]Face, 0, FaceCount)
	for _, f := range deck {
		k := matchKey(f)
		if _, ok := byKey[k]; !ok {
			order = append(order, k)
		}
		byKey[k] = append(byKey[k], f)
	}
	pairs := make([][2]Face, 0, len(deck)/2)
	for _, k := range order {
		fs := byKey[k]
		for i := 0; i+1 < len(fs); i += 2 {
			pairs = append(pairs, [2]Face{fs[i], fs[i+1]})
		}
	}
	return pairs
}

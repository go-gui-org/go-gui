package svg

import (
	"math"
	"reflect"
	"testing"
)

// --- Small pure functions ---

func TestPathIsNumberTokenDigit(t *testing.T) {
	if !isNumberToken("42") {
		t.Fatalf("'42' should be a number token")
	}
}

func TestPathIsNumberTokenNegative(t *testing.T) {
	if !isNumberToken("-3.5") {
		t.Fatalf("'-3.5' should be a number token")
	}
}

func TestPathIsNumberTokenDot(t *testing.T) {
	if !isNumberToken(".5") {
		t.Fatalf("'.5' should be a number token")
	}
}

func TestPathIsNumberTokenCommand(t *testing.T) {
	if isNumberToken("M") {
		t.Fatalf("'M' should not be a number token")
	}
}

func TestPathIsNumberTokenEmpty(t *testing.T) {
	if isNumberToken("") {
		t.Fatalf("empty should not be a number token")
	}
}

func TestPathParseF32Valid(t *testing.T) {
	if f32Abs(parseF32("3.14")-3.14) > 1e-4 {
		t.Fatalf("expected 3.14, got %f", parseF32("3.14"))
	}
}

func TestPathParseF32Negative(t *testing.T) {
	if f32Abs(parseF32("-2.5")+2.5) > 1e-5 {
		t.Fatalf("expected -2.5, got %f", parseF32("-2.5"))
	}
}

func TestPathParseF32Invalid(t *testing.T) {
	if parseF32("abc") != 0 {
		t.Fatalf("invalid should return 0")
	}
}

func TestPathParseF32NonFinite(t *testing.T) {
	if parseF32("NaN") != 0 {
		t.Fatalf("NaN should return 0")
	}
	if parseF32("Inf") != 0 {
		t.Fatalf("Inf should return 0")
	}
}

func TestPathParseNumberList(t *testing.T) {
	nums := parseNumberList("1 2,3 4")
	if len(nums) != 4 {
		t.Fatalf("expected 4 numbers, got %d", len(nums))
	}
	if nums[0] != 1 || nums[1] != 2 || nums[2] != 3 || nums[3] != 4 {
		t.Fatalf("expected [1,2,3,4], got %v", nums)
	}
}

func TestPathParseNumberListEmpty(t *testing.T) {
	nums := parseNumberList("")
	if len(nums) != 0 {
		t.Fatalf("expected empty, got %v", nums)
	}
}

// --- tokenizePath ---

func TestPathTokenizeSimple(t *testing.T) {
	tokens := tokenizePath("M 10 20 L 30 40")
	expected := []string{"M", "10", "20", "L", "30", "40"}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d: %v", len(expected), len(tokens), tokens)
	}
	for i := range expected {
		if tokens[i] != expected[i] {
			t.Fatalf("token[%d] = %q, want %q", i, tokens[i], expected[i])
		}
	}
}

func TestPathTokenizeCommas(t *testing.T) {
	tokens := tokenizePath("M10,20L30,40")
	expected := []string{"M", "10", "20", "L", "30", "40"}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d: %v", len(expected), len(tokens), tokens)
	}
	for i := range expected {
		if tokens[i] != expected[i] {
			t.Fatalf("token[%d] = %q, want %q", i, tokens[i], expected[i])
		}
	}
}

func TestPathTokenizeNegativesAndDots(t *testing.T) {
	tokens := tokenizePath("M-5-10L3.5.7")
	// Should split: M, -5, -10, L, 3.5, .7
	if len(tokens) != 6 {
		t.Fatalf("expected 6 tokens, got %d: %v", len(tokens), tokens)
	}
	if tokens[1] != "-5" || tokens[2] != "-10" {
		t.Fatalf("negative split failed: %v", tokens)
	}
	if tokens[4] != "3.5" || tokens[5] != ".7" {
		t.Fatalf("dot split failed: %v", tokens)
	}
}

func TestPathTokenizeEmpty(t *testing.T) {
	tokens := tokenizePath("")
	if len(tokens) != 0 {
		t.Fatalf("expected empty, got %v", tokens)
	}
}

// --- parsePathD ---

func TestPathParsePathDMoveTo(t *testing.T) {
	segs := parsePathD("M 10 20")
	if len(segs) != 1 || segs[0].Cmd != cmdMoveTo {
		t.Fatalf("expected 1 MoveTo, got %v", segs)
	}
	if segs[0].Points[0] != 10 || segs[0].Points[1] != 20 {
		t.Fatalf("expected (10,20), got %v", segs[0].Points)
	}
}

func TestPathParsePathDLineTo(t *testing.T) {
	segs := parsePathD("M 0 0 L 10 20")
	if len(segs) != 2 || segs[1].Cmd != cmdLineTo {
		t.Fatalf("expected MoveTo+LineTo, got %v", segs)
	}
}

func TestPathParsePathDRelative(t *testing.T) {
	segs := parsePathD("M 10 10 l 5 5")
	if len(segs) != 2 {
		t.Fatalf("expected 2 segments, got %d", len(segs))
	}
	// Relative: (10+5, 10+5) = (15, 15)
	if f32Abs(segs[1].Points[0]-15) > 1e-5 || f32Abs(segs[1].Points[1]-15) > 1e-5 {
		t.Fatalf("expected (15,15), got %v", segs[1].Points)
	}
}

func TestPathParsePathDHorizontal(t *testing.T) {
	segs := parsePathD("M 0 5 H 10")
	if len(segs) != 2 || segs[1].Cmd != cmdLineTo {
		t.Fatalf("expected LineTo for H, got %v", segs)
	}
	if segs[1].Points[0] != 10 || segs[1].Points[1] != 5 {
		t.Fatalf("H should keep Y=5, got %v", segs[1].Points)
	}
}

func TestPathParsePathDVertical(t *testing.T) {
	segs := parsePathD("M 5 0 V 10")
	if len(segs) != 2 {
		t.Fatalf("expected 2 segments, got %d", len(segs))
	}
	if segs[1].Points[0] != 5 || segs[1].Points[1] != 10 {
		t.Fatalf("V should keep X=5, got %v", segs[1].Points)
	}
}

func TestPathParsePathDClose(t *testing.T) {
	segs := parsePathD("M 0 0 L 10 0 L 10 10 Z")
	if segs[len(segs)-1].Cmd != cmdClose {
		t.Fatalf("last segment should be Close")
	}
}

func TestPathParsePathDCubic(t *testing.T) {
	segs := parsePathD("M 0 0 C 10 0 10 10 0 10")
	if len(segs) != 2 || segs[1].Cmd != cmdCubicTo {
		t.Fatalf("expected CubicTo, got %v", segs)
	}
	if len(segs[1].Points) != 6 {
		t.Fatalf("CubicTo should have 6 args, got %d", len(segs[1].Points))
	}
}

func TestPathParsePathDQuad(t *testing.T) {
	segs := parsePathD("M 0 0 Q 5 10 10 0")
	if len(segs) != 2 || segs[1].Cmd != cmdQuadTo {
		t.Fatalf("expected QuadTo, got %v", segs)
	}
	if len(segs[1].Points) != 4 {
		t.Fatalf("QuadTo should have 4 args, got %d", len(segs[1].Points))
	}
}

func TestPathParsePathDEmpty(t *testing.T) {
	segs := parsePathD("")
	if len(segs) != 0 {
		t.Fatalf("expected empty, got %v", segs)
	}
}

// Regression: arg-less commands (Z) followed by another command
// (M) must not swallow the subsequent command. Before the fix,
// iBefore was captured after the cmd-letter was consumed, so the
// post-switch "no progress" skip discarded the M and collapsed
// all subpaths into one malformed contour (wind-toy bug).
func TestPathParsePathDZFollowedByMKeepsSubpaths(t *testing.T) {
	segs := parsePathD("M0,0 L1,0 L1,1 Z M5,5 L6,5 L6,6 Z")
	moves := 0
	closes := 0
	for _, s := range segs {
		switch s.Cmd {
		case cmdMoveTo:
			moves++
		case cmdClose:
			closes++
		}
	}
	if moves != 2 {
		t.Fatalf("expected 2 MoveTo segments, got %d (segs=%v)", moves, segs)
	}
	if closes != 2 {
		t.Fatalf("expected 2 Close segments, got %d", closes)
	}
}

// --- vectorAngle ---

func TestPathVectorAngleParallel(t *testing.T) {
	a := vectorAngle(1, 0, 1, 0)
	if f32Abs(a) > 1e-5 {
		t.Fatalf("parallel vectors should have angle 0, got %f", a)
	}
}

func TestPathVectorAnglePerpendicular(t *testing.T) {
	a := vectorAngle(1, 0, 0, 1)
	if f32Abs(a-math.Pi/2) > 1e-4 {
		t.Fatalf("expected pi/2, got %f", a)
	}
}

func TestPathVectorAngleOpposite(t *testing.T) {
	a := vectorAngle(1, 0, -1, 0)
	if f32Abs(a-math.Pi) > 1e-4 {
		t.Fatalf("expected pi, got %f", a)
	}
}

func TestPathVectorAngleZeroLength(t *testing.T) {
	a := vectorAngle(0, 0, 1, 0)
	if a != 0 {
		t.Fatalf("zero-length should return 0, got %f", a)
	}
}

// --- arcToCubic ---

func TestPathArcToCubicZeroRadius(t *testing.T) {
	segs := arcToCubic(0, 0, 0, 0, 0, false, true, 10, 0)
	if len(segs) != 1 || segs[0].Cmd != cmdLineTo {
		t.Fatalf("zero radius should produce LineTo, got %v", segs)
	}
}

func TestPathArcToCubicQuarterCircle(t *testing.T) {
	segs := arcToCubic(10, 0, 10, 10, 0, false, true, 0, 10)
	if len(segs) < 1 {
		t.Fatalf("expected at least 1 segment, got %d", len(segs))
	}
	for _, seg := range segs {
		if seg.Cmd != cmdCubicTo {
			t.Fatalf("expected CubicTo segments, got cmd=%d", seg.Cmd)
		}
	}
	// Last segment endpoint should be near (0,10)
	last := segs[len(segs)-1]
	ex := last.Points[4]
	ey := last.Points[5]
	if f32Abs(ex) > 0.5 || f32Abs(ey-10) > 0.5 {
		t.Fatalf("endpoint should be near (0,10), got (%f,%f)", ex, ey)
	}
}

// arcToCubic regression: non-finite / overflow inputs must not panic.
// See gui/svg/path.go arcToCubic guard and nSegs clamp.
func TestPathArcToCubicNonFinite(t *testing.T) {
	tests := []struct {
		name                string
		x1, y1, rx, ry, phi float32
		largeArc, sweep     bool
		x2, y2              float32
	}{
		{
			name: "rx NaN",
			rx:   float32(math.NaN()), ry: 10, x1: 0, y1: 0, x2: 10, y2: 10,
		},
		{
			name: "ry NaN",
			rx:   10, ry: float32(math.NaN()), x1: 0, y1: 0, x2: 10, y2: 10,
		},
		{
			name: "rx +Inf",
			rx:   float32(math.Inf(1)), ry: 10, x1: 0, y1: 0, x2: 10, y2: 10,
		},
		{
			name: "ry -Inf",
			rx:   10, ry: float32(math.Inf(-1)), x1: 0, y1: 0, x2: 10, y2: 10,
		},
		{
			// Squares overflow float32: 2e19 * 2e19 = 4e38 → +Inf
			name: "large radii overflow float32 squares",
			rx:   2e19, ry: 2e19, x1: 0, y1: 0, x2: 10, y2: 10,
		},
		{
			// Extreme y2 produces near-coincident endpoints after
			// transform, denominator ~0 before the identical-endpoint
			// guard fires.
			name: "extreme y2 with large radii",
			rx:   5, ry: 5, x1: 0, y1: 0, phi: 45,
			largeArc: false, sweep: false, x2: 8, y2: 1e19,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Must not panic.
			segs := arcToCubic(tt.x1, tt.y1, tt.rx, tt.ry,
				tt.phi, tt.largeArc, tt.sweep, tt.x2, tt.y2)
			// Must produce a valid fallback segment.
			if len(segs) == 0 {
				t.Fatal("expected fallback segment, got empty")
			}
			for _, s := range segs {
				if s.Cmd != cmdLineTo && s.Cmd != cmdCubicTo {
					t.Fatalf("expected LineTo or CubicTo, got cmd=%d", s.Cmd)
				}
				for _, v := range s.Points {
					if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
						t.Fatalf("non-finite point %v in segment", v)
					}
				}
			}
		})
	}
}

// Regression: FuzzParseSvg found input where arc radii overflow during
// squaring (ryAbs*ryAbs → +Inf), producing NaN in the centre-point
// denominator, then NaN nSegs, then panic in make().
func TestPathArcToCubicFuzzRegression(t *testing.T) {
	// Equivalent to the fuzzer's path:
	// <path d="...A 1000000000000000000000000000000 ..."/>
	ry := float32(1e30)
	// Must not panic, must fall back to line.
	segs := arcToCubic(0, 0, 5, ry, 0, false, false, 10, 10)
	if len(segs) == 0 {
		t.Fatal("expected fallback segment")
	}
	if segs[0].Cmd != cmdLineTo {
		t.Fatalf("expected LineTo fallback, got cmd=%d", segs[0].Cmd)
	}
}

// SVG arc flags are one character, '0' or '1', and need no separator: "00.5.5" is
// large-arc 0, sweep 0, x .5, y .5 (#1459). The expected curves come from
// arcToCubic with the flags given directly, so a parser that drops the arc or
// reads a wrong flag value cannot pass.
func TestPathParsePathDArcPackedFlags(t *testing.T) {
	for _, tc := range []struct {
		d               string
		largeArc, sweep bool
		x, y            float32
	}{
		{"M0 0a1 1 0 00.5.5", false, false, .5, .5},
		{"M0 0a1 1 0 01.5.5", false, true, .5, .5},
		{"M0 0a1 1 0 10.5.5", true, false, .5, .5},
		{"M0 0a1 1 0 111 1", true, true, 1, 1},
		{"M0 0A1 1 0 011-1", false, true, 1, -1},
	} {
		want := append([]pathSegment{{cmdMoveTo, []float32{0, 0}}},
			arcToCubic(0, 0, 1, 1, 0, tc.largeArc, tc.sweep, tc.x, tc.y)...)
		if got := parsePathD(tc.d); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %v, want %v", tc.d, got, want)
		}
	}
}

// Two packed arcs after one command letter: the split of the first arc's token
// must not move the start of the second arc.
func TestPathParsePathDArcPackedFlagsRepeat(t *testing.T) {
	got := parsePathD("M0 0a1 1 0 011-1 1 1 0 10-1 1")
	want := parsePathD("M0 0a1 1 0 0 1 1 -1a1 1 0 1 0 -1 1")
	if len(want) < 3 || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// A truncated arc draws nothing, and the command after it still runs.
func TestPathParsePathDArcTruncatedKeepsNextCommand(t *testing.T) {
	want := []pathSegment{
		{cmdMoveTo, []float32{0, 0}},
		{cmdLineTo, []float32{5, 5}},
	}
	for _, d := range []string{"M0 0a1 1 0 00L5 5", "M0 0a1 1 0 0 0 1L5 5"} {
		if got := parsePathD(d); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %v, want %v", d, got, want)
		}
	}
}

// A flag that does not start with '0' or '1' keeps the lenient reading: the whole
// token, non-zero is true. A truncated arc adds nothing.
func TestPathParsePathDArcMalformed(t *testing.T) {
	got := parsePathD("M0 0a1 1 0 .5 0 1 1")
	want := parsePathD("M0 0a1 1 0 1 0 1 1")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("lenient flag: got %v, want %v", got, want)
	}
	move := pathSegment{cmdMoveTo, []float32{0, 0}}
	for d, want := range map[string][]pathSegment{
		"M0 0a1 1 0 00":     {move},
		"M0 0a1 1":          {move},
		"M0 0a1 1 0 0 0 1z": {move, {cmdClose, nil}},
	} {
		if got := parsePathD(d); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %v, want %v", d, got, want)
		}
	}
}

// Flags written as floats are not valid SVG, but some generators write them. A
// large-arc flag with a '.' cannot be a packed flag, so both flags are read as
// whole numbers.
func TestPathParsePathDArcFloatFlags(t *testing.T) {
	want := parsePathD("M0 0A5 5 0 0 1 10 0")
	for _, d := range []string{
		"M0 0A5 5 0 0.0 1.0 10 0",
		"M0 0A5.0 5.0 0.0 0.000 1.000 10.0 0.0",
	} {
		if got := parsePathD(d); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %v, want %v", d, got, want)
		}
	}
}

// After a plain large-arc flag the SVG grammar applies: "1.0" is sweep 1 and x .0.
// The last 0 starts an arc that is incomplete and draws nothing.
func TestPathParsePathDArcPlainThenFloatFlag(t *testing.T) {
	got := parsePathD("M0 0A5 5 0 0 1.0 10 0")
	want := parsePathD("M0 0A5 5 0 0 1 0 10")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// The Docker icon from Simple Icons, as reported in #1459. Every point, control
// points included, must stay near its 24x24 viewBox.
func TestPathParsePathDDockerIcon(t *testing.T) {
	const d = "M13.983 11.078h2.119a.186.186 0 00.186-.185V9.006a.186.186 0 00-.186-." +
		"186h-2.119a.185.185 0 00-.185.185v1.888c0 .102.083.185.185.185m-2.954-" +
		"5.43h2.118a.186.186 0 00.186-.186V3.574a.186.186 0 00-.186-.185h-2.118" +
		"a.185.185 0 00-.185.185v1.888c0 .102.082.185.185.185m0 2.716h2.118a.18" +
		"7.187 0 00.186-.186V6.29a.186.186 0 00-.186-.185h-2.118a.185.185 0 00-" +
		".185.185v1.887c0 .102.082.185.185.186m-2.93 0h2.12a.186.186 0 00.184-." +
		"186V6.29a.185.185 0 00-.185-.185H8.1a.185.185 0 00-.185.185v1.887c0 .1" +
		"02.083.185.185.186m-2.964 0h2.119a.186.186 0 00.185-.186V6.29a.185.185" +
		" 0 00-.185-.185H5.136a.186.186 0 00-.186.185v1.887c0 .102.084.185.186." +
		"186m5.893 2.715h2.118a.186.186 0 00.186-.185V9.006a.186.186 0 00-.186-" +
		".186h-2.118a.185.185 0 00-.185.185v1.888c0 .102.082.185.185.185m-2.93 " +
		"0h2.12a.185.185 0 00.184-.185V9.006a.185.185 0 00-.184-.186h-2.12a.185" +
		".185 0 00-.184.185v1.888c0 .102.083.185.185.185m-2.964 0h2.119a.185.18" +
		"5 0 00.185-.185V9.006a.185.185 0 00-.184-.186h-2.12a.186.186 0 00-.186" +
		".186v1.887c0 .102.084.185.186.185m-2.92 0h2.12a.185.185 0 00.184-.185V" +
		"9.006a.185.185 0 00-.184-.186h-2.12a.185.185 0 00-.184.185v1.888c0 .10" +
		"2.082.185.185.185M23.763 9.89c-.065-.051-.672-.51-1.954-.51-.338.001-." +
		"676.03-1.01.087-.248-1.7-1.653-2.53-1.716-2.566l-.344-.199-.226.327c-." +
		"284.438-.49.922-.612 1.43-.23.97-.09 1.882.403 2.661-.595.332-1.55.413" +
		"-1.744.42H.751a.751.751 0 00-.75.748 11.376 11.376 0 00.692 4.062c.545" +
		" 1.428 1.355 2.48 2.41 3.124 1.18.723 3.1 1.137 5.275 1.137.983.003 1." +
		"963-.086 2.93-.266a12.248 12.248 0 003.823-1.389c.98-.567 1.86-1.288 2" +
		".61-2.136 1.252-1.418 1.998-2.997 2.553-4.4h.221c1.372 0 2.215-.549 2." +
		"68-1.009.309-.293.55-.65.707-1.046l.098-.288Z"
	segs := parsePathD(d)
	if len(segs) == 0 {
		t.Fatal("no segments")
	}
	minX, minY := float32(math.MaxFloat32), float32(math.MaxFloat32)
	var maxX, maxY float32
	for i, s := range segs {
		for j := 0; j+1 < len(s.Points); j += 2 {
			x, y := s.Points[j], s.Points[j+1]
			if x < -0.5 || x > 24.5 || y < 2.5 || y > 21.5 {
				t.Fatalf("segment %d: point (%v, %v) outside viewBox", i, x, y)
			}
			minX, maxX = min(minX, x), max(maxX, x)
			minY, maxY = min(minY, y), max(maxY, y)
		}
	}
	// The whole icon is present: it reaches the four sides of its bounds.
	if minX > 0.5 || maxX < 23.5 || minY > 3.5 || maxY < 20 {
		t.Fatalf("bounds x %v..%v, y %v..%v: shapes are missing",
			minX, maxX, minY, maxY)
	}
}

package svg

import (
	"math"
	"strconv"
)

// pathParser holds mutable state during SVG path d-attribute parsing.
type pathParser struct {
	tokens   []string
	i        int
	segments []pathSegment

	curX, curY           float32
	startX, startY       float32
	lastCtrlX, lastCtrlY float32
	lastCmd              byte
}

// parsePathD parses the SVG path d attribute into segments.
func parsePathD(d string) []pathSegment {
	p := pathParser{
		tokens:   tokenizePath(d),
		segments: make([]pathSegment, 0, 32),
	}
	return p.parse()
}

func (p *pathParser) parse() []pathSegment {
	for p.i < len(p.tokens) && len(p.segments) < maxPathSegments {
		token := p.tokens[p.i]
		if len(token) == 0 {
			p.i++
			continue
		}

		c := token[0]
		isCmd := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')

		// DoS guard. Captured before cmd-letter consumption so an
		// arg-less command (e.g. Z) followed by another command
		// (e.g. M) can't trip the post-switch skip and lose data.
		iBefore := p.i
		cmd := p.lastCmd
		if isCmd {
			cmd = c
			p.i++
		}

		cmd = p.dispatch(cmd)

		if p.i == iBefore {
			p.i++
		}
		p.lastCmd = cmd
	}
	return p.segments
}

func (p *pathParser) dispatch(cmd byte) byte {
	switch cmd {
	case 'M', 'm':
		return p.parseMoveTo(cmd)
	case 'L', 'l':
		return p.parseLineTo(cmd)
	case 'H', 'h':
		return p.parseHLineTo(cmd)
	case 'V', 'v':
		return p.parseVLineTo(cmd)
	case 'C', 'c':
		return p.parseCubicTo(cmd)
	case 'S', 's':
		return p.parseSmoothCubic(cmd)
	case 'Q', 'q':
		return p.parseQuadTo(cmd)
	case 'T', 't':
		return p.parseSmoothQuad(cmd)
	case 'A', 'a':
		return p.parseArcTo(cmd)
	case 'Z', 'z':
		return p.parseClose(cmd)
	default:
		p.i++
		return cmd
	}
}

func (p *pathParser) parseMoveTo(cmd byte) byte {
	relative := cmd == 'm'
	nextCmd := byte('L')
	if relative {
		nextCmd = 'l'
	}
	first := true
	for p.i < len(p.tokens) && isNumberToken(p.tokens[p.i]) {
		x := parseF32(p.tokens[p.i])
		y := float32(0)
		if p.i+1 < len(p.tokens) {
			y = parseF32(p.tokens[p.i+1])
		}
		p.i += 2
		if relative {
			p.curX += x
			p.curY += y
		} else {
			p.curX = x
			p.curY = y
		}
		if first {
			p.segments = append(p.segments, pathSegment{cmdMoveTo, []float32{p.curX, p.curY}})
			p.startX = p.curX
			p.startY = p.curY
			first = false
		} else {
			p.segments = append(p.segments, pathSegment{cmdLineTo, []float32{p.curX, p.curY}})
		}
	}
	if first {
		return cmd
	}
	return nextCmd
}

func (p *pathParser) parseLineTo(cmd byte) byte {
	relative := cmd == 'l'
	for p.i < len(p.tokens) && isNumberToken(p.tokens[p.i]) {
		x := parseF32(p.tokens[p.i])
		y := float32(0)
		if p.i+1 < len(p.tokens) {
			y = parseF32(p.tokens[p.i+1])
		}
		p.i += 2
		if relative {
			p.curX += x
			p.curY += y
		} else {
			p.curX = x
			p.curY = y
		}
		p.segments = append(p.segments, pathSegment{cmdLineTo, []float32{p.curX, p.curY}})
	}
	return cmd
}

func (p *pathParser) parseHLineTo(cmd byte) byte {
	relative := cmd == 'h'
	for p.i < len(p.tokens) && isNumberToken(p.tokens[p.i]) {
		x := parseF32(p.tokens[p.i])
		p.i++
		if relative {
			p.curX += x
		} else {
			p.curX = x
		}
		p.segments = append(p.segments, pathSegment{cmdLineTo, []float32{p.curX, p.curY}})
	}
	return cmd
}

func (p *pathParser) parseVLineTo(cmd byte) byte {
	relative := cmd == 'v'
	for p.i < len(p.tokens) && isNumberToken(p.tokens[p.i]) {
		y := parseF32(p.tokens[p.i])
		p.i++
		if relative {
			p.curY += y
		} else {
			p.curY = y
		}
		p.segments = append(p.segments, pathSegment{cmdLineTo, []float32{p.curX, p.curY}})
	}
	return cmd
}

func (p *pathParser) parseCubicTo(cmd byte) byte {
	relative := cmd == 'c'
	for p.i+5 < len(p.tokens) && isNumberToken(p.tokens[p.i]) {
		c1x := parseF32(p.tokens[p.i])
		c1y := parseF32(p.tokens[p.i+1])
		c2x := parseF32(p.tokens[p.i+2])
		c2y := parseF32(p.tokens[p.i+3])
		x := parseF32(p.tokens[p.i+4])
		y := parseF32(p.tokens[p.i+5])
		p.i += 6
		if relative {
			p.segments = append(p.segments, pathSegment{cmdCubicTo, []float32{
				p.curX + c1x, p.curY + c1y,
				p.curX + c2x, p.curY + c2y,
				p.curX + x, p.curY + y,
			}})
			p.lastCtrlX = p.curX + c2x
			p.lastCtrlY = p.curY + c2y
			p.curX += x
			p.curY += y
		} else {
			p.segments = append(p.segments, pathSegment{cmdCubicTo, []float32{
				c1x, c1y, c2x, c2y, x, y,
			}})
			p.lastCtrlX = c2x
			p.lastCtrlY = c2y
			p.curX = x
			p.curY = y
		}
	}
	return cmd
}

func (p *pathParser) parseSmoothCubic(cmd byte) byte {
	relative := cmd == 's'
	for p.i+3 < len(p.tokens) && isNumberToken(p.tokens[p.i]) {
		var c1x, c1y float32
		if p.lastCmd == 'C' || p.lastCmd == 'c' || p.lastCmd == 'S' || p.lastCmd == 's' {
			c1x = p.curX*2 - p.lastCtrlX
			c1y = p.curY*2 - p.lastCtrlY
		} else {
			c1x = p.curX
			c1y = p.curY
		}
		c2x := parseF32(p.tokens[p.i])
		c2y := parseF32(p.tokens[p.i+1])
		x := parseF32(p.tokens[p.i+2])
		y := parseF32(p.tokens[p.i+3])
		p.i += 4
		if relative {
			p.segments = append(p.segments, pathSegment{cmdCubicTo, []float32{
				c1x, c1y,
				p.curX + c2x, p.curY + c2y,
				p.curX + x, p.curY + y,
			}})
			p.lastCtrlX = p.curX + c2x
			p.lastCtrlY = p.curY + c2y
			p.curX += x
			p.curY += y
		} else {
			p.segments = append(p.segments, pathSegment{cmdCubicTo, []float32{
				c1x, c1y, c2x, c2y, x, y,
			}})
			p.lastCtrlX = c2x
			p.lastCtrlY = c2y
			p.curX = x
			p.curY = y
		}
		p.lastCmd = cmd
	}
	return cmd
}

func (p *pathParser) parseQuadTo(cmd byte) byte {
	relative := cmd == 'q'
	for p.i+3 < len(p.tokens) && isNumberToken(p.tokens[p.i]) {
		cx := parseF32(p.tokens[p.i])
		cy := parseF32(p.tokens[p.i+1])
		x := parseF32(p.tokens[p.i+2])
		y := parseF32(p.tokens[p.i+3])
		p.i += 4
		if relative {
			p.segments = append(p.segments, pathSegment{cmdQuadTo, []float32{
				p.curX + cx, p.curY + cy,
				p.curX + x, p.curY + y,
			}})
			p.lastCtrlX = p.curX + cx
			p.lastCtrlY = p.curY + cy
			p.curX += x
			p.curY += y
		} else {
			p.segments = append(p.segments, pathSegment{cmdQuadTo, []float32{
				cx, cy, x, y,
			}})
			p.lastCtrlX = cx
			p.lastCtrlY = cy
			p.curX = x
			p.curY = y
		}
	}
	return cmd
}

func (p *pathParser) parseSmoothQuad(cmd byte) byte {
	relative := cmd == 't'
	for p.i+1 < len(p.tokens) && isNumberToken(p.tokens[p.i]) {
		var cx, cy float32
		if p.lastCmd == 'Q' || p.lastCmd == 'q' || p.lastCmd == 'T' || p.lastCmd == 't' {
			cx = p.curX*2 - p.lastCtrlX
			cy = p.curY*2 - p.lastCtrlY
		} else {
			cx = p.curX
			cy = p.curY
		}
		x := parseF32(p.tokens[p.i])
		y := parseF32(p.tokens[p.i+1])
		p.i += 2
		if relative {
			p.segments = append(p.segments, pathSegment{cmdQuadTo, []float32{
				cx, cy, p.curX + x, p.curY + y,
			}})
			p.lastCtrlX = cx
			p.lastCtrlY = cy
			p.curX += x
			p.curY += y
		} else {
			p.segments = append(p.segments, pathSegment{cmdQuadTo, []float32{
				cx, cy, x, y,
			}})
			p.lastCtrlX = cx
			p.lastCtrlY = cy
			p.curX = x
			p.curY = y
		}
		p.lastCmd = cmd
	}
	return cmd
}

func (p *pathParser) parseArcTo(cmd byte) byte {
	relative := cmd == 'a'
	// A flag can take only part of a token, so the number of tokens per arc is
	// not fixed. Each value is bounds-checked as it is read.
	for p.i < len(p.tokens) && isNumberToken(p.tokens[p.i]) {
		rx, _ := p.arcNum()
		ry, _ := p.arcNum()
		phi, _ := p.arcNum()
		largeArc, sweep := p.arcFlags()
		x, _ := p.arcNum()
		y, ok := p.arcNum()
		// A failed read consumes nothing, so each read after it fails too.
		// The last result thus covers all seven values.
		if !ok {
			break // truncated arc: draw nothing for it
		}

		ex, ey := x, y
		if relative {
			ex += p.curX
			ey += p.curY
		}

		if rx <= 0 || ry <= 0 || math.IsNaN(float64(rx)) || math.IsInf(float64(rx), 0) ||
			math.IsNaN(float64(ry)) || math.IsInf(float64(ry), 0) {
			p.segments = append(p.segments, pathSegment{cmdLineTo, []float32{ex, ey}})
		} else {
			arcSegs := arcToCubic(p.curX, p.curY, rx, ry, phi, largeArc, sweep, ex, ey)
			p.segments = append(p.segments, arcSegs...)
		}
		p.curX = ex
		p.curY = ey
	}
	return cmd
}

// arcNum reads one numeric arc argument. It is false, and consumes nothing, at
// the end of the tokens or at a command letter.
func (p *pathParser) arcNum() (float32, bool) {
	if p.i >= len(p.tokens) || !isNumberToken(p.tokens[p.i]) {
		return 0, false
	}
	v := parseF32(p.tokens[p.i])
	p.i++
	return v, true
}

// arcFlags reads the large-arc and sweep flags. Flags written as floats ("1.0")
// are not valid SVG, but some generators write them. A '.' cannot follow a valid
// large-arc flag, so such a token, or one that does not start with '0' or '1',
// makes both flags whole numbers, non-zero is true. A '.' can follow a valid
// sweep flag (x is ".5"), so the sweep token has no such test: after a plain "0"
// or "1" large-arc flag, "1.0" is sweep 1 and x ".0", as the SVG grammar says.
func (p *pathParser) arcFlags() (largeArc, sweep bool) {
	if p.i < len(p.tokens) {
		tok := p.tokens[p.i]
		if isNumberToken(tok) && ((tok[0] != '0' && tok[0] != '1') ||
			(len(tok) > 1 && tok[1] == '.')) {
			a, _ := p.arcNum()
			b, _ := p.arcNum()
			return a != 0, b != 0
		}
	}
	largeArc = p.arcFlag()
	sweep = p.arcFlag()
	return largeArc, sweep
}

// arcFlag reads one arc flag. In SVG path grammar a flag is exactly one '0' or
// '1' and needs no separator after it, so the tokenizer can join it with the
// next values ("00.5" is flag 0, flag 0, x .5). Only the arc parser knows that
// this argument is a flag, so the split is done here: the rest of the token is
// stored back in the same slot (a substring, no allocation) and read next.
// A token that starts with another character is malformed; the whole token is
// read and non-zero is true. At the end of the arguments it consumes nothing,
// and the arcNum calls that follow report the truncation.
func (p *pathParser) arcFlag() bool {
	if p.i >= len(p.tokens) || !isNumberToken(p.tokens[p.i]) {
		return false
	}
	tok := p.tokens[p.i]
	if tok[0] != '0' && tok[0] != '1' {
		v, _ := p.arcNum()
		return v != 0
	}
	if len(tok) > 1 {
		p.tokens[p.i] = tok[1:]
	} else {
		p.i++
	}
	return tok[0] == '1'
}

func (p *pathParser) parseClose(cmd byte) byte {
	p.segments = append(p.segments, pathSegment{cmdClose, nil})
	p.curX = p.startX
	p.curY = p.startY
	return cmd
}

// arcToCubic converts an SVG arc to cubic bezier curves.
func arcToCubic(x1, y1, rx, ry, phi float32, largeArc, sweep bool, x2, y2 float32) []pathSegment {
	if rx == 0 || ry == 0 || math.IsNaN(float64(rx)) || math.IsInf(float64(rx), 0) ||
		math.IsNaN(float64(ry)) || math.IsInf(float64(ry), 0) {
		return []pathSegment{{cmdLineTo, []float32{x2, y2}}}
	}
	// SVG spec: "If the endpoints (x1, y1) and (x2, y2) are identical,
	// then this is equivalent to omitting the elliptical arc segment
	// entirely." Without this guard the denominator (rx2*y1p2 +
	// ry2*x1p2) becomes zero, producing Inf → NaN in centre point.
	if x1 == x2 && y1 == y2 {
		return nil
	}

	rxAbs := f32Abs(rx)
	ryAbs := f32Abs(ry)
	phiRad := float64(phi) * math.Pi / 180.0

	cosPhi := float32(math.Cos(phiRad))
	sinPhi := float32(math.Sin(phiRad))

	dx := (x1 - x2) / 2
	dy := (y1 - y2) / 2
	x1p := cosPhi*dx + sinPhi*dy
	y1p := -sinPhi*dx + cosPhi*dy

	// Correct radii
	lambda := (x1p*x1p)/(rxAbs*rxAbs) + (y1p*y1p)/(ryAbs*ryAbs)
	if lambda > 1 {
		sqrtLambda := float32(math.Sqrt(float64(lambda)))
		rxAbs *= sqrtLambda
		ryAbs *= sqrtLambda
	}

	rx2 := rxAbs * rxAbs
	ry2 := ryAbs * ryAbs
	x1p2 := x1p * x1p
	y1p2 := y1p * y1p

	sq := (rx2*ry2 - rx2*y1p2 - ry2*x1p2) / (rx2*y1p2 + ry2*x1p2)
	sq = max(sq, 0)
	coef := float32(math.Sqrt(float64(sq)))
	if largeArc == sweep {
		coef = -coef
	}

	cxp := coef * rxAbs * y1p / ryAbs
	cyp := -coef * ryAbs * x1p / rxAbs

	cx := cosPhi*cxp - sinPhi*cyp + (x1+x2)/2
	cy := sinPhi*cxp + cosPhi*cyp + (y1+y2)/2

	theta1 := vectorAngle(1, 0, (x1p-cxp)/rxAbs, (y1p-cyp)/ryAbs)
	dtheta := vectorAngle((x1p-cxp)/rxAbs, (y1p-cyp)/ryAbs, (-x1p-cxp)/rxAbs, (-y1p-cyp)/ryAbs)

	if !sweep && dtheta > 0 {
		dtheta -= 2 * math.Pi
	} else if sweep && dtheta < 0 {
		dtheta += 2 * math.Pi
	}

	nSegs := int(math.Ceil(math.Abs(float64(dtheta)) / (math.Pi / 2)))
	if nSegs < 1 || nSegs > 4096 {
		// Degenerate or NaN-produced nSegs; fall back to line segment.
		return []pathSegment{{cmdLineTo, []float32{x2, y2}}}
	}
	dTheta := dtheta / float32(nSegs)

	segments := make([]pathSegment, 0, nSegs)
	theta := theta1
	for range nSegs {
		seg := arcSegmentToCubic(cx, cy, rxAbs, ryAbs, float32(phiRad), theta, dTheta)
		segments = append(segments, seg)
		theta += dTheta
	}
	return segments
}

func vectorAngle(ux, uy, vx, vy float32) float32 {
	n := float32(math.Sqrt(float64(ux*ux+uy*uy))) * float32(math.Sqrt(float64(vx*vx+vy*vy)))
	if n == 0 {
		return 0
	}
	c := (ux*vx + uy*vy) / n
	if c < -1 {
		c = -1
	}
	c = min(c, 1)
	angle := float32(math.Acos(float64(c)))
	if ux*vy-uy*vx < 0 {
		return -angle
	}
	return angle
}

func arcSegmentToCubic(cx, cy, rx, ry, phi, theta, dtheta float32) pathSegment {
	t := float32(math.Tan(float64(dtheta/4))) * 4 / 3

	cosTheta := float32(math.Cos(float64(theta)))
	sinTheta := float32(math.Sin(float64(theta)))
	cosTheta2 := float32(math.Cos(float64(theta + dtheta)))
	sinTheta2 := float32(math.Sin(float64(theta + dtheta)))

	cosPhi := float32(math.Cos(float64(phi)))
	sinPhi := float32(math.Sin(float64(phi)))

	x1 := rx * cosTheta
	y1 := ry * sinTheta
	dx1 := -rx * sinTheta * t
	dy1 := ry * cosTheta * t

	x2 := rx * cosTheta2
	y2 := ry * sinTheta2
	dx2 := -rx * sinTheta2 * t
	dy2 := ry * cosTheta2 * t

	p1x := cosPhi*(x1+dx1) - sinPhi*(y1+dy1) + cx
	p1y := sinPhi*(x1+dx1) + cosPhi*(y1+dy1) + cy
	p2x := cosPhi*(x2-dx2) - sinPhi*(y2-dy2) + cx
	p2y := sinPhi*(x2-dx2) + cosPhi*(y2-dy2) + cy
	ex := cosPhi*x2 - sinPhi*y2 + cx
	ey := sinPhi*x2 + cosPhi*y2 + cy

	return pathSegment{cmdCubicTo, []float32{p1x, p1y, p2x, p2y, ex, ey}}
}

// tokenizePath splits path d string into tokens.
//
//nolint:gocyclo // character-level tokenizer
func tokenizePath(d string) []string {
	// Cap the upfront capacity: a hostile points/path attribute can be
	// megabytes long, and len(d)/4 would pre-size millions of slots
	// the maxPathSegments break below never fills.
	capHint := min(len(d)/4+1, maxPathSegments)
	tokens := make([]string, 0, capHint)
	tokenStart := -1
	hasDot := false
	lastByte := byte(0)

	flushCurrent := func(end int) bool {
		if tokenStart < 0 {
			return true
		}
		tokens = append(tokens, d[tokenStart:end])
		tokenStart = -1
		hasDot = false
		lastByte = 0
		return len(tokens) < maxPathSegments
	}

	for i := range len(d) {
		if len(tokens) >= maxPathSegments {
			break
		}
		c := d[i]

		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == ',' {
			if !flushCurrent(i) {
				break
			}
			continue
		}

		// Command letters
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			if (c == 'e' || c == 'E') && tokenStart >= 0 {
				lastByte = c
				continue
			}
			if !flushCurrent(i) {
				break
			}
			tokens = append(tokens, d[i:i+1])
			continue
		}

		// Numbers
		if (c >= '0' && c <= '9') || c == '-' || c == '+' || c == '.' {
			if (c == '-' || c == '+') && tokenStart >= 0 {
				if lastByte != 'e' && lastByte != 'E' {
					if !flushCurrent(i) {
						break
					}
				}
			}
			if c == '.' && hasDot && tokenStart >= 0 {
				if !flushCurrent(i) {
					break
				}
			}
			if tokenStart < 0 {
				tokenStart = i
			}
			if c == '.' {
				hasDot = true
			}
			lastByte = c
			continue
		}
	}

	flushCurrent(len(d))
	return tokens
}

func isNumberToken(s string) bool {
	if len(s) == 0 {
		return false
	}
	c := s[0]
	return (c >= '0' && c <= '9') || c == '-' || c == '+' || c == '.'
}

// parseF32 silently zeros for malformed/NaN/Inf input. Reserved for
// tolerant geometry paths; SMIL endpoints use parseFloatStrict so a
// bogus 0 cannot synthesize a real animation endpoint.
func parseF32(s string) float32 {
	v, _ := strconv.ParseFloat(s, 32)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return float32(v)
}

// parseNumberList parses a space/comma separated list of numbers.
func parseNumberList(s string) []float32 {
	tokens := tokenizePath(s)
	numbers := make([]float32, 0, len(tokens))
	for _, t := range tokens {
		if isNumberToken(t) {
			numbers = append(numbers, parseF32(t))
		}
	}
	return numbers
}

package text

import (
	"slices"

	"github.com/egoist/mygo/internal/scene"
)

// A Warming is text Warm readies ahead of the frames that draw it: the
// style it is drawn in, the shades of its colors, and the strings it
// shows.
type Warming struct {
	Style  Style
	Shades []Shade
	// Texts are shaped as they are, each one line: labels as a window
	// shows them shape alike then, from what their font learned of them.
	// Their glyphs are readied.
	Texts []string
	// Pairs are sets of characters text in the style puts side by side,
	// as the letters and digits of names and numbers: every pair of
	// characters of a set is shaped, so that short ASCII text of them,
	// which the text stack puts together from its characters and pairs,
	// needs no shaping of its own. A set of n characters shapes n² pairs.
	Pairs []string
}

// maxReadyBytes is how many bytes of glyphs Warm keeps waiting for the
// frames that draw them, at most.
const maxReadyBytes = 8 << 20

// maxReadyRoom is how large the atlas the first frame after Warm grows to
// at most to take the glyphs readied (growForReady): 1024 pixels a side
// of coverage, a megabyte, and of color.
const maxReadyRoom = 1024 * 1024

// Warm readies text ahead of the frames that draw it, on the caller's
// goroutine, as an app reading a document readies the text of the window
// that is to show it: for each Warming, its font, the shaping of its
// texts, and their glyphs rasterized at scale pixels per DIP for text of
// each of its shades, at each position within a pixel the system's text
// stack draws them at, then the pairs of its Pairs. The glyphs wait beside the atlases, which only the
// window's thread changes, until a frame draws them: it copies them in
// rather than rasterizing them. They look as the glyphs that frame would
// have rasterized: the same calls make them. Each step holds the System's
// lock alone, a font, a text's shaping, a glyph or the pairs of one
// character, so a frame drawn
// meanwhile waits for one of those at most. Warm ends early once stop, if
// not nil, reports true, and keeps maxReadyBytes of glyphs waiting at
// most; those no frame drew for keptGlyphFrames frames after it go. It
// returns how many glyphs it readied.
func (s *System) Warm(ws []Warming, scale float32, stop func() bool) int {
	if scale <= 0 {
		scale = 1
	}
	scaleKey := uint32(scale*256 + 0.5)
	readied := 0
	for _, w := range ws {
		for _, t := range w.Texts {
			if stop != nil && stop() {
				return readied
			}
			for _, g := range s.warmShape(w.Style, t) {
				for _, shade := range shadesOf(g.font, w.Shades) {
					for _, subpixel := range s.warmSubpixels() {
						n := s.warmPositions(g.font, scaleKey, scale, subpixel)
						for q := range n {
							if stop != nil && stop() {
								return readied
							}
							if s.warmGlyph(glyphKey{font: g.font, id: g.id, scale: scaleKey, subX: uint8(q), shade: shade, subpixel: subpixel}, scale, n) {
								readied++
							}
						}
					}
				}
			}
		}
	}
	// The pairs last: glyphs save more of a first frame.
	for _, w := range ws {
		s.warmPairs(w.Style, w.Pairs, stop)
	}
	return readied
}

// warmPairs shapes every pair of characters of each set in style, the
// pairs of one character at a time under the System's lock.
func (s *System) warmPairs(style Style, sets []string, stop func() bool) {
	for _, set := range sets {
		rs := []rune(set)
		for _, a := range rs {
			if stop != nil && stop() {
				return
			}
			s.mu.Lock()
			if style.Lang == "" {
				style.Lang = s.lang
			}
			s.takeAppFonts()
			e := s.engine()
			for _, b := range rs {
				if pair := []rune{a, b}; mayBeASCII(pair, style, nil, false) {
					e.shape(pair, style, nil, 0, false, false)
				}
			}
			s.mu.Unlock()
		}
	}
}

// warmGlyphID is a glyph of a font.
type warmGlyphID struct {
	font *Font
	id   uint32
}

// warmShape shapes text in a style as one line and returns its glyphs,
// each once, in the order they show.
func (s *System) warmShape(style Style, text string) []warmGlyphID {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.takeAppFonts()
	c := s.layout(Params{Text: text, Style: style, NoWrap: true})
	var out []warmGlyphID
	seen := map[warmGlyphID]bool{}
	for _, line := range c.layout.Lines {
		for _, g := range line.Glyphs {
			k := warmGlyphID{g.Font, g.ID}
			if g.Object || g.Font == nil || seen[k] {
				continue
			}
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

// shadesOf returns the shades glyphs of f are drawn for, for text of
// shades (dark text when none), each once.
func shadesOf(f *Font, shades []Shade) []Shade {
	if len(shades) == 0 {
		shades = []Shade{0}
	}
	var out []Shade
	for _, sh := range shades {
		sh = f.shadeFor(sh)
		if !slices.Contains(out, sh) {
			out = append(out, sh)
		}
	}
	return out
}

// warmSubpixels returns whether glyphs are drawn without subpixel
// antialiasing, as on transparent backgrounds, and with it, as on opaque
// ones where the system's settings ask for it.
func (s *System) warmSubpixels() []bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, subpixel := s.engine().textParams(); subpixel {
		return []bool{false, true}
	}
	return []bool{false}
}

// warmPositions returns how many positions within a pixel glyphs of f
// are drawn at.
func (s *System) warmPositions(f *Font, scaleKey uint32, scale float32, subpixel bool) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadPlace(placeKey{f, scaleKey, subpixel}, scale).n
}

// warmGlyph rasterizes the glyph of key, at position subX of n, to wait
// for the frame that draws it, unless it is in the atlas or waiting
// already, or enough glyphs wait. It reports whether it did.
func (s *System) warmGlyph(key glyphKey, scale float32, n int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.glyphs[key]; ok {
		return false
	}
	if _, ok := s.ready[key]; ok || s.readyBytes >= maxReadyBytes {
		return false
	}
	b := s.engineGlyph(key.font, key.id, scale, float32(key.subX)/float32(n), key.shade, key.subpixel, true)
	if s.ready == nil {
		s.ready = map[glyphKey]bitmap{}
	}
	s.ready[key] = b
	s.readyBytes += len(b.pix)
	if b.w > 0 && b.h > 0 {
		s.readyRoom[readyAtlas(b)] += (b.w + 1) * (b.h + 1)
	}
	s.readyFrame = s.frame
	return true
}

// readyAtlas returns which atlas a bitmap goes to: 0 for coverage, 1 for
// color.
func readyAtlas(b bitmap) int {
	if b.color || b.subpixel {
		return 1
	}
	return 0
}

// takeReady places a glyph Warm readied in its atlas, as rasterize would
// have, and forgets it, or keeps it waiting when the atlas is full.
func (s *System) takeReady(key glyphKey, b bitmap) GlyphImage {
	failed := s.failed
	g := s.placeBitmap(key, b, true)
	if s.failed == failed {
		s.dropReady(key, b)
	}
	return g
}

// dropReady forgets a glyph Warm readied.
func (s *System) dropReady(key glyphKey, b bitmap) {
	delete(s.ready, key)
	s.readyBytes -= len(b.pix)
	if b.w > 0 && b.h > 0 {
		s.readyRoom[readyAtlas(b)] -= (b.w + 1) * (b.h + 1)
	}
}

// forgetReady forgets every glyph Warm readied.
func (s *System) forgetReady() {
	clear(s.ready)
	s.readyBytes = 0
	s.readyRoom = [2]int{}
}

// growForReady grows the atlases, as a frame starts, to take the glyphs
// Warm readied that wait, keeping them at most half full as makeRoom
// does, up to maxReadyRoom: else the frame drawing them fills them, makes
// room and paints again. Growing keeps what they hold where it is.
func (s *System) growForReady() {
	for i, a := range [2]*scene.Atlas{s.MaskAtlas, s.ColorAtlas} {
		need := s.readyRoom[i]
		if need == 0 {
			continue
		}
		for (need+a.Used())*2 > a.W*a.H && a.W*a.H < maxReadyRoom && a.Grow() {
		}
	}
}

// expireReady forgets the glyphs Warm readied that no frame drew for
// keptGlyphFrames frames after it.
func (s *System) expireReady() {
	if len(s.ready) > 0 && s.frame-s.readyFrame > keptGlyphFrames {
		s.forgetReady()
	}
}

// Rasterized returns how many glyphs the system's text stack rasterized
// for frames since the System started, glyphs Warm readied left out.
func (s *System) Rasterized() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rasterized
}

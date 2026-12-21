//go:build !js

package text

import (
	"bytes"
	"sync"
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// drawText draws a layout of text in style at scale with each pen offset
// of pens, as frames do, and returns the glyphs' pixels, each cut from its
// atlas, in the order drawn, and whether the frame left any out.
func drawText(s *System, style Style, text string, scale float32, shade Shade, pens []float32) ([][]byte, bool) {
	l := s.Layout(Params{Text: text, Style: style, NoWrap: true})
	var out [][]byte
	s.BeginFrame()
	for _, dx := range pens {
		glyphs, _ := s.AppendGlyphs(nil, l, 0, 0, scale, dx, 0, -1e9, 1e9, shade, false, true, scene.Color{}, 0)
		for _, g := range glyphs {
			a := s.MaskAtlas
			bpp := 1
			if g.Colored || g.Subpixel {
				a, bpp = s.ColorAtlas, 4
			}
			var pix []byte
			for y := int(g.V); y < int(g.V)+int(g.VH); y++ {
				i := (y*a.W + int(g.U)) * bpp
				pix = append(pix, a.Pix[i:i+int(g.UW)*bpp]...)
			}
			out = append(out, pix)
		}
	}
	full := s.Full()
	s.EndFrame()
	return out, full
}

// pens are pen offsets that put glyphs at every position within a pixel
// that engines draw them at (at most five).
var pens = []float32{0, 0.1, 0.25, 0.3, 0.45, 0.5, 0.65, 0.7, 0.85, 0.9}

func TestWarmReadiesTheGlyphsAFrameDraws(t *testing.T) {
	const label = "Documents 1,234 · Tags (ÅÉ)"
	style := Style{Size: 13}
	for _, scale := range []float32{1, 2} {
		for _, shade := range []Shade{0, 3} {
			cold := New()
			want, _ := drawText(cold, style, label, scale, shade, pens)
			if cold.Rasterized() == 0 {
				t.Fatal("a cold system rasterized nothing")
			}

			warm := New()
			if n := warm.Warm([]Warming{{Style: style, Shades: []Shade{shade}, Texts: []string{label}}}, scale, nil); n == 0 {
				t.Fatal("Warm readied nothing")
			}
			got, full := drawText(warm, style, label, scale, shade, pens)
			if r := warm.Rasterized(); r != 0 {
				t.Errorf("scale %v shade %d: the frame rasterized %d glyphs after Warm", scale, shade, r)
			}
			if full {
				t.Errorf("scale %v shade %d: the frame left glyphs out", scale, shade)
			}
			// They look as the glyphs the frame rasterized itself.
			if len(got) != len(want) {
				t.Fatalf("scale %v shade %d: %d glyphs drawn, want %d", scale, shade, len(got), len(want))
			}
			for i := range got {
				if !bytes.Equal(got[i], want[i]) {
					t.Errorf("scale %v shade %d: glyph %d differs from the one rasterized cold", scale, shade, i)
				}
			}
		}
	}
}

func TestWarmLeavesOtherTextToTheFrame(t *testing.T) {
	s := New()
	s.Warm([]Warming{{Style: Style{Size: 12}, Texts: []string{"abc"}}}, 1, nil)
	// Another size, shade and text are rasterized as they are drawn.
	drawText(s, Style{Size: 12}, "abc", 1, 0, pens[:1])
	if r := s.Rasterized(); r != 0 {
		t.Fatalf("warmed text: %d rasterized", r)
	}
	drawText(s, Style{Size: 14}, "abc", 1, 0, pens[:1])
	drawText(s, Style{Size: 12}, "xyz", 1, 0, pens[:1])
	drawText(s, Style{Size: 12}, "abc", 1, 3, pens[:1])
	if r := s.Rasterized(); r < 9 {
		t.Fatalf("other text: %d rasterized, want at least 9", r)
	}
}

func TestWarmStops(t *testing.T) {
	s := New()
	if n := s.Warm([]Warming{{Style: Style{Size: 12}, Texts: []string{"abc"}}}, 1, func() bool { return true }); n != 0 || len(s.ready) != 0 {
		t.Fatalf("stopped at once, readied %d (%d waiting)", n, len(s.ready))
	}
	// Nothing is readied twice, nor what the atlas holds.
	w := []Warming{{Style: Style{Size: 12}, Texts: []string{"abc"}}}
	if n := s.Warm(w, 1, nil); n == 0 {
		t.Fatal("readied nothing")
	}
	if n := s.Warm(w, 1, nil); n != 0 {
		t.Fatalf("readied %d again", n)
	}
	drawText(s, Style{Size: 12}, "abc", 1, 0, pens)
	if n := s.Warm(w, 1, nil); n != 0 {
		t.Fatalf("readied %d drawn already", n)
	}
}

func TestReadyGlyphsGo(t *testing.T) {
	w := []Warming{{Style: Style{Size: 12}, Texts: []string{"Warm text"}}}
	// No frame drawing them for a while.
	s := New()
	s.Warm(w, 1, nil)
	if len(s.ready) == 0 || s.readyBytes == 0 || s.readyRoom[0] == 0 {
		t.Fatalf("waiting: %d, %d bytes, room %v", len(s.ready), s.readyBytes, s.readyRoom)
	}
	for range keptGlyphFrames + 1 {
		s.BeginFrame()
		s.EndFrame()
	}
	if len(s.ready) != 0 || s.readyBytes != 0 || s.readyRoom != [2]int{} {
		t.Fatalf("after %d frames: %d waiting, %d bytes, room %v", keptGlyphFrames+1, len(s.ready), s.readyBytes, s.readyRoom)
	}
	// Forgetting the fonts, as memory runs short.
	s.Warm(w, 1, nil)
	s.Forget()
	if len(s.ready) != 0 || s.readyBytes != 0 {
		t.Fatalf("after Forget: %d waiting", len(s.ready))
	}
	// A frame drawing them all takes them all.
	s.Warm(w, 1, nil)
	drawText(s, Style{Size: 12}, "Warm text", 1, 0, pens)
	if len(s.ready) != 0 || s.readyBytes != 0 || s.readyRoom != [2]int{} {
		t.Fatalf("drawn: %d waiting, %d bytes, room %v", len(s.ready), s.readyBytes, s.readyRoom)
	}
}

func TestWarmGrowsTheAtlasForTheFrame(t *testing.T) {
	// More glyphs than the first atlas holds at half full: the frame drawing
	// them finds room grown for them, rather than filling it and painting
	// again.
	var texts []string
	for r := rune('!'); r <= '~'; r++ {
		texts = append(texts, string(r))
	}
	style := Style{Size: 24}
	all := ""
	for _, t := range texts {
		all += t
	}
	s := New()
	s.Warm([]Warming{{Style: style, Shades: []Shade{0, 3}, Texts: texts}}, 2, nil)
	if s.readyRoom[0]*2 <= s.MaskAtlas.W*s.MaskAtlas.H {
		t.Fatalf("readied %d pixels, the atlas has %dx%d already", s.readyRoom[0], s.MaskAtlas.W, s.MaskAtlas.H)
	}
	_, full := drawText(s, style, all, 2, 0, pens)
	if full || s.Rasterized() != 0 {
		t.Fatalf("full %v, %d rasterized; atlas %dx%d", full, s.Rasterized(), s.MaskAtlas.W, s.MaskAtlas.H)
	}
}

func TestWarmWhileFramesDraw(t *testing.T) {
	s := New()
	style := Style{Size: 13}
	text := "The quick brown fox jumps over the lazy dog 0123456789"
	var wg sync.WaitGroup
	wg.Go(func() {
		s.Warm([]Warming{{Style: style, Shades: []Shade{0, 1, 2, 3}, Texts: []string{text}}}, 2, nil)
	})
	for range 20 {
		drawText(s, style, text, 2, 1, pens[:3])
	}
	wg.Wait()
	cold := New()
	want, _ := drawText(cold, style, text, 2, 1, pens[:3])
	got, _ := drawText(s, style, text, 2, 1, pens[:3])
	if len(got) != len(want) {
		t.Fatalf("%d glyphs, want %d", len(got), len(want))
	}
	for i := range got {
		if !bytes.Equal(got[i], want[i]) {
			t.Errorf("glyph %d differs from the one rasterized cold", i)
		}
	}
}

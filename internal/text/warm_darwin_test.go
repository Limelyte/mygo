//go:build darwin && !ios

package text

import "testing"

// TestWarmPairsShapeTextAhead: after Warm readied a set's pairs, Core
// Text has shaped every pair of its characters, so a short line of them
// the warm-up never saw is put together without shaping, and comes out
// as a cold system shapes it.
func TestWarmPairsShapeTextAhead(t *testing.T) {
	style := Style{Size: 15.5, Weight: 600}
	set := "ABCDEFGHIJKLMNOPQRSTUVWXYZ_0123456789 "
	s := New()
	s.Warm([]Warming{{Style: style, Texts: []string{set}, Pairs: []string{set}}}, 1, nil)
	s.mu.Lock()
	e := s.engine().(*coreText)
	f := e.ascii[numberKey{e.ctFont(style), false}]
	s.mu.Unlock()
	if f == nil {
		t.Fatal("no ASCII font after the warm-up")
	}
	for _, a := range set {
		for _, b := range set {
			row := f.pairs[a-asciiFirst]
			if row == nil || !row[b-asciiFirst].known {
				t.Fatalf("pair %q not shaped", string([]rune{a, b}))
			}
		}
	}

	line := "ZQ_9 XJ7"
	got := s.Layout(Params{Text: line, Style: style})
	want := New().Layout(Params{Text: line, Style: style})
	if len(got.Lines) != 1 || len(want.Lines) != 1 || len(got.Lines[0].Glyphs) != len(want.Lines[0].Glyphs) {
		t.Fatalf("lines %+v, want %+v", got.Lines, want.Lines)
	}
	for i, g := range got.Lines[0].Glyphs {
		w := want.Lines[0].Glyphs[i]
		if g.ID != w.ID || g.X-w.X > 1e-3 || w.X-g.X > 1e-3 {
			t.Errorf("glyph %d: %d at %g, want %d at %g", i, g.ID, g.X, w.ID, w.X)
		}
	}
}

package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// TestWarmTextReadiesTheFirstFrame: a Tester drawing in the shared text
// system after WarmText readied its text rasterizes no glyph for its
// first frame, and draws the same pixels as a cold Tester of its own.
func TestWarmTextReadiesTheFirstFrame(t *testing.T) {
	// A size and weight no other test draws in the shared text system.
	head := Font{Size: 17.25, Weight: 600}
	body := Font{Size: 12.75}
	ink, muted := style.RGB(0x1d, 0x1d, 0x1f), style.RGB(0xa0, 0xa0, 0xa6)
	view := func() {
		Column().Children(func() {
			Text("Warm Documents").Style(style.FontSize(head.Size), style.FontWeight(head.Weight), style.TextColor(ink))
			Text("696,175 rows · 12 tags").Style(style.FontSize(body.Size), style.TextColor(muted))
			Text("Filed 2015-01-01").Style(style.FontSize(body.Size), style.TextColor(ink))
		})
	}
	cold := NewTester(view, 320, 120)
	if r := cold.Stats().Rasterized; r == 0 {
		t.Fatal("a cold Tester's first frame rasterized no glyph")
	}

	n := WarmText([]TextWarmup{
		{Font: head, Colors: []style.Color{ink}, Texts: []string{"Warm Documents"}},
		{Font: body, Colors: []style.Color{ink, muted}, Texts: []string{"696,175 rows · 12 tags", "Filed 2015-01-01"}},
	}, 1, nil)
	if n == 0 {
		t.Fatal("WarmText readied no glyph")
	}
	warm := NewTesterWith(view, 320, 120, TesterOptions{SharedText: true})
	if warm.Stats().Rasterized != 0 {
		t.Errorf("the first frame rasterized %d glyphs after WarmText", warm.Stats().Rasterized)
	}
	a, b := cold.Image(), warm.Image()
	if !a.Rect.Eq(b.Rect) {
		t.Fatalf("images %v and %v", a.Rect, b.Rect)
	}
	diff := 0
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			diff++
		}
	}
	if diff > 0 {
		t.Errorf("the warmed window's first frame differs from a cold one's in %d bytes", diff)
	}
}

// TestSharedTextTester: SharedText draws in the text system the app's
// windows share, the others in their own.
func TestSharedTextTester(t *testing.T) {
	view := func() { Text("Shared") }
	a := NewTesterWith(view, 100, 40, TesterOptions{SharedText: true})
	b := NewTesterWith(view, 100, 40, TesterOptions{SharedText: true})
	c := NewTester(view, 100, 40)
	if a.e.text != b.e.text || a.e.text == c.e.text {
		t.Fatal("SharedText Testers do not share the app's text system alone")
	}
}

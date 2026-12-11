package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sheetTester shows a sheet resting at detents, with a box labeled
// "content" filling it, and returns where the content's top is.
func sheetTester(open *ui.Signal[bool], detents []float32) (*ui.Tester, func() float32) {
	tt := ui.NewTester(func() {
		Sheet(open, SheetOptions{Detents: detents}, func() {
			ui.Box().Style(style.Width(style.Fill), style.Grow(1)).Label("content")
		})
	}, 400, 800)
	return tt, func() float32 {
		r, ok := tt.Find("content")
		if !ok {
			return -1
		}
		return r.Y
	}
}

// The window turned, a sheet stays open at its detent of the new height.
func TestSheetTurns(t *testing.T) {
	open := ui.NewSignal(true)
	tt, top := sheetTester(open, []float32{0.5, 1})
	advance(tt, 2*time.Second)
	tt.Resize(800, 300)
	tt.Frame()
	advance(tt, 2*time.Second)
	if !open.Peek() {
		t.Fatal("turned: it closed")
	}
	if y := top(); y < 130 || y > 170 {
		t.Errorf("turned: its content shows at %v of 300", y)
	}
}

// Opened again as it closes, it opens.
func TestSheetReopens(t *testing.T) {
	open := ui.NewSignal(true)
	tt, top := sheetTester(open, []float32{0.5})
	advance(tt, 2*time.Second)
	open.Set(false)
	tt.Frame()
	advance(tt, 50*time.Millisecond)
	open.Set(true)
	tt.Frame()
	advance(tt, 2*time.Second)
	if y := top(); !open.Peek() || y < 0 || y > 420 {
		t.Errorf("reopened: open %v, its content shows at %v", open.Peek(), y)
	}
}

// On a wide window (an iPad's) a sheet is set in from the sides, no wider
// than its MaxWidth, centered; on a narrow one it is the window's width.
func TestSheetWide(t *testing.T) {
	open := ui.NewSignal(true)
	tt, _ := sheetTester(open, []float32{0.5})
	advance(tt, 2*time.Second)
	if r, _ := tt.Find("content"); r.W < 390 {
		t.Errorf("narrow: content %v wide of 400", r.W)
	}
	tt.Resize(1180, 820)
	tt.Frame()
	advance(tt, 2*time.Second)
	r, ok := tt.Find("content")
	if !ok || r.W > 600 || r.W < 560 || r.X < 280 || r.X > 300 {
		t.Errorf("wide: content at %+v, want 600 wide at 290", r)
	}
	if got := sheetInset(1180, 420); got != 380 {
		t.Errorf("an action sheet's inset %v, want 380", got)
	}
}

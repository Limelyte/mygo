package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A sheet opened comes up from below the window to its detent, frame by
// frame, rather than showing at its detent on its first frame; opened
// again as it goes down, it turns back from where it is, keeping its
// speed as a spring does.
func TestSheetRises(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
		Sheet(open, SheetOptions{Detents: []float32{0.5}}, func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(40)).Label("content")
		})
	}, 400, 800)
	advance(tt, time.Second)
	open.Set(true)
	tt.Frame()
	var ys []float32
	for range 12 {
		r, _ := tt.Find("content")
		ys = append(ys, r.Y)
		tt.Advance(16 * time.Millisecond)
	}
	if ys[0] < 780 {
		t.Fatalf("on its first frame the sheet's top is at %v, not below the window", ys[0])
	}
	for i := 1; i < len(ys); i++ {
		if ys[i] > ys[i-1] {
			t.Errorf("it went down on its way up: %v", ys)
			break
		}
	}
	advance(tt, time.Second)
	r, _ := tt.Find("content")
	if r.Y < 395 || r.Y > 440 {
		t.Errorf("risen, the sheet's top is at %v, not at its detent", r.Y)
	}
	// Closed, and opened again partway down: it turns back.
	open.Set(false)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	mid, _ := tt.Find("content")
	open.Set(true)
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	back, _ := tt.Find("content")
	if back.Y >= mid.Y {
		t.Errorf("opened as it went down, it went on down: %v then %v", mid.Y, back.Y)
	}
	advance(tt, time.Second)
	if r, _ := tt.Find("content"); r.Y < 395 || r.Y > 440 {
		t.Errorf("opened again, it rests at %v", r.Y)
	}
	// Closed all the way, and opened again: it rises from below again.
	open.Set(false)
	advance(tt, time.Second)
	open.Set(true)
	tt.Frame()
	if r, _ := tt.Find("content"); r.Y < 780 {
		t.Errorf("opened after it closed, its first frame shows it at %v, not below the window", r.Y)
	}
}

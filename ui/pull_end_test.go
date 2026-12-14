package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A pull up past the content's end ticks as it crosses the line, asks its
// caption whether letting go now goes on, and letting go past the line
// runs fn once; let go short of it, nothing runs. Content shorter than its
// box pulls too.
func TestPullAtEnd(t *testing.T) {
	withOverscroll(t, overscrollBounce)
	ran := 0
	var asked []bool
	tt := NewTester(func() {
		ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).
			PullAtEnd(func() { ran++ }, func(armed bool) string {
				asked = append(asked, armed)
				return "Next"
			}).
			Children(func() { Box().Style(style.Height(50), style.NoShrink(true)) })
	}, 200, 400)
	tt.e.enableTouch()
	ticks := func() int {
		n := 0
		for _, h := range tt.Haptics() {
			if h == "light" {
				n++
			}
		}
		return n
	}
	pull := func(by float32) {
		y := float32(380)
		tt.FingerDown(Point{100, y})
		tt.Advance(time.Millisecond)
		for d := float32(0); d < by; d += 10 {
			y -= 10
			tt.FingerMove(Point{100, y})
			tt.Advance(16 * time.Millisecond)
		}
		tt.Advance(200 * time.Millisecond) // held: no throw
		tt.FingerUp(Point{100, y})
		for range 60 {
			tt.Advance(16 * time.Millisecond)
		}
	}
	pull(60)
	if ran != 0 || ticks() != 0 {
		t.Fatalf("a short pull ran %d times, ticked %d", ran, ticks())
	}
	pull(320)
	if ran != 1 {
		t.Fatalf("a pull past the line ran %d times, want 1", ran)
	}
	if n := ticks(); n != 1 {
		t.Errorf("%d ticks, want 1", n)
	}
	saw := map[bool]bool{}
	for _, a := range asked {
		saw[a] = true
	}
	if !saw[false] || !saw[true] {
		t.Errorf("the caption was asked %v, want both before and past the line", saw)
	}
}

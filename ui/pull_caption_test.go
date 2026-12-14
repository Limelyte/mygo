package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A pull ticks once as it crosses the line where letting go refreshes,
// not again while it stays past it, and again only after going back
// under; its caption says where it is, and content rests lower while it
// refreshes to show the caption.
func TestPullCaptionAndTick(t *testing.T) {
	withOverscroll(t, overscrollBounce)
	refreshing := NewSignal(false)
	var phases []PullPhase
	var sv Element
	tt := NewTester(func() {
		sv = ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).
			PullToRefresh(refreshing, func() {}).
			PullCaption(func(p PullPhase) string {
				phases = append(phases, p)
				return "Checking"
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
	tt.FingerDown(Point{100, 20})
	tt.Advance(time.Millisecond)
	y := float32(20)
	move := func(to float32) {
		for y != to {
			if y < to {
				y = min(y+10, to)
			} else {
				y = max(y-10, to)
			}
			tt.FingerMove(Point{100, y})
			tt.Advance(16 * time.Millisecond)
		}
	}
	move(260)
	if n := ticks(); n != 1 {
		t.Fatalf("pulled past the line: %d ticks, want 1", n)
	}
	move(320)
	if n := ticks(); n != 1 {
		t.Errorf("pulled further: %d ticks, want still 1", n)
	}
	move(40)
	move(300)
	if n := ticks(); n != 2 {
		t.Errorf("back under and past again: %d ticks, want 2", n)
	}
	tt.FingerUp(Point{100, y})
	if !refreshing.Peek() {
		t.Fatal("letting go armed did not refresh")
	}
	if n := ticks(); n != 2 {
		t.Errorf("letting go ticked again: %d ticks", n)
	}
	for range 60 {
		tt.Advance(16 * time.Millisecond)
	}
	if _, over := scrollOf(tt, sv); over > -refreshPullCaption+1 || over < -refreshPullCaption-1 {
		t.Errorf("refreshing with a caption rests at %v, want %v", over, -refreshPullCaption)
	}
	saw := map[PullPhase]bool{}
	for _, p := range phases {
		saw[p] = true
	}
	if !saw[PullArmed] || !saw[PullRefreshing] {
		t.Errorf("caption asked for phases %v, want armed and refreshing", saw)
	}
	refreshing.Set(false)
	for range 60 {
		tt.Advance(16 * time.Millisecond)
	}
	if _, over := scrollOf(tt, sv); over != 0 {
		t.Errorf("done refreshing, content still down %v", over)
	}
}

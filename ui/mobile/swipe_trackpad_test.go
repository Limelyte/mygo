package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// macRow is a row of a Mac's mail list, swiped by two fingers on the
// trackpad: Unread leading, Archive trailing, as Mail's on a Mac.
func macRow(s *SwipeState, ran *[]string) func() {
	act := func(label string) SwipeAction {
		return SwipeAction{Label: label, OnTap: func() { *ran = append(*ran, label) }}
	}
	return func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			SwipeRow(s, SwipeOptions{Full: true, Trackpad: true,
				Leading:  []SwipeAction{act("Unread")},
				Trailing: []SwipeAction{act("Archive")},
			}, func() { ui.Box().Style(style.Height(60), style.Width(style.Fill)) })
		})
	}
}

// pad scrolls two fingers by (dx, dy) a step, n steps, as macOS tells
// it: the first touches, and the fingers lift after the last.
func pad(tt *ui.Tester, at ui.Point, dx, dy float32, n int) {
	for i := range n {
		tt.TouchpadScroll(at, dx, dy, i == 0, false, false)
		tt.Advance(8 * time.Millisecond)
	}
	tt.TouchpadScroll(at, 0, 0, false, true, false)
}

// Two fingers moving left across a Mac's row slide it left, Archive
// showing under it, and past most of the row letting go archives it;
// moving right shows Unread. A mouse's drag leaves the row where it is,
// and a scroll that starts down the list is the list's.
func TestSwipeRowTrackpad(t *testing.T) {
	passedAt, passedGesture = time.Time{}, false
	var s SwipeState
	var ran []string
	tt := ui.NewTester(macRow(&s, &ran), 400, 200)
	at := ui.Point{X: 200, Y: 30}

	// Fingers left: positive DX scrolls content left. Held still past
	// a pause, the row stays with them.
	tt.TouchpadScroll(at, 20, 0, true, false, false)
	tt.TouchpadScroll(at, 20, 0, false, false, false)
	tt.TouchpadScroll(at, 20, 0, false, false, false)
	advance(tt, 300*time.Millisecond)
	if !tt.HasText("Archive") || tt.HasText("Unread") {
		t.Fatalf("two fingers left: texts %q", tt.Texts())
	}
	tt.TouchpadScroll(at, 0, 0, false, true, false)
	advance(tt, 300*time.Millisecond)
	if !ui.Untrack(s.Open) {
		t.Error("let go past half the action: the row closed")
	}
	s.Close()
	advance(tt, time.Second)

	pad(tt, at, 30, 0, 12)
	advance(tt, time.Second)
	if len(ran) != 1 || ran[0] != "Archive" {
		t.Fatalf("a full trackpad swipe left ran %v, want Archive", ran)
	}
	advance(tt, time.Second)

	pad(tt, at, -8, 0, 5)
	advance(tt, 300*time.Millisecond)
	if !tt.HasText("Unread") {
		t.Errorf("two fingers right: texts %q", tt.Texts())
	}
	s.Close()
	advance(tt, time.Second)

	// A scroll that starts down the list stays the list's, even where it
	// turns sideways.
	tt.TouchpadScroll(at, 0, 10, true, false, false)
	for range 3 {
		tt.TouchpadScroll(at, 10, 1, false, false, false)
	}
	tt.TouchpadScroll(at, 0, 0, false, true, false)
	if ui.Untrack(s.Open) || tt.HasText("Archive") {
		t.Errorf("a scroll that started down swiped the row: texts %q", tt.Texts())
	}
	advance(tt, time.Second)

	// The coasting after a swipe's throw is the swipe's.
	tt.TouchpadScroll(at, -20, 0, true, false, false)
	tt.Advance(8 * time.Millisecond)
	tt.TouchpadScroll(at, -20, 0, false, false, false)
	tt.TouchpadScroll(at, 0, 0, false, true, false)
	tt.TouchpadScroll(at, -10, 0, false, false, true)
	advance(tt, time.Second)
	s.Close()
	advance(tt, time.Second)

	// A mouse's drag does not swipe it.
	swipe(tt, ui.Point{X: 380, Y: 30}, ui.Point{X: 60, Y: 30})
	if ui.Untrack(s.Open) || len(ran) != 1 {
		t.Errorf("a mouse drag swiped the row: open %v, ran %v", ui.Untrack(s.Open), ran)
	}
}

// Where the platform does not say fingers lifted, a pause lets go.
func TestSwipeRowTrackpadPause(t *testing.T) {
	old := phasesTold
	phasesTold, passedAt, passedGesture = false, time.Time{}, false
	t.Cleanup(func() { phasesTold = old })
	var s SwipeState
	var ran []string
	tt := ui.NewTester(macRow(&s, &ran), 400, 200)
	for range 12 {
		tt.Wheel(ui.Point{X: 200, Y: 30}, 30, 0, true, 0)
		tt.Advance(8 * time.Millisecond)
	}
	advance(tt, time.Second)
	if len(ran) != 1 || ran[0] != "Archive" {
		t.Errorf("a full swipe and a pause ran %v, want Archive", ran)
	}
}

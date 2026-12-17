package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// TestListShownFollowsScrolling: an effect reading Shown runs again in
// the frame after a scroll changes the rows in view, with them, and not
// in frames that change nothing.
func TestListShownFollowsScrolling(t *testing.T) {
	var l *ListElement[int, int]
	var got [][2]int
	tt := NewTester(func() {
		Column().Style(style.Height(style.Fill)).Children(func() {
			l = List(ints(1000), self, textRow).RowHeight(20)
			Effect(func() {
				f, la := l.Shown()
				got = append(got, [2]int{f, la})
			})
		})
	}, 300, 400)
	tt.Frame()
	if last := got[len(got)-1]; last != [2]int{0, 20} {
		t.Fatalf("at the start: shown %v, want [0 20]", last)
	}
	runs := len(got)
	tt.Frame()
	tt.Frame()
	if len(got) != runs {
		t.Errorf("frames with no scroll ran the effect: %v", got[runs:])
	}
	tt.Scroll(Point{100, 200}, 0, 100)
	tt.Frame()
	if last := got[len(got)-1]; last[0] != 5 {
		t.Errorf("scrolled 105: shown %v, want from row 5", last)
	}
	f, la := l.Visible()
	if last := got[len(got)-1]; last != [2]int{f, la} {
		t.Errorf("Shown %v, Visible %d %d", last, f, la)
	}
}

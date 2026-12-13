package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A row of a list with a MoveAnimation whose item goes plays its Exit
// where it showed, under the rows gliding up over it, and goes once it
// is done: collapsing (s.Collapse), it shows less of itself. A row only
// scrolled out of view goes at once, and so does one without an Exit.
func TestListRowExit(t *testing.T) {
	for _, exit := range []bool{true, false} {
		ids := NewSignalFunc(ints(50), nil)
		var l *ListElement[int, int]
		tt := NewTester(func() {
			row := style.Of(laFlat)
			if exit {
				row = style.Of(laFlat, style.Exit(style.Opacity(0), style.Collapse(true)),
					Animate(&Transition{Opacity: true, Animation: Animation{Duration: 200 * time.Millisecond, Ease: Linear}}))
			}
			l = List(ids, self, func(id int, r ListRow) {
				Box().Style(style.Height(40)).Children(func() { Textf("Item %d", id) })
			}).Style(laFlat).RowStyle(row).MoveAnimation(Animation{Duration: 200 * time.Millisecond, Ease: Linear})
		}, 300, 400)
		tt.Frame()
		// Item 2 goes.
		ids.Set(append(ints(2), ints(50)[3:]...))
		tt.Frame()
		for range 3 {
			tt.Advance(20 * time.Millisecond)
		}
		if got := len(l.v.leaving); got != map[bool]int{true: 1, false: 0}[exit] {
			t.Fatalf("exit %v: %d rows leaving", exit, got)
		}
		if exit {
			// Find skips what leaves: where it shows, as it paints.
			r := tt.e.shownBox(l.v.leaving[0].node)
			if r.Y != 80 {
				t.Errorf("item 2 leaves from %v, not where it showed (80)", r.Y)
			}
			if part, cut := tt.e.visiblePart(l.v.leaving[0].node, r); !cut || part.H >= 40 || part.H <= 0 {
				t.Errorf("item 2 collapsing shows %v of its 40 (cut %v)", part.H, cut)
			}
			// A row still, not the list's empty message, which hides
			// while rows show.
			if tt.e.n(l.v.leaving[0].node).flags&flagHidden != 0 {
				t.Error("item 2 hides as it leaves")
			}
			// It paints: its text shows, fading, where it was.
			img, ink := tt.Image(), 0
			for y := 80; y < 80+int(r.H)-2; y++ {
				for x := 0; x < 100; x++ {
					if c := img.RGBAAt(x, y); c.R < 200 {
						ink++
					}
				}
			}
			if ink == 0 {
				t.Error("item 2 does not paint as it leaves")
			}
			if id := l.v.leaving[0].node; tt.e.n(l.v.id).first != id {
				t.Error("the row leaving does not paint under the others")
			}
		}
		tt.Advance(time.Second)
		if exit && len(l.v.leaving) != 0 {
			t.Errorf("still leaving: %d", len(l.v.leaving))
		}
		// Scrolled out of view, rows go at once.
		l.ScrollTo(40, style.Start)
		tt.Advance(time.Second)
		if len(l.v.leaving) != 0 {
			t.Errorf("exit %v: rows scrolled away leave: %d", exit, len(l.v.leaving))
		}
	}
}

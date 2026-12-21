package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// ScrollToEnd goes to the end as the list is next laid out, also when rows
// come between the call and that layout, as the message just sent and the
// first of its answer do. It aimed at the row that was last as it was
// called: the new rows stayed below, and the list no longer followed them.
func TestScrollToEndWithRowsThatComeAtOnce(t *testing.T) {
	for _, follow := range []bool{true, false} {
		n := NewSignal(30)
		items := NewMemoFunc(func() []int { return ints(n.Get()) }, nil)
		var l *ListElement[int, int]
		tt := NewTester(func() {
			l = List(items, self, func(i int, _ ListRow) {
				Box().Style(style.Height(40)).Children(func() { Textf("Message %d", i) })
			}).Style(laFlat, style.Height(400)).RowStyle(laFlat)
			if follow {
				l.FollowEnd()
			}
		}, 300, 400)
		tt.Frame()
		l.ScrollTo(3, style.Start) // reading above
		tt.Frame()
		if l.AtEnd() {
			t.Fatal("scrolled away, the list is at its end")
		}
		l.ScrollToEnd()
		n.Set(32)
		tt.Frame()
		tt.Frame()
		if r, ok := rowBox(l, 31); !l.AtEnd() || !ok || r.Y+r.H != 400 {
			t.Errorf("follow %v: at the end %v, the last row %v %v", follow, l.AtEnd(), r, ok)
		}
		if !follow {
			continue
		}
		n.Set(35)
		tt.Frame()
		tt.Frame()
		if !l.AtEnd() {
			t.Error("the list does not follow its end after ScrollToEnd")
		}
		// Another scroll after it, before the layout, is the one meant.
		l.ScrollToEnd()
		l.ScrollTo(5, style.Start)
		n.Set(36)
		tt.Frame()
		if first, _ := l.Shown(); first > 5 || l.AtEnd() {
			t.Errorf("ScrollTo after ScrollToEnd shows from row %d, at the end %v", first, l.AtEnd())
		}
	}
}

package ui

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A row whose item changes under its key is made anew, and shows at
// once: its Enter is for items that come. One that comes still enters.
func TestListRowRemadeShowsAtOnce(t *testing.T) {
	type item struct {
		id   int
		mark string
	}
	var l *ListElement[item, int]
	items := NewSignalFunc([]item{{0, ""}, {1, ""}, {2, ""}, {3, ""}}, nil)
	tt := NewTester(func() {
		row := style.Of(laFlat, style.Enter(style.Opacity(0), style.Collapse(true)),
			Animate(&Transition{Opacity: true, Animation: Animation{Duration: 200 * time.Millisecond, Ease: Linear}}))
		l = List(items, func(it item) int { return it.id }, func(it item, r ListRow) {
			Box().Style(style.Height(40)).Children(func() { Text(fmt.Sprintf("Item %d%s", it.id, it.mark)) })
		}).Style(laFlat).RowStyle(row).MoveAnimation(Animation{Duration: 200 * time.Millisecond, Ease: Linear})
	}, 300, 400)
	tt.Frame()
	tt.Advance(time.Second)
	ink := func(y int) int {
		img, n := tt.Image(), 0
		for yy := y; yy < y+38; yy++ {
			for x := 0; x < 100; x++ {
				if c := img.RGBAAt(x, yy); c.R < 200 {
					n++
				}
			}
		}
		return n
	}
	full := ink(80)
	if full == 0 {
		t.Fatal("item 2 does not paint")
	}
	// Item 2 changes.
	items.Set([]item{{0, ""}, {1, ""}, {2, "!"}, {3, ""}})
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if got := ink(80); got < full {
		t.Errorf("item 2, changed, comes in again: ink %d of %d", got, full)
	}
	// Item 9 comes, after item 1: it enters, opening its room.
	items.Set([]item{{0, ""}, {1, ""}, {9, ""}, {2, "!"}, {3, ""}})
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	r := l.v.rows[9]
	if r == nil {
		t.Fatal("no row for item 9")
	}
	box := tt.e.shownBox(r.node)
	if part, cut := tt.e.visiblePart(r.node, box); !cut || part.H >= 40 {
		t.Errorf("item 9, new, shows at once: %v of 40 (cut %v)", part.H, cut)
	}
}

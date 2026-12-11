package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A finger scrolls over selectable text, as a mail's body taller than it
// is wide, rather than dragging a selection across it: on a touch screen
// text is chosen by other means, and the page it is on must scroll.
func TestTouchScrollsSelectable(t *testing.T) {
	para := strings.Repeat("Words of a paragraph that wraps over many lines. ", 12)
	for _, single := range []bool{false, true} {
		var sv, body Element
		tt := NewTester(func() {
			sv = ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				if single {
					body = Text(strings.Repeat(para, 6)).Style(style.Width(style.Fill)).Selectable()
					return
				}
				body = Column().Style(style.Width(style.Fill)).Children(func() {
					for range 6 {
						Text(para)
					}
				}).Selectable()
			})
		}, 200, 300)
		tt.Frame()
		if b := body.Bounds(); b.H <= b.W {
			t.Fatalf("single %v: the text is %v, not taller than wide", single, b)
		}
		tt.FingerDown(Point{100, 200})
		tt.FingerMove(Point{100, 190})
		tt.Advance(16 * time.Millisecond)
		tt.FingerMove(Point{100, 120})
		if y, _ := scrollOf(tt, sv); y != 70 {
			t.Errorf("single %v: dragged 70 up over the text: scrolled to %v", single, y)
		}
		tt.FingerUp(Point{100, 120})
	}
}

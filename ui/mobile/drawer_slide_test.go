package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A drawer opened slides in from its side frame by frame rather than
// showing in place on its first frame.
func TestDrawerSlidesIn(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
		Drawer(open, DrawerOptions{}, func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(40)).Label("content")
		})
	}, 400, 800)
	advance(tt, time.Second)
	open.Set(true)
	tt.Frame()
	first, _ := tt.Find("content")
	tt.Advance(48 * time.Millisecond)
	mid, _ := tt.Find("content")
	advance(tt, time.Second)
	rest, _ := tt.Find("content")
	if first.X > -250 {
		t.Errorf("on its first frame the drawer is at %v, not off its side", first.X)
	}
	if !(first.X < mid.X && mid.X < rest.X) || rest.X != 0 {
		t.Errorf("the drawer goes %v, %v, %v: it does not slide in to 0", first.X, mid.X, rest.X)
	}
	// Closed all the way, and opened again: it slides in again.
	open.Set(false)
	advance(tt, time.Second)
	open.Set(true)
	tt.Frame()
	if again, _ := tt.Find("content"); again.X > -250 {
		t.Errorf("opened after it closed, its first frame shows it at %v, not off its side", again.X)
	}
}

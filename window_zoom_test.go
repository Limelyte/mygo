//go:build !js

package mygo

import (
	"testing"

	"github.com/egoist/mygo/internal/fake"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/ui"
)

// TestShowFromZooms: a hidden window of content shown with ShowFrom zooms
// out of the rectangle, from a picture of its content, then shows; one
// closed with CloseInto zooms into its rectangle once it closed. With no
// zoom (Reduce Motion) both are Show and Close.
func TestShowFromZooms(t *testing.T) {
	for _, none := range []bool{false, true} {
		w := NewWindow(WindowOptions{Width: 300, Height: 200, Hidden: true, Content: ui.View(func() { ui.Text("Reply") })})
		fw := fakeWindow(w)
		onMain(func() { fw.NoZoom = none })
		w.ShowFrom(Rectangle{X: 40, Y: 50, Width: 30, Height: 30})
		if !w.IsVisible() {
			t.Fatalf("no zoom %v: not shown", none)
		}
		w.CloseInto(Rectangle{X: 10, Y: 400, Width: 280, Height: 60})
		if !w.IsDestroyed() {
			t.Fatalf("no zoom %v: not closed", none)
		}
		got := onMainValue(func() []fake.Zoom { return fw.Zooms })
		if none {
			if len(got) != 0 {
				t.Errorf("zooms played with none: %+v", got)
			}
			continue
		}
		want := []fake.Zoom{
			{Kind: "in", Rect: platform.Rect{X: 40, Y: 50, Width: 30, Height: 30}},
			{Kind: "out", Rect: platform.Rect{X: 10, Y: 400, Width: 280, Height: 60}, Closed: true},
		}
		if len(got) != 2 {
			t.Fatalf("zooms %+v", got)
		}
		for i := range want {
			if got[i].Kind != want[i].Kind || got[i].Rect != want[i].Rect || got[i].Closed != want[i].Closed || got[i].Width == 0 || got[i].Height == 0 {
				t.Errorf("zoom %d = %+v, want %+v with a picture", i, got[i], want[i])
			}
		}
	}
}

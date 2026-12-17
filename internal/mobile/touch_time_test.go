package mobile

import (
	"testing"

	"github.com/egoist/mygo/internal/mobile/wire"
	"github.com/egoist/mygo/internal/platform"
)

func TestMobilePointerEventsCarryHostTimestamps(t *testing.T) {
	handler := &surfaceEvents{}
	s := newSurface(&window{h: handler})
	phases := [...]string{"down", "move", "up"}
	timestamps := [...]float64{12.5, 12.55, 12.6}
	for i := range phases {
		s.touch(&wire.TouchEvent{Pointer: 1, Phase: phases[i], Kind: "touch", Time: timestamps[i]})
	}
	pointer := pointerEvents(handler.events)
	if len(pointer) != 5 {
		t.Fatalf("unexpected touch events: %+v", handler.events)
	}
	kinds := [...]platform.SurfaceEventKind{platform.PointerDown, platform.PointerMove, platform.PointerUp}
	for i, event := range pointer[1:4] {
		if event.Kind != kinds[i] || event.TouchTime != timestamps[i] || event.Time != timestamps[i]*1000 {
			t.Fatalf("%s lost native event time: %+v", phases[i], event)
		}
	}
}

// pointerEvents leaves out the events for each finger by itself.
func pointerEvents(evs []platform.SurfaceEvent) []platform.SurfaceEvent {
	var out []platform.SurfaceEvent
	for _, ev := range evs {
		switch ev.Kind {
		case platform.TouchDown, platform.TouchMove, platform.TouchUp, platform.TouchCancel:
		default:
			out = append(out, ev)
		}
	}
	return out
}

func kindsOf(evs []platform.SurfaceEvent) []platform.SurfaceEventKind {
	var out []platform.SurfaceEventKind
	for _, ev := range evs {
		out = append(out, ev.Kind)
	}
	return out
}

func TestTwoThumbs(t *testing.T) {
	fingers := func(s *surface) {
		s.touch(&wire.TouchEvent{Pointer: 1, Phase: "down", Kind: "touch", X: 50, Y: 300})
		s.touch(&wire.TouchEvent{Pointer: 2, Phase: "down", Kind: "touch", X: 700, Y: 300})
		s.touch(&wire.TouchEvent{Pointer: 1, Phase: "move", Kind: "touch", X: 80, Y: 290})
		s.touch(&wire.TouchEvent{Pointer: 2, Phase: "move", Kind: "touch", X: 720, Y: 310})
		s.touch(&wire.TouchEvent{Pointer: 2, Phase: "up", Kind: "touch", X: 720, Y: 310})
		s.touch(&wire.TouchEvent{Pointer: 1, Phase: "up", Kind: "touch", X: 80, Y: 290})
	}
	// With gestures, as a window starts, the second finger pinches and
	// ends the first's press.
	h := &surfaceEvents{}
	s := newSurface(&window{h: h})
	fingers(s)
	got := kindsOf(pointerEvents(h.events))
	want := []platform.SurfaceEventKind{platform.PointerMove, platform.PointerDown, platform.PointerUp, platform.PointerLeave,
		platform.PointerMove, platform.PointerZoom, platform.PointerMove, platform.PointerZoom}
	if len(got) != len(want) {
		t.Fatalf("with gestures: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("with gestures: %v", got)
		}
	}
	if !pointerEvents(h.events)[2].Canceled {
		t.Errorf("the pinch did not cancel the press")
	}
	// Without, the first finger stays the pointer to the end, with a
	// click, and nothing zooms.
	h = &surfaceEvents{}
	s = newSurface(&window{h: h})
	s.SetFingerGestures(false)
	fingers(s)
	got = kindsOf(pointerEvents(h.events))
	want = []platform.SurfaceEventKind{platform.PointerMove, platform.PointerDown, platform.PointerMove, platform.PointerUp, platform.PointerLeave}
	if len(got) != len(want) {
		t.Fatalf("without gestures: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("without gestures: %v", got)
		}
	}
	if up := pointerEvents(h.events)[3]; up.Canceled || up.X != 80 {
		t.Errorf("the first finger's press: %+v", up)
	}
	// Each finger comes as itself in both.
	n := 0
	for _, ev := range h.events {
		if ev.Kind == platform.TouchDown || ev.Kind == platform.TouchMove || ev.Kind == platform.TouchUp {
			n++
		}
	}
	if n != 6 {
		t.Errorf("%d finger events, want 6", n)
	}
	// After both lift, the next finger is the pointer again.
	s.touch(&wire.TouchEvent{Pointer: 3, Phase: "down", Kind: "touch", X: 400, Y: 200})
	if last := h.events[len(h.events)-1]; last.Kind != platform.PointerDown || last.X != 400 {
		t.Errorf("next finger: %+v", last)
	}
}

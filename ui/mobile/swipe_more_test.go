package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mailRow is a row of a phone's mail list, narrower than all its actions
// side by side, as Mail's: two leading, three trailing.
func mailRow(s *SwipeState, full bool, ran *[]string) func() {
	act := func(label string) SwipeAction {
		return SwipeAction{Label: label, OnTap: func() { *ran = append(*ran, label) }}
	}
	return func() {
		SwipeRow(s, SwipeOptions{Rounded: true, Full: full,
			Leading:  []SwipeAction{act("Read"), act("Later")},
			Trailing: []SwipeAction{act("Trash"), act("Flag"), act("Archive")},
		}, func() { ui.Box().Style(style.Height(80), style.Width(style.Fill)) })
	}
}

// Swiped one way, a row shows only that side's actions, however narrow
// it is: the other side's do not show in the room it uncovers.
func TestSwipeRowShowsOneSide(t *testing.T) {
	var s SwipeState
	var ran []string
	tt := ui.NewTester(mailRow(&s, false, &ran), 350, 200)
	swipe(tt, ui.Point{X: 20, Y: 40}, ui.Point{X: 190, Y: 40})
	if !ui.Untrack(s.Open) {
		t.Fatal("swiped right, it stays closed")
	}
	for _, l := range []string{"Read", "Later"} {
		if !tt.HasText(l) {
			t.Errorf("swiped right: %s does not show", l)
		}
	}
	for _, l := range []string{"Trash", "Flag", "Archive"} {
		if tt.HasText(l) {
			t.Errorf("swiped right: the trailing %s shows", l)
		}
	}
	// Each leading action has its share of the room, side by side.
	read, _ := tt.Find("Read")
	later, _ := tt.Find("Later")
	if read.X >= later.X || later.X+later.W > 170 {
		t.Errorf("leading actions at %v and %v", read, later)
	}
	tt.Click("Read")
	advance(tt, time.Second)
	s.Close()
	advance(tt, time.Second)
	swipe(tt, ui.Point{X: 330, Y: 40}, ui.Point{X: 100, Y: 40})
	if tt.HasText("Read") || tt.HasText("Later") || !tt.HasText("Archive") {
		t.Errorf("swiped left: texts %q", tt.Texts())
	}
	if len(ran) != 1 || ran[0] != "Read" {
		t.Errorf("ran %v", ran)
	}
}

// With Full, a drag past most of the row runs the action at its edge and
// closes it, as Mail's full swipe; a shorter one opens it as before.
func TestSwipeRowFull(t *testing.T) {
	var s SwipeState
	var ran []string
	tt := ui.NewTester(mailRow(&s, true, &ran), 350, 200)
	// Held past the line, the edge's action takes the room.
	tt.FingerDown(ui.Point{X: 340, Y: 40})
	for i := 1; i <= 8; i++ {
		tt.FingerMove(ui.Point{X: 340 - 40*float32(i), Y: 40})
		tt.Advance(16 * time.Millisecond)
	}
	advance(tt, time.Second)
	archive, _ := tt.Find("Archive")
	trash, _ := tt.Find("Trash")
	if archive.W < 250 || trash.W > 1 {
		t.Errorf("held past the line: Archive %v wide, Trash %v", archive.W, trash.W)
	}
	tt.FingerMove(ui.Point{X: 300, Y: 40})
	advance(tt, time.Second)
	if archive, _ = tt.Find("Archive"); archive.W > 60 {
		t.Errorf("back short of the line: Archive %v wide", archive.W)
	}
	tt.FingerUp(ui.Point{X: 300, Y: 40})
	advance(tt, 2*time.Second)
	s.Close()
	advance(tt, time.Second)
	ran = nil
	swipe(tt, ui.Point{X: 340, Y: 40}, ui.Point{X: 20, Y: 40})
	if len(ran) != 1 || ran[0] != "Archive" || ui.Untrack(s.Open) {
		t.Errorf("full swipe left: ran %v, open %v", ran, ui.Untrack(s.Open))
	}
	swipe(tt, ui.Point{X: 10, Y: 40}, ui.Point{X: 330, Y: 40})
	if len(ran) != 2 || ran[1] != "Read" {
		t.Errorf("full swipe right: ran %v", ran)
	}
	swipe(tt, ui.Point{X: 10, Y: 40}, ui.Point{X: 150, Y: 40})
	if len(ran) != 2 || !ui.Untrack(s.Open) {
		t.Errorf("a short swipe right: ran %v, open %v", ran, ui.Untrack(s.Open))
	}
	// Three actions are more than most of a narrow row: resting open, it
	// shows them all, and a swipe that far runs none.
	s.Close()
	advance(tt, time.Second)
	swipe(tt, ui.Point{X: 340, Y: 40}, ui.Point{X: 80, Y: 40})
	if len(ran) != 2 || !tt.HasText("Trash") || !tt.HasText("Flag") {
		t.Errorf("open left on a narrow row: ran %v, texts %q", ran, tt.Texts())
	}
	if trash, _ := tt.Find("Trash"); trash.W < 40 {
		t.Errorf("open left on a narrow row: Trash %v wide", trash.W)
	}
}

// A Leaves action's full swipe slides the row away and runs it as the
// row gets past its edge, as Mail's archive; a row still there after
// slides back. A tap on the action does the same.
func TestSwipeRowLeaves(t *testing.T) {
	var s SwipeState
	var ran []string
	gone := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Show(func() bool { return !gone.Get() }, func() {
			SwipeRow(&s, SwipeOptions{Rounded: true, Full: true,
				Trailing: []SwipeAction{
					{Label: "Flag", OnTap: func() { ran = append(ran, "Flag") }},
					{Label: "Archive", Leaves: true, OnTap: func() { ran = append(ran, "Archive") }},
				},
			}, func() { ui.Text("Face").Style(style.Height(80), style.Width(style.Fill)) })
		})
	}, 350, 200)
	face := func() float32 { r, _ := tt.Find("Face"); return r.X }
	tt.FingerDown(ui.Point{X: 340, Y: 40})
	for i := 1; i <= 8; i++ {
		tt.FingerMove(ui.Point{X: 340 - 38*float32(i), Y: 40})
		tt.Advance(16 * time.Millisecond)
	}
	tt.FingerUp(ui.Point{X: 36, Y: 40})
	tt.Advance(16 * time.Millisecond)
	if len(ran) != 0 {
		t.Fatalf("ran %v as the finger lifted, before the row left", ran)
	}
	// It runs once the row is off its edge, the action filling the row.
	for len(ran) == 0 && face() > -400 {
		tt.Advance(16 * time.Millisecond)
		if len(ran) == 0 {
			if a, _ := tt.Find("Archive"); a.W < 250 {
				t.Errorf("leaving, Archive is %v wide", a.W)
			}
		}
		if x := face(); len(ran) == 1 && x > -330 {
			t.Errorf("ran with the face at %v, still on the row", x)
		}
	}
	advance(tt, 100*time.Millisecond)
	if len(ran) != 1 || ran[0] != "Archive" {
		t.Fatalf("after leaving, ran %v", ran)
	}
	// Still there: it comes back.
	advance(tt, 1500*time.Millisecond)
	if x := face(); x < -1 || x > 1 || ui.Untrack(s.Open) {
		t.Errorf("a row still there stays away: face at %v", x)
	}
	// A tap on an open row's Archive leaves too; Flag does not.
	swipe(tt, ui.Point{X: 340, Y: 40}, ui.Point{X: 150, Y: 40})
	tt.Click("Flag")
	advance(tt, 100*time.Millisecond)
	if len(ran) != 2 || ran[1] != "Flag" {
		t.Fatalf("tapped Flag: ran %v", ran)
	}
	advance(tt, time.Second)
	swipe(tt, ui.Point{X: 340, Y: 40}, ui.Point{X: 150, Y: 40})
	tt.Click("Archive")
	tt.Advance(16 * time.Millisecond)
	if len(ran) != 2 {
		t.Errorf("tapped Archive: ran %v at once", ran)
	}
	advance(tt, 250*time.Millisecond)
	if x := face(); x > -300 {
		t.Errorf("tapped Archive: face at %v", x)
	}
	gone.Set(true) // the list takes it
	advance(tt, time.Second)
	if len(ran) != 3 || tt.HasText("Face") {
		t.Errorf("tapped Archive: ran %v", ran)
	}
}

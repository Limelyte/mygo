package ui

import (
	"testing"
	"time"
)

// TouchLikeIOS lets a Tester's finger swipe a Router's page back, as
// on iOS, and undoes it.
func TestTouchLikeIOS(t *testing.T) {
	old := overscrollKind
	overscrollKind = overscrollNone
	defer func() { overscrollKind = old }()
	undo := TouchLikeIOS()
	r := NewRouter("/a")
	tt := swipeTester(r)
	r.Push("/a/b")
	tt.Advance(time.Second)
	swipeFrom(tt, 110)
	if v := r.views[0]; v.peek == nil {
		t.Error("like iOS, an edge swipe does not go back")
	}
	undo()
	if overscrollKind != overscrollNone {
		t.Error("undo leaves iOS's touch")
	}
}

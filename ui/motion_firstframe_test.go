package ui

import (
	"testing"
	"time"
)

// A motion starts on the frame that first shows it: however long that
// frame took to come, it shows the motion one frame in, not part way
// through, as Core Animation starts an animation when it is first drawn.
func TestMotionStartsOnItsFrame(t *testing.T) {
	NewTester(func() {}, 10, 10)
	motionStartsOnFrame.Store(true)
	t.Cleanup(func() { motionStartsOnFrame.Store(false) })
	at := time.Unix(1000, 0)
	var tr track
	tr.jump([]float64{0}, at)
	tr.to([]float64{100}, Animation{Duration: 200 * time.Millisecond, Ease: Linear}, at)
	// The first frame shows it 60 ms after it started (a page made).
	tr.advance(at.Add(60 * time.Millisecond))
	want := 100 * firstStep.Seconds() / 0.2
	if v := tr.value[0]; v < want-0.01 || v > want+0.01 {
		t.Fatalf("first frame at %v, want %v (one frame in)", v, want)
	}
	// From there it runs its course: 200 ms from that frame, less one.
	tr.advance(at.Add(60*time.Millisecond + 100*time.Millisecond))
	want = 100 * (0.1 + firstStep.Seconds()) / 0.2
	if v := tr.value[0]; v < want-0.01 || v > want+0.01 {
		t.Errorf("100 ms on at %v, want %v", v, want)
	}
	// A motion already moving keeps its time when it heads elsewhere.
	tr.to([]float64{0}, Animation{Duration: 200 * time.Millisecond, Ease: Linear}, at.Add(170*time.Millisecond))
	if tr.fresh {
		t.Error("a motion redirected starts again")
	}
	// A spring, the same.
	var sp track
	sp.jump([]float64{0}, at)
	sp.to([]float64{100}, Animation{Spring: SpringOptions{Duration: 400 * time.Millisecond}}, at)
	var once track
	once.jump([]float64{0}, at)
	once.to([]float64{100}, Animation{Spring: SpringOptions{Duration: 400 * time.Millisecond}}, at)
	sp.advance(at.Add(80 * time.Millisecond))
	once.advance(at.Add(firstStep))
	if sp.value[0] != once.value[0] {
		t.Errorf("a spring's first frame 80 ms on at %v, one frame in at %v", sp.value[0], once.value[0])
	}
}

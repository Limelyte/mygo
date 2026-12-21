package markdown

import (
	"testing"
	"time"
)

// A frame can be timed before the one the text was last shown at: the
// two times are read apart. No time has passed then; the text
// neither runs backwards nor off its start.
func TestRevealWithAnEarlierTime(t *testing.T) {
	now := time.Now()
	const src = "Hello there, all"
	for _, u := range []RevealUnit{ByWord, ByCharacter, BySentence, ByLine, ByParagraph} {
		r := DefaultReveal
		r.Unit = u
		rs := &revealState{}
		rs.step(now, "", true, &r, false)
		shown := 0
		for i, at := range []time.Duration{-5 * time.Second, -5 * time.Second, -30 * time.Second, 0, 16 * time.Millisecond, -time.Second} {
			got, _ := rs.step(now.Add(at), src, true, &r, false)
			if got < shown || got > len(src) {
				t.Fatalf("unit %v, step %d: shows %d after %d", u, i, got, shown)
			}
			shown = got
		}
	}
}

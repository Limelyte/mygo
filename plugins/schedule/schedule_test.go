package schedule

import (
	"fmt"
	"testing"
	"time"
)

func TestUpcoming(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	all := []Notification{
		{ID: "late", At: now.Add(2 * time.Hour)}, {ID: "gone", At: now.Add(-time.Second)},
		{ID: "soon", Title: "T", Body: "B", At: now.Add(time.Hour)}, {ID: "now", At: now}, {At: now.Add(time.Hour)},
	}
	got := upcoming(all, now)
	if len(got) != 2 || got[0] != (item{"soon", "T", "B", now.Add(time.Hour).UnixMilli()}) || got[1].ID != "late" {
		t.Errorf("upcoming = %+v", got)
	}
	if got := upcoming(nil, now); got == nil || len(got) != 0 {
		t.Errorf("none = %#v, which is not the empty list of JSON", got)
	}
	all = nil
	for i := range 2 * Max {
		all = append(all, Notification{ID: fmt.Sprint(i), At: now.Add(time.Duration(2*Max-i) * time.Minute)})
	}
	if got := upcoming(all, now); len(got) != Max || got[0].ID != fmt.Sprint(2*Max-1) {
		t.Errorf("kept %d from %q", len(got), got[0].ID)
	}
}

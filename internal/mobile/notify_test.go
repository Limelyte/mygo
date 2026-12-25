package mobile

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/mobile/wire"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/wait"
)

// A notification's actions reach the host in Notify, each a column of
// its own, and the host's NotificationAction reaches the app.
func TestNotificationActions(t *testing.T) {
	b, h, a := startBackendApp(t)
	got := make(chan wire.Notify, 1)
	doneReq := make(chan int, 2)
	h.answer = func(op uint64, r *wire.Reader) []byte {
		switch op {
		case wire.CallNotify:
			m := wire.Notify{Req: r.Int(), NotificationID: r.String(), Title: r.String(), Subtitle: r.String(),
				Body: r.String(), Group: r.String(), Silent: r.Bool(), Level: r.Int(),
				ActionIDs: r.Strings(), ActionTitles: r.Strings(), ActionForeground: r.Bools(), ActionDestructive: r.Bools(),
				ActionText: r.Bools(), ActionPlaceholders: r.Strings(), Sound: r.String()}
			got <- m
			deliver(encodeEvent(func(w *wire.Writer) {
				w.Uvarint(wire.EventNotifyDone)
				w.Int(m.Req)
				w.String("")
			}), true)
		case wire.CallNotificationActionDone:
			doneReq <- r.Int()
		}
		return nil
	}
	shown := make(chan error, 1)
	onMain(b, func() {
		b.ShowNotification(&platform.Notification{ID: "m1", Title: "Ada", Sound: "chime.caf", Actions: []platform.NotificationAction{
			{ID: "read", Title: "Mark as read"},
			{ID: "reply", Title: "Reply", Foreground: true},
			{ID: "delete", Title: "Delete", Destructive: true},
			{ID: "answer", Title: "Answer", Text: true, Placeholder: "Message"},
		}}, func(err error) { shown <- err })
	})
	m := wait.For(t, "the Notify call", got)
	if err := wait.For(t, "the notification shown", shown); err != nil {
		t.Fatal(err)
	}
	if want := []string{"read", "reply", "delete", "answer"}; !slices.Equal(m.ActionIDs, want) {
		t.Errorf("ActionIDs = %q, want %q", m.ActionIDs, want)
	}
	if want := []string{"Mark as read", "Reply", "Delete", "Answer"}; !slices.Equal(m.ActionTitles, want) {
		t.Errorf("ActionTitles = %q, want %q", m.ActionTitles, want)
	}
	if want := []bool{false, true, false, false}; !slices.Equal(m.ActionForeground, want) {
		t.Errorf("ActionForeground = %v, want %v", m.ActionForeground, want)
	}
	if want := []bool{false, false, true, false}; !slices.Equal(m.ActionDestructive, want) {
		t.Errorf("ActionDestructive = %v, want %v", m.ActionDestructive, want)
	}
	if want := []bool{false, false, false, true}; !slices.Equal(m.ActionText, want) || m.ActionPlaceholders[3] != "Message" || m.Sound != "chime.caf" {
		t.Errorf("ActionText = %v, placeholders %q, sound %q", m.ActionText, m.ActionPlaceholders, m.Sound)
	}

	// Nonzero Req: Go reports NotificationActionDone after the listener ran.
	h.onUI(func() {
		deliver(encodeEvent(func(w *wire.Writer) {
			w.Uvarint(wire.EventNotificationAction)
			w.Int(7)
			w.String("m1")
			w.String("read")
			w.String("On my way")
			w.String(`{"a":1}`)
		}), true)
	})
	if req := wait.For(t, "NotificationActionDone", doneReq); req != 7 {
		t.Errorf("NotificationActionDone req = %d, want 7", req)
	}
	a.mu.Lock()
	gotActions := slices.Clone(a.actions)
	a.mu.Unlock()
	if want := []string{`m1 read On my way {"a":1}`}; !slices.Equal(gotActions, want) {
		t.Errorf("actions = %q, want %q", gotActions, want)
	}

	// Zero Req (foreground Activity intent on Android): no NotificationActionDone.
	h.onUI(func() {
		deliver(encodeEvent(func(w *wire.Writer) {
			w.Uvarint(wire.EventNotificationAction)
			w.Int(0)
			w.String("m1")
			w.String("reply")
			w.String("")
			w.String("")
		}), true)
	})
	wait.Until(t, "the second action", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return len(a.actions) == 2
	})
	a.mu.Lock()
	gotActions = slices.Clone(a.actions)
	a.mu.Unlock()
	if want := []string{`m1 read On my way {"a":1}`, "m1 reply"}; !slices.Equal(gotActions, want) {
		t.Errorf("actions = %q, want %q", gotActions, want)
	}
	select {
	case req := <-doneReq:
		t.Errorf("unexpected NotificationActionDone(%d) for Req=0", req)
	default:
	}
}

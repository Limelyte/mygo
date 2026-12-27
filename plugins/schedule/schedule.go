// Package schedule has phones show notifications at a later time, whether the
// app runs then or not, also after a restart: the reminders of a list of
// tasks, an alarm of a timer. Elsewhere its functions report
// errors.ErrUnsupported.
//
// The app says all that is to come at once, and says it again as that changes:
//
//	ok, err := schedule.Allow(ctx)
//	err = schedule.Set(ctx, schedule.Options{Channel: "Reminders"}, []schedule.Notification{
//		{ID: task.ID, Title: task.Title, At: task.RemindAt},
//	})
//
// A tap reaches App.OnNotificationClick with the notification's ID, also the
// one that launched the app.
package schedule

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/egoist/mygo"
)

const pluginID = "schedule"

// Max is how many notifications Set keeps: iOS has room for 64 of an app.
const Max = 60

// Notification is one to show at a time.
type Notification struct {
	// ID identifies it. One shown under the ID of another still in the
	// system's list replaces that.
	ID    string
	Title string
	Body  string
	// At is when to show it. Android may take longer, to save the battery:
	// see Exact.
	At time.Time
}

// Options are those of all the app's scheduled notifications.
type Options struct {
	// Channel is what Android's settings call them: "Reminders" by default.
	Channel string
}

type item struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
	At    int64  `json:"at"` // in milliseconds since 1970
}

// upcoming is what there is room for of those still to come, the soonest first.
func upcoming(all []Notification, now time.Time) []item {
	items := []item{}
	for _, n := range all {
		if n.ID != "" && n.At.After(now) {
			items = append(items, item{n.ID, n.Title, n.Body, n.At.UnixMilli()})
		}
	}
	slices.SortStableFunc(items, func(a, b item) int { return cmp.Compare(a.At, b.At) })
	return items[:min(len(items), Max)]
}

// Allow asks the user to allow notifications, the first time, and reports
// whether they do. Call it off the main goroutine, as it waits for the user,
// and as they ask for something it is needed for.
func Allow(ctx context.Context) (bool, error) {
	var r struct {
		Granted bool `json:"granted"`
	}
	err := mygo.Native(pluginID).Call(ctx, "allow", nil, &r)
	return r.Granted, err
}

// Exact reports whether notifications show at their time. On Android 14 and
// later they may take 10 minutes longer, or an hour while the device sleeps,
// until the user lets the app set exact alarms: see AskExact.
func Exact(ctx context.Context) (bool, error) {
	var r struct {
		Exact bool `json:"exact"`
	}
	err := mygo.Native(pluginID).Call(ctx, "exact", nil, &r)
	return r.Exact, err
}

// AskExact opens the page of Android's settings where the user lets the app
// set exact alarms. What is scheduled follows as they do. iOS has none, and
// needs none.
func AskExact(ctx context.Context) error {
	return mygo.Native(pluginID).Call(ctx, "askExact", nil, nil)
}

// Set replaces all that is scheduled: none are left with an empty list. Those
// whose time has gone are left out, and the soonest are kept of more than Max.
// It asks nothing of the user; what they do not allow does not show.
func Set(ctx context.Context, o Options, all []Notification) error {
	return mygo.Native(pluginID).Call(ctx, "set", map[string]any{
		"channel": cmp.Or(o.Channel, "Reminders"),
		"items":   upcoming(all, time.Now()),
	}, nil)
}

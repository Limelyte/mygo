//go:build windows && (amd64 || arm64)

package windows

import (
	"strings"
	"testing"
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

type toastHandler struct {
	platform.AppHandler
	got []string
}

func (h *toastHandler) NotificationClicked(id string) { h.got = append(h.got, "click "+id) }
func (h *toastHandler) NotificationAction(r platform.NotificationResponse) {
	h.got = append(h.got, "action "+r.ID+" "+r.Action+" "+r.Text)
}

// The activator's objects answer as COM calls them: the factory makes the
// callback, and Activate takes a click, a button and a text field's value
// to the app on the main thread.
func TestToastActivatorRoutesClicks(t *testing.T) {
	h := &toastHandler{}
	b := New()
	b.h = h
	f := toastActivatorFactory()
	toastCOM.b = b
	t.Cleanup(func() { toastCOM.b = nil })

	cfIID, cbIID, other := guid(iidClassFactory), guid(iidActivationCallback), guid(iidXmlDocument)
	if queryInterface(f, &cfIID) != f || queryInterface(f, &other) != 0 {
		t.Fatal("factory QueryInterface")
	}
	var cb uintptr
	if hr := comCall(f, 3, 0, uintptr(unsafe.Pointer(&cbIID)), uintptr(unsafe.Pointer(&cb))); failed(hr) || cb == 0 {
		t.Fatalf("CreateInstance %#x", hr)
	}
	var agg uintptr = 1
	if hr := comCall(f, 3, 1, uintptr(unsafe.Pointer(&cbIID)), uintptr(unsafe.Pointer(&agg))); uint32(hr) != classENoAggregation || agg != 0 {
		t.Fatal("aggregation")
	}
	app := utf16z("MyGo.Test")
	activate := func(args string, kv ...string) {
		a := utf16z(args)
		var data [][2]uintptr
		var keep [][]uint16
		for i := 0; i+1 < len(kv); i += 2 {
			k, v := utf16z(kv[i]), utf16z(kv[i+1])
			keep = append(keep, k, v)
			data = append(data, [2]uintptr{uintptr(unsafe.Pointer(&k[0])), uintptr(unsafe.Pointer(&v[0]))})
		}
		var p uintptr
		if len(data) > 0 {
			p = uintptr(unsafe.Pointer(&data[0]))
		}
		if hr := comCall(cb, 3, uintptr(unsafe.Pointer(&app[0])), uintptr(unsafe.Pointer(&a[0])), p, uintptr(len(data))); failed(hr) {
			t.Fatalf("Activate %#x", hr)
		}
		_ = keep
	}
	activate(toastArgs("arrival|1|C:\\a.txt", ""))
	activate(toastArgs("mail:7", "reply"), "reply", "on my way")
	activate(toastArgs("mail:7", "open"))
	activate("not ours")
	b.runPosted()
	want := "click arrival|1|C:\\a.txt,action mail:7 reply on my way,action mail:7 open "
	if got := strings.Join(h.got, ","); got != want {
		t.Fatalf("got %q", got)
	}
}

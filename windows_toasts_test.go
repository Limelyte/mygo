package mygo

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

func TestTakeToastArg(t *testing.T) {
	args, ok := takeToastArg([]string{"app.exe", platform.ToastActivatedArg, "x"})
	if !ok || strings.Join(args, " ") != "app.exe x" {
		t.Fatal(args, ok)
	}
	// COM starts the class's LocalServer32 with -Embedding added.
	args, ok = takeToastArg([]string{"app.exe", platform.ToastActivatedArg, "-Embedding"})
	if !ok || strings.Join(args, " ") != "app.exe" {
		t.Fatal(args, ok)
	}
	if args, _ := takeToastArg([]string{"app.exe", "-Embedding"}); len(args) != 2 {
		t.Fatal("-Embedding is only taken with the toast argument", args)
	}
	if _, ok := takeToastArg([]string{"app.exe", "x"}); ok {
		t.Fatal("no toast")
	}
}

func TestSetWindowsToasts(t *testing.T) {
	a := &Application{}
	a.SetWindowsToasts(WindowsToasts{})
	if a.windowsToasts() != nil {
		t.Fatal("no ID, no toasts")
	}
	a.SetName("Shunt")
	a.SetWindowsToasts(WindowsToasts{AppID: "Limelyte Agent Tools", Icon: []byte{1}})
	got := a.windowsToasts()
	if got == nil || got.AppID != "Limelyte Agent Tools" || got.DisplayName != "Shunt" || len(got.Icon) != 1 {
		t.Fatalf("%+v", got)
	}
}

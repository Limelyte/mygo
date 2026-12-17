package mygo

import (
	"os"
	"slices"
	"strings"

	"github.com/egoist/mygo/internal/platform"
)

// WindowsToasts is who the app shows its notifications as on Windows
// (Application.SetWindowsToasts).
type WindowsToasts struct {
	// AppID is the app's AppUserModelID. Windows keeps the user's
	// notification settings for the app under it, so it stays the same
	// from one version to the next.
	AppID string
	// DisplayName is the name the toasts show; App.Name() when empty.
	DisplayName string
	// Icon is a PNG the toasts show as the app's icon, or nil.
	Icon []byte
}

// SetWindowsToasts makes the app's notifications on Windows toasts under
// t.AppID, with their Actions as buttons (and a text field for an action
// that asks for text), rather than notification area balloons, which
// have no buttons. Call it before Run; it does nothing on other systems.
//
// A click on a toast or on one of its buttons reaches OnNotificationClick,
// OnNotificationAction and OnNotificationResponse, also from the notification
// center after the app quit: Windows then starts the app and hands it the
// click once it runs, so register those listeners before Run. To let it,
// the app registers t.AppID for the current user as it starts, under
// HKEY_CURRENT_USER\Software\Classes\AppUserModelId, with a COM class
// under HKEY_CURRENT_USER\Software\Classes\CLSID that starts its
// executable; an uninstaller removes both. A notification that cannot be
// shown as a toast is shown as a balloon.
func (a *Application) SetWindowsToasts(t WindowsToasts) {
	if t.AppID == "" {
		return
	}
	linkWindowsToasts()
	a.mu.Lock()
	a.toasts = &platform.ToastIdentity{AppID: t.AppID, DisplayName: t.DisplayName, Icon: t.Icon}
	a.mu.Unlock()
}

// windowsToasts is the identity SetWindowsToasts set, its name filled in,
// or nil.
func (a *Application) windowsToasts() *platform.ToastIdentity {
	a.mu.Lock()
	t := a.toasts
	a.mu.Unlock()
	if t == nil {
		return nil
	}
	c := *t
	if c.DisplayName == "" {
		c.DisplayName = a.Name()
	}
	return &c
}

// openedForToast reports whether Windows started the app for a click on
// one of its toasts; the argument it passed is removed from os.Args
// before main sees it.
var openedForToast = func() bool {
	var ok bool
	os.Args, ok = takeToastArg(os.Args)
	return ok
}()

// takeToastArg removes platform.ToastActivatedArg from a command line,
// with the -Embedding that COM adds to the command line of the class's
// LocalServer32 when it starts the app for a click.
func takeToastArg(args []string) ([]string, bool) {
	i := slices.Index(args, platform.ToastActivatedArg)
	if i <= 0 {
		return args, false
	}
	args = slices.Delete(slices.Clone(args), i, i+1)
	rest := slices.DeleteFunc(args[1:], func(a string) bool {
		return strings.EqualFold(a, "-Embedding") || strings.EqualFold(a, "/Embedding")
	})
	return args[:1+len(rest)], true
}

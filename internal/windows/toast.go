//go:build windows && (amd64 || arm64)

package windows

import (
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

// Toasts: an app that names its AppUserModelID (App.SetWindowsToasts)
// shows its notifications as toasts, through the Windows Runtime's
// ToastNotificationManager, rather than as notification area balloons.
// Toasts have buttons and text fields, and a click on one, or on a
// button, comes back to the app even from the notification center after
// it was restarted.
//
// An unpackaged executable has no identity of its own for toasts, so the
// app registers one for the current user under
// HKEY_CURRENT_USER\Software\Classes\AppUserModelId\<ID>, with its name,
// icon and a COM activator class. While the app runs that class is its
// own (CoRegisterClassObject), and Windows hands it the clicks; when the
// app is not running, Windows starts the executable with
// platform.ToastActivatedArg, then hands the click to the class it
// registers as it starts.

// toastState is the app's toasts, main thread only.
type toastState struct {
	id       platform.ToastIdentity
	notifier uintptr // IToastNotifier
	factory  uintptr // IToastNotificationFactory
	history  uintptr // IToastNotificationHistory
	dir      string  // where the images the toasts show are written
}

// The code of toasts, which LinkToasts links: the backend's methods are
// linked into every app, and only call it.
var (
	toastSetUp     func(b *Backend, id *platform.ToastIdentity)
	toastShow      func(b *Backend, n *platform.Notification) error
	toastRemove    func(b *Backend, id string)
	toastRemoveAll func(b *Backend)
)

// LinkToasts links the code of toasts, when the app names its
// AppUserModelID.
func LinkToasts() {
	toastSetUp, toastShow, toastRemove, toastRemoveAll = setUpToasts, showToast, removeToast, removeAllToasts
}

// Identifiers of the interfaces (windows.ui.notifications.h,
// windows.data.xml.dom.h, notificationactivationcallback.h).
var (
	iidToastManagerStatics  = "50ac103f-d235-4598-bbef-98fe4d1a3ad4"
	iidToastManagerStatics2 = "7ab93c52-0e48-4750-ba9d-1a4113981847"
	iidToastFactory         = "04124b20-82c6-4229-b109-fd9ed4662b53"
	iidToastNotification2   = "9dfb9fd1-143a-490e-90bf-b9fba7132de7"
	iidXmlDocument          = "f7f3a506-1e87-42d6-bcfb-b8c809fa5494"
	iidXmlDocumentIO        = "6cd0e74e-ee65-4489-9ebf-ca43e87ba637"
	iidActivationCallback   = "53e31837-6600-4a81-9395-75cffe746f94"
	iidClassFactory         = "00000001-0000-0000-c000-000000000046"
	iidUnknown              = "00000000-0000-0000-c000-000000000046"
)

// Vtable indices; IInspectable takes the first six.
const (
	managerCreateNotifierWithID = 7 // IToastNotificationManagerStatics
	manager2GetHistory          = 6 // IToastNotificationManagerStatics2
	toastFactoryCreate          = 6 // IToastNotificationFactory
	toast2PutTag                = 6 // IToastNotification2
	toast2PutGroup              = 8
	toast2PutSuppressPopup      = 10
	notifierShow                = 6 // IToastNotifier
	notifierGetSetting          = 8
	historyRemoveGroupedTagID   = 8 // IToastNotificationHistory
	historyClearWithID          = 12
	xmlIOLoadXML                = 6 // IXmlDocumentIO

	clsctxLocalServer    = 4
	regclsMultipleUse    = 1
	classENoAggregation  = 0x80040110
	toastImagesKeptFor   = 7 * 24 * time.Hour
	notificationEnabled  = 0 // NotificationSetting_Enabled
	toastSuppressPopupOn = 1
)

func setUpToasts(b *Backend, id *platform.ToastIdentity) {
	if id == nil || id.AppID == "" {
		return
	}
	ts := &toastState{id: *id}
	if cache, err := os.UserCacheDir(); err == nil {
		ts.dir = filepath.Join(cache, "MyGo Toasts", toastTag(id.AppID)[:12])
		if os.MkdirAll(ts.dir, 0o755) != nil {
			ts.dir = ""
		}
	}
	pruneToastImages(ts.dir)
	icon := ""
	if len(id.Icon) > 0 && ts.dir != "" {
		p := filepath.Join(ts.dir, "icon.png")
		if os.WriteFile(p, id.Icon, 0o644) == nil {
			icon = p
		}
	}
	exe, err := os.Executable()
	if err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		clsid := toastActivatorCLSID(id.AppID)
		for _, v := range toastRegistry(id.AppID, id.DisplayName, icon, exe, clsid) {
			_ = regSet(hkeyCurrentUser, v.Path, v.Name, v.Value)
		}
		registerToastActivator(b, guid(clsid))
	}

	mgrIID := guid(iidToastManagerStatics)
	mgr := activationFactory("Windows.UI.Notifications.ToastNotificationManager", &mgrIID)
	if mgr == 0 {
		return
	}
	defer release(mgr)
	withHString(id.AppID, func(h uintptr) {
		comCall(mgr, managerCreateNotifierWithID, h, uintptr(unsafe.Pointer(&ts.notifier)))
	})
	if ts.notifier == 0 {
		return
	}
	mgr2IID := guid(iidToastManagerStatics2)
	if mgr2 := queryInterface(mgr, &mgr2IID); mgr2 != 0 {
		comCall(mgr2, manager2GetHistory, uintptr(unsafe.Pointer(&ts.history)))
		release(mgr2)
	}
	factoryIID := guid(iidToastFactory)
	ts.factory = activationFactory("Windows.UI.Notifications.ToastNotification", &factoryIID)
	if ts.factory == 0 {
		release(ts.notifier)
		return
	}
	b.toasts = ts
}

// pruneToastImages removes the images of toasts shown long ago.
func pruneToastImages(dir string) {
	if dir == "" {
		return
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && e.Name() != "icon.png" && time.Since(info.ModTime()) > toastImagesKeptFor {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// writeToastImage writes data for the toast and returns its file URL, or
// "".
func (ts *toastState) writeToastImage(name string, data []byte) string {
	if len(data) == 0 || ts.dir == "" {
		return ""
	}
	p := filepath.Join(ts.dir, name+imageExt(data))
	if os.WriteFile(p, data, 0o644) != nil {
		return ""
	}
	return fileURL(p)
}

func showToast(b *Backend, n *platform.Notification) error {
	ts := b.toasts
	var setting int32
	if !failed(comCall(ts.notifier, notifierGetSetting, uintptr(unsafe.Pointer(&setting)))) && setting != notificationEnabled {
		return platform.ErrNotificationsDenied
	}
	tag := toastTag(n.ID)
	var img toastImages
	img.Image = ts.writeToastImage(tag, n.Image)
	if n.Sender != nil {
		img.Avatar = ts.writeToastImage(tag+"-sender", n.Sender.Avatar)
	}

	doc := activate("Windows.Data.Xml.Dom.XmlDocument")
	if doc == 0 {
		return errToast("XmlDocument", 0)
	}
	defer release(doc)
	ioIID, docIID := guid(iidXmlDocumentIO), guid(iidXmlDocument)
	io := queryInterface(doc, &ioIID)
	if io == 0 {
		return errToast("IXmlDocumentIO", 0)
	}
	var hr uintptr
	withHString(toastXML(n, img), func(h uintptr) { hr = comCall(io, xmlIOLoadXML, h) })
	release(io)
	if failed(hr) {
		return errToast("LoadXml", hr)
	}
	xdoc := queryInterface(doc, &docIID)
	if xdoc == 0 {
		return errToast("IXmlDocument", 0)
	}
	var toast uintptr
	hr = comCall(ts.factory, toastFactoryCreate, xdoc, uintptr(unsafe.Pointer(&toast)))
	release(xdoc)
	if failed(hr) || toast == 0 {
		return errToast("CreateToastNotification", hr)
	}
	defer release(toast)
	t2IID := guid(iidToastNotification2)
	if t2 := queryInterface(toast, &t2IID); t2 != 0 {
		// Shown again under its ID, the toast replaces the one it had.
		withHString(tag, func(h uintptr) { comCall(t2, toast2PutTag, h) })
		withHString(toastGroup, func(h uintptr) { comCall(t2, toast2PutGroup, h) })
		if n.Level == platform.NotificationPassive {
			// Straight to the notification center, with no banner.
			comCall(t2, toast2PutSuppressPopup, toastSuppressPopupOn)
		}
		release(t2)
	}
	if hr := comCall(ts.notifier, notifierShow, toast); failed(hr) {
		return errToast("Show", hr)
	}
	return nil
}

func errToast(what string, hr uintptr) error { return hresultError("toast "+what, hr) }

func removeToast(b *Backend, id string) {
	ts := b.toasts
	if ts.history == 0 {
		return
	}
	withHString(toastTag(id), func(tag uintptr) {
		withHString(toastGroup, func(group uintptr) {
			withHString(ts.id.AppID, func(app uintptr) {
				comCall(ts.history, historyRemoveGroupedTagID, tag, group, app)
			})
		})
	})
}

func removeAllToasts(b *Backend) {
	ts := b.toasts
	if ts.history == 0 {
		return
	}
	withHString(ts.id.AppID, func(app uintptr) { comCall(ts.history, historyClearWithID, app) })
}

// The toast activator: a class factory and the
// INotificationActivationCallback it makes, both static objects that
// live as long as the process. Windows calls Activate for a click on a
// toast or one of its buttons, with the toast's arguments and the values
// of its text fields.
var toastCOM struct {
	once         sync.Once
	factoryVtbl  [5]uintptr
	callbackVtbl [4]uintptr
	factory      struct{ vtbl *[5]uintptr }
	callback     struct{ vtbl *[4]uintptr }
	b            *Backend
	cookie       uint32
}

// toastQI answers QueryInterface for one of the static objects: itself
// for IUnknown and iid, nothing else.
func toastQI(this, riid, out uintptr, iid GUID) uintptr {
	got := *(*GUID)(native(riid))
	if got != guid(iidUnknown) && got != iid {
		*(*uintptr)(native(out)) = 0
		return eNoInterface
	}
	*(*uintptr)(native(out)) = this
	return sOK
}

func registerToastActivator(b *Backend, clsid GUID) {
	f := toastActivatorFactory()
	toastCOM.b = b
	reg := ole32.NewProc("CoRegisterClassObject")
	reg.Call(uintptr(unsafe.Pointer(&clsid)), f, clsctxLocalServer, regclsMultipleUse, uintptr(unsafe.Pointer(&toastCOM.cookie)))
}

// toastActivatorFactory is the activator's class factory, made once.
func toastActivatorFactory() uintptr {
	toastCOM.once.Do(func() {
		factoryIID, callbackIID := guid(iidClassFactory), guid(iidActivationCallback)
		static := syscall.NewCallback(func(this uintptr) uintptr { return 1 }) // AddRef, Release
		toastCOM.factoryVtbl = [5]uintptr{
			syscall.NewCallback(func(this, riid, out uintptr) uintptr { return toastQI(this, riid, out, factoryIID) }),
			static, static,
			// CreateInstance(outer, riid, out)
			syscall.NewCallback(func(this, outer, riid, out uintptr) uintptr {
				if outer != 0 {
					*(*uintptr)(native(out)) = 0
					return classENoAggregation
				}
				return toastQI(uintptr(unsafe.Pointer(&toastCOM.callback)), riid, out, callbackIID)
			}),
			syscall.NewCallback(func(this, lock uintptr) uintptr { return sOK }), // LockServer
		}
		toastCOM.callbackVtbl = [4]uintptr{
			syscall.NewCallback(func(this, riid, out uintptr) uintptr { return toastQI(this, riid, out, callbackIID) }),
			static, static,
			// Activate(appUserModelId, invokedArgs, data, count)
			syscall.NewCallback(func(this, app, args, data, count uintptr) uintptr {
				toastActivated(wstr(args), toastInputs(data, count))
				return sOK
			}),
		}
		toastCOM.factory.vtbl = &toastCOM.factoryVtbl
		toastCOM.callback.vtbl = &toastCOM.callbackVtbl
	})
	return uintptr(unsafe.Pointer(&toastCOM.factory))
}

// toastInputs reads the NOTIFICATION_USER_INPUT_DATA array Activate gets:
// the values of the toast's text fields by their IDs.
func toastInputs(data, count uintptr) map[string]string {
	if data == 0 || count == 0 {
		return nil
	}
	in := map[string]string{}
	for _, kv := range unsafe.Slice((*[2]uintptr)(native(data)), count) {
		in[wstr(kv[0])] = wstr(kv[1])
	}
	return in
}

// toastActivated takes a click on a toast to the app, on the main thread.
func toastActivated(args string, inputs map[string]string) {
	id, action, ok := parseToastArgs(args)
	b := toastCOM.b
	if !ok || b == nil {
		return
	}
	b.post(func() {
		if action == "" {
			b.h.NotificationClicked(id)
			return
		}
		b.h.NotificationAction(platform.NotificationResponse{ID: id, Action: action, Text: inputs[action]})
	})
}

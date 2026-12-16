package windows

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"

	"github.com/egoist/mygo/internal/platform"
)

// The parts of toast notifications that are plain data: the toast's XML,
// the arguments a click comes back with, and the registry values that
// let Windows show the toasts of an unpackaged executable and start it
// for a click. They build on every system, so their tests run anywhere;
// toast.go shows the toasts.

// toastGroup is the group of every toast of the app, so the history
// finds one by its tag alone.
const toastGroup = "mygo"

// maxToastActions is how many buttons a toast takes.
const maxToastActions = 5

// toastTag is the tag of the toast of notification id: Windows takes at
// most 64 characters, so it is a hash of the ID.
func toastTag(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:16])
}

// toastArgs is what a click on the toast (action "") or on one of its
// buttons comes back with.
func toastArgs(id, action string) string {
	v := url.Values{"mygo-id": {id}}
	if action != "" {
		v.Set("mygo-action", action)
	}
	return v.Encode()
}

// parseToastArgs reads toastArgs back. ok is false for arguments that are
// not a MyGo toast's.
func parseToastArgs(s string) (id, action string, ok bool) {
	v, err := url.ParseQuery(s)
	if err != nil || !v.Has("mygo-id") {
		return "", "", false
	}
	return v.Get("mygo-id"), v.Get("mygo-action"), true
}

// toastImages are the files a toast shows, as file URLs; "" for none.
type toastImages struct {
	// Image is the notification's image, shown in its body.
	Image string
	// Avatar is the sender's picture, shown round in place of the app's
	// icon.
	Avatar string
}

// fileURL is the file URL of a Windows path, as the toast's image src
// takes it.
func fileURL(path string) string {
	if path == "" {
		return ""
	}
	u := url.URL{Scheme: "file", Path: "/" + strings.TrimPrefix(strings.ReplaceAll(path, `\`, "/"), "/")}
	return u.String()
}

// toastXML is the toast of n: ToastGeneric with the title, the subtitle
// and the body, the images, a text field for each action that asks for
// text, and up to five buttons. A click comes back with toastArgs(n.ID,
// "") and a button with toastArgs(n.ID, action.ID); a text field's
// value comes back under the action's ID.
func toastXML(n *platform.Notification, img toastImages) string {
	var b bytes.Buffer
	esc := func(s string) { _ = xml.EscapeText(&b, []byte(s)) }
	attr := func(name, value string) {
		b.WriteString(" " + name + `="`)
		esc(value)
		b.WriteString(`"`)
	}
	b.WriteString("<toast")
	attr("launch", toastArgs(n.ID, ""))
	attr("activationType", "foreground")
	b.WriteString("><visual><binding")
	attr("template", "ToastGeneric")
	b.WriteString(">")
	for _, t := range []string{n.Title, n.Subtitle, n.Body} {
		if t == "" {
			continue
		}
		b.WriteString("<text>")
		esc(t)
		b.WriteString("</text>")
	}
	if img.Avatar != "" {
		b.WriteString("<image")
		attr("placement", "appLogoOverride")
		attr("hint-crop", "circle")
		attr("src", img.Avatar)
		b.WriteString("/>")
	}
	if img.Image != "" {
		b.WriteString("<image")
		attr("src", img.Image)
		b.WriteString("/>")
	}
	b.WriteString("</binding></visual>")
	actions := n.Actions
	if len(actions) > maxToastActions {
		actions = actions[:maxToastActions]
	}
	if len(actions) > 0 {
		b.WriteString("<actions>")
		// The text fields come before the buttons.
		for _, a := range actions {
			if !a.Text {
				continue
			}
			b.WriteString("<input")
			attr("id", a.ID)
			attr("type", "text")
			if a.Placeholder != "" {
				attr("placeHolderContent", a.Placeholder)
			}
			b.WriteString("/>")
		}
		for _, a := range actions {
			b.WriteString("<action")
			attr("content", a.Title)
			attr("arguments", toastArgs(n.ID, a.ID))
			attr("activationType", "foreground")
			if a.Text {
				attr("hint-inputId", a.ID)
			}
			if a.Destructive {
				attr("hint-buttonStyle", "Critical")
			}
			b.WriteString("/>")
		}
		b.WriteString("</actions>")
	}
	if n.Silent || n.Level == platform.NotificationPassive {
		b.WriteString(`<audio silent="true"/>`)
	}
	b.WriteString("</toast>")
	return b.String()
}

// toastActivatorCLSID is the class ID of the app's toast activator: a
// name-based (version 5) UUID of its AppUserModelID, the same at every
// start, so the registry keeps pointing at it.
func toastActivatorCLSID(appID string) string {
	// A namespace of MyGo's own for these IDs.
	ns := [16]byte{0x6d, 0x79, 0x67, 0x6f, 0x2d, 0x74, 0x6f, 0x61, 0x73, 0x74, 0x2d, 0x61, 0x63, 0x74, 0x69, 0x76}
	h := sha1.New()
	h.Write(ns[:])
	h.Write([]byte(appID))
	var u [16]byte
	copy(u[:], h.Sum(nil))
	u[6] = u[6]&0x0f | 0x50
	u[8] = u[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", u[0:4], u[4:6], u[6:8], u[8:10], u[10:16])
}

// toastRegValue is a string value of the current user's registry.
type toastRegValue struct{ Path, Name, Value string }

// toastRegistry is what lets Windows show the toasts of an unpackaged
// executable under appID and start it for a click: the app's entry under
// AppUserModelId, with its name, icon and activator, and the activator's
// class, which Windows starts as exe with platform.ToastActivatedArg
// when the app is not running.
func toastRegistry(appID, displayName, iconPath, exe, clsid string) []toastRegValue {
	app := `Software\Classes\AppUserModelId\` + appID
	vals := []toastRegValue{
		{app, "DisplayName", displayName},
		{app, "CustomActivator", "{" + clsid + "}"},
	}
	if iconPath != "" {
		vals = append(vals, toastRegValue{app, "IconUri", iconPath})
	}
	vals = append(vals, toastRegValue{`Software\Classes\CLSID\{` + clsid + `}\LocalServer32`, "", `"` + exe + `" ` + platform.ToastActivatedArg})
	return vals
}

// imageExt is the file extension of a PNG or JPEG image.
func imageExt(data []byte) string {
	if bytes.HasPrefix(data, []byte{0xff, 0xd8, 0xff}) {
		return ".jpg"
	}
	return ".png"
}

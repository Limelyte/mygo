package windows

import (
	"encoding/xml"
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// The parsed toast, as Windows reads it.
type toastDoc struct {
	Launch         string `xml:"launch,attr"`
	ActivationType string `xml:"activationType,attr"`
	Binding        struct {
		Template string   `xml:"template,attr"`
		Texts    []string `xml:"text"`
		Images   []struct {
			Placement string `xml:"placement,attr"`
			Crop      string `xml:"hint-crop,attr"`
			Src       string `xml:"src,attr"`
		} `xml:"image"`
	} `xml:"visual>binding"`
	Inputs []struct {
		ID          string `xml:"id,attr"`
		Type        string `xml:"type,attr"`
		Placeholder string `xml:"placeHolderContent,attr"`
	} `xml:"actions>input"`
	Actions []struct {
		Content   string `xml:"content,attr"`
		Arguments string `xml:"arguments,attr"`
		Type      string `xml:"activationType,attr"`
		InputID   string `xml:"hint-inputId,attr"`
		Style     string `xml:"hint-buttonStyle,attr"`
	} `xml:"actions>action"`
	Audio *struct {
		Silent string `xml:"silent,attr"`
	} `xml:"audio"`
}

func parseToast(t *testing.T, s string) toastDoc {
	t.Helper()
	var d toastDoc
	if err := xml.Unmarshal([]byte(s), &d); err != nil {
		t.Fatalf("not XML: %v\n%s", err, s)
	}
	return d
}

func TestToastXMLHasTheTextsButtonsAndClicks(t *testing.T) {
	n := &platform.Notification{
		ID: `arrival|3|C:\Users\Rob\Downloads\R&D "notes" <1>.txt`, Title: "New file", Subtitle: "From Studio", Body: `R&D "notes" <1>.txt`,
		Actions: []platform.NotificationAction{
			{ID: "show", Title: "Show in Explorer"},
			{ID: "open", Title: "Open"},
			{ID: "reply", Title: "Reply", Text: true, Placeholder: "Say something"},
			{ID: "trash", Title: "Delete", Destructive: true},
		},
	}
	d := parseToast(t, toastXML(n, toastImages{Image: "file:///C:/x/a.png", Avatar: "file:///C:/x/b.png"}))
	if d.Binding.Template != "ToastGeneric" || strings.Join(d.Binding.Texts, "|") != `New file|From Studio|R&D "notes" <1>.txt` {
		t.Fatalf("texts %+v", d.Binding)
	}
	if id, action, ok := parseToastArgs(d.Launch); !ok || id != n.ID || action != "" || d.ActivationType != "foreground" {
		t.Fatalf("a click: %q %q %v", id, action, ok)
	}
	if len(d.Binding.Images) != 2 || d.Binding.Images[0].Placement != "appLogoOverride" || d.Binding.Images[0].Crop != "circle" ||
		d.Binding.Images[0].Src != "file:///C:/x/b.png" || d.Binding.Images[1].Src != "file:///C:/x/a.png" || d.Binding.Images[1].Placement != "" {
		t.Fatalf("images %+v", d.Binding.Images)
	}
	if len(d.Actions) != 4 {
		t.Fatalf("actions %+v", d.Actions)
	}
	for i, want := range []string{"show", "open", "reply", "trash"} {
		a := d.Actions[i]
		id, action, ok := parseToastArgs(a.Arguments)
		if !ok || id != n.ID || action != want || a.Type != "foreground" || a.Content != n.Actions[i].Title {
			t.Fatalf("button %d: %+v -> %q %q", i, a, id, action)
		}
	}
	if len(d.Inputs) != 1 || d.Inputs[0].ID != "reply" || d.Inputs[0].Type != "text" || d.Inputs[0].Placeholder != "Say something" || d.Actions[2].InputID != "reply" {
		t.Fatalf("text field %+v %+v", d.Inputs, d.Actions[2])
	}
	if d.Actions[3].Style != "Critical" || d.Actions[0].Style != "" {
		t.Fatal("a destructive button is Critical")
	}
	if d.Audio != nil {
		t.Fatal("sound by default")
	}
}

func TestToastXMLPlainSilentAndCapped(t *testing.T) {
	d := parseToast(t, toastXML(&platform.Notification{ID: "a", Title: "Hi", Silent: true}, toastImages{}))
	if len(d.Binding.Texts) != 1 || len(d.Binding.Images) != 0 || len(d.Actions) != 0 || d.Audio == nil || d.Audio.Silent != "true" {
		t.Fatalf("%+v", d)
	}
	if s := toastXML(&platform.Notification{ID: "a", Title: "Hi"}, toastImages{}); strings.Contains(s, "<actions>") {
		t.Fatal(s)
	}
	d = parseToast(t, toastXML(&platform.Notification{ID: "a", Level: platform.NotificationPassive}, toastImages{}))
	if d.Audio == nil {
		t.Fatal("a passive toast is silent")
	}
	var many []platform.NotificationAction
	for _, id := range []string{"1", "2", "3", "4", "5", "6"} {
		many = append(many, platform.NotificationAction{ID: id, Title: id})
	}
	d = parseToast(t, toastXML(&platform.Notification{ID: "a", Actions: many}, toastImages{}))
	if len(d.Actions) != maxToastActions {
		t.Fatalf("Windows takes five buttons: %d", len(d.Actions))
	}
}

func TestToastArgs(t *testing.T) {
	for _, c := range [][2]string{{"x", ""}, {"a&b=c|d/é ?", "open"}, {"", "show"}} {
		id, action, ok := parseToastArgs(toastArgs(c[0], c[1]))
		if !ok || id != c[0] || action != c[1] {
			t.Fatalf("%q: %q %q %v", c, id, action, ok)
		}
	}
	for _, s := range []string{"", "action=open", "%zz"} {
		if _, _, ok := parseToastArgs(s); ok {
			t.Fatalf("%q is not a MyGo toast's", s)
		}
	}
}

func TestToastTagFitsAndDiffers(t *testing.T) {
	long := strings.Repeat("x", 500)
	if a, b := toastTag(long), toastTag("y"); len(a) > 64 || a == b || a != toastTag(long) {
		t.Fatal(a, b)
	}
}

func TestToastActivatorCLSID(t *testing.T) {
	a := toastActivatorCLSID("Limelyte Agent Tools")
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(a) {
		t.Fatalf("not a version 5 UUID: %s", a)
	}
	if a != toastActivatorCLSID("Limelyte Agent Tools") || a == toastActivatorCLSID("Other") {
		t.Fatal("the class must be the same at every start, and the app's own")
	}
}

func TestToastRegistry(t *testing.T) {
	got := toastRegistry("Acme.App", "Acme", `C:\Users\R\AppData\Local\icon.png`, `C:\Program Files\Acme\acme.exe`, "11111111-2222-5333-8444-555555555555")
	var lines []string
	for _, v := range got {
		lines = append(lines, v.Path+" ["+v.Name+"] = "+v.Value)
	}
	want := []string{
		`Software\Classes\AppUserModelId\Acme.App [DisplayName] = Acme`,
		`Software\Classes\AppUserModelId\Acme.App [CustomActivator] = {11111111-2222-5333-8444-555555555555}`,
		`Software\Classes\AppUserModelId\Acme.App [IconUri] = C:\Users\R\AppData\Local\icon.png`,
		`Software\Classes\CLSID\{11111111-2222-5333-8444-555555555555}\LocalServer32 [] = "C:\Program Files\Acme\acme.exe" ` + platform.ToastActivatedArg,
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s", strings.Join(lines, "\n"))
	}
	if len(toastRegistry("A", "A", "", "a.exe", "c")) != 3 {
		t.Fatal("no icon, no IconUri")
	}
}

func TestToastFiles(t *testing.T) {
	if got := fileURL(`C:\Users\Rob\My Pics\a#1.png`); got != "file:///C:/Users/Rob/My%20Pics/a%231.png" {
		t.Fatal(got)
	}
	if fileURL("") != "" || imageExt([]byte{0xff, 0xd8, 0xff, 0xe0}) != ".jpg" || imageExt([]byte("\x89PNG")) != ".png" {
		t.Fatal("ext")
	}
}

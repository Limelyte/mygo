package mobile

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/mobile/wire"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/wait"
)

// A progress indicator of unknown length, as ui.Spinner's (min 0, max 1,
// now -1), has no value to read: the desktop backends give none, and
// "-100%" is nonsense for the host to read out (#3321).
func TestAProgressOfUnknownLengthHasNoValue(t *testing.T) {
	s := &surface{accessOn: true, access: &platform.AccessTree{Nodes: []platform.AccessNode{
		{ID: 1, Parent: -1, Role: platform.RoleProgress, Label: "Loading", Min: 0, Max: 1, Now: -1},
	}}}
	r := wire.Reader{Buf: s.accessTree()}
	r.Int() // ID
	r.Int() // parent
	r.Int() // role
	_ = r.String()
	if value := r.String(); value != "" {
		t.Errorf("the value is %q, want none", value)
	}

	// A determinate one still reads its percentage.
	s.access.Nodes[0].Now = 0.25
	r = wire.Reader{Buf: s.accessTree()}
	r.Int()
	r.Int()
	r.Int()
	_ = r.String()
	if value := r.String(); value != "25%" {
		t.Errorf("the value is %q, want 25%%", value)
	}
}

// The host hears which view it holds a node stands for, to put the page's own
// elements there, and hears again when it is another.
func TestAWebViewsNodeNamesItsView(t *testing.T) {
	b, h := startBackend(t)
	w, _ := surfaceWindow(t, b, h)
	onMain(b, func() {
		v, err := w.s.NewWebView(&platform.WindowOptions{}, &winHandler{})
		if err != nil {
			t.Error(err)
			return
		}
		tree := func(v platform.WebView) *platform.AccessTree {
			return &platform.AccessTree{Nodes: []platform.AccessNode{
				{ID: 1, Parent: -1, Role: platform.RoleButton, Label: "Back"},
				{ID: 2, Parent: -1, Role: platform.RoleGroup, WebView: v},
			}}
		}
		w.s.accessOn, w.s.access = true, tree(v)
		views := func() []int {
			var got []int
			r := wire.Reader{Buf: w.s.accessTree()}
			for range 2 {
				r.Int() // ID
				r.Int() // parent
				r.Int() // role
				for range 3 {
					_ = r.String()
				}
				for range 4 {
					r.Float()
				}
				r.Int() // states
				r.Int() // actions
				r.Int() // level
				got = append(got, r.Int())
			}
			return got
		}
		if got, want := views(), []int{0, v.(*window).id}; !slices.Equal(got, want) {
			t.Errorf("the nodes' views are %v, want %v", got, want)
		}
		v.Close()
		if got := views(); got[1] != 0 {
			t.Errorf("a closed view is still named: %v", got)
		}
		w.s.UpdateAccessibility(tree(nil))
	})
	wait.Until(t, "the host to hear that the view is another", func() bool { return h.called(wire.CallAccessibilityChanged) })
}

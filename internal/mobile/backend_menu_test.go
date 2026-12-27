package mobile

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/mobile/wire"
	"github.com/egoist/mygo/internal/platform"
)

// The hosts read a menu's submenus as they are nested.
func TestEncodeMenu(t *testing.T) {
	item := func(id int, label string) *platform.MenuItem {
		return &platform.MenuItem{ID: id, Label: label, Visible: true, Enabled: true}
	}
	m := &platform.Menu{Items: []*platform.MenuItem{
		{Label: "Move to", Visible: true, Submenu: &platform.Menu{Items: []*platform.MenuItem{item(4, "Home")}}},
		{Type: platform.MenuItemSeparator, Visible: true},
		{ID: 5, Label: "Gone"},
		{ID: 6, Label: "Delete", Visible: true, Danger: true},
	}}
	var got, want wire.Writer
	encodeMenu(&got, m)
	want.Int(menuOpen)
	want.String("Move to")
	one := func(id int, label string, enabled, danger bool) {
		want.Int(menuItem)
		want.Int(id)
		want.String(label)
		want.String("")
		want.Bool(enabled)
		want.Bool(false)
		want.Bool(danger)
	}
	one(4, "Home", true, false)
	want.Int(menuClose)
	want.Int(menuSeparator)
	one(6, "Delete", false, true)
	if !slices.Equal(got.Buf, want.Buf) {
		t.Errorf("got %q, want %q", got.Buf, want.Buf)
	}
}

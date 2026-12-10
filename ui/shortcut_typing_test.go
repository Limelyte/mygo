package ui

import "testing"

// A window's single-key shortcut leaves a key that types to a focused
// text input: typing "greg" in a search field types it, R not replying.
// Away from the field, and with Cmd, the shortcuts still run.
func TestShortcutLeavesTypingToTextInput(t *testing.T) {
	query := NewSignal("")
	var replies, cmdR int
	tt := NewTester(func() {
		Shortcut(0, KeyR, func() { replies++ })
		Shortcut(Cmd, KeyR, func() { cmdR++ })
		Column().Children(func() {
			Button("Other")
			SearchField(query).Label("Search")
		})
	}, 400, 300)
	if err := tt.Focus("Search"); err != nil {
		t.Fatal(err)
	}
	for _, k := range []Key{KeyG, KeyR, KeyE, KeyG} {
		tt.Key(0, k)
	}
	tt.Key(Shift, KeyR)
	if replies != 0 {
		t.Fatalf("R ran the shortcut %d times while the field had the focus", replies)
	}
	tt.Key(Cmd, KeyR)
	if cmdR != 1 {
		t.Fatalf("Cmd+R in the field: %d", cmdR)
	}
	tt.Click("Other")
	tt.Key(0, KeyR)
	if replies != 1 {
		t.Fatalf("R away from the field: %d", replies)
	}
}

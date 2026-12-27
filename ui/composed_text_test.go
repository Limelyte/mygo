package ui

import "testing"

// TestComposedText checks that what an input method composes shows in
// ComposedText, letter by letter, while the value waits for the word.
func TestComposedText(t *testing.T) {
	query := NewSignal("red ")
	var field *TextInputElement
	var seen []string
	tt := NewTester(func() {
		field = TextInput(query)
		field.Label("Find")
		Watch(func() string { query.Get(); return field.ComposedText() }, func(now, _ string) { seen = append(seen, now) })
	}, 300, 100)
	defer tt.Close()
	tt.Click("Find")
	tt.Key(0, KeyEnd)
	seen = nil // the text it started with
	for _, s := range []string{"h", "ho", "hou"} {
		tt.Compose(s, len(s))
	}
	if query.Peek() != "red " {
		t.Errorf("the value took %q before it was composed", query.Peek())
	}
	tt.Type("house")
	want := []string{"red h", "red ho", "red hou", "red house"}
	if len(seen) != len(want) {
		t.Fatalf("saw %q, want %q", seen, want)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Errorf("saw %q, want %q", seen, want)
		}
	}
}

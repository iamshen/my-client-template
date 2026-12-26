package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)
import "testing"

func checkCleanSignals(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked %v", u)
	}
	if u := tt.StaticEffects(); len(u) > 0 {
		t.Errorf("static %v", u)
	}
	if u := tt.OwnedWrites(); len(u) > 0 {
		t.Errorf("owned %v", u)
	}
}

func TestKit(t *testing.T) {
	p := NewPalette(false)
	v := ui.NewSignal(false)
	query := ui.NewSignal("")
	selected := ui.NewSignal("a")
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(UITheme(p))
		ui.Column().Style(s.Width(420), s.Gap(8)).Children(func() {
			Card(p, func() {
				PrimaryButton(p, "Open").OnClick(func() { open.Set(true) })
				SecondaryButton(p, "Save")
				GhostButton(p, "Cancel")
			})
			Inset(p, func() { Badge(p, "2"); Keycap(p, "B"); StatusPill(p, "Ready") })
			Divider(p)
			ui.Dynamic(func() { Segmented(p, selected.Get(), []Option{{"a", "First"}, {"b", "Second"}}, selected.Set) })
			Switch("Compact", v)
			SearchInput("Search", query)
			Modal(p, open, "Title", func() { GhostButton(p, "Close").OnClick(func() { open.Set(false) }) })
		})
	}, 560, 720)
	for _, label := range []string{"Second", "Compact", "Open"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if selected.Peek() != "b" || !v.Peek() || !open.Peek() {
		t.Fatal("control state")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("modal still open")
	}
	checkCleanSignals(t, tt)
}

package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Option struct{ ID, Label string }

func Segmented(p Palette, selected string, options []Option, change func(string)) {
	ui.Row().Style(s.Gap(4)).Children(func() {
		for _, o := range options {
			NavItem(p, o.Label, o.ID == selected).Key(o.ID).OnClick(func() { change(o.ID) })
		}
	})
}

func Switch(label string, v *ui.Signal[bool]) ui.Element { return ui.Switch(v, label) }

func NavItem(p Palette, label string, active bool) ui.Element {
	if active {
		return PrimaryButton(p, label)
	}
	return GhostButton(p, label)
}

func SettingRow(p Palette, label string, body func()) {
	ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Width(s.Fill)).Children(func() { ui.Text(label).Style(s.TextColor(p.Text), s.Grow(1)); body() })
}

func StatusPill(p Palette, label string) {
	ui.Text(label).Style(s.Padding(4, 8), s.Background(p.Muted), s.TextColor(p.Text), s.Radius(16))
}

func Badge(p Palette, label string) {
	ui.Text(label).Style(s.FontSize(12), s.Padding(4), s.Background(p.Accent), s.TextColor(p.OnAccent), s.Radius(4))
}

func Keycap(p Palette, label string) {
	ui.Text(label).Style(s.FontSize(12), s.Padding(4), s.TextColor(p.Secondary), s.BorderColor(p.Border), s.BorderWidth(1), s.Radius(4))
}

func SearchInput(label string, v *ui.Signal[string]) ui.Element {
	return ui.SearchField(v).Placeholder(label).Label(label)
}

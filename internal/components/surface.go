package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Card(p Palette, body func()) {
	ui.Column().Style(s.Background(p.Surface), s.Padding(16), s.Radius(RadiusSurface), s.Gap(12)).Children(body)
}

func Inset(p Palette, body func()) {
	ui.Column().Style(s.Background(p.Muted), s.Padding(8), s.Radius(RadiusControl)).Children(body)
}

func Divider(p Palette) { ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(p.Border)) }

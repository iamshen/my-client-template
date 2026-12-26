package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Modal(p Palette, open *ui.Signal[bool], title string, body func()) {
	ui.DialogBase(open, func(bg, panel ui.Element) {
		bg.Style(s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGBA(0, 0, 0, .3)), ModalBackdropTransition)
		panel.Style(s.Width(400), s.MaxWidth(s.Percent(92)), s.Background(p.Background), s.Radius(RadiusSurface), s.Padding(24), s.Gap(16), ModalPanelTransition).Children(func() { ui.Text(title).Style(s.FontSize(18), s.TextColor(p.Text)); body() })
	})
}

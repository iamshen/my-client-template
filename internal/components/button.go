package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func button(label string, bg, fg, hover s.Color, icon *ui.SVG) ui.Element {
	b := ui.ButtonBase().Label(label).Style(s.Align(s.Center), s.Justify(s.Center), s.Background(bg), s.TextColor(fg), s.Padding(8, 12), s.Radius(RadiusControl), s.Hover(s.Background(hover)), PressScale(.98), HoverTransition)
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(16))
		} else {
			ui.Text(label).Style(s.FontSize(14), s.FontWeight(WeightMedium), s.SingleLine(true))
		}
	})
	return b
}

func PrimaryButton(p Palette, label string) ui.Element {
	return button(label, p.Accent, p.OnAccent, p.Accent.Alpha(.86), nil)
}

func SecondaryButton(p Palette, label string) ui.Element {
	return button(label, p.Muted, p.Text, p.Hover, nil)
}

func GhostButton(p Palette, label string) ui.Element {
	return button(label, p.Background.Alpha(0), p.Text, p.Hover, nil)
}

func IconButton(p Palette, label string, icon *ui.SVG) ui.Element {
	return button(label, p.Background.Alpha(0), p.Text, p.Hover, icon).Style(s.Padding(8))
}

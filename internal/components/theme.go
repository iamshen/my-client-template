package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	RadiusControl          = 8
	RadiusSurface          = 12
	WeightRegular s.Weight = s.Light
	WeightMedium  s.Weight = s.Regular
	Tracking               = -0.15
	UIFont                 = "system-ui, sans-serif"
	MonoFont               = "monospace"
	BaseFontSize           = 14
)

type Palette struct {
	Dark                                                                         bool
	Background, Surface, Muted, Hover, Border, Text, Secondary, Accent, OnAccent s.Color
}

func NewPalette(dark bool) Palette {
	tone := func(light, night float32) s.Color {
		if dark {
			light = night
		}
		return s.Oklch(light/100, 0, 0)
	}
	return Palette{Dark: dark, Background: tone(100, 19), Surface: tone(98, 23), Muted: tone(95, 28), Hover: tone(91, 34), Border: tone(86, 39), Text: tone(18, 96), Secondary: tone(47, 74), Accent: tone(24, 92), OnAccent: tone(100, 19)}
}

func AdaptivePalette() Palette {
	l, d := NewPalette(false), NewPalette(true)
	return Palette{Background: s.LightDark(l.Background, d.Background), Surface: s.LightDark(l.Surface, d.Surface), Muted: s.LightDark(l.Muted, d.Muted), Hover: s.LightDark(l.Hover, d.Hover), Border: s.LightDark(l.Border, d.Border), Text: s.LightDark(l.Text, d.Text), Secondary: s.LightDark(l.Secondary, d.Secondary), Accent: s.LightDark(l.Accent, d.Accent), OnAccent: s.LightDark(l.OnAccent, d.OnAccent)}
}

func UITheme(p Palette) *ui.Theme {
	t := ui.LightTheme()
	if p.Dark {
		t = ui.DarkTheme()
	}
	t.Background = p.Background
	t.Surface = p.Surface
	t.SurfaceHover = p.Hover
	t.SurfacePressed = p.Muted
	t.Text = p.Text
	t.TextMuted = p.Secondary
	t.Border = p.Border
	t.Accent = p.Accent
	t.AccentText = p.OnAccent
	t.Focus = p.Secondary
	t.Font = UIFont
	t.FontSize = BaseFontSize
	t.Radius = RadiusControl
	return t
}

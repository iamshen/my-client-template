package ui

import (
	c "example.com/myclient/internal/components"
	"example.com/myclient/internal/config"
	"example.com/myclient/internal/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type App struct {
	prefs             *ui.Signal[config.Preferences]
	settings, compact *ui.Signal[bool]
	OnChange          func(config.Preferences)
}

func New(p config.Preferences) *App {
	p.Language = i18n.Normalize(p.Language)
	return &App{prefs: ui.NewSignal(p), settings: ui.NewSignal(false), compact: ui.NewSignal(p.Compact)}
}

func (a *App) Toggle() { p := a.prefs.Peek(); p.SidebarHidden = !p.SidebarHidden; a.prefs.Set(p) }

func (a *App) Settings() { a.settings.Set(true) }

func (a *App) Back() { a.settings.Set(false) }

func (a *App) Language(tag string) {
	p := a.prefs.Peek()
	p.Language = i18n.Normalize(tag)
	a.prefs.Set(p)
}

func (a *App) preferences() config.Preferences {
	p := a.prefs.Get()
	p.Compact = a.compact.Get()
	return p
}

func (a *App) View() {
	ui.Shortcut(ui.Cmd, ui.KeyB, a.Toggle)
	ui.Shortcut(ui.Cmd, ui.KeyComma, a.Settings)
	ui.Shortcut(0, ui.KeyEscape, a.Back)
	if a.OnChange != nil {
		ui.Watch(a.preferences, func(p, old config.Preferences) { a.OnChange(p) })
	}
	ui.Dynamic(func() {
		p := a.preferences()
		settings := a.settings.Get()
		pal := c.NewPalette(p.Theme == "dark")
		if p.Theme == "system" {
			ui.Current().SetThemes(c.UITheme(c.NewPalette(false)), c.UITheme(c.NewPalette(true)))
			pal = c.AdaptivePalette()
		} else {
			ui.Current().SetTheme(c.UITheme(pal))
		}
		tr := func(k string) string { return i18n.T(p.Language, k) }
		gap := float32(16)
		if p.Compact {
			gap = 8
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(pal.Background), s.TextColor(pal.Text), s.FontSize(14), s.FontWeight(c.WeightRegular)).Children(func() {
			if !p.SidebarHidden {
				ui.Column().Key("sidebar").Style(s.Width(184), s.Height(s.Fill), s.Padding(gap), s.Gap(gap), s.Background(pal.Surface)).Children(func() {
					c.NavItem(pal, tr("home"), !settings).Key("home").OnClick(a.Back)
					c.NavItem(pal, tr("settings"), settings).Key("settings").OnClick(a.Settings)
				})
			}
			ui.Column().Key("content").Style(s.Grow(1), s.MinWidth(0), s.Padding(gap), s.Gap(gap)).Children(func() {
				ui.Row().Style(s.Gap(8)).Children(func() {
					c.GhostButton(pal, tr("sidebar")).Key("toggle").OnClick(a.Toggle)
					if settings {
						c.GhostButton(pal, tr("back")).OnClick(a.Back)
					} else if p.SidebarHidden {
						c.GhostButton(pal, tr("settings")).OnClick(a.Settings)
					}
				})
				ui.Column().Style(s.Padding(gap), s.Gap(gap), s.Width(s.Fill), s.MaxWidth(600)).Children(func() {
					title := tr("settings")
					if !settings {
						title = i18n.Tf(p.Language, "welcome", map[string]any{"name": "MyClient"})
					}
					ui.Text(title).Style(s.FontSize(24), s.FontWeight(c.WeightMedium))
					if !settings {
						return
					}
					c.SettingRow(pal, tr("theme"), func() {
						options := []c.Option{
							{ID: "system", Label: tr("system")},
							{ID: "light", Label: tr("light")},
							{ID: "dark", Label: tr("dark")},
						}
						c.Segmented(pal, p.Theme, options, func(v string) {
							next := a.prefs.Peek()
							next.Theme = v
							a.prefs.Set(next)
						})
					})
					c.SettingRow(pal, tr("language"), func() {
						var options []c.Option
						for _, tag := range i18n.AllLocales() {
							options = append(options, c.Option{ID: tag, Label: i18n.ShortLabel(tag)})
						}
						c.Segmented(pal, p.Language, options, a.Language)
					})
					c.Switch(tr("compact"), a.compact)
				})
			})
		})
	})
}

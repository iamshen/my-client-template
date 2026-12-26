package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"example.com/myclient/internal/config"
	"example.com/myclient/internal/i18n"
	"github.com/egoist/mygo/ui"
)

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

func export(t *testing.T, tt *ui.Tester, name string) {
	dir := os.Getenv("MYCLIENT_SCREENSHOT_DIR")
	if dir == "" {
		return
	}
	root, e := filepath.Abs("../..")
	if e != nil {
		t.Fatal(e)
	}
	dir, e = filepath.Abs(dir)
	if e != nil {
		t.Fatal(e)
	}
	if rel, e := filepath.Rel(root, dir); e == nil && filepath.IsLocal(rel) {
		t.Fatal("screenshots must be outside repository")
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	f, e := os.Create(filepath.Join(dir, name+".png"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if e = png.Encode(f, tt.Image()); e != nil {
		t.Fatal(e)
	}
}

func TestWorkspace(t *testing.T) {
	for _, theme := range []string{"light", "dark", "system"} {
		for _, lang := range i18n.AllLocales() {
			t.Run(theme+"-"+lang, func(t *testing.T) {
				p := config.Preferences{Theme: theme, Language: lang, Version: 1}
				a := New(p)
				a.OnChange = func(next config.Preferences) { p = next }
				tt := ui.NewTester(a.View, 960, 640)
				bg := tt.Image().RGBAAt(900, 600)
				if bg.A != 255 || (theme == "dark" && bg.R > 40) || (theme == "light" && bg.R < 240) {
					t.Fatalf("unexpected %s canvas: %v", theme, bg)
				}
				click := func(label string) {
					t.Helper()
					if e := tt.Click(label); e != nil {
						t.Fatal(e)
					}
				}
				if _, ok := tt.Find(i18n.Tf(lang, "welcome", map[string]any{"name": "MyClient"})); !ok {
					t.Fatal("missing welcome")
				}
				export(t, tt, theme+"-"+lang+"-home")
				tt.Key(ui.Cmd, ui.KeyB)
				if !p.SidebarHidden {
					t.Fatal("sidebar")
				}
				tt.Key(ui.Cmd, ui.KeyB)
				tt.Key(ui.Cmd, ui.KeyComma)
				if !a.settings.Peek() {
					t.Fatal("settings")
				}
				export(t, tt, theme+"-"+lang+"-settings")
				click(i18n.T(lang, "compact"))
				if !p.Compact {
					t.Fatal("density")
				}
				click(i18n.T(lang, "dark"))
				if p.Theme != "dark" {
					t.Fatal("theme")
				}
				next := i18n.NextLocale(lang)
				click(i18n.ShortLabel(next))
				if p.Language != next {
					t.Fatal("language")
				}
				tt.Key(0, ui.KeyEscape)
				if a.settings.Peek() {
					t.Fatal("escape")
				}
				click(i18n.T(next, "settings"))
				if !a.settings.Peek() {
					t.Fatal("navigation")
				}
				checkCleanSignals(t, tt)
			})
		}
	}
}

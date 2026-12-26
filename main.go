package main

import (
	"fmt"
	"log"
	"os"

	"example.com/myclient/internal/config"
	"example.com/myclient/internal/i18n"
	workspace "example.com/myclient/internal/ui"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var version = "dev"

func menu(a *workspace.App, w *mygo.Window, lang string) *mygo.Menu {
	item := func(label, key string, fn func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Accelerator: key, Click: func(*mygo.MenuItem, *mygo.Window) { w.Update(fn) }}
	}
	var languages []*mygo.MenuItem
	for _, tag := range i18n.AllLocales() {
		languages = append(languages, item(i18n.ShortLabel(tag), "", func() { a.Language(tag) }))
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: i18n.T(lang, "home"), Submenu: []*mygo.MenuItem{item(i18n.T(lang, "sidebar"), "CmdOrCtrl+B", a.Toggle), item(i18n.T(lang, "settings"), "CmdOrCtrl+,", a.Settings)}},
		{Label: i18n.T(lang, "language"), Submenu: languages}, {Role: mygo.RoleEditMenu}, {Role: mygo.RoleWindowMenu}})
}

func run() error {
	path, err := config.DefaultPath()
	if err != nil {
		return err
	}
	p, err := config.Load(path)
	if err != nil {
		return err
	}
	app := workspace.New(p)
	pending := make(chan config.Preferences, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for v := range pending {
			if err := config.Save(path, v); err != nil {
				log.Print(err)
			}
		}
	}()
	mygo.App.WhenReady(func() {
		var win *mygo.Window
		lang := i18n.Normalize(p.Language)
		app.OnChange = func(v config.Preferences) {
			if v.Language != lang {
				lang = v.Language
				mygo.App.SetMenu(menu(app, win, lang))
			}
			select {
			case <-pending:
			default:
			}
			pending <- v
		}
		win = mygo.NewWindow(mygo.WindowOptions{Title: "MyClient", Width: 1040, Height: 720, MinWidth: 720, MinHeight: 440, Content: ui.View(app.View)})
		mygo.App.SetMenu(menu(app, win, lang))
		win.OnClosed(func() { mygo.App.Quit() })
	})
	err = mygo.App.Run()
	close(pending)
	<-done
	return err
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println(version)
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

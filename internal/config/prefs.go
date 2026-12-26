package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const Version = 1

type Preferences struct {
	Version                int
	Theme, Language        string
	Compact, SidebarHidden bool
}

func DefaultPath() (string, error) {
	if p := os.Getenv("MYCLIENT_PREFS_PATH"); p != "" {
		return p, nil
	}
	d, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(d, "myclient", "preferences.json"), nil
}

func migrate(p Preferences) (Preferences, error) {
	if p.Version == 0 {
		p.Version = 1
		if p.Theme == "" {
			p.Theme = "system"
		}
		if p.Language == "" {
			p.Language = "en"
		}
	}
	if p.Version != Version {
		return p, fmt.Errorf("unsupported preferences version %d", p.Version)
	}
	switch p.Theme {
	case "system", "light", "dark":
	default:
		return p, errors.New("invalid theme")
	}
	return p, nil
}

func Load(path string) (Preferences, error) {
	var p Preferences
	data, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		return migrate(p)
	}
	if e != nil {
		return p, e
	}
	if e = json.Unmarshal(data, &p); e != nil {
		return p, e
	}
	return migrate(p)
}

func Save(path string, p Preferences) error {
	p, e := migrate(p)
	if e != nil {
		return e
	}
	data, e := json.MarshalIndent(p, "", "  ")
	if e != nil {
		return e
	}
	return writeFileAtomic(path, data)
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".prefs-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(data); e == nil {
		e = f.Sync()
	}
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}

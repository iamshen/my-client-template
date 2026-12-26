package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPreferences(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "prefs.json")
	t.Setenv("MYCLIENT_PREFS_PATH", path)
	if got, e := DefaultPath(); got != path || e != nil {
		t.Fatal(got, e)
	}
	p, e := Load(path)
	if e != nil || p.Version != Version || p.Theme != "system" {
		t.Fatal(p, e)
	}
	for _, v := range []bool{true, false} {
		p.Compact = v
		if e = Save(path, p); e != nil {
			t.Fatal(e)
		}
		if got, e := Load(path); e != nil || got != p {
			t.Fatal(got, e)
		}
	}
	for _, s := range []string{"{", "{\"Version\":99}"} {
		if e = os.WriteFile(path, []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = Load(path); e == nil {
			t.Fatal("invalid preferences accepted")
		}
	}
}

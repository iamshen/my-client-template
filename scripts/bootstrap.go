//go:build ignore

// Run via bootstrap.sh or bootstrap.ps1 from a fresh copy.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type identity struct{ Name, Slug, Module, Bundle, Prefix string }

type edit struct {
	src, dst string
	data     []byte
	mode     fs.FileMode
}

func main() {
	var id identity
	flag.StringVar(&id.Name, "name", "", "display name")
	flag.StringVar(&id.Slug, "slug", "", "binary name")
	flag.StringVar(&id.Module, "module", "", "Go module")
	flag.StringVar(&id.Bundle, "bundle", "", "application ID")
	flag.StringVar(&id.Prefix, "prefix", "", "environment prefix including trailing underscore")
	dry := flag.Bool("dry-run", false, "show changes only")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatal("unexpected arguments")
	}
	if err := apply(id, *dry); err != nil {
		log.Fatal(err)
	}
}

func apply(id identity, dry bool) error {
	for _, pair := range [][2]string{
		{id.Name, `^[\pL\pN][\pL\pN .-]{0,63}$`}, {id.Slug, `^[a-z][a-z0-9]*(-[a-z0-9]+)*$`},
		{id.Module, `^[a-z0-9]+([.-][a-z0-9]+)+(/[A-Za-z0-9][A-Za-z0-9_-]*)+$`},
		{id.Bundle, `^[a-z][a-z0-9]*(\.[a-z][a-z0-9]*)+$`}, {id.Prefix, `^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*_$`}} {
		if !regexp.MustCompile(pair[1]).MatchString(pair[0]) {
			return fmt.Errorf("invalid value %q for %s", pair[0], pair[1])
		}
	}
	for _, part := range strings.Split(id.Bundle, ".") {
		if slices.Contains(strings.Fields("as break class continue do else false for fun if in interface is null object package return super this throw true try typealias typeof val var when while"), part) {
			return fmt.Errorf("reserved package name %q", part)
		}
	}
	const marker = ".bootstrap.json"
	data, _ := json.Marshal(id)
	if b, e := os.ReadFile(marker); e == nil {
		if string(b) == string(data) {
			fmt.Println("Already configured")
			return nil
		}
		return fmt.Errorf("already configured with different values")
	} else if !os.IsNotExist(e) {
		return e
	}
	mod, e := os.ReadFile("go.mod")
	if e != nil || !strings.HasPrefix(string(mod), "module example.com/myclient\n") {
		return fmt.Errorf("expected fresh template")
	}
	pkg := strings.ReplaceAll(id.Bundle, ".", "/")
	replace := strings.NewReplacer("example.com/myclient", id.Module, "com.example.myclient", id.Bundle, "com/example/myclient", pkg, "MYCLIENT_", id.Prefix, "MyClientApp", "MyClientApp", "MyClientTests", "MyClientTests", "MyClient", id.Name, "myclient", id.Slug)
	var edits []edit
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		path = filepath.ToSlash(path)
		if d.IsDir() {
			if path != "." && (!strings.Contains(path, "/") && !slices.Contains([]string{"cmd", "internal", "docs", "mobile", ".github"}, path) || slices.Contains([]string{"build", ".gradle", ".idea", "DerivedData"}, d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !(path == "go.mod" || path == "LICENSE" || path == ".gitignore" || slices.Contains([]string{".go", ".swift", ".md", ".kt", ".kts", ".xml", ".yml"}, filepath.Ext(path))) {
			return nil
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		dst := strings.Replace(path, "cmd/myclient-serve/", "cmd/"+id.Slug+"-serve/", 1)
		dst = strings.Replace(dst, "/java/com/example/myclient/", "/java/"+pkg+"/", 1)
		next := replace.Replace(string(b))
		if next == string(b) && path == dst {
			return nil
		}
		if dst != path {
			if _, e := os.Lstat(dst); !os.IsNotExist(e) {
				return fmt.Errorf("destination exists: %s", dst)
			}
			for dir := filepath.Dir(dst); dir != "."; dir = filepath.Dir(dir) {
				if info, e := os.Lstat(dir); e == nil && !info.IsDir() {
					return fmt.Errorf("unsafe destination %s", dir)
				}
			}
		}
		body := []byte(next)
		if filepath.Ext(path) == ".go" {
			body, e = format.Source(body)
			if e != nil {
				return fmt.Errorf("%s: %w", path, e)
			}
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		edits = append(edits, edit{path, dst, body, info.Mode()})
		return nil
	})
	if err != nil {
		return err
	}
	for _, v := range edits {
		fmt.Printf("%s -> %s\n", v.src, v.dst)
		if dry {
			continue
		}
		dir := filepath.Dir(v.dst)
		if e := os.MkdirAll(dir, 0755); e != nil {
			return e
		}
		if e := write(v, dir); e != nil {
			return e
		}
		if v.src != v.dst {
			if e := os.Remove(v.src); e != nil {
				return e
			}
		}
	}
	if dry {
		return nil
	}
	return os.WriteFile(marker, data, 0644)
}

func write(v edit, dir string) error {
	f, e := os.CreateTemp(dir, ".rename-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(v.data); e == nil {
		e = f.Chmod(v.mode)
	}
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), v.dst)
}

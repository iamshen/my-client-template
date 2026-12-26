package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestImports(t *testing.T) {
	const root = "example.com/myclient/internal/"
	const gpu = "github.com/egoist/mygo/ui"
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, e := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if e != nil {
			return e
		}
		file := strings.TrimPrefix(filepath.ToSlash(path), "../")
		banned := []string{"C"}
		switch {
		case strings.HasPrefix(file, "internal/components/"):
			banned = append(banned, root+"ui", root+"core")
		case strings.HasPrefix(file, "internal/core/"), strings.HasPrefix(file, "cmd/myclient-serve/"):
			banned = append(banned, root+"ui", root+"components", gpu)
		}
		for _, imp := range f.Imports {
			v, e := strconv.Unquote(imp.Path.Value)
			if e != nil {
				return e
			}
			for _, b := range banned {
				if v == b || strings.HasPrefix(v, b+"/") {
					t.Errorf("%s imports %s", file, v)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

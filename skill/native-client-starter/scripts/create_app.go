//go:build ignore

// Scaffold a new native client project from the template repository.
// Invoked via create-app.ps1 or create-app.sh.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
)

type options struct {
	Template string
	Dest     string
	Name     string
	Slug     string
	Module   string
	Bundle   string
	Prefix   string
	DryRun   bool
	Verify   bool
	GitInit  bool
}

var reservedKotlin = map[string]bool{
	"as": true, "break": true, "class": true, "continue": true, "do": true,
	"else": true, "false": true, "for": true, "fun": true, "if": true,
	"in": true, "interface": true, "is": true, "null": true, "object": true,
	"package": true, "return": true, "super": true, "this": true, "throw": true,
	"true": true, "try": true, "typealias": true, "typeof": true, "val": true,
	"var": true, "when": true, "while": true,
}

func main() {
	var opt options
	flag.StringVar(&opt.Template, "template", "", "path to template repository (auto-detected if omitted)")
	flag.StringVar(&opt.Dest, "dest", "", "target directory for the new project (required)")
	flag.StringVar(&opt.Name, "name", "", "application display name (required)")
	flag.StringVar(&opt.Slug, "slug", "", "lowercase binary/directory slug (auto-derived if omitted)")
	flag.StringVar(&opt.Module, "module", "", "Go module path (defaults to example.com/<slug>)")
	flag.StringVar(&opt.Bundle, "bundle", "", "mobile bundle / package ID (defaults to com.example.<slug>)")
	flag.StringVar(&opt.Prefix, "prefix", "", "env var prefix ending with _ (auto-derived if omitted)")
	flag.BoolVar(&opt.DryRun, "dry-run", false, "preview resolved configuration without writing files")
	flag.BoolVar(&opt.Verify, "verify", false, "run offline gofmt, go vet, go build, and go test after creation")
	flag.BoolVar(&opt.GitInit, "git-init", false, "initialize a fresh git repository in dest")
	flag.Parse()

	if flag.NArg() != 0 {
		log.Fatalf("unexpected positional arguments: %v", flag.Args())
	}
	if err := run(opt); err != nil {
		log.Fatal(err)
	}
}

func run(opt options) error {
	if strings.TrimSpace(opt.Dest) == "" {
		return errors.New("--dest is required")
	}
	if strings.TrimSpace(opt.Name) == "" {
		return errors.New("--name is required")
	}

	tmplRoot, err := resolveTemplateRoot(opt.Template)
	if err != nil {
		return err
	}
	destAbs, err := filepath.Abs(opt.Dest)
	if err != nil {
		return fmt.Errorf("resolve dest: %w", err)
	}
	if isSameOrInside(tmplRoot, destAbs) {
		return fmt.Errorf("destination %q must be outside the template repository %q", destAbs, tmplRoot)
	}

	if err := fillDefaults(&opt); err != nil {
		return err
	}

	fmt.Printf("Template : %s\n", tmplRoot)
	fmt.Printf("Dest     : %s\n", destAbs)
	fmt.Printf("Name     : %s\n", opt.Name)
	fmt.Printf("Slug     : %s\n", opt.Slug)
	fmt.Printf("Module   : %s\n", opt.Module)
	fmt.Printf("Bundle   : %s\n", opt.Bundle)
	fmt.Printf("Prefix   : %s\n", opt.Prefix)

	if err := checkDestReady(destAbs); err != nil {
		return err
	}

	if opt.DryRun {
		fmt.Println("Dry-run  : OK (no files created)")
		return nil
	}

	if err := copyTemplate(tmplRoot, destAbs); err != nil {
		return fmt.Errorf("copy template: %w", err)
	}

	bootstrapArgs := []string{
		"run", "./scripts/bootstrap.go",
		"--name", opt.Name,
		"--slug", opt.Slug,
		"--module", opt.Module,
		"--bundle", opt.Bundle,
		"--prefix", opt.Prefix,
	}
	if err := runGo(destAbs, bootstrapArgs...); err != nil {
		return fmt.Errorf("bootstrap rename failed: %w", err)
	}

	if opt.GitInit {
		cmd := exec.Command("git", "init")
		cmd.Dir = destAbs
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("git init failed: %w", err)
		}
	}

	if opt.Verify {
		fmt.Println("Verifying new project offline (CGO_ENABLED=0, GOPROXY=off)...")
		out, err := execGoOutput(destAbs, "gofmt", "-l", ".")
		if err != nil {
			return fmt.Errorf("gofmt check failed: %w", err)
		}
		if strings.TrimSpace(out) != "" {
			return fmt.Errorf("unformatted Go files:\n%s", out)
		}
		for _, args := range [][]string{
			{"vet", "./..."},
			{"build", "./..."},
			{"test", "-count=1", "./..."},
		} {
			if err := runGo(destAbs, args...); err != nil {
				return fmt.Errorf("go %s failed: %w", strings.Join(args, " "), err)
			}
		}
	}

	fmt.Printf("\nReady: %s\n", destAbs)
	fmt.Println("Next: read AGENTS.md and DESIGN.md inside the new project before writing feature code.")
	return nil
}

func resolveTemplateRoot(explicit string) (string, error) {
	candidates := []string{}
	if strings.TrimSpace(explicit) != "" {
		candidates = append(candidates, explicit)
	}
	if envDir := strings.TrimSpace(os.Getenv("MYCLIENT_TEMPLATE_DIR")); envDir != "" {
		candidates = append(candidates, envDir)
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		resolved := resolveRealPath(file)
		// skill/native-client-starter/scripts/create_app.go -> repo root (3 levels up from scripts/)
		candidates = append(candidates, filepath.Clean(filepath.Join(filepath.Dir(resolved), "..", "..", "..")))
	}

	for _, c := range candidates {
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if isTemplateRoot(abs) {
			return abs, nil
		}
	}
	return "", errors.New("could not locate template repository root (set --template or MYCLIENT_TEMPLATE_DIR)")
}

// resolveRealPath resolves symlinks and Windows NTFS directory junctions on
// any ancestor directory of p, stripping any extended-length `\\?\` prefix.
func resolveRealPath(p string) string {
	cur := filepath.Clean(filepath.FromSlash(p))
	if eval, err := filepath.EvalSymlinks(cur); err == nil {
		cur = eval
	}
	// Walk ancestors to catch Windows NTFS directory junctions that older Go
	// EvalSymlinks implementations may leave unresolved.
	var tail []string
	dir := cur
	for {
		if target, err := os.Readlink(dir); err == nil && target != "" {
			target = strings.TrimPrefix(target, `\\?\`)
			if !filepath.IsAbs(target) {
				target = filepath.Join(filepath.Dir(dir), target)
			}
			parts := append([]string{target}, tail...)
			return filepath.Clean(filepath.Join(parts...))
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		tail = append([]string{filepath.Base(dir)}, tail...)
		dir = parent
	}
	return strings.TrimPrefix(cur, `\\?\`)
}

func isTemplateRoot(dir string) bool {
	mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil || !strings.HasPrefix(string(mod), "module example.com/myclient") {
		return false
	}
	if _, err := os.Stat(filepath.Join(dir, "scripts", "bootstrap.go")); err != nil {
		return false
	}
	return true
}

func fillDefaults(opt *options) error {
	if opt.Slug == "" {
		opt.Slug = deriveSlug(opt.Name)
		if opt.Slug == "" {
			return fmt.Errorf("cannot auto-derive ASCII --slug from %q; please pass --slug explicitly", opt.Name)
		}
	}
	if opt.Module == "" {
		opt.Module = "example.com/" + opt.Slug
	}
	if opt.Bundle == "" {
		seg := strings.ReplaceAll(opt.Slug, "-", "")
		if reservedKotlin[seg] {
			seg += "app"
		}
		opt.Bundle = "com.example." + seg
	}
	if opt.Prefix == "" {
		opt.Prefix = strings.ToUpper(strings.ReplaceAll(opt.Slug, "-", "_")) + "_"
	}
	return nil
}

func deriveSlug(name string) string {
	var parts []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			parts = append(parts, cur.String())
			cur.Reset()
		}
	}
	runes := []rune(name)
	for i, r := range runes {
		if r <= unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			if i > 0 && unicode.IsUpper(r) && unicode.IsLower(runes[i-1]) {
				flush()
			}
			cur.WriteRune(unicode.ToLower(r))
		} else {
			flush()
		}
	}
	flush()
	slug := strings.Join(parts, "-")
	if slug == "" || (slug[0] < 'a' || slug[0] > 'z') {
		return ""
	}
	return slug
}

func isSameOrInside(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, "..") && rel != "..")
}

func checkDestReady(dest string) error {
	info, err := os.Stat(dest)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("destination %q exists and is not a directory", dest)
	}
	entries, err := os.ReadDir(dest)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("destination %q already exists and is not empty", dest)
	}
	return nil
}

func copyTemplate(srcRoot, dstRoot string) error {
	excludedDirs := map[string]bool{
		".git":        true,
		"skill":       true,
		"dist":        true,
		"build":       true,
		".gradle":     true,
		"DerivedData": true,
	}
	excludedFiles := map[string]bool{
		".bootstrap.json":           true,
		"scripts/install-skill.ps1": true,
		"scripts/install-skill.sh":  true,
		"scripts/install_skill.go":  true,
	}

	return filepath.WalkDir(srcRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcRoot, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return os.MkdirAll(dstRoot, 0o755)
		}
		slashRel := filepath.ToSlash(rel)
		if d.IsDir() {
			if excludedDirs[d.Name()] {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dstRoot, rel), 0o755)
		}
		if excludedFiles[slashRel] {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return copyFile(path, filepath.Join(dstRoot, rel), info.Mode())
	})
}

func copyFile(src, dst string, mode fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func runGo(dir string, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOPROXY=off")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func execGoOutput(dir, bin string, args ...string) (string, error) {
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOPROXY=off")
	b, err := cmd.CombinedOutput()
	return string(b), err
}

package updater

import (
	"cmp"
	"fmt"
	"regexp"
	"strings"
)

var pattern = regexp.MustCompile(`^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)

func numeric(s string) bool { return strings.Trim(s, "0123456789") == "" }

func parse(s string) []string {
	v := pattern.FindStringSubmatch(s)
	if v == nil {
		return nil
	}
	for _, id := range strings.Split(v[4], ".") {
		if len(id) > 1 && id[0] == '0' && numeric(id) {
			return nil
		}
	}
	return v
}

// CompareVersions accepts optional v. Invalid versions sort below releases.
func CompareVersions(a, b string) int {
	x, y := parse(a), parse(b)
	if x == nil || y == nil {
		return cmp.Compare(len(x), len(y))
	}
	for i := 1; i <= 3; i++ {
		if n := compareID(x[i], y[i]); n != 0 {
			return n
		}
	}
	if x[4] == "" || y[4] == "" {
		return cmp.Compare(len(y[4]), len(x[4]))
	}
	l, r := strings.Split(x[4], "."), strings.Split(y[4], ".")
	for i := 0; i < min(len(l), len(r)); i++ {
		if n := compareID(l[i], r[i]); n != 0 {
			return n
		}
	}
	return cmp.Compare(len(l), len(r))
}

func compareID(a, b string) int {
	if numeric(a) != numeric(b) {
		if numeric(a) {
			return -1
		}
		return 1
	}
	if numeric(a) && len(a) != len(b) {
		return cmp.Compare(len(a), len(b))
	}
	return strings.Compare(a, b)
}

// AssetName is shared by the desktop and daemon release contract.
func AssetName(tag, os, arch string, daemon bool) string {
	name := "myclient"
	if daemon {
		name += "-serve"
	}
	ext := ""
	if os == "windows" {
		ext = ".exe"
	}
	return fmt.Sprintf("%s_%s_%s_%s%s", name, tag, os, arch, ext)
}

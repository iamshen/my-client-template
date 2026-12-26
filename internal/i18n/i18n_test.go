package i18n

import (
	"encoding/json"
	"regexp"
	"slices"
	"testing"
)

func TestCatalogKeyAndPlaceholderParity(t *testing.T) {
	re := regexp.MustCompile(`\{[\w.]+\}`)
	var base map[string]string
	for _, tag := range AllLocales() {
		var m map[string]string
		b, e := files.ReadFile("locales/" + tag + ".json")
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, &m); e != nil {
			t.Fatal(e)
		}
		if base == nil {
			base = m
		}
		if len(base) != len(m) {
			t.Fatal(tag)
		}
		for k, v := range base {
			a, b := re.FindAllString(v, -1), re.FindAllString(m[k], -1)
			slices.Sort(a)
			slices.Sort(b)
			if m[k] == "" || !slices.Equal(a, b) {
				t.Error(tag, k)
			}
		}
	}
}

func TestNormalizeAndFormat(t *testing.T) {
	if Normalize("ZH_cn") != "zh-Hans" || Normalize("fr") != "en" || Tf("zh", "welcome", map[string]any{"name": "X"}) != "欢迎使用 X" || NextLocale("zh") != "en" {
		t.Fatal("locale mismatch")
	}
}

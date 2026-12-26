package i18n

import (
	"embed"
	"io/fs"
	"strings"

	cldr "github.com/egoist/mygo/i18n"
	_ "github.com/egoist/mygo/locales/zh-Hans"
)

//go:embed locales/*.json
var files embed.FS
var catalog *cldr.Catalog

func init() {
	dir, e := fs.Sub(files, "locales")
	if e != nil {
		panic(e)
	}
	catalog, e = cldr.NewCatalog(dir, "en")
	if e != nil {
		panic(e)
	}
	cldr.Register(catalog)
}

func AllLocales() []string { return []string{"en", "zh-Hans"} }

func Normalize(lang string) string {
	if strings.EqualFold(strings.Split(strings.ReplaceAll(strings.TrimSpace(lang), "_", "-"), "-")[0], "zh") {
		return "zh-Hans"
	}
	return "en"
}

func NextLocale(lang string) string {
	if Normalize(lang) == "en" {
		return "zh-Hans"
	}
	return "en"
}

func ShortLabel(lang string) string {
	if Normalize(lang) == "en" {
		return "EN"
	}
	return "中文"
}

func T(lang, key string) string { return Tf(lang, key, nil) }

func Tf(lang, key string, args map[string]any) string {
	return catalog.Format(Normalize(lang), key, args)
}

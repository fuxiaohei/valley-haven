package main

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/l10n"
)

var valleyLocales = []string{"en", "zh-Hans"}

func loadValleyCatalog() *l10n.Catalog {
	catalog := l10n.NewCatalog("en")
	for _, locale := range valleyLocales {
		data, err := valleyStrings.ReadFile("strings/" + locale + ".yaml")
		if err != nil {
			panic(fmt.Sprintf("valley strings %s: %v", locale, err))
		}
		if err := catalog.LoadYAML(data); err != nil {
			panic(fmt.Sprintf("valley strings %s: %v", locale, err))
		}
	}
	return catalog
}

func valleyLocale(device string) string {
	want, _, _ := strings.Cut(l10n.NormalizeLocale(device), "-")
	for _, locale := range valleyLocales {
		primary, _, _ := strings.Cut(locale, "-")
		if primary == want {
			return locale
		}
	}
	return valleyLocales[0]
}

// Package i18n
package i18n

import (
	"net/http"
	"slices"
)

type Locale map[string]string

type Localizer struct {
	locales map[string]Locale
}

type Lang struct {
	Tag     string
	Variant string
	Weight  string
}

func NewLocalizer(locales map[string]Locale) (*Localizer, error) {
	if len(locales) < 1 {
		return nil, ErrEmptyLocales
	}

	return &Localizer{locales}, nil
}

func (l *Localizer) Localize(locale, key string) string {
	// Match
	if loc, ok := l.locales[locale]; ok {
		if val, ok := loc[key]; ok {
			return val
		}
	}

	// Use the first configured locale as fallback.
	for _, loc := range l.locales {
		if val, ok := loc[key]; ok {
			return val
		}

		break
	}

	// Use key as fallback
	return key
}

func (l *Localizer) RequestLocalizerFunc(r *http.Request) func(string) string {
	reqLangs := ParseRequestLanguages(r)
	best := l.pickPreferredLanguage(reqLangs)

	return func(key string) string {
		return l.Localize(best, key)
	}
}

func (l *Localizer) pickPreferredLanguage(langs []Lang) string {
	supported := make([]string, 0, len(l.locales))
	for locale := range l.locales {
		supported = append(supported, locale)
	}

	for _, l := range langs {
		full := l.Tag
		if l.Variant != "" {
			full = full + "-" + l.Variant
		}

		// exact match: "es-419"
		if slices.Contains(supported, full) {
			return full
		}

		// tag-only match: "es"
		if slices.Contains(supported, l.Tag) {
			return l.Tag
		}
	}

	for locale := range l.locales {
		return locale
	}

	return ""
}

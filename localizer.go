// Package i18n provides a small localizer with HTTP request language selection.
package i18n

import (
	"bytes"
	"net/http"
	"slices"
	"text/template"
)

// Locale maps translation keys to localized values.
type Locale map[string]string

// Localizer resolves translation keys against a set of locales.
type Localizer struct {
	locales map[string]Locale
}

// Lang represents a parsed language tag from an Accept-Language-style value.
type Lang struct {
	Tag     string
	Variant string
	Weight  string
}

// NewLocalizer creates a Localizer from the given locales.
func NewLocalizer(locales map[string]Locale) (*Localizer, error) {
	if len(locales) < 1 {
		return nil, ErrEmptyLocales
	}

	return &Localizer{locales}, nil
}

// Localize returns the localized value for key in locale.
//
// When data is provided, only the first value is used as the input for a Go
// text template contained in the localized string. If the locale or key is not
// found, Localize falls back to the first configured locale and finally to key.
func (l *Localizer) Localize(locale, key string, data ...any) string {
	val := l.lookup(locale, key)
	if len(data) == 0 || data[0] == nil {
		return val
	}

	tpl, err := template.New(key).Parse(val)
	if err != nil {
		return val
	}

	var out bytes.Buffer
	if err := tpl.Execute(&out, data[0]); err != nil {
		return val
	}

	return out.String()
}

func (l *Localizer) lookup(locale, key string) string {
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

// LocalizerFunc returns a function bound to a specific locale.
func (l *Localizer) LocalizerFunc(locale string) func(string, ...any) string {
	return func(key string, data ...any) string {
		return l.Localize(locale, key, data...)
	}
}

// PickLanguageFromRequest returns the best supported locale for r.
//
// By default it reads the Accept-Language header and lets a lang cookie
// override it. A custom selector can replace that selection logic.
func (l *Localizer) PickLanguageFromRequest(r *http.Request, selector ...RequestLanguageSelector) string {
	reqLangs := parseRequestLanguages(r, selector...)
	return l.pickPreferredLanguage(reqLangs)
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

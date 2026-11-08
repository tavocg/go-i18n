// Package i18n provides a small localizer with HTTP request language selection.
package i18n

import (
	"bytes"
	"net/http"
	"slices"
	"strings"
)

// Locale maps translation keys to localized values.
type Locale map[string]string

// Localizer resolves translation keys against a set of locales.
type Localizer struct {
	locales   map[string]map[string]translation
	supported []string
}

// Lang represents a parsed language tag from an Accept-Language-style value.
type Lang struct {
	Tag     string
	Variant string
	Weight  string
}

// NewLocalizer copies the locales and compiles their templates for reuse.
func NewLocalizer(locales map[string]Locale) (*Localizer, error) {
	if len(locales) < 1 {
		return nil, ErrEmptyLocales
	}

	l := &Localizer{locales: make(map[string]map[string]translation, len(locales))}
	for name, locale := range locales {
		entries := make(map[string]translation, len(locale))
		for key, value := range locale {
			entries[key] = compileTranslation(key, value)
		}
		l.locales[name] = entries
		l.supported = append(l.supported, name)
	}
	slices.Sort(l.supported)
	return l, nil
}

// Localize returns the localized value for key in locale.
//
// When data is provided, only the first value is used as the input for a Go
// text template contained in the localized string. If the locale or key is not
// found, Localize searches locales in lexical order and finally returns key
// literally. Only configured translation values are parsed as templates.
func (l *Localizer) Localize(locale, key string, data ...any) string {
	entry := l.lookup(locale, key)
	if entry.template == nil || len(data) == 0 || data[0] == nil {
		return entry.value
	}

	var out bytes.Buffer
	if err := entry.template.Execute(&out, data[0]); err != nil {
		return entry.value
	}

	return out.String()
}

func (l *Localizer) lookup(locale, key string) translation {
	// Match
	if entry, ok := l.locales[locale][key]; ok {
		return entry
	}

	// Map iteration has no stable order.
	for _, name := range l.supported {
		if val, ok := l.locales[name][key]; ok {
			return val
		}
	}

	// Use key as fallback
	return translation{value: key}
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

// An empty result means all supported locales were explicitly excluded.
func (l *Localizer) pickPreferredLanguage(langs []Lang) string {
	// Evaluate exclusions once per supported locale, not once per preference.
	// Repeated ranges must not cause quadratic work on untrusted headers.
	allowed := make([]string, 0, len(l.supported))
	for _, name := range l.supported {
		if languageAllowed(name, langs) {
			allowed = append(allowed, name)
		}
	}
	if len(allowed) == 0 {
		return ""
	}
	for _, lang := range langs {
		if languageWeight(lang) == 0 {
			continue
		}
		full := languageRange(lang)
		// Prefer an exact match before a base language or regional variant.
		for _, candidate := range []string{full, lang.Tag} {
			for _, name := range allowed {
				if strings.EqualFold(candidate, name) {
					return name
				}
			}
		}
		for _, name := range allowed {
			if matchesLanguage(full, name) {
				return name
			}
		}
	}
	return allowed[0]
}

func languageRange(lang Lang) string {
	if lang.Variant != "" {
		return lang.Tag + "-" + lang.Variant
	}
	return lang.Tag
}

func matchesLanguage(pattern, name string) bool {
	pattern, name = strings.ToLower(pattern), strings.ToLower(name)
	return pattern == "*" || name == pattern || strings.HasPrefix(name, pattern+"-")
}

// A more specific preference overrides a broader exclusion (and vice versa).
func languageAllowed(name string, langs []Lang) bool {
	specificity, allowed := -1, true
	for _, lang := range langs {
		pattern := languageRange(lang)
		if matchesLanguage(pattern, name) && len(pattern) > specificity {
			specificity, allowed = len(pattern), languageWeight(lang) > 0
		}
	}
	return allowed
}

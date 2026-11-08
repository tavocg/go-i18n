package i18n

import (
	"strings"
	"text/template"
)

type translation struct {
	value    string
	template *template.Template
}

func compileTranslation(key, value string) translation {
	entry := translation{value: value}
	if strings.Contains(value, "{{") {
		if parsed, err := template.New(key).Parse(value); err == nil {
			entry.template = parsed
		}
	}
	return entry
}

type errStr string

func (e errStr) Error() string {
	return string(e)
}

const (
	// ErrEmptyLocales is returned when a Localizer is created without locales.
	ErrEmptyLocales = errStr("empty locales")
)

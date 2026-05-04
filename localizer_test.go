package i18n

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

var locales = map[string]Locale{
	"en": {"hello": "Hello {{.Name}}"},
	"es": {"hello": "Hola {{.Name}}"},
}

var data = struct{ Name string }{Name: "Ada"}

func TestLocalizeTemplate(t *testing.T) {
	l, err := NewLocalizer(locales)
	if err != nil {
		t.Fatalf("NewLocalizer() error = %v", err)
	}

	got := l.Localize("en", "hello", data)

	if got != "Hello Ada" {
		t.Fatalf("Localize() = %q", got)
	}
}

func TestLocalizerFuncWithRequestLanguage(t *testing.T) {
	l, err := NewLocalizer(locales)
	if err != nil {
		t.Fatalf("NewLocalizer() error = %v", err)
	}

	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Accept-Language", "es,en;q=0.8")

	lang := l.PickLanguageFromRequest(r)
	L := l.LocalizerFunc(lang)

	data := struct{ Name string }{Name: "Ada"}

	got := L("hello", data)

	if got != "Hola Ada" {
		t.Fatalf("LocalizerFunc() = %q", got)
	}
}

func TestPickLanguageFromRequestWithHeaderOption(t *testing.T) {
	l, err := NewLocalizer(locales)
	if err != nil {
		t.Fatalf("NewLocalizer() error = %v", err)
	}

	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-Lang", "es,en;q=0.8")

	lang := l.PickLanguageFromRequest(r, WithHeaderKey("X-Lang"))
	if lang != "es" {
		t.Fatalf("PickLanguageFromRequest() = %q", lang)
	}
}

func TestPickLanguageFromRequestWithSelector(t *testing.T) {
	l, err := NewLocalizer(locales)
	if err != nil {
		t.Fatalf("NewLocalizer() error = %v", err)
	}

	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-Lang", "es,en;q=0.8")

	lang := l.PickLanguageFromRequest(r, WithLanguageSelector(func(r *http.Request) string {
		return r.Header.Get("X-Lang")
	}))
	if lang != "es" {
		t.Fatalf("PickLanguageFromRequest() = %q", lang)
	}
}

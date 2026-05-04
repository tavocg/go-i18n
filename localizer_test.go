package i18n

import (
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

func TestRequestLocalizerFunc(t *testing.T) {
	l, err := NewLocalizer(locales)
	if err != nil {
		t.Fatalf("NewLocalizer() error = %v", err)
	}

	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Accept-Language", "es,en;q=0.8")

	L := l.RequestLocalizerFunc(r)

	data := struct{ Name string }{Name: "Ada"}

	got := L("hello", data)

	if got != "Hola Ada" {
		t.Fatalf("RequestLocalizerFunc() = %q", got)
	}
}

func TestParseRequestLanguagesWithHeaderOption(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-Lang", "es,en;q=0.8")

	langs := ParseRequestLanguages(r, WithHeaderKey("X-Lang"))
	if len(langs) == 0 {
		t.Fatal("ParseRequestLanguages() returned no languages")
	}
	if langs[0].Tag != "es" {
		t.Fatalf("ParseRequestLanguages() first tag = %q", langs[0].Tag)
	}
}

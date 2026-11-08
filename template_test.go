package i18n

import (
	"fmt"
	"sync"
	"testing"
)

func TestLocalizeUnknownKeyIsLiteral(t *testing.T) {
	l, err := NewLocalizer(locales)
	if err != nil {
		t.Fatal(err)
	}
	const key = "unknown {{.Name}}"
	if got := l.Localize("en", key, data); got != key {
		t.Fatalf("unknown key was executed as a template: %q", got)
	}
}

func TestLocalizeTemplateFallbacks(t *testing.T) {
	l, err := NewLocalizer(map[string]Locale{
		"es": {"greeting": "Hola {{.Name}}"},
		"en": {
			"greeting": "Hello {{.Name}}",
			"invalid":  "Hello {{",
			"missing":  "Hello {{.Missing}}",
			"empty":    "",
			"plain":    "plain text",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ locale, key, want string }{
		{"en", "greeting", "Hello Ada"},
		{"es", "greeting", "Hola Ada"},
		{"fr", "greeting", "Hello Ada"},
		{"es", "plain", "plain text"},
		{"en", "invalid", "Hello {{"},
		{"en", "missing", "Hello {{.Missing}}"},
		{"en", "empty", ""},
		{"en", "unknown", "unknown"},
	} {
		t.Run(tt.locale+"/"+tt.key, func(t *testing.T) {
			if got := l.Localize(tt.locale, tt.key, data); got != tt.want {
				t.Fatalf("Localize() = %q, want %q", got, tt.want)
			}
		})
	}
	if got := l.Localize("en", "greeting"); got != "Hello {{.Name}}" {
		t.Fatalf("without data = %q, want the raw value", got)
	}
	if got := l.Localize("en", "greeting", nil, data); got != "Hello {{.Name}}" {
		t.Fatalf("nil first data = %q, want the raw value", got)
	}
	if got := l.Localize("en", "greeting", data, struct{ Name string }{"ignored"}); got != "Hello Ada" {
		t.Fatalf("multiple data values = %q, want only the first value used", got)
	}
}

func TestLocalizerOwnsTranslationSnapshot(t *testing.T) {
	input := map[string]Locale{"en": {"greeting": "Hello {{.Name}}", "plain": "original"}}
	l, err := NewLocalizer(input)
	if err != nil {
		t.Fatal(err)
	}
	input["en"]["greeting"] = "Changed {{.Name}}"
	input["en"]["plain"] = "changed"
	delete(input, "en")
	if got := l.Localize("en", "greeting", data); got != "Hello Ada" {
		t.Fatalf("caller mutation changed the template: %q", got)
	}
	if got := l.Localize("en", "plain", data); got != "original" {
		t.Fatalf("caller mutation changed the plain text: %q", got)
	}
}

func TestLocalizeConcurrentTemplates(t *testing.T) {
	l, err := NewLocalizer(locales)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := fmt.Sprintf("user-%d", i)
			for j := 0; j < 100; j++ {
				if got := l.Localize("en", "hello", struct{ Name string }{name}); got != "Hello "+name {
					t.Errorf("concurrent render = %q, want %q", got, "Hello "+name)
					return
				}
			}
		}(i)
	}
	wg.Wait()
}

var benchmarkTranslation string

func BenchmarkLocalizeTemplate(b *testing.B) {
	l, err := NewLocalizer(locales)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkTranslation = l.Localize("en", "hello", data)
	}
}

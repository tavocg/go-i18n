package i18n

import (
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestPickLanguageFromRequestPreferences(t *testing.T) {
	l, err := NewLocalizer(map[string]Locale{
		"en": {}, "en-US": {}, "es": {}, "es-419": {},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ name, preferences, want string }{
		{"default", "", "en"},
		{"weights", "en;q=0.2,es;q=0.9", "es"},
		{"stable ties", "es;q=0.5,en;q=0.5", "es"},
		{"exact variant", "es-419,es;q=0.8", "es-419"},
		{"base language", "es-MX", "es"},
		{"case insensitive", "EN-us", "en-US"},
		{"wildcard", "*", "en"},
		{"specific inclusion", "*;q=0,es;q=0.1", "es"},
		{"regional inclusion", "es;q=0,es-419;q=1", "es-419"},
		{"regional exclusion", "en;q=1,en-US;q=0", "en"},
		{"all excluded", "en;q=0,es;q=0", ""},
		{"wildcard exclusion", "*;q=0", ""},
		{"unmatched fallback", "fr", "en"},
		{"invalid weight", "es;q=2,en;q=0.8", "en"},
		{"repeated excluded wildcards", strings.Repeat("*,", 3000) + "en;q=0,es;q=0", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("Accept-Language", test.preferences)
			if got := l.PickLanguageFromRequest(r); got != test.want {
				t.Fatalf("language = %q, want %q", got, test.want)
			}
		})
	}
}

func BenchmarkPickLanguageFromRequestExclusions(b *testing.B) {
	l, err := NewLocalizer(locales)
	if err != nil {
		b.Fatal(err)
	}
	for _, count := range []int{250, 1000, 3000} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("Accept-Language", strings.Repeat("*,", count)+"en;q=0,es;q=0")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if got := l.PickLanguageFromRequest(r); got != "" {
					b.Fatalf("language = %q, want no acceptable language", got)
				}
			}
		})
	}
}

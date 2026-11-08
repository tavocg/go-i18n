# go-i18n

Go stdlib-only string localization.

## Features

- Translate keys from an in-memory locale map
- Render localized strings using precompiled `text/template` templates
- Pick the best supported language from `Accept-Language`
- Let a `lang` cookie override the request header
- Support custom request language selectors

## Installation

```bash
go get github.com/tavocg/go-i18n
```

## Quick Start

```go
package main

import (
	"fmt"

	i18n "github.com/tavocg/go-i18n"
)

func main() {
	locales := map[string]i18n.Locale{
		"en": {
			"hello": "Hello {{.Name}}",
		},
		"es": {
			"hello": "Hola {{.Name}}",
		},
	}

	l, err := i18n.NewLocalizer(locales)
	if err != nil {
		panic(err)
	}

	msg := l.Localize("es", "hello", struct{ Name string }{Name: "Ada"})
	fmt.Println(msg)
}
```

Output:

```text
Hola Ada
```

## HTTP Language Selection

Use `PickLanguageFromRequest` to resolve the best supported locale for a request:

```go
package main

import (
	"fmt"
	"net/http/httptest"

	i18n "github.com/tavocg/go-i18n"
)

func main() {
	locales := map[string]i18n.Locale{
		"en": {"hello": "Hello {{.Name}}"},
		"es": {"hello": "Hola {{.Name}}"},
	}

	l, _ := i18n.NewLocalizer(locales)

	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Accept-Language", "es,en;q=0.8")

	lang := l.PickLanguageFromRequest(r)
	L := l.LocalizerFunc(lang)

	fmt.Println(L("hello", struct{ Name string }{Name: "Ada"}))
}
```

By default:

- `Accept-Language` is used to determine the preferred language
- A `lang` cookie overrides the header when present
- Exact matches such as `es-419` are preferred over tag-only matches such as `es`
- Language matching is case-insensitive; numeric weights are sorted while preserving input order for ties
- Invalid preferences are ignored; `q=0` excludes matching locales unless a more specific positive preference overrides it
- With no matching preference, the first non-excluded locale in lexical order is used
- If all supported locales are excluded, selection returns an empty string; the caller decides how to respond

Exclusions are evaluated once per supported locale, keeping repeated preferences
from causing quadratic work during language selection.

You can also provide a custom selector:

```go
lang := l.PickLanguageFromRequest(r, func(r *http.Request) string {
	return r.Header.Get("X-Lang")
})
```

## Fallback Behavior

`Localize(locale, key, data...)` behaves as follows:

- If `locale` and `key` exist, it returns the localized value
- If template parsing or execution fails, it returns the raw localized value
- If the requested locale or key is missing, it searches configured locales in lexical order
- Locale maps are copied at construction; later caller mutations do not affect the localizer
- If no translation is found, it returns `key`

Configured templates are compiled once during `NewLocalizer` and can be
executed concurrently; each call uses its own output buffer. Plain values skip
template processing. Parse failures retain the raw value, and execution failures
return that value as before. Missing keys are always literal, even when they
contain template actions; only configured translation values are executable.

## API Overview

```go
type Locale map[string]string

func NewLocalizer(locales map[string]Locale) (*Localizer, error)
func (l *Localizer) Localize(locale, key string, data ...any) string
func (l *Localizer) LocalizerFunc(locale string) func(string, ...any) string
func (l *Localizer) PickLanguageFromRequest(r *http.Request, selector ...RequestLanguageSelector) string
```

## Testing

```bash
env GOCACHE=/tmp/go-build-cache go test ./...
```

Run the race detector and the benchmark for repeated, excluded preferences:

```bash
go test -race ./...
go test -run '^$' -bench '^BenchmarkPickLanguageFromRequestExclusions$' -benchmem
go test -run '^$' -bench '^BenchmarkLocalizeTemplate$' -benchmem
```

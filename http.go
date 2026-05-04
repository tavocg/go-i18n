package i18n

import (
	"net/http"
	"sort"
	"strings"
)

const (
	langHeaderKey = "Accept-Language"
	langCookieKey = "lang"
)

type RequestLanguageOptions struct {
	HeaderKey string
	CookieKey string
	Selector  RequestLanguageSelector
}

type RequestLanguageSelector func(*http.Request) string

type RequestLanguageOption func(*RequestLanguageOptions)

func WithHeaderKey(key string) RequestLanguageOption {
	return func(opts *RequestLanguageOptions) {
		opts.HeaderKey = key
	}
}

func WithCookieKey(key string) RequestLanguageOption {
	return func(opts *RequestLanguageOptions) {
		opts.CookieKey = key
	}
}

func WithLanguageSelector(selector RequestLanguageSelector) RequestLanguageOption {
	return func(opts *RequestLanguageOptions) {
		opts.Selector = selector
	}
}

func parseRequestLanguages(r *http.Request, options ...RequestLanguageOption) []Lang {
	opts := RequestLanguageOptions{}
	for _, option := range options {
		if option != nil {
			option(&opts)
		}
	}

	selector := opts.Selector
	if selector == nil {
		selector = defaultRequestLanguageSelector(opts)
	}

	s := selector(r)
	s = strings.ReplaceAll(s, " ", "")

	return parseLangs(s)
}

func defaultRequestLanguageSelector(opts RequestLanguageOptions) RequestLanguageSelector {
	headerKey := opts.HeaderKey
	if headerKey == "" {
		headerKey = langHeaderKey
	}

	cookieKey := opts.CookieKey
	if cookieKey == "" {
		cookieKey = langCookieKey
	}

	return func(r *http.Request) string {
		s := r.Header.Get(headerKey)
		if c, err := r.Cookie(cookieKey); err == nil {
			s = c.Value
		}

		return s
	}
}

func sortLangs(langs []Lang) {
	sort.SliceStable(langs, func(i, j int) bool {
		a, b := langs[i], langs[j]

		if a.Weight != b.Weight {
			return a.Weight > b.Weight
		}

		if a.Tag != b.Tag {
			return a.Tag < b.Tag
		}

		return a.Variant < b.Variant
	})
}

func parseLang(s string) Lang {
	base, qpart, hasQ := strings.Cut(s, ";")

	if base == "" {
		return Lang{}
	}

	tag, variant, _ := strings.Cut(base, "-")

	weight := "1.0"

	if hasQ {
		if _, val, ok := strings.Cut(qpart, "q="); ok {
			weight = strings.TrimSpace(val)
		}
	}

	return Lang{
		Tag:     tag,
		Variant: variant,
		Weight:  weight,
	}
}

func parseLangs(s string) []Lang {
	langs := make([]Lang, 0, strings.Count(s, ",")+1)

	for langStr := range strings.SplitSeq(s, ",") {
		if l := parseLang(langStr); l.Tag != "" {
			langs = append(langs, l)
		}
	}

	sortLangs(langs)

	return langs
}

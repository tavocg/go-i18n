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

func ParseRequestLanguages(r *http.Request) []Lang {
	// TODO: Allow parsinng options like:
	// ParseAcceptLanguageHeader(r *http.Request, ... opts) or something,
	// in order to set custom cookie language key or Accept-Language header.

	s := r.Header.Get(langHeaderKey)
	if c, err := r.Cookie(langCookieKey); err == nil {
		s = c.Value
	}

	s = strings.ReplaceAll(s, " ", "")

	return parseLangs(s)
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

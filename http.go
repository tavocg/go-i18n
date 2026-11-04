package i18n

import (
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// RequestLanguageSelector extracts the raw language preference string from a request.
type RequestLanguageSelector func(*http.Request) string

func parseRequestLanguages(r *http.Request, selector ...RequestLanguageSelector) []Lang {
	sel := defaultRequestLanguageSelector()
	if len(selector) > 0 && selector[0] != nil {
		sel = selector[0]
	}

	s := sel(r)
	s = strings.ReplaceAll(s, " ", "")

	return parseLangs(s)
}

func defaultRequestLanguageSelector() RequestLanguageSelector {
	return func(r *http.Request) string {
		s := r.Header.Get("Accept-Language")
		if c, err := r.Cookie("lang"); err == nil {
			s = c.Value
		}

		return s
	}
}

func sortLangs(langs []Lang) {
	sort.SliceStable(langs, func(i, j int) bool {
		return languageWeight(langs[i]) > languageWeight(langs[j])
	})
}

func languageWeight(lang Lang) float64 {
	weight, _ := strconv.ParseFloat(lang.Weight, 64)
	return weight
}

var qualityPattern = regexp.MustCompile(`^(0(?:\.[0-9]{0,3})?|1(?:\.0{0,3})?)$`)
var languagePattern = regexp.MustCompile(`^(\*|[a-z]{1,8}(?:-[a-z0-9]{1,8})*)$`)

func parseLang(s string) Lang {
	base, qpart, hasQ := strings.Cut(strings.ToLower(strings.TrimSpace(s)), ";")
	base = strings.TrimSpace(base)
	if !languagePattern.MatchString(base) {
		return Lang{}
	}
	weight := "1"
	if hasQ {
		var ok bool
		weight, ok = strings.CutPrefix(strings.TrimSpace(qpart), "q=")
		if !ok || !qualityPattern.MatchString(weight) {
			return Lang{}
		}
	}
	tag, variant, _ := strings.Cut(base, "-")
	return Lang{Tag: tag, Variant: variant, Weight: weight}
}

func parseLangs(s string) []Lang {
	langs := make([]Lang, 0, strings.Count(s, ",")+1)

	for _, langStr := range strings.Split(s, ",") {
		if l := parseLang(langStr); l.Tag != "" {
			langs = append(langs, l)
		}
	}

	sortLangs(langs)

	return langs
}

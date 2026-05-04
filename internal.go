package i18n

type errStr string

func (e errStr) Error() string {
	return string(e)
}

const (
	// ErrEmptyLocales is returned when a Localizer is created without locales.
	ErrEmptyLocales = errStr("empty locales")
)

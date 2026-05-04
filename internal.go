package i18n

type errStr string

func (e errStr) Error() string {
	return string(e)
}

const (
	ErrEmptyLocales = errStr("empty locales")
)

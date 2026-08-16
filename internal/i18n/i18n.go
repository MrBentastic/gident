// Package i18n provides minimal message translation for gident's CLI/TUI output.
package i18n

import "fmt"

type Lang string

const (
	EN Lang = "en"
	FR Lang = "fr"
)

func ParseLang(s string) (Lang, error) {
	switch Lang(s) {
	case EN, FR:
		return Lang(s), nil
	default:
		return "", fmt.Errorf("unsupported language %q (use en or fr)", s)
	}
}

func (l Lang) Other() Lang {
	if l == EN {
		return FR
	}
	return EN
}

var current = EN

func SetLang(l Lang) { current = l }
func Current() Lang  { return current }

type Key string

// T renders the message for key in the current language, falling back to English
// if the key is missing for that language, and to the key itself if missing entirely.
func T(key Key, args ...any) string {
	tmpl, ok := catalog[current][key]
	if !ok {
		if tmpl, ok = catalog[EN][key]; !ok {
			return string(key)
		}
	}
	if len(args) == 0 {
		return tmpl
	}
	return fmt.Sprintf(tmpl, args...)
}

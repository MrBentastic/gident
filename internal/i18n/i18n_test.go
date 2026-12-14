package i18n

import (
	"regexp"
	"slices"
	"testing"
)

var verb = regexp.MustCompile(`%[a-z]`)

func TestCatalogsMatch(t *testing.T) {
	for key, en := range catalog[EN] {
		fr, ok := catalog[FR][key]
		if !ok {
			t.Errorf("%s: missing in French", key)
			continue
		}
		if !slices.Equal(verb.FindAllString(en, -1), verb.FindAllString(fr, -1)) {
			t.Errorf("%s: placeholders differ", key)
		}
	}
	for key := range catalog[FR] {
		if _, ok := catalog[EN][key]; !ok {
			t.Errorf("%s: missing in English", key)
		}
	}
}

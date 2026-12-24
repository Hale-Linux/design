package widget

import (
	"slices"
	"strings"
	"testing"
)

func TestWishes(t *testing.T) {
	for in, want := range map[string][]string{
		`[]`:                            nil,
		`["weather","media","weather"]`: {"media", "weather"},
		`["host:api.example.org"]`:      {"host:api.example.org"},
	} {
		a, err := Words([]byte(`{"allows": ` + in + `}`))
		if err != nil || !slices.Equal(a.Allows, want) {
			t.Errorf("%s: %v %v", in, a.Allows, err)
		}
	}
	for in, says := range map[string]string{
		`["host:api.example.org","calendar"]`: "stands alone",
		`["host:a.example.org","host:b.org"]`: "one address only",
		`["file:notes.txt"]`:                  "cannot read files",
		`["camera"]`:                          "there is no",
		`["host:API.example.org"]`:            "small letters",
		`["host:192.168.1.1"]`:                "no number",
		`["host:example.org:80"]`:             "port",
		`["host:example.org/x"]`:              "path",
		`["host:*.example.org"]`:              "wildcard",
		`["host:router.lan"]`:                 "at home",
		`["host:localhost"]`:                  "full name",
		`["host:"]`:                           "full name",
		`"calendar"`:                          "nothing else",
	} {
		if _, err := Words([]byte(`{"allows": ` + in + `}`)); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: %v", in, err)
		}
	}
}

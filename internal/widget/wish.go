package widget

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Private is what a widget can only show when the person has allowed it. haled asks them and keeps the answer, and the
// program that shows widgets holds it. The rules here are those of haled (core, CONTRACTS.md, section 8).
var Private = []string{"calendar", "media", "tasks", "weather"}

const hostWish = "host:"

var (
	// The last part begins with a letter, so no number is a name.
	hostName = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]([a-z0-9-]{0,61}[a-z0-9])$`)
	// atHome are names that lead to this computer or into the network at home.
	atHome = []string{".local", ".localhost", ".localdomain", ".lan", ".home", ".internal", ".intranet", ".corp", ".private", ".arpa", ".test", ".invalid", ".onion"}
)

func isHost(s string) bool {
	return len(s) <= 253 && hostName.MatchString(s) && !slices.ContainsFunc(atHome, func(end string) bool { return strings.HasSuffix(s, end) })
}

// wishes checks allows of widget.json, and sorts it.
func wishes(asked []string) ([]string, error) {
	all := slices.Compact(slices.Sorted(slices.Values(asked)))
	hosts := 0
	for _, w := range all {
		host, net := strings.CutPrefix(w, hostWish)
		switch {
		case net && !isHost(host):
			return nil, fmt.Errorf("allows in widget.json: %s has to be one full name in small letters, such as host:api.example.org: no number, port, path or wildcard, and nothing in the network at home", short(w))
		case net:
			hosts++
		case strings.HasPrefix(w, "file:"):
			return nil, errors.New("allows in widget.json: a widget cannot read files of the person. Put what it shows into its source")
		case !slices.Contains(Private, w):
			return nil, fmt.Errorf("allows in widget.json: there is no %s; possible are %s, or one host:NAME", short(w), strings.Join(Private, ", "))
		}
	}
	if hosts > 1 {
		return nil, errors.New("allows in widget.json: a widget can connect to one address only")
	}
	if hosts == 1 && len(all) > 1 {
		return nil, errors.New("allows in widget.json: a widget that connects to the internet cannot see what is private, so a host stands alone")
	}
	return all, nil
}

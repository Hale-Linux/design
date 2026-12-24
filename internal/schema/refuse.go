package schema

import (
	"slices"
	"strings"
)

// Words with which somebody would try to take a part away, and parts that stay. A design has no field for it; these
// only make the answer say more than "unknown field".
var (
	away = []string{"hide", "hidden", "visible", "visibility", "show", "enabled", "disabled", "remove", "removed", "autohide", "none", "off", "display"}
	kept = []struct {
		words []string
		text  string
	}{
		{[]string{"tray", "network", "wifi", "sound", "volume", "battery", "notification", "notifications", "bell"},
			"network, sound, battery and notifications stay in sight, so that nobody misses that they are offline or nearly out of power. Possible instead: a lower strip (strip.height from 32), a fainter one (strip.opacity), quieter colours, the strip at another edge (strip.position), or one that comes when it is needed (strip.hiding auto)"},
		{[]string{"stream", "flow", "undo", "history"},
			"the stream stays, because there everything that was done can be taken back. Possible instead: another key (keys.stream), a lower or fainter strip"},
		{[]string{"assistant", "memo", "panel", "sidepanel", "chat"},
			"the way to the assistant stays: its key and the panel at the side. Possible instead: another key (keys.panel)"},
		{[]string{"ring", "field", "launcher", "search", "menu"},
			"the ring and the field stay, because everything can be reached from there. Possible instead: another colour of the ring (colors.night.ring, colors.day.ring), a lower or compact strip, another key (keys.field)"},
		{[]string{"state", "status", "word"},
			"the word that says what the assistant is doing stays, so that nobody is surprised by it. Possible instead: quieter colours. The ring in the sky can be calmed with wallpaper.halo false"},
		{[]string{"settings", "reset", "default"},
			"the way to the settings and back to the default stays, so that nobody gets stuck. It is a page in Hale Merkezi and has no key"},
		{[]string{"strip", "bar", "taskbar", "dock"},
			"the strip stays, because the ring, the assistant, the network and the battery stand on it. Possible instead: strip.hiding auto or dodge, strip.height from 32, strip.opacity, strip.length, strip.margin, strip.position"},
	}
	never = []string{"lock", "lockscreen", "login", "greeter", "approval", "permission", "polkit"}
)

// unknown explains why a path is no field. With group, a path above fields is one: null takes all of them back.
func unknown(p string, group bool) string {
	if _, ok := find(p); ok {
		return ""
	}
	if group && !strings.HasPrefix(p, "widgets."+anyWidget) {
		for k := range fields {
			if strings.HasPrefix(k, general(p)+".") {
				return ""
			}
		}
	}
	if name, _, ok := Widget(p); !ok && strings.HasPrefix(p, "widgets.") {
		return "“" + cut(name) + "” cannot be the name of a widget: small letters a to z, digits and -, a letter first, at most 32"
	}
	words := strings.FieldsFunc(strings.ToLower(p), func(r rune) bool { return r == '.' || r == '_' || r == '-' || r == ':' || r == ' ' })
	for _, w := range words {
		if slices.Contains(never, w) {
			return "the login, the lock screen and the question for a permission look the same for everybody, so that nobody can imitate them. A design cannot change them"
		}
	}
	last := words
	if len(words) > 1 {
		last = words[len(words)-1:]
	}
	if len(words) > 0 && (slices.Contains(away, last[0]) || len(words) == 1 || isPart(last[0])) {
		// The most particular part is named last: strip.battery.visible is about the battery.
		for i := len(words) - 1; i >= 0; i-- {
			for _, k := range kept {
				if slices.Contains(k.words, words[i]) {
					return "there is no such field, and this part cannot be taken away: " + k.text
				}
			}
		}
	}
	if near := nearest(general(p)); near != "" {
		return "there is no such field. Did you mean " + near + "? `schema` shows all of them"
	}
	return "there is no such field; `schema` shows all of them"
}

func isPart(w string) bool {
	return slices.ContainsFunc(kept, func(k struct {
		words []string
		text  string
	}) bool {
		return slices.Contains(k.words, w)
	})
}

// nearest finds a field with the same last word, or one that is hardly spelled differently.
func nearest(p string) string {
	best, least := "", 4
	for k := range fields {
		d := distance(strings.ToLower(p), k)
		if p[strings.LastIndex(p, ".")+1:] == k[strings.LastIndex(k, ".")+1:] {
			d = min(d, 3)
		}
		if d < least || d == least && best != "" && k < best {
			best, least = k, d
		}
	}
	return best
}

func distance(a, b string) int {
	if len(a) > 60 {
		return 99
	}
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range len(a) {
		before := row[0]
		row[0] = i + 1
		for j := range len(b) {
			cost := before
			if a[i] != b[j] {
				cost++
			}
			before = row[j+1]
			row[j+1] = min(cost, row[j]+1, row[j+1]+1)
		}
	}
	return row[len(b)]
}

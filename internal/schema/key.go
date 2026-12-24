package schema

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Key is a key with the keys that are held, as Qt counts them.
type Key struct {
	Held int
	Code int
	name string
	raw  bool
}

// Modifiers of Qt, in the order in which Qt writes them.
var held = []struct {
	name string
	bit  int
}{{"Meta", 0x10000000}, {"Ctrl", 0x04000000}, {"Alt", 0x08000000}, {"Shift", 0x02000000}}

// other spellings that people and other desktops use
var also = map[string]string{
	"super": "Meta", "win": "Meta", "windows": "Meta", "cmd": "Meta", "mod4": "Meta", "$mod": "Meta", "control": "Ctrl", "strg": "Ctrl",
	"enter": "Return", "escape": "Esc", "delete": "Del", "insert": "Ins", "pageup": "PgUp", "pagedown": "PgDown", "printscreen": "Print",
	"spacebar": "Space", "boşluk": "Space", "plus": "+", "minus": "-", "comma": ",", "period": ".", "prtsc": "Print",
}

var special = map[string]int{
	"Esc": 0x01000000, "Tab": 0x01000001, "Backspace": 0x01000003, "Return": 0x01000004, "Ins": 0x01000006, "Del": 0x01000007,
	"Pause": 0x01000008, "Print": 0x01000009, "Home": 0x01000010, "End": 0x01000011, "Left": 0x01000012, "Up": 0x01000013,
	"Right": 0x01000014, "Down": 0x01000015, "PgUp": 0x01000016, "PgDown": 0x01000017, "Space": 0x20,
}

// ParseKey reads "Meta+Shift+B". It accepts what people call the keys and writes them the way of Qt.
func ParseKey(s string) (Key, error) {
	var k Key
	bad := func(why string) (Key, error) {
		return Key{}, fmt.Errorf("%q is not a key that can be used: %s. Examples: \"Meta+B\", \"Meta+Shift+Return\", \"Alt+F4\"", cut(s), why)
	}
	if n, ok := strings.CutPrefix(s, "#"); ok {
		if v, err := strconv.ParseInt(n, 10, 32); err == nil && v != 0 {
			return Key{Held: int(v) & 0x1E000000, Code: int(v) &^ 0x1E000000, name: s, raw: true}, nil
		}
	}
	if len(s) > 60 {
		return bad("it is too long")
	}
	parts := strings.Split(strings.ReplaceAll(s, " ", ""), "+")
	if n := len(parts); n > 1 && parts[n-1] == "" { // "Meta++" is the plus
		parts = append(parts[:max(n-2, 0)], "+")
	}
	for i, p := range parts {
		if to, ok := also[strings.ToLower(p)]; ok {
			p = to
		}
		if at := slices.IndexFunc(held, func(h struct {
			name string
			bit  int
		}) bool {
			return strings.EqualFold(h.name, p)
		}); at >= 0 {
			if k.Held&held[at].bit != 0 {
				return bad(held[at].name + " is in it twice")
			}
			k.Held |= held[at].bit
			continue
		}
		if i != len(parts)-1 {
			return bad("only Meta, Ctrl, Alt and Shift can be held")
		}
		if k.name, k.Code = code(p); k.Code == 0 {
			return bad("the last part is not known")
		}
	}
	switch {
	case k.Code == 0 && k.Held != held[0].bit:
		return bad("only the Meta key works alone")
	case k.Code != 0 && k.Held&^held[3].bit == 0 && !strings.HasPrefix(k.name, "F") && k.name != "Print" && k.name != "Pause" || k.name == "F" && k.Held&^held[3].bit == 0:
		return bad("without Meta, Ctrl or Alt nobody could write this letter any more")
	case k.Held == held[1].bit && len(k.name) == 1:
		return bad("Ctrl with a letter belongs to the programs, like Ctrl+C for copying; add Meta or Alt")
	}
	return k, nil
}

func code(p string) (string, int) {
	if len(p) == 1 {
		c := strings.ToUpper(p)[0]
		if c > 0x20 && c < 0x7f {
			return string(c), int(c)
		}
		return "", 0
	}
	var n int
	if _, err := fmt.Sscanf(strings.ToUpper(p), "F%d", &n); err == nil && n >= 1 && n <= 24 && strings.EqualFold(p, fmt.Sprintf("F%d", n)) {
		return fmt.Sprintf("F%d", n), 0x01000030 + n - 1
	}
	for name, c := range special {
		if strings.EqualFold(name, p) {
			return name, c
		}
	}
	return "", 0
}

// Qt is the number with which Qt and KDE know the key.
func (k Key) Qt() int32 { return int32(k.Held | k.Code) }

func (k Key) String() string {
	if k.raw {
		return k.name
	}
	var out []string
	for _, h := range held {
		if k.Held&h.bit != 0 {
			out = append(out, h.name)
		}
	}
	if k.name != "" {
		out = append(out, k.name)
	}
	return strings.Join(out, "+")
}

// KeyName is the opposite of Qt. A key that a design cannot name is written as "#" and its number, which ParseKey reads
// too: the keys of others have to come back as they were.
func KeyName(n int32) string {
	k := Key{Held: int(n) & 0x1E000000, Code: int(n) &^ 0x1E000000}
	switch {
	case k.Code == 0:
		return k.String()
	case k.Code > 0x20 && k.Code < 0x7f:
		k.name = string(rune(k.Code))
	case k.Code >= 0x01000030 && k.Code < 0x01000030+24:
		k.name = fmt.Sprintf("F%d", k.Code-0x01000030+1)
	}
	for name, c := range special {
		if c == k.Code {
			k.name = name
		}
	}
	if back, err := ParseKey(k.String()); k.name == "" || err != nil || back.Qt() != n {
		return fmt.Sprintf("#%d", n)
	}
	return k.String()
}

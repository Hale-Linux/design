package schema

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Problem is one thing that is wrong, with a sentence that the assistant can act on.
type Problem struct {
	Field string `json:"field"`
	Text  string `json:"text"`
}

func (p Problem) Error() string { return p.Field + ": " + p.Text }

var (
	desktopFile = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.+-]{0,150}\.desktop$`)
	hexColour   = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
)

// Check looks at a part that is to be laid over a design. It returns the part in the form in which it is kept
// and everything that is wrong with it. null is allowed everywhere: it takes a field back.
func Check(part Flat) (Flat, []Problem) {
	good, bad := Flat{}, []Problem{}
	for p, v := range part {
		if v == nil {
			if text := unknown(p, true); text != "" {
				bad = append(bad, Problem{p, text})
			} else {
				good[p] = nil
			}
			continue
		}
		f, ok := find(p)
		if !ok {
			bad = append(bad, Problem{p, unknown(p, false)})
			continue
		}
		w, text := f.check(p, v)
		if text != "" {
			bad = append(bad, Problem{p, text})
			continue
		}
		if p != "version" {
			good[p] = w
		}
	}
	slices.SortFunc(bad, func(a, b Problem) int { return strings.Compare(a.Field, b.Field) })
	return good, bad
}

func (f Field) check(p string, v any) (any, string) {
	switch f.Kind {
	case yes:
		if b, ok := v.(bool); ok {
			return b, ""
		}
		return nil, "it has to be true or false"
	case number, whole:
		n, ok := v.(float64)
		if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, fmt.Sprintf("it has to be a number from %s to %s, without quotes", short(*f.Min), short(*f.Max))
		}
		if n < *f.Min || n > *f.Max {
			return nil, fmt.Sprintf("%s is outside of what is possible: from %s to %s%s", short(n), short(*f.Min), short(*f.Max), why(p))
		}
		if f.Kind == whole {
			n = math.Round(n)
		}
		return n, ""
	case colour:
		s, ok := v.(string)
		if !ok || !hexColour.MatchString(s) {
			return nil, "it has to be a colour like \"#1A1B26\": # and six hexadecimal digits"
		}
		return strings.ToUpper(s), ""
	case paint:
		return checkPaint(v)
	case source:
		if s, ok := v.(string); ok && sourceHash.MatchString(s) {
			return s, ""
		}
		return nil, "this is not the mark of a version"
	case list:
		return checkList(p, v)
	case key:
		return checkKey(p, v)
	}
	s, ok := v.(string)
	if !ok {
		return nil, "it has to be a text in quotes"
	}
	if len(f.Values) > 0 {
		if slices.Contains(f.Values, s) {
			return s, ""
		}
		plain := func(s string) string {
			return strings.NewReplacer("-", "", "_", "", " ", "").Replace(strings.ToLower(s))
		}
		if at := slices.IndexFunc(f.Values, func(v string) bool { return plain(v) == plain(s) }); at >= 0 {
			return nil, fmt.Sprintf("%q is not possible, it is written %q", cut(s), f.Values[at])
		}
		return nil, fmt.Sprintf("%q is not possible, it can be: %s", cut(s), strings.Join(f.Values, ", "))
	}
	most := 200
	switch p {
	case "name":
		most = 60
	case "wallpaper.file":
		most = 4096
	}
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > most || strings.ContainsFunc(s, unicode.IsControl) {
		return nil, fmt.Sprintf("it has to be a text of 1 to %d letters without line breaks; null takes the field back", most)
	}
	if p != "name" && p != "wallpaper.file" && strings.ContainsAny(s, `/\,;="'$[]`) {
		return nil, "a name has none of the signs / \\ , ; = \" ' $ [ ]"
	}
	return s, ""
}

func checkList(p string, v any) (any, string) {
	l, ok := v.([]any)
	if !ok {
		return nil, "it has to be a list: [\"…\", \"…\"]"
	}
	out := make([]any, 0, len(l))
	if p == "strip.apps" {
		if len(l) > 12 {
			return nil, "there is room for at most 12 applications"
		}
		for _, one := range l {
			s, _ := one.(string)
			if !desktopFile.MatchString(s) {
				return nil, "every entry has to be the name of a desktop file, like \"org.mozilla.firefox.desktop\""
			}
			if slices.Contains(out, one) {
				return nil, s + " stands in the list twice"
			}
			out = append(out, s)
		}
		return out, ""
	}
	if strings.HasSuffix(p, ".gradient.colors") {
		if len(l) < 2 || len(l) > 4 {
			return nil, "it has to be two to four colours; one colour alone is ground"
		}
		for _, one := range l {
			c, text := checkPaint(one)
			if text != "" {
				return nil, "every entry: " + text
			}
			out = append(out, c)
		}
		return out, ""
	}
	if strings.HasSuffix(p, ".sky") {
		if len(l) < 1 || len(l) > 3 {
			return nil, "it has to be one to three colours, from top to bottom; null takes the field back"
		}
	} else if len(l) != 8 {
		return nil, "it has to be eight colours: black, red, green, yellow, blue, magenta, cyan, white"
	}
	for _, one := range l {
		s, _ := one.(string)
		if !hexColour.MatchString(s) {
			return nil, "every entry has to be a colour like \"#1A1B26\""
		}
		out = append(out, strings.ToUpper(s))
	}
	return out, ""
}

func checkPaint(v any) (any, string) {
	s, _ := v.(string)
	if slices.Contains(Paints, s) {
		return s, ""
	}
	if !hexColour.MatchString(s) {
		return nil, "it has to be a colour like \"#1A1B26\", or one of " + strings.Join(Paints, ", ")
	}
	return strings.ToUpper(s), ""
}

func checkKey(p string, v any) (any, string) {
	s, ok := v.(string)
	if !ok {
		return nil, "it has to be a key like \"Meta+B\""
	}
	if strings.TrimSpace(s) == "" {
		switch p {
		case "keys.field":
			return nil, "the field always keeps a key, because everything can be reached from there. Another key is possible, like \"Meta+Space\"; null gives the usual one"
		case "keys.panel":
			return nil, "the way to the assistant always keeps a key. Another key is possible, like \"Meta+Shift+M\"; null gives the usual one"
		}
		return "", ""
	}
	k, err := ParseKey(s)
	if err == nil && k.raw {
		err = fmt.Errorf("%q is not a key; write it like \"Meta+B\"", cut(s))
	}
	if err != nil {
		return nil, err.Error()
	}
	if k.String() == "Meta" && p != "keys.field" {
		return nil, "the Meta key alone belongs to the field; use it together with another key, like \"Meta+B\""
	}
	return k.String(), ""
}

// Whole looks at a finished design: what no single field can tell.
func Whole(d Flat) []Problem {
	bad := wholeWidgets(d)
	switch d.Text("wallpaper.kind", "sky") {
	case "picture":
		_, name := d["wallpaper.name"]
		_, file := d["wallpaper.file"]
		if name == file {
			bad = append(bad, Problem{"wallpaper", "a picture needs either wallpaper.name (an installed wallpaper) or wallpaper.file (a file in the home folder); take the other one back with null"})
		}
	case "color":
		if _, ok := d["wallpaper.color"]; !ok {
			bad = append(bad, Problem{"wallpaper.color", "the kind color needs a colour here"})
		}
	}
	taken := map[string]string{}
	for name, def := range Keys {
		if k := d.Text("keys."+name, def); k != "" {
			if other, ok := taken[k]; ok {
				bad = append(bad, twice(d, k, "keys."+name, other))
			}
			taken[k] = "keys." + name
		}
	}
	for _, p := range d.Below("keys") {
		if k := d.Text(p, ""); strings.HasPrefix(p, "keys.app:") && k != "" {
			if other, ok := taken[k]; ok {
				bad = append(bad, twice(d, k, p, other))
			}
			taken[k] = p
		}
	}
	return bad
}

func twice(d Flat, k, a, b string) Problem {
	if _, chosen := d[a]; !chosen {
		a, b = b, a
	}
	return Problem{a, fmt.Sprintf("%s already belongs to %s; choose another key or change that one as well", k, b)}
}

func short(n float64) string { return strconv.FormatFloat(n, 'g', 6, 64) }

func cut(s string) string {
	if r := []rune(s); len(r) > 40 {
		return string(r[:40]) + "…"
	}
	return s
}

func why(p string) string {
	switch p {
	case "strip.height":
		return ". Smaller, its words could not be read or hit any more"
	case "strip.opacity":
		return ". Fainter, its words could not be read over a picture"
	case "fonts.scale":
		return ", so that everything can be read and fits on the screen"
	case "cursor.size":
		return ". Smaller, the pointer would be lost on the screen"
	}
	return ""
}

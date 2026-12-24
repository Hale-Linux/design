package schema

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Limits of widgets. The program that shows them holds them as well.
const (
	MostWidgets               = 12
	WideWidget, TallWidget    = 900, 700 // larger is allowed for one widget, and only on the desktop
	defaultWidth, defaultTall = 280, 160
)

// Paints are the colours that a surface can name instead of a number: these follow the design, the night and the day.
var Paints = []string{"ground", "sheet", "text", "accent", "ring", "red", "green", "orange"}

// Corners in the order of look.json.
var Corners = []string{"topLeft", "topRight", "bottomRight", "bottomLeft"}

// Anchors are the places of the screen that a widget is measured from.
var Anchors = []string{"top-left", "top", "top-right", "left", "center", "right", "bottom-left", "bottom", "bottom-right"}

// WidgetName is what a widget can be called.
var WidgetName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

var sourceHash = regexp.MustCompile(`^[0-9a-f]{64}$`)

// anyWidget stands for the name of a widget in the table of fields.
const anyWidget = "NAME"

// form are the fields that every surface has, below its own path.
func form(f map[string]Field, at string) {
	f[at+".radius"] = between(whole, 0, 64, nil, "all four corners, in pixels. Without it those of the design")
	for _, c := range Corners {
		f[at+".corners."+c] = between(whole, 0, 64, nil, "this corner alone")
	}
	f[at+".ground"] = Field{Kind: paint, About: "its colour: #RRGGBB, or one that follows the design: " + strings.Join(Paints, ", ")}
	f[at+".gradient.colors"] = Field{Kind: list, About: "two to four colours that run into each other, instead of ground"}
	f[at+".gradient.angle"] = between(number, 0, 360, 180, "the way they run: 180 from top to bottom, 90 from left to right")
	f[at+".opacity"] = between(number, 0, 1, 1, "of its ground; what stands on it stays whole. Where words could not be read any more they get an outline")
	f[at+".border.width"] = between(whole, 0, 12, 1, "line around it, in pixels")
	f[at+".border.color"] = Field{Kind: paint, About: "of this line"}
	f[at+".shadow.size"] = between(whole, 0, 64, 0, "how far its shadow reaches, in pixels")
	f[at+".shadow.x"] = between(whole, -64, 64, 0, "moves the shadow to the right")
	f[at+".shadow.y"] = between(whole, -64, 64, 0, "moves the shadow down")
	f[at+".shadow.color"] = Field{Kind: paint, About: "of the shadow; one that shines makes a glow"}
	f[at+".shadow.opacity"] = between(number, 0, 1, 0.35, "of the shadow")
	f[at+".blur"] = Field{Kind: yes, Default: false, About: "blurs what lies behind it. Behind a free shape this may have no effect"}
}

func widgetFields(f map[string]Field) {
	at := "widgets." + anyWidget
	f[at+".anchor"] = one("top-right", "the corner, edge or middle of the screen from which x and y are measured", Anchors...)
	f[at+".x"] = between(whole, -8000, 8000, 24, "pixels from there into the screen; from the middle to the right")
	f[at+".y"] = between(whole, -8000, 8000, 24, "pixels from there into the screen; from the middle down")
	f[at+".width"] = between(whole, 40, 8000, defaultWidth, fmt.Sprintf("pixels. One widget may be larger than %d x %d, on the layer desktop", WideWidget, TallWidget))
	f[at+".height"] = between(whole, 24, 8000, defaultTall, "pixels")
	f[at+".layer"] = one("desktop", "desktop: on the wallpaper, behind the windows; above: over the windows", "desktop", "above")
	f[at+".hidden"] = Field{Kind: yes, Default: false, About: "keeps it without showing it"}
	f[at+".source"] = Field{Kind: source, About: "which version of its files; only `widget put` changes it"}
	f[at+".design"] = Field{Kind: text, About: "the ready design that brought it; it goes with that design. Nobody sets this by hand"}
	form(f, at)
}

// Widget takes a path apart: "widgets.clock.x" is the widget clock and its field x.
func Widget(p string) (name, field string, ok bool) {
	rest, ok := strings.CutPrefix(p, "widgets.")
	if !ok {
		return "", "", false
	}
	name, field, _ = strings.Cut(rest, ".")
	return name, field, WidgetName.MatchString(name)
}

// general is the path under which a field stands in the table.
func general(p string) string {
	if _, field, ok := Widget(p); ok {
		return strings.TrimSuffix("widgets."+anyWidget+"."+field, ".")
	}
	if strings.HasPrefix(p, "widgets.") {
		return "widgets.?" // a name that is not possible
	}
	return p
}

// Widgets lists the names of the widgets of a design, sorted.
func (f Flat) Widgets() []string {
	var out []string
	for _, p := range f.Below("widgets") {
		if name, _, ok := Widget(p); ok && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// Size is how large a widget is.
func (f Flat) Size(name string) (width, height float64) {
	return f.Number("widgets."+name+".width", defaultWidth), f.Number("widgets."+name+".height", defaultTall)
}

// Usual tells that a value is the one that Hale has when nothing is chosen.
func Usual(p string, v any) bool {
	f, ok := find(p)
	switch def := f.Default.(type) {
	case int:
		return ok && v == float64(def)
	case nil:
		return false
	}
	return ok && v == f.Default
}

// Fixed refuses the fields that hale-design sets itself.
func Fixed(part Flat) []Problem {
	var bad []Problem
	for p := range part {
		if _, field, ok := Widget(p); ok && (field == "source" || field == "design") {
			bad = append(bad, Problem{p, "this cannot be set by itself; the files of a widget are changed with `widget put`"})
		}
	}
	return bad
}

// Instead adds to a part what it replaces without saying so: one radius takes the place of single corners, a plain
// ground that of a gradient, and the other way round.
func Instead(part Flat) {
	for _, p := range slices.Sorted(maps.Keys(part)) {
		top, _, _ := strings.Cut(p, ".")
		if top != "widgets" && !slices.Contains(Surfaces, top) || part[p] == nil {
			continue
		}
		for _, pair := range [][2]string{{".radius", ".corners"}, {".ground", ".gradient"}, {"strip.width", "strip.length"}, {"strip.length", "strip.width"},
			{"strip.floating", "strip.margin"}, {"strip.margin", "strip.floating"}} {
			at, ok := strings.CutSuffix(p, pair[0])
			if at != "" && pair[0][0] != '.' { // a widget can be called strip
				continue
			}
			if ok && len(part.Below(at+pair[1])) == 0 {
				part[at+pair[1]] = nil
			}
		}
		if at, ok := strings.CutSuffix(p, ".gradient.colors"); ok {
			if _, both := part[at+".ground"]; !both {
				part[at+".ground"] = nil
			}
		}
	}
}

func wholeWidgets(d Flat) []Problem {
	var bad []Problem
	large := ""
	for i, name := range d.Widgets() {
		at := "widgets." + name
		if i >= MostWidgets {
			bad = append(bad, Problem{at, fmt.Sprintf("there is room for at most %d widgets; remove one first", MostWidgets)})
			continue
		}
		w, h := d.Size(name)
		if w <= WideWidget && h <= TallWidget {
			continue
		}
		if d.Text(at+".layer", "desktop") == "above" {
			bad = append(bad, Problem{at, fmt.Sprintf("over the windows a widget is at most %d x %d pixels, so that they can still be reached; larger is possible with layer desktop", WideWidget, TallWidget)})
			continue
		}
		if large != "" {
			bad = append(bad, Problem{at, fmt.Sprintf("only one widget can be larger than %d x %d pixels, and that is %s", WideWidget, TallWidget, large)})
			continue
		}
		large = name
	}
	return bad
}

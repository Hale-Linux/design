package schema

import (
	"math"
	"slices"
	"strings"
)

// Surfaces are the parts of Hale that have a form of their own beside the widgets.
var Surfaces = []string{"strip", "panel", "field", "stream"}

// Parts are what stands on the strip. Each of them is always there; where it stands can be chosen.
var Parts = []string{"clock", "panel", "field", "apps", "tray", "stream"}

// Least is the smallest size of a sheet in pixels, with text of normal size.
var Least = map[string][2]float64{"panel": {320, 360}, "field": {360, 0}, "stream": {300, 320}}

func surfaceFields(f map[string]Field) {
	for _, at := range Surfaces {
		form(f, at)
	}
	f["strip.ground"] = Field{Kind: paint, About: "its colour: #RRGGBB, or one that follows the design: " + strings.Join(Paints, ", ") + ". Without it that of the sky"}
	f["strip.opacity"] = between(number, 0, 1, nil, "of the ground behind the words; the words stay whole, and right behind them the ground stays as dense as they need it. Without it Hale draws a ground only over a window or a foreign picture")
	f["strip.border.width"] = between(whole, 0, 12, nil, "line around it, in pixels")
	f["strip.length"] = between(whole, 20, 100, nil, "how much of its edge it takes, in percent; takes the place of width")
	f["strip.align"] = one("center", "where on its edge a strip stands that does not take all of it; start is left or top", "start", "center", "end")
	f["strip.margin"] = between(whole, 0, 64, nil, "distance to the edge of the screen, in pixels; takes the place of floating")
	f["strip.hiding"] = one("none", "auto: it comes when the pointer touches the edge; dodge: it steps aside for windows", "none", "auto", "dodge")
	f["strip.islands"] = Field{Kind: islands, About: "groups with room between them, each a paper of its own, in order: lists of the parts " + strings.Join(Parts, ", ") +
		`, like [["clock"], ["field", "apps"], ["tray", "panel", "stream"]]. A part that is left out goes into the last one`}
	for at, about := range map[string]string{"panel": "the side panel with the assistant", "stream": "the stream"} {
		f[at+".place"] = one("", "where "+about+" opens", "left", "right", "top", "bottom", "center")
		f[at+".width"] = between(whole, 10, 100, nil, "in percent of the screen; never too small for its words")
		f[at+".height"] = between(whole, 10, 100, nil, "in percent of the screen; never too small for its words")
	}
	f["field.place"] = one("", "where the field opens; strip: at the ring", "strip", "center", "top", "bottom")
	f["field.width"] = between(whole, 10, 100, nil, "in percent of the screen; never too small for its words")
}

// Thickness is how thick the strip becomes: more than was asked for when its words would not fit.
func Thickness(d Flat) float64 {
	scale := d.Number("fonts.scale", 1)
	least := 20*scale + 12
	if Upright(d) {
		least = 24*scale + 24
	}
	return max(math.Round(least), d.Number("strip.height", 56))
}

// Upright tells that the strip stands at a side of the screen.
func Upright(d Flat) bool {
	p := d.Text("strip.position", "bottom")
	return p == "left" || p == "right"
}

// Floats tells that the strip keeps a distance from the edge.
func Floats(d Flat) bool {
	return d.Yes("strip.floating", false) || d.Number("strip.margin", 0) > 0
}

// Loose tells that the strip is a paper of its own and not a part of the edge.
func Loose(d Flat) bool {
	return d.Text("strip.width", "full") == "compact" || d.Number("strip.length", 100) < 100 || Floats(d)
}

func checkIslands(v any) (any, string) {
	wrong := "it has to be one to six lists of " + strings.Join(Parts, ", ") + `, like [["clock"], ["field"], ["tray", "stream"]]`
	l, ok := v.([]any)
	if !ok || len(l) < 1 || len(l) > len(Parts) {
		return nil, wrong
	}
	seen, out := []string{}, []any{}
	for _, one := range l {
		group, ok := one.([]any)
		if !ok || len(group) == 0 {
			return nil, wrong
		}
		for _, p := range group {
			s, _ := p.(string)
			if !slices.Contains(Parts, s) {
				return nil, wrong
			}
			if slices.Contains(seen, s) {
				return nil, s + " stands in it twice"
			}
			seen = append(seen, s)
		}
		out = append(out, slices.Clone(group))
	}
	return out, ""
}

// Islands are the groups on the strip with every part in one of them, and the parts that had been left out.
func Islands(d Flat) (groups [][]string, added []string) {
	all, _ := d["strip.islands"].([]any)
	seen := []string{}
	for _, one := range all {
		group := Flat{"": one}.List("")
		seen = append(seen, group...)
		groups = append(groups, group)
	}
	if len(groups) == 0 {
		return nil, nil
	}
	for _, p := range Parts {
		if !slices.Contains(seen, p) {
			added = append(added, p)
		}
	}
	last := len(groups) - 1
	groups[last] = append(groups[last], added...)
	return groups, added
}

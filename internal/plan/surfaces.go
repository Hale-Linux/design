package plan

import (
	"math"
	"slices"
	"strings"

	"github.com/Hale-Linux/design/internal/colour"
	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// Sheet is the place and the form of the panel, the field or the stream, as far as the person has chosen any.
type Sheet struct {
	Place  string       `json:"place,omitempty"`
	Width  float64      `json:"width,omitempty"`  // percent of the screen
	Height float64      `json:"height,omitempty"` // percent of the screen
	Least  [2]float64   `json:"least"`            // pixels
	Form   *colour.Form `json:"form,omitempty"`
}

// differs tells whether anything at or below one of the paths is chosen and not what Hale has anyway.
func (m *maker) differs(paths ...string) bool {
	return slices.ContainsFunc(m.has(paths...), func(p string) bool { return !schema.Usual(p, m.d[p]) })
}

// formed tells whether the person has chosen anything about the form of a surface.
func (m *maker) formed(at string) bool {
	return m.differs(at+".radius", at+".corners", at+".ground", at+".gradient", at+".opacity", at+".border", at+".shadow", at+".blur")
}

// surfaces adds what was chosen about the shape of the strip and the sheets. What is missing stays as Hale draws it.
func (m *maker) surfaces(l *Look) {
	d := m.d
	for name, to := range map[string]**Sheet{"panel": &l.Panel, "field": &l.Field, "stream": &l.Stream} {
		if !m.differs(name) {
			continue
		}
		s := &Sheet{Place: d.Text(name+".place", ""), Width: d.Number(name+".width", 0), Height: d.Number(name+".height", 0)}
		for i, v := range schema.Least[name] {
			s.Least[i] = math.Round(v * d.Number("fonts.scale", 1))
		}
		if m.formed(name) {
			f := colour.Surface(d, name, m.moods, colour.Plain{Radius: m.tokens.Radius, Border: 1, Ground: "sheet"}, colour.Anything)
			s.Form = &f
		}
		*to = s
	}
	for _, name := range []string{"length", "align", "margin", "hiding"} {
		if v := d["strip."+name]; m.differs("strip." + name) {
			l.Strip[name] = v
		}
	}
	groups, added := schema.Islands(d)
	if groups != nil {
		l.Strip["islands"] = groups
	}
	if len(added) > 0 {
		m.t.Notes = append(m.t.Notes, left(added))
	}
	if m.formed("strip") {
		plain := colour.Plain{Ground: "sky"}
		if schema.Loose(d) || groups != nil {
			plain.Radius, plain.Border = max(m.tokens.Radius, 5), 1
		}
		behind := m.behind()
		if d.Text("strip.hiding", "none") != "none" { // then windows lie under it
			behind = colour.Anything
		}
		f := colour.Surface(d, "strip", m.moods, plain, behind)
		f.Opacity, _ = l.Strip["opacity"].(float64)
		l.Strip["form"] = f
	}
	if thick := schema.Thickness(d); thick > d.Number("strip.height", 56) {
		at := tokens.Number(thick)
		m.t.Notes = append(m.t.Notes, colour.Note{TR: "Çizgi " + at + " piksel kalın oldu, daha incesine yazılar sığmıyor.",
			EN: "The strip became " + at + " pixels thick, its words do not fit into less."})
	}
}

var partNames = map[string][2]string{"clock": {"saat", "the clock"}, "panel": {"yardımcı", "the assistant"}, "field": {"halka", "the ring"},
	"apps": {"uygulamalar", "the applications"}, "tray": {"ağ, ses ve pil", "network, sound and battery"}, "stream": {"akış", "the stream"}}

func left(parts []string) colour.Note {
	var tr, en []string
	for _, p := range parts {
		tr, en = append(tr, partNames[p][0]), append(en, partNames[p][1])
	}
	return colour.Note{TR: "Çizginin her parçası kalır. Son gruba eklenenler: " + strings.Join(tr, ", ") + ".",
		EN: "Every part of the strip stays. Added to the last group: " + strings.Join(en, ", ") + "."}
}

// behind is what the wallpaper can show: its colours when they are known, and anything with a picture.
func (m *maker) behind() colour.Behind {
	switch m.d.Text("wallpaper.kind", "sky") {
	case "picture":
		return colour.Anything
	case "color":
		c, err := tokens.Parse(m.d.Text("wallpaper.color", ""))
		if err != nil {
			return colour.Anything
		}
		return colour.Behind{Night: []tokens.Color{c}, Day: []tokens.Color{c}}
	}
	of := func(mood tokens.Mood, sky map[string]tokens.Color) []tokens.Color {
		out := []tokens.Color{mood.Sky}
		for _, name := range []string{"top", "middle", "bottom"} {
			if c, ok := sky[name]; ok {
				out = append(out, c)
			}
		}
		return out
	}
	return colour.Behind{Night: of(m.moods.Night, m.moods.NightSky), Day: of(m.moods.Day, m.moods.DaySky)}
}

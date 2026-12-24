package colour

import (
	"fmt"

	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// Where the strip ends in the sky, as a part of the height of the screen: 96 pixels of a small one.
const reach = 0.125

// Below this the ground of the strip is so thin that the sky has to give way as if there was none.
const solid = 0.35

// sky makes the colours of the moving sky, with the names of tokens.json and of the wallpaper in `desktop`. The words
// of the strip stand on it without anything between, so at that edge it gives way until they can be read. Everywhere
// else it may be as bright as somebody wants it, and also there when the strip has a ground of its own. out.Sky is what
// the words stand on: that edge, or the ground.
func (m mood) sky(out *tokens.Mood) map[string]tokens.Color {
	white := tokens.Color{R: 255, G: 255, B: 255, A: 255}
	var stops []tokens.Color
	for _, s := range m.d.List("colors." + m.name + ".sky") {
		if c, err := tokens.Parse(s); err == nil {
			stops = append(stops, c)
		}
	}
	asked := len(stops) > 0
	// A plain colour is all there is to see behind the strip. In the mood that it does not fit, the strip has a ground.
	if c, err := tokens.Parse(m.d.Text("wallpaper.color", "")); err == nil && m.d.Text("wallpaper.kind", "") == "color" {
		stops, asked = []tokens.Color{c}, false
	}
	switch len(stops) {
	case 0:
		if m.dark {
			stops = []tokens.Color{tokens.Mix(out.Sky, tokens.Color{A: 255}, 0.18), tokens.Mix(out.Sky, out.Accent, 0.05), tokens.Mix(out.Sky, out.Accent, 0.13)}
		} else {
			stops = []tokens.Color{tokens.Mix(out.Sky, out.Accent, 0.16), tokens.Mix(out.Sky, out.Accent, 0.05), tokens.Mix(out.Base, white, 0.4)}
		}
	case 1:
		stops = []tokens.Color{stops[0], stops[0], stops[0]}
	case 2:
		stops = []tokens.Color{stops[0], tokens.Mix(stops[0], stops[1], 0.5), stops[1]}
	}
	inks := []tokens.Color{out.Text, out.Text2, out.Text3}
	middle := stops[1]
	_, thin := m.d["strip.opacity"]
	grounded := (thin || m.d["strip.ground"] != nil || m.d["strip.gradient.colors"] != nil) && m.d.Number("strip.opacity", 1) >= solid
	end := 2
	if m.d.Text("strip.position", "bottom") == "top" {
		end = 0
	}
	own := stops
	if grounded {
		// The ground has one colour and lies over the sky, which stays as it was asked for.
		stops = []tokens.Color{stops[end], stops[end], stops[end]}
		middle, asked = stops[1], false
	}
	wish := stops[end]
	readable := func(end, middle tokens.Color) bool {
		// The sky does not have one colour under the strip: the middle already mixes in there.
		for _, paper := range []tokens.Color{end, tokens.Mix(end, middle, reach)} {
			for _, ink := range inks {
				if tokens.Contrast(ink, paper) < Least {
					return false
				}
			}
		}
		return true
	}
	// Every ink can be read on the ground of the design, so this ends there at the latest.
	for t := 1; t <= 25 && !readable(stops[end], middle); t++ {
		stops[end] = tokens.Mix(wish, out.Base, float64(t)/25)
	}
	for t := 1; t <= 25 && !readable(stops[end], middle); t++ {
		middle = tokens.Mix(stops[1], out.Base, float64(t)/25)
	}
	if asked && apart(wish, stops[end]) > 24 {
		where := [3][2]string{{"üst", "top"}, {}, {"alt", "bottom"}}[end]
		*m.notes = append(*m.notes, Note{
			TR: fmt.Sprintf("%s gökyüzünün %s kenarında yazılar okunmuyordu, orada %s yerine %s oldu.", capital(m.tr), where[0], wish.Hex(), stops[end].Hex()),
			EN: fmt.Sprintf("At the %s of the %s sky the words could not be read, so there %s became %s.", where[1], m.en, wish.Hex(), stops[end].Hex()),
		})
	}
	stops[1] = middle
	if schema.Upright(m.d) && !grounded { // at the side the words stand on all of it
		end = 1
		for i, from := range stops {
			for t := 1; t <= 25 && !readable(stops[i], stops[i]); t++ {
				stops[i] = tokens.Mix(from, out.Base, float64(t)/25)
			}
		}
	}
	out.Sky = stops[end]
	if grounded {
		stops = own
	}
	papers := []tokens.Color{out.Base, out.Sheet, out.Panel, out.Raised, out.Sky}
	out.Ring = legible(out.Ring, papers, out.Text, Mark)
	out.OnAction = legible(out.Sky, []tokens.Color{out.Action}, on(out.Action, out.Sky), Least)

	sky := map[string]tokens.Color{"top": stops[0], "middle": stops[1], "bottom": stops[2]}
	if m.dark {
		sky["haze"] = tokens.Mix(tokens.Mix(stops[1], out.Accent, 0.16), out.Text, 0.05)
		sky["crest"], sky["warmEdge"] = tokens.Mix(out.Ring, out.Accent, 0.12), tokens.Mix(out.Accent, out.Ring, 0.25)
		sky["coolGlow"] = tokens.Mix(out.Accent, stops[1], 0.25)
	} else {
		sky["light"], sky["warm"] = tokens.Mix(stops[1], white, 0.75), tokens.Mix(stops[1], out.Accent, 0.4)
	}
	return sky
}

// apart is how far two colours are from each other, 0 to 765.
func apart(a, b tokens.Color) int {
	d := func(x, y uint8) int { return max(int(x), int(y)) - min(int(x), int(y)) }
	return d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B)
}

package colour

import (
	"slices"

	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// Both is something for night and for day.
type Both[T any] struct {
	Night T `json:"night"`
	Day   T `json:"day"`
}

// Gradient runs from one colour to the next. 180 is from top to bottom, 90 from left to right.
type Gradient struct {
	Angle  float64        `json:"angle"`
	Colors Both[[]string] `json:"colors"`
}

// Border is the line around a surface.
type Border struct {
	Width float64      `json:"width"`
	Color Both[string] `json:"color"`
}

// Shadow lies behind a surface.
type Shadow struct {
	Size    float64      `json:"size"`
	X       float64      `json:"x"`
	Y       float64      `json:"y"`
	Color   Both[string] `json:"color"`
	Opacity float64      `json:"opacity"`
}

// Form is a surface with nothing left to work out, see look.json in README.md.
type Form struct {
	Corners  [4]float64              `json:"corners"`
	Ground   Both[string]            `json:"ground"`
	Gradient *Gradient               `json:"gradient"`
	Opacity  float64                 `json:"opacity"`
	Border   Border                  `json:"border"`
	Shadow   *Shadow                 `json:"shadow"`
	Blur     bool                    `json:"blur"`
	Ink      Both[map[string]string] `json:"ink"`
	Outline  Both[bool]              `json:"outline"`
	// Density is how much of the ground the words need right behind them to be readable over anything, 1 for all of it.
	Density Both[float64] `json:"density"`
}

// Plain is what a surface looks like where the person has chosen nothing.
type Plain struct {
	Radius, Border float64
	Ground         string
}

// Behind is what a surface can have behind it.
type Behind struct{ Night, Day []tokens.Color }

// Anything is a window or a picture that nobody knows: every colour lies between these two.
var Anything = Behind{unknown, unknown}

var unknown = []tokens.Color{{A: 255}, {R: 255, G: 255, B: 255, A: 255}}

// paint is a colour of a design: a number, or the name of one that belongs to the mood.
func paint(s string, m tokens.Mood) tokens.Color {
	switch s {
	case "ground":
		return m.Base
	case "sheet":
		return m.Sheet
	case "sky": // the ground of the strip; no design names it
		return m.Sky
	case "text":
		return m.Text
	case "accent":
		return m.Accent
	case "ring":
		return m.Ring
	case "red":
		return m.Red
	case "green":
		return m.Green
	case "orange":
		return m.Orange
	}
	c, err := tokens.Parse(s)
	if err != nil { // the schema lets none through
		return m.Sheet
	}
	return c
}

// Surface works out the form that stands below a path of a design.
func Surface(d schema.Flat, at string, m Moods, plain Plain, behind Behind) Form {
	f := Form{Opacity: d.Number(at+".opacity", 1), Blur: d.Yes(at+".blur", false)}
	round := d.Number(at+".radius", plain.Radius)
	for i, c := range schema.Corners {
		f.Corners[i] = d.Number(at+".corners."+c, round)
	}
	both := func(field, or string) Both[string] {
		s := d.Text(at+"."+field, or)
		return Both[string]{Write(paint(s, m.Night)), Write(paint(s, m.Day))}
	}
	var papers [2][]tokens.Color
	names := d.List(at + ".gradient.colors")
	if len(names) > 0 {
		f.Gradient = &Gradient{Angle: d.Number(at+".gradient.angle", 180)}
		for _, n := range names {
			night, day := paint(n, m.Night), paint(n, m.Day)
			papers[0], papers[1] = append(papers[0], night), append(papers[1], day)
			f.Gradient.Colors.Night = append(f.Gradient.Colors.Night, Write(night))
			f.Gradient.Colors.Day = append(f.Gradient.Colors.Day, Write(day))
		}
		f.Ground = Both[string]{f.Gradient.Colors.Night[0], f.Gradient.Colors.Day[0]}
	} else {
		s := d.Text(at+".ground", plain.Ground)
		papers = [2][]tokens.Color{{paint(s, m.Night)}, {paint(s, m.Day)}}
		f.Ground = both("ground", plain.Ground)
	}
	f.Border = Border{d.Number(at+".border.width", plain.Border), Both[string]{Write(m.Night.Hairline), Write(m.Day.Hairline)}}
	if d.Text(at+".border.color", "") != "" {
		f.Border.Color = both("border.color", "")
	}
	if size := d.Number(at+".shadow.size", 0); size > 0 {
		f.Shadow = &Shadow{Size: size, X: d.Number(at+".shadow.x", 0), Y: d.Number(at+".shadow.y", 0),
			Color: both("shadow.color", "#000000"), Opacity: d.Number(at+".shadow.opacity", 0.35)}
	}
	f.Ink.Night, f.Outline.Night = inks(m.Night, papers[0], behind.Night, f.Opacity)
	f.Ink.Day, f.Outline.Day = inks(m.Day, papers[1], behind.Day, f.Opacity)
	f.Density = Both[float64]{density(f.Ink.Night, papers[0]), density(f.Ink.Day, papers[1])}
	return f
}

// density is the least part of the ground with which every word can be read, whatever lies behind it.
func density(ink map[string]string, papers []tokens.Color) float64 {
	for part := range 100 {
		var seen []tokens.Color
		for _, p := range papers {
			for _, b := range unknown {
				seen = append(seen, tokens.Mix(b, p, float64(part)/100))
			}
		}
		if !slices.ContainsFunc([]string{"text", "text2", "text3"}, func(name string) bool {
			c, err := tokens.Parse(ink[name])
			return err != nil || worst(c, seen) < Least
		}) {
			return float64(part) / 100
		}
	}
	return 1
}

// inks are the colours of the words on a ground that lets something through. The second result says that no colour can
// be read on all of it, so that the words need a line around them.
func inks(m tokens.Mood, papers, behind []tokens.Color, opacity float64) (map[string]string, bool) {
	var seen []tokens.Color
	for _, p := range papers {
		for _, b := range behind {
			seen = append(seen, tokens.Mix(b, p, opacity))
		}
	}
	text := m.Text
	if worst(text, seen) < Least {
		text = legible(text, seen, extreme(seen), Good)
	}
	outline := worst(text, seen) < Least
	if outline { // the line around the words does the rest, so they keep to the ground
		if seen = papers; opacity < 0.5 {
			seen = []tokens.Color{m.Base}
		}
		text = legible(m.Text, seen, extreme(seen), Good)
	}
	out := map[string]string{"text": Write(text)}
	for name, c := range map[string]tokens.Color{"text2": m.Text2, "text3": m.Text3, "accent": m.AccentText} {
		out[name] = Write(legible(c, seen, text, Least))
	}
	return out, outline
}

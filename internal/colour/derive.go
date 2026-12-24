// Package colour makes the two whole palettes of Hale from the few colours that a design names, and sees to it that
// everything written with them can be read.
package colour

import (
	"fmt"
	"math"

	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// What the words need on every paper they can stand on. A given text below Least is moved until it reaches Good:
// the selection behind the words takes a part of the contrast.
const (
	Least = 4.5
	Good  = 5.5
	Mark  = 3.0
)

// Note is a sentence for the person.
type Note struct {
	TR string `json:"tr"`
	EN string `json:"en"`
}

// Frame is the line around the window in use, and around the others.
type Frame struct{ Active, Inactive tokens.Color }

// Moods are the finished palettes.
type Moods struct {
	Night, Day           tokens.Mood
	NightFrame, DayFrame *Frame
	// NightSky and DaySky are the colours of the moving sky, with the names of tokens.json.
	NightSky, DaySky map[string]tokens.Color
	Notes            []Note
}

type mood struct {
	name, tr, en string
	dark         bool
	base         tokens.Mood
	d            schema.Flat
	notes        *[]Note
}

// Make derives both moods. A design that is against its mood (a light ground for the night) is a problem.
func Make(d schema.Flat, t *tokens.Tokens) (Moods, []schema.Problem) {
	var m Moods
	var bad []schema.Problem
	night := mood{"night", "gece", "night", true, t.Moods.Night, d, &m.Notes}
	day := mood{"day", "gündüz", "day", false, t.Moods.Day, d, &m.Notes}
	// An accent for one mood only shows in the other one as well: it is the same design.
	na, day0 := night.given("accent"), day.given("accent")
	if na == nil {
		na = day0
	}
	if day0 == nil {
		day0 = na
	}
	for _, x := range []*mood{&night, &day} {
		bad = append(bad, x.side()...)
	}
	if len(bad) > 0 {
		return m, bad
	}
	m.Night, m.NightFrame = night.make(na)
	m.Day, m.DayFrame = day.make(day0)
	if len(d.Below("colors")) > 0 {
		m.NightSky = map[string]tokens.Color{
			"haze": tokens.Mix(m.Night.Sky, m.Night.Raised, 0.45), "warmEdge": tokens.Mix(m.Night.Accent, m.Night.Text, 0.12),
			"crest": tokens.Mix(m.Night.Ring, m.Night.Accent, 0.12), "coolGlow": tokens.Mix(m.Night.Text3, m.Night.Sky, 0.12),
		}
		white := tokens.Color{R: 255, G: 255, B: 255, A: 255}
		m.DaySky = map[string]tokens.Color{
			"top": tokens.Mix(m.Day.Sky, m.Day.Text, 0.05), "middle": m.Day.Sky, "bottom": tokens.Mix(m.Day.Base, white, 0.4),
			"light": tokens.Mix(m.Day.Base, white, 0.8), "warm": tokens.Mix(m.Day.Base, m.Day.Accent, 0.28),
		}
	}
	return m, nil
}

func (m mood) given(ink string) *tokens.Color {
	s := m.d.Text("colors."+m.name+"."+ink, "")
	if s == "" {
		return nil
	}
	c, err := tokens.Parse(s)
	if err != nil {
		return nil
	}
	return &c
}

// side makes sure that the night is dark and the day is light: KDE, web pages and the lock screen rely on it.
func (m mood) side() (bad []schema.Problem) {
	for _, ink := range []string{"ground", "sheet"} {
		c := m.given(ink)
		if c == nil {
			continue
		}
		l := c.Luminance()
		if m.dark && l > 0.11 {
			bad = append(bad, schema.Problem{Field: "colors.night." + ink, Text: c.Hex() + " is too light for the night. Put light colours into colors.day and set look to day, or take a darker one"})
		}
		if !m.dark && l < 0.45 {
			bad = append(bad, schema.Problem{Field: "colors.day." + ink, Text: c.Hex() + " is too dark for the day. Put dark colours into colors.night and set look to night, or take a lighter one"})
		}
	}
	return bad
}

func (m mood) make(accent *tokens.Color) (tokens.Mood, *Frame) {
	out := m.base
	if len(m.d.Below("colors."+m.name)) == 0 && accent == nil {
		return out, nil
	}
	ground, sheet, text := m.given("ground"), m.given("sheet"), m.given("text")
	if ground != nil || sheet != nil || text != nil {
		m.papers(&out, ground, sheet, text)
	}
	papers := []tokens.Color{out.Base, out.Sheet, out.Panel, out.Raised}
	fix := func(name, trName string, c tokens.Color, want float64, said bool) tokens.Color {
		k := legible(c, papers, out.Text, want)
		if said && k != c {
			*m.notes = append(*m.notes, Note{
				TR: fmt.Sprintf("%s renklerinde %s okunmuyordu, %s yerine %s oldu.", capital(m.tr), trName, c.Hex(), k.Hex()),
				EN: fmt.Sprintf("With the %s colours the %s could not be read, so %s became %s.", m.en, name, c.Hex(), k.Hex()),
			})
		}
		return k
	}
	// Accents.
	if accent != nil {
		own := m.given("accent") != nil
		a := *accent
		if !own { // from the other mood: the same hue, as light as it has to be here
			a = legible(a, papers, out.Text, Least)
		}
		out.Bronze = a
		out.Accent = fix("accent", "vurgu", a, Mark, own)
		out.AccentText = legible(a, papers, out.Text, Least)
		out.Selection = a.WithAlpha(0.26)
		if !m.dark && m.given("ring") == nil {
			out.Ring = legible(a, append(papers, out.Sky), out.Text, Mark)
		}
	} else {
		out.Accent = legible(out.Accent, papers, out.Text, Mark)
		out.AccentText = legible(out.AccentText, papers, out.Text, Least)
	}
	out.OnAccent = on(out.Accent, m.base.OnAccent)
	if ring := m.given("ring"); ring != nil {
		out.Ring = legible(*ring, append(papers, out.Sky), out.Text, Mark)
		if out.Ring != *ring {
			fix("ring", "halka", *ring, Mark, true)
		}
	} else if m.dark && text != nil {
		out.Ring = out.Text
	} else {
		out.Ring = legible(out.Ring, append(papers, out.Sky), out.Text, Mark)
	}
	for _, s := range []struct {
		name, tr string
		c        *tokens.Color
	}{{"red", "kırmızı", &out.Red}, {"green", "yeşil", &out.Green}, {"orange", "turuncu", &out.Orange}} {
		if g := m.given(s.name); g != nil {
			*s.c = fix(s.name, s.tr, *g, Least, true)
		} else {
			*s.c = legible(*s.c, papers, out.Text, Least)
		}
	}
	return out, m.frame(out)
}

// papers fills in the grounds and the inks that are written on them.
func (m mood) papers(out *tokens.Mood, ground, sheet, text *tokens.Color) {
	if ground == nil {
		ground = &m.base.Base
		if sheet != nil {
			g := *sheet
			if m.dark {
				g = tokens.Mix(g, tokens.Color{A: 255}, 0.08)
			}
			ground = &g
		}
	}
	ink := m.base.Text
	if text != nil {
		ink = *text
	}
	// The steps between the grounds are those of Hale, only on other paper.
	step := func(t float64) tokens.Color { return tokens.Mix(*ground, ink, t) }
	out.Base = *ground
	if m.dark {
		out.Sky = tokens.Mix(*ground, tokens.Color{A: 255}, 0.13)
		out.Sheet, out.Panel, out.Raised, out.Hover = step(0.015), step(0.035), step(0.075), step(0.13)
		if sheet != nil {
			out.Sheet, out.Panel = *sheet, tokens.Mix(*sheet, ink, 0.02)
			out.Raised, out.Hover = tokens.Mix(*sheet, ink, 0.06), tokens.Mix(*sheet, ink, 0.115)
		}
	} else {
		white := tokens.Color{R: 255, G: 255, B: 255, A: 255}
		out.Sky = tokens.Mix(*ground, ink, 0.05)
		out.Sheet = tokens.Mix(*ground, white, 0.8)
		if sheet != nil {
			out.Sheet = *sheet
		}
		out.Panel = tokens.Mix(*ground, out.Sheet, 0.6)
		out.Raised = out.Sheet
		out.Hover = tokens.Mix(*ground, ink, 0.07)
	}
	papers := []tokens.Color{out.Base, out.Sheet, out.Panel, out.Raised}
	if worst(ink, papers) < Least {
		fixed := legible(ink, papers, extreme(papers), Good)
		if text != nil {
			*m.notes = append(*m.notes, Note{
				TR: fmt.Sprintf("%s renklerinde yazı zeminde okunmuyordu, %s yerine %s oldu.", capital(m.tr), ink.Hex(), fixed.Hex()),
				EN: fmt.Sprintf("With the %s colours the text could not be read on its ground, so %s became %s.", m.en, ink.Hex(), fixed.Hex()),
			})
		}
		ink = fixed
	} else if worst(ink, papers) < Good {
		ink = legible(ink, papers, extreme(papers), Good)
	}
	out.Text = ink
	out.Text2 = legible(tokens.Mix(ink, *ground, 0.14), papers, ink, Least+0.3)
	out.Text3 = legible(tokens.Mix(ink, *ground, 0.31), papers, ink, Least)
	out.Hairline = ink.WithAlpha(m.base.Hairline.Opacity())
	out.Border = ink.WithAlpha(m.base.Border.Opacity())
	out.Action = ink
	out.OnAction = legible(out.Sky, []tokens.Color{ink}, on(ink, out.Sky), Least)
}

// frame is the coloured line around windows; without a wish for one the hairline of Hale stays.
func (m mood) frame(out tokens.Mood) *Frame {
	c := m.given("frame")
	if c == nil {
		if m.d.Number("windows.border", 1) < 4 {
			return nil
		}
		c = &out.Accent
	}
	return &Frame{*c, tokens.Mix(out.Panel, out.Text, 0.14)}
}

// Lines returns the frame for a design without colours of its own.
func Lines(d schema.Flat, out tokens.Mood, name string) *Frame {
	return mood{name: name, d: d}.frame(out)
}

func worst(c tokens.Color, papers []tokens.Color) float64 {
	least := math.Inf(1)
	for _, p := range papers {
		least = min(least, tokens.Contrast(c, p))
	}
	return least
}

// legible moves a colour towards the ink until it can be read on every paper, and not further. When the ink itself is
// too weak it goes on to black or white, one of which can always be read.
func legible(c tokens.Color, papers []tokens.Color, ink tokens.Color, want float64) tokens.Color {
	c.A = 255
	for _, to := range []tokens.Color{ink, extreme(papers)} {
		if worst(c, papers) >= want {
			return c
		}
		for t := range 51 {
			if k := tokens.Mix(c, to, float64(t)/50); worst(k, papers) >= want {
				return k
			}
		}
	}
	return extreme(papers)
}

// extreme is black or white, whichever can be read better on all of them.
func extreme(papers []tokens.Color) tokens.Color {
	black, white := tokens.Color{A: 255}, tokens.Color{R: 255, G: 255, B: 255, A: 255}
	if worst(black, papers) > worst(white, papers) {
		return black
	}
	return white
}

// on is what can be read on a colour: the wanted ink if it can be, else black or white.
func on(back, wish tokens.Color) tokens.Color {
	if tokens.Contrast(back, wish) >= Good {
		return wish
	}
	return extreme([]tokens.Color{back})
}

func capital(s string) string {
	if s == "gece" {
		return "Gece"
	}
	return "Gündüz"
}

// Write writes a colour as tokens.json does.
func Write(c tokens.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

// Names returns a mood with the names of tokens.json.
func Names(m tokens.Mood) map[string]string {
	out := map[string]string{}
	for name, c := range map[string]tokens.Color{
		"sky": m.Sky, "base": m.Base, "sheet": m.Sheet, "panel": m.Panel, "raised": m.Raised, "hover": m.Hover,
		"text": m.Text, "text2": m.Text2, "text3": m.Text3, "bronze": m.Bronze, "accent": m.Accent, "accentText": m.AccentText,
		"onAccent": m.OnAccent, "selection": m.Selection, "ring": m.Ring, "red": m.Red, "green": m.Green, "orange": m.Orange,
		"hairline": m.Hairline, "border": m.Border, "shadow": m.Shadow, "action": m.Action, "onAction": m.OnAction,
	} {
		out[name] = Write(c)
	}
	return out
}

// Package ink writes the themes of the text editor.
package ink

import (
	"github.com/Hale-Linux/theme/tools/scheme"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// Inks are the colours for one mood, all readable on Paper.
type Inks struct {
	Mood  string // gece or gunduz
	Name  string
	Paper tokens.Color

	Text, Text2, Quiet, Accent              tokens.Color
	Red, Green, Yellow, Blue, Magenta, Cyan tokens.Color
	Selection                               tokens.Color
	dark                                    bool
}

// Both returns the inks for the night and the day. The paper is that of every list and document, so
// that the editor looks like the other windows.
func Both(t *tokens.Tokens) []Inks {
	s := scheme.Both(t)
	gece := build(t.Moods.Night, s[0])
	gece.Mood, gece.Name, gece.dark = "gece", "Hale Gece", true
	gunduz := build(t.Moods.Day, s[1])
	gunduz.Mood, gunduz.Name = "gunduz", "Hale Gündüz"
	return []Inks{gece, gunduz}
}

func build(m tokens.Mood, s scheme.Scheme) Inks {
	paper := s.View.Background
	ink := func(c tokens.Color) tokens.Color { return scheme.Readable(c, paper, m.Text, scheme.TextContrast) }
	return Inks{
		Paper: paper, Text: m.Text, Text2: ink(m.Text2), Quiet: ink(m.Text3), Accent: ink(m.AccentText),
		Red: ink(m.Red), Green: ink(m.Green), Yellow: ink(m.Orange),
		Blue: ink(tokens.Kin(m.Green, 250)), Magenta: ink(tokens.Kin(m.Red, 330)), Cyan: ink(tokens.Kin(m.Green, 200)),
		Selection: s.Selection.Background,
	}
}

// wash is the paper with a little of a colour on it.
func (i Inks) wash(c tokens.Color, t float64) tokens.Color { return tokens.Mix(i.Paper, c, t) }

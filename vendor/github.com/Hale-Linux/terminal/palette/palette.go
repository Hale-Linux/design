// Package palette makes the colours of the terminal from the tokens of the brand.
//
// Programs in a terminal know sixteen colours by number, and each number has a meaning: red is an
// error, green is good, black is a dark background, bright black is something unimportant. The
// palette keeps these meanings in both moods, and everything that is used for text can be read.
package palette

import (
	"bytes"
	"fmt"

	"github.com/Hale-Linux/brand"
)

// Text is the least contrast of anything that can be text, on the background of the window.
const Text = 4.5

// Names are the sixteen colours in the order of their numbers, without "bright".
var Names = [8]string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}

// Palette is one mood.
type Palette struct {
	File, Title    string // name of the file without its end, name for people
	Paper, Ink     brand.Color
	Cursor, Quiet  brand.Color
	Normal, Bright [8]brand.Color
	accent, soft   brand.Color
}

// Both returns night and day. The files are called as the program that switches them expects.
func Both() []Palette {
	m := brand.Load().Moods
	return []Palette{Make("gece", "Hale Gece", m.Night, m.Night.Base, true), Make("gunduz", "Hale Gündüz", m.Day, m.Day.Sheet, false)}
}

// Make derives a palette from any colours, so that the design of a person can have one as well. Everything
// that is written stays readable on the paper.
func Make(file, title string, m brand.Mood, paper brand.Color, night bool) Palette {
	ink := func(c brand.Color) brand.Color { return readable(c, paper, m.Text, Text) }
	p := Palette{File: file, Title: title, Paper: paper, Ink: m.Text, Cursor: ink(m.AccentText), Quiet: ink(m.Text3),
		accent: ink(m.AccentText), soft: m.Text2}
	p.Normal = [8]brand.Color{{}, ink(m.Red), ink(m.Green), ink(m.Orange),
		ink(kin(m.Green, 252, 1.3)), ink(kin(m.Red, 330, 1)), ink(kin(m.Green, 203, 1.3)), {}}
	for i := 1; i < 7; i++ {
		p.Bright[i] = mix(p.Normal[i], m.Text, 0.35)
	}
	// Suggestions and comments: as quiet as text may be, so that they are not taken for what was typed.
	p.Bright[0] = readable(mix(paper, m.Text, 0.4), paper, m.Text, Text+0.1)
	if night {
		p.Normal[0], p.Normal[7], p.Bright[7] = m.Raised, m.Text2, m.Text
		return p
	}
	// By day text in "white" would vanish: many programs write in it and think of a dark window.
	p.Normal[0], p.Normal[7], p.Bright[7] = m.Text, m.Text2, m.Text3
	return p
}

// wash is the paper with a little of a colour on it.
func (p Palette) wash(c brand.Color, t float64) brand.Color { return mix(p.Paper, c, t) }

// Alacritty writes the palette as a file that Alacritty imports.
func (p Palette) Alacritty() []byte {
	var b bytes.Buffer
	pair := func(group string, fg, bg brand.Color) {
		fmt.Fprintf(&b, "\n[colors.%s]\nforeground = %q\nbackground = %q\n", group, fg.Hex(), bg.Hex())
	}
	fmt.Fprintf(&b, "# %s. Written by hale-terminal from tokens.json: do not edit.\n", p.Title)
	pair("primary", p.Ink, p.Paper)
	fmt.Fprintf(&b, "dim_foreground = %q\n", p.Quiet.Hex())
	fmt.Fprintf(&b, "\n[colors.cursor]\ntext = %q\ncursor = %q\n", p.Paper.Hex(), p.Cursor.Hex())
	fmt.Fprintf(&b, "\n[colors.vi_mode_cursor]\ntext = %q\ncursor = %q\n", p.Paper.Hex(), p.soft.Hex())
	fmt.Fprintf(&b, "\n[colors.selection]\ntext = \"CellForeground\"\nbackground = %q\n", p.Selection().Hex())
	pair("search.matches", p.Ink, p.Selection())
	pair("search.focused_match", p.Paper, p.accent)
	pair("hints.start", p.Paper, p.accent)
	pair("hints.end", p.Ink, p.Selection())
	pair("line_indicator", p.Paper, p.soft)
	pair("footer_bar", p.Ink, p.wash(p.Ink, 0.1))
	for i, set := range [][8]brand.Color{p.Normal, p.Bright} {
		fmt.Fprintf(&b, "\n[colors.%s]\n", [2]string{"normal", "bright"}[i])
		for n, c := range set {
			fmt.Fprintf(&b, "%s = %q\n", Names[n], c.Hex())
		}
	}
	return b.Bytes()
}

// Selection is the background of selected text; the text keeps its own colour on it.
func (p Palette) Selection() brand.Color { return p.wash(p.accent, 0.2) }

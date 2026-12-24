// Package scheme turns the tokens into KDE colour schemes, the files that decide the colours of
// every Qt and KDE program, of the Plasma style and, through kde-gtk-config, of GTK programs.
package scheme

import (
	"bytes"
	"fmt"

	"github.com/Hale-Linux/theme/tools/tokens"
)

// Contrast that text and marks must keep on their background.
const (
	TextContrast = 4.5
	MarkContrast = 3.0
)

// Set is one of KDE's colour sets.
type Set struct {
	Background, Alternate                                    tokens.Color
	Text, Inactive, Active, Link, Visited, Bad, Notice, Good tokens.Color
	Focus, Hover                                             tokens.Color
}

// Scheme is one colour scheme.
type Scheme struct {
	ID, Name, NameTR string
	Dark             bool

	Window, View, Button, Selection, Tooltip, Header, HeaderInactive, Complementary Set

	// Frame colours the line around the window in use, and FrameInactive that around the others. Hale has
	// none; the design of a person can (see the repository design).
	Frame, FrameInactive *tokens.Color
}

// Both returns the night and the day scheme.
func Both(t *tokens.Tokens) []Scheme {
	night, day := t.Moods.Night, t.Moods.Day
	gece := build(night, night)
	gece.ID, gece.Name, gece.NameTR, gece.Dark = "HaleGece", "Hale Night", "Hale Gece", true
	gunduz := build(day, night)
	gunduz.ID, gunduz.Name, gunduz.NameTR = "HaleGunduz", "Hale Day", "Hale Gündüz"
	return []Scheme{gece, gunduz}
}

func build(m, night tokens.Mood) Scheme {
	view, alternate := m.Base, m.Sheet
	if m.Sheet.Luminance() > 0.5 { // by day pages are white and the frame around them is cream
		view, alternate = m.Sheet, tokens.Mix(m.Sheet, m.Panel, 0.6)
	}
	s := Scheme{
		Window:        on(m, m.Panel, m.Raised),
		View:          on(m, view, alternate),
		Button:        on(m, m.Raised, m.Hover),
		Tooltip:       on(m, m.Sheet, m.Panel),
		Header:        on(m, m.Panel, m.Sheet),
		Complementary: on(night, night.Base, night.Panel),
	}
	if m.Panel.Luminance() > 0.5 {
		s.Window.Alternate = tokens.Mix(m.Panel, m.Hover, 0.35)
	}
	// Nothing in KDE marks a tip with a decoration; the Plasma style finds the colour of the ring there.
	s.Tooltip.Hover = m.Ring
	s.HeaderInactive = s.Header
	s.HeaderInactive.Text = m.Text3
	s.HeaderInactive.Active = m.Text2
	s.Selection = selection(m, view)
	return s
}

// on is the common shape: the same ink on another paper.
func on(m tokens.Mood, paper, alternate tokens.Color) Set {
	return Set{
		Background: paper, Alternate: alternate,
		Text: m.Text, Inactive: m.Text3, Active: m.AccentText, Link: m.AccentText, Visited: visited(m, paper),
		Bad: m.Red, Notice: m.Orange, Good: m.Green,
		Focus: m.Accent, Hover: m.Bronze,
	}
}

func visited(m tokens.Mood, paper tokens.Color) tokens.Color {
	return Readable(tokens.Mix(m.AccentText, m.Text3, 0.5), paper, m.Text, TextContrast)
}

// selection is the strongest bronze on which the normal text can still be read well. KDE uses this
// one colour for selected rows and also for progress, sliders and ticks, so it cannot be as faint as
// the selection of the drafts; the Plasma style, which has its own shapes, thins it out.
func selection(m tokens.Mood, paper tokens.Color) Set {
	back := paper
	for t := range 101 {
		c := tokens.Mix(paper, m.Bronze, float64(t)/100)
		if tokens.Contrast(c, m.Text) < TextContrast+0.15 {
			break
		}
		back = c
	}
	ink := func(c tokens.Color) tokens.Color { return Readable(c, back, m.Text, TextContrast) }
	return Set{
		Background: back, Alternate: tokens.Mix(back, paper, 0.35),
		Text: m.Text, Inactive: ink(m.Text2), Active: m.Text, Link: ink(m.AccentText), Visited: ink(m.Text3),
		Bad: ink(m.Red), Notice: ink(m.Orange), Good: ink(m.Green),
		Focus: m.Text, Hover: m.Text,
	}
}

// Readable moves c towards ink until it reaches the wanted contrast on paper.
func Readable(c, paper, ink tokens.Color, want float64) tokens.Color {
	for t := range 20 {
		if m := tokens.Mix(c, ink, float64(t)/20); tokens.Contrast(m, paper) >= want {
			return m
		}
	}
	return ink
}

// FrameContrast is how far lines around fields and between parts stand out from their background,
// from 0 to 1. Breeze, Kirigami and the Plasma style all use it; the default of KDE is 0.2.
const FrameContrast = 0.17

// File writes the .colors file.
func (s Scheme) File() []byte {
	return fmt.Appendf(nil, `# Generated from tokens.json by tools/halegen. Do not edit.
[General]
ColorScheme=%s
Name=%s
Name[tr]=%s
shadeSortColumn=true
%s`, s.ID, s.Name, s.NameTR, s.Colors())
}

// Colors writes the groups that KDE also keeps in kdeglobals: everything but the name.
func (s Scheme) Colors() []byte {
	var b bytes.Buffer
	b.WriteString("\n" + s.effects())
	for _, g := range s.Sets() {
		fmt.Fprintf(&b, "\n[Colors:%s]\n%s", g.Name, g.Set.lines())
	}
	b.WriteString("\n" + s.extra())
	return b.Bytes()
}

// NamedSet is a set together with the name of its group.
type NamedSet struct {
	Name string
	Set  Set
}

// Sets returns all sets in the order of the file.
func (s Scheme) Sets() []NamedSet {
	return []NamedSet{
		{"Button", s.Button}, {"Complementary", s.Complementary}, {"Header", s.Header},
		{"Header][Inactive", s.HeaderInactive}, {"Selection", s.Selection}, {"Tooltip", s.Tooltip},
		{"View", s.View}, {"Window", s.Window},
	}
}

func (s Set) lines() string {
	var b bytes.Buffer
	for _, l := range []struct {
		key string
		c   tokens.Color
	}{
		{"BackgroundAlternate", s.Alternate}, {"BackgroundNormal", s.Background},
		{"DecorationFocus", s.Focus}, {"DecorationHover", s.Hover},
		{"ForegroundActive", s.Active}, {"ForegroundInactive", s.Inactive}, {"ForegroundLink", s.Link},
		{"ForegroundNegative", s.Bad}, {"ForegroundNeutral", s.Notice}, {"ForegroundNormal", s.Text},
		{"ForegroundPositive", s.Good}, {"ForegroundVisited", s.Visited},
	} {
		fmt.Fprintf(&b, "%s=%s\n", l.key, l.c.CSV())
	}
	return b.String()
}

// effects says how switched-off things look (their text fades, nothing else) and that the selection
// of a window in the background steps back.
func (s Scheme) effects() string {
	return fmt.Sprintf(`[ColorEffects:Disabled]
ChangeSelectionColor=false
Color=%s
ColorAmount=0
ColorEffect=0
ContrastAmount=0.55
ContrastEffect=1
Enable=true
IntensityAmount=0
IntensityEffect=0

[ColorEffects:Inactive]
ChangeSelectionColor=true
Color=%s
ColorAmount=0
ColorEffect=0
ContrastAmount=0
ContrastEffect=0
Enable=false
IntensityAmount=0
IntensityEffect=0
`, s.Window.Background.CSV(), s.Window.Background.CSV())
}

// extra writes the groups that are not colour sets. KDE works out shades of the window colour for frames
// and for the paper behind pictures and documents. With contrast 0 they stay next to that colour; more
// would make them brown by day.
func (s Scheme) extra() string {
	frame := ""
	if s.Frame != nil && s.FrameInactive != nil {
		frame = "frame=" + s.Frame.CSV() + "\ninactiveFrame=" + s.FrameInactive.CSV() + "\n"
	}
	return fmt.Sprintf(`[KDE]
contrast=0
frameContrast=%s

[WM]
activeBackground=%s
activeBlend=%s
activeForeground=%s
inactiveBackground=%s
inactiveBlend=%s
inactiveForeground=%s
%s`, tokens.Number(FrameContrast),
		s.Header.Background.CSV(), s.Header.Background.CSV(), s.Header.Text.CSV(),
		s.HeaderInactive.Background.CSV(), s.HeaderInactive.Background.CSV(), s.HeaderInactive.Text.CSV(), frame)
}

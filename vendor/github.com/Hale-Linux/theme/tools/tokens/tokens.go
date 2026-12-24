// Package tokens reads tokens.json, the colours and sizes of Hale's visual identity, and does the
// colour arithmetic the generators need.
//
// tokens.json is a copy of the file in the brand repository; `make check` compares the two when both
// repositories lie side by side.
package tokens

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

//go:embed tokens.json
var raw []byte

// Raw returns the bytes of tokens.json.
func Raw() []byte { return bytes.Clone(raw) }

// Color is an sRGB colour with straight alpha.
type Color struct{ R, G, B, A uint8 }

// Parse reads #RRGGBB or #RRGGBBAA.
func Parse(s string) (Color, error) {
	if (len(s) != 7 && len(s) != 9) || s[0] != '#' {
		return Color{}, fmt.Errorf("%q is not #RRGGBB or #RRGGBBAA", s)
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return Color{}, fmt.Errorf("%q is not a colour: %w", s, err)
	}
	if len(s) == 7 {
		v = v<<8 | 0xff
	}
	return Color{uint8(v >> 24), uint8(v >> 16), uint8(v >> 8), uint8(v)}, nil
}

// UnmarshalText lets encoding/json fill colours.
func (c *Color) UnmarshalText(b []byte) error {
	v, err := Parse(string(b))
	if err == nil {
		*c = v
	}
	return err
}

// Hex returns the colour without its alpha, as #rrggbb.
func (c Color) Hex() string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// CSV returns the colour without its alpha the way KConfig writes it: r,g,b.
func (c Color) CSV() string { return fmt.Sprintf("%d,%d,%d", c.R, c.G, c.B) }

// Opacity returns the alpha as a number from 0 to 1.
func (c Color) Opacity() float64 { return float64(c.A) / 255 }

// RGBA returns the colour as CSS rgba().
func (c Color) RGBA() string {
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.R, c.G, c.B, Number(c.Opacity()))
}

// WithAlpha returns the same colour with another opacity.
func (c Color) WithAlpha(a float64) Color {
	c.A = uint8(math.Round(min(max(a, 0), 1) * 255))
	return c
}

// Over returns the opaque colour that is seen when c lies on back.
func (c Color) Over(back Color) Color { return Mix(back, c, c.Opacity()) }

// Mix goes from a (t = 0) to b (t = 1), in the same way KColorUtils and SVG renderers do it: on the
// encoded values. The result is opaque.
func Mix(a, b Color, t float64) Color {
	f := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return Color{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

// Luminance is the relative luminance of WCAG 2.
func (c Color) Luminance() float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// Contrast is the WCAG 2 contrast ratio of two opaque colours, 1 to 21.
func Contrast(a, b Color) float64 {
	x, y := a.Luminance(), b.Luminance()
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

// Number writes a float without trailing zeros and with at most three decimals.
func Number(v float64) string {
	return strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64)
}

// Mood is one palette.
type Mood struct {
	Sky, Base, Sheet, Panel, Raised, Hover Color
	Text, Text2, Text3                     Color
	Bronze, Accent, AccentText, OnAccent   Color
	Selection, Ring, Red, Green, Orange    Color
	Hairline, Border, Shadow               Color
	Action, OnAction                       Color
}

// Tokens is the part of tokens.json that this repository uses.
type Tokens struct {
	Moods struct{ Night, Day Mood }
	Fonts struct{ Heading, Text, Mono string }
	Line  struct{ Rest, Focus, Hairline float64 }
	// Radius is the only corner radius there is.
	Radius float64
	Motion struct{ Quick, Normal, Slow float64 }
}

// Load returns the tokens.
func Load() (*Tokens, error) {
	var t Tokens
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("tokens.json: %w", err)
	}
	zero := Color{}
	for name, m := range map[string]Mood{"night": t.Moods.Night, "day": t.Moods.Day} {
		if m.Panel == zero || m.Text == zero || m.Accent == zero || m.OnAction == zero {
			return nil, fmt.Errorf("tokens.json: the %s palette is incomplete", name)
		}
	}
	if t.Fonts.Text == "" || t.Radius <= 0 || t.Line.Focus <= t.Line.Rest {
		return nil, fmt.Errorf("tokens.json: fonts, radius or line are missing")
	}
	return &t, nil
}

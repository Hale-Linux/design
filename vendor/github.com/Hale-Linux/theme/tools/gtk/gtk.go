// Package gtk writes the colours of Hale for programs made with GTK 4 and libadwaita.
//
// Such programs ask the desktop only for "dark or light" and for one of nine accents. The rest is their
// own, but their colours are variables, and GTK reads gtk.css from the settings of the person. Both moods
// are in one file: a program that is already open changes with the desktop without reading it again.
package gtk

import (
	"fmt"
	"strings"

	"github.com/Hale-Linux/theme/tools/tokens"
)

// Mark is the first line of the file. hale-mood replaces a file that begins with it and no other, so its
// words must stay as they are.
const Mark = "/* Hale's colours for GTK 4, put here by hale-mood. Remove this line to keep a file of your own. */"

// Import is the line that KDE adds to the same file. The theme "Breeze" for GTK 4 takes its colours from
// there, so it belongs in the file in any case.
const Import = "@import 'colors.css';"

// Pair is a colour and what is written on it.
type Pair struct {
	Name     string
	Back, On tokens.Color
}

// Pairs returns the surfaces of a mood, the way the windows of KDE programs have them.
func Pairs(m tokens.Mood) []Pair {
	return []Pair{
		{"window", m.Panel, m.Text}, {"view", m.Base, m.Text}, {"headerbar", m.Panel, m.Text},
		{"sidebar", m.Panel, m.Text}, {"secondary-sidebar", m.Panel, m.Text},
		{"card", m.Raised, m.Text}, {"dialog", m.Sheet, m.Text}, {"popover", m.Sheet, m.Text},
		{"thumbnail", m.Raised, m.Text},
		{"accent", m.Accent, m.OnAccent}, {"destructive", m.Red, m.OnAccent}, {"error", m.Red, m.OnAccent},
		{"success", m.Green, m.OnAccent}, {"warning", m.Orange, m.OnAccent},
	}
}

// CSS returns the whole file.
func CSS(t *tokens.Tokens) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", Mark)
	// Without these conditions an old GTK, which does not know them, would mix the moods. So it reads none.
	mood(&b, "dark", t, t.Moods.Night)
	mood(&b, "light", t, t.Moods.Day)
	fmt.Fprintf(&b, "\n%s\n", Import)
	return []byte(b.String())
}

func mood(b *strings.Builder, name string, t *tokens.Tokens, m tokens.Mood) {
	set := func(key, value string) { fmt.Fprintf(b, "    --%s: %s;\n", key, value) }
	fmt.Fprintf(b, "\n@media (prefers-color-scheme: %s) {\n  :root {\n", name)
	for _, p := range Pairs(m) {
		set(p.Name+"-bg-color", p.Back.Hex())
		set(p.Name+"-fg-color", p.On.Hex())
	}
	// The same names without "bg": the colour as text on a window.
	set("accent-color", m.AccentText.Hex())
	set("destructive-color", m.Red.Hex())
	set("error-color", m.Red.Hex())
	set("success-color", m.Green.Hex())
	set("warning-color", m.Orange.Hex())
	for _, part := range []string{"headerbar", "sidebar", "secondary-sidebar"} {
		set(part+"-backdrop-color", m.Panel.Hex())
		set(part+"-border-color", m.Hairline.RGBA())
		set(part+"-shade-color", m.Hairline.RGBA())
	}
	set("headerbar-darker-shade-color", m.Hairline.RGBA())
	set("card-shade-color", m.Hairline.RGBA())
	set("popover-shade-color", m.Hairline.RGBA())
	set("shade-color", m.Hairline.RGBA())
	set("window-radius", tokens.Number(t.Radius)+"px")
	b.WriteString("  }\n}\n")
}

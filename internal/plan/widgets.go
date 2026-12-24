package plan

import (
	"os"
	"path/filepath"

	"github.com/Hale-Linux/design/internal/colour"
	"github.com/Hale-Linux/design/internal/widget"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// Widget is an entry of look.json.
type Widget struct {
	ID     string      `json:"id"`
	Hash   string      `json:"hash"`
	Path   string      `json:"path"`
	Title  colour.Note `json:"title"`
	Anchor string      `json:"anchor"`
	X      float64     `json:"x"`
	Y      float64     `json:"y"`
	Width  float64     `json:"width"`
	Height float64     `json:"height"`
	Layer  string      `json:"layer"`
	Hidden bool        `json:"hidden"`
	Form   colour.Form `json:"form"`
}

// Widgets is where the files of the widgets lie, each version under the hash of its content.
func (w World) Widgets() string { return filepath.Join(w.Data, "hale/design/widgets") }

// Title is what a widget is called: its own words, or its name.
func (w World) Title(name, hash string) (colour.Note, bool) {
	title := colour.Note{TR: name, EN: name}
	raw, err := os.ReadFile(filepath.Join(w.Widgets(), hash, "widget.json"))
	if err != nil || hash == "" {
		return title, false
	}
	if a, err := widget.Words(raw); err == nil && a.Title.TR != "" {
		title = a.Title
	}
	return title, true
}

func (m *maker) widgets() []Widget {
	var out []Widget
	for _, name := range m.d.Widgets() {
		at := "widgets." + name
		hash := m.d.Text(at+".source", "")
		title, there := m.Title(name, hash)
		if !there {
			continue
		}
		v := Widget{ID: name, Hash: hash, Path: filepath.Join(m.Widgets(), hash), Title: title,
			Anchor: m.d.Text(at+".anchor", "top-right"), X: m.d.Number(at+".x", 24), Y: m.d.Number(at+".y", 24),
			Layer: m.d.Text(at+".layer", "desktop"), Hidden: m.d.Yes(at+".hidden", false)}
		v.Width, v.Height = m.d.Size(name)
		behind := colour.Anything
		if v.Layer == "desktop" {
			behind = m.behind()
		}
		v.Form = colour.Surface(m.d, at, m.moods, m.tokens.Radius, behind)
		out = append(out, v)
	}
	return out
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

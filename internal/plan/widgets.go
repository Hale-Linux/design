package plan

import (
	"os"
	"path/filepath"

	"github.com/Hale-Linux/design/internal/colour"
	"github.com/Hale-Linux/design/internal/widget"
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
	Allows []string    `json:"allows,omitempty"` // what it wishes for, not what it was given
	Form   colour.Form `json:"form"`
}

// Widgets is where the files of the widgets lie, each version under the hash of its content.
func (w World) Widgets() string { return filepath.Join(w.Data, "hale/design/widgets") }

// About is what a version of a widget says about itself.
func (w World) About(hash string) (widget.About, bool) {
	raw, err := os.ReadFile(filepath.Join(w.Widgets(), hash, "widget.json"))
	if err != nil || hash == "" {
		return widget.About{}, false
	}
	a, _ := widget.Words(raw) // what cannot be read stays empty
	return a, true
}

// Title is what a widget is called: its own words, or its name.
func (w World) Title(name, hash string) (colour.Note, bool) {
	title := colour.Note{TR: name, EN: name}
	a, there := w.About(hash)
	if a.Title.TR != "" {
		title = a.Title
	}
	return title, there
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
		about, _ := m.About(hash)
		v.Allows = about.Allows
		v.Width, v.Height = m.d.Size(name)
		behind := colour.Anything
		if v.Layer == "desktop" {
			behind = m.behind()
		}
		v.Form = colour.Surface(m.d, at, m.moods, colour.Plain{Radius: m.tokens.Radius, Border: 1, Ground: "sheet"}, behind)
		out = append(out, v)
	}
	return out
}

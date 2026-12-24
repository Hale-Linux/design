package app

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
)

// Ready is a design in /usr/share/hale/designs: a design with words about it.
type Ready struct {
	Title  Note           `json:"title"`
	About  Note           `json:"about"`
	Design map[string]any `json:"design"`
	// widgets is the folder with those that it brings, one folder for each.
	widgets string
}

// Listed is an entry of `list`.
type Listed struct {
	Name    string `json:"name"`
	Title   Note   `json:"title"`
	About   *Note  `json:"about,omitempty"`
	Source  string `json:"source"` // hale or own
	Present bool   `json:"present,omitempty"`
	// Preview is enough for a small picture: the finished values.
	Preview *plan.Look `json:"preview"`
	Mood    string     `json:"mood"` // the mood that shows it best
}

var savedName = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} _.()-]{0,59}$`)

func (a *App) savedDir() string { return filepath.Join(a.World.Config, "hale/designs") }

// personal are choices that belong to the person and not to a look.
func personal(p string) bool {
	return strings.HasPrefix(p, "keys.") || strings.HasPrefix(p, "widgets.") || p == "fonts.scale" || p == "cursor.size" || p == "strip.apps"
}

// Save keeps the present design under a name.
func (a *App) Save(name string) (Answer, error) {
	if !savedName.MatchString(name) || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return refuse(schema.Problem{Field: "name", Text: "a name has 1 to 60 letters, digits, spaces, - or _, and begins with a letter or a digit"}), nil
	}
	if _, ok := a.ready(name); ok {
		return refuse(schema.Problem{Field: "name", Text: "a design that comes with Hale has this name; choose another one"}), nil
	}
	d, _, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	raw, err := pretty(withVersion(d))
	if err != nil {
		return Answer{}, err
	}
	if err := os.MkdirAll(a.savedDir(), 0o700); err != nil {
		return Answer{}, err
	}
	if err := put(filepath.Join(a.savedDir(), name+".json"), raw); err != nil {
		return Answer{}, err
	}
	return Answer{OK: true, Text: &Note{TR: "Görünüm “" + name + "” adıyla saklandı.", EN: "The look was kept as “" + name + "”."}}, nil
}

func (a *App) ready(name string) (Ready, bool) {
	var r Ready
	if !savedName.MatchString(name) {
		return r, false
	}
	for _, d := range a.World.Shared {
		if raw, err := os.ReadFile(filepath.Join(d, "hale/designs", name+".json")); err == nil && json.Unmarshal(raw, &r) == nil {
			r.widgets = filepath.Join(d, "hale/designs", name+".widgets")
			return r, true
		}
	}
	return r, false
}

// Load puts a design in the place of the present one. What belongs to the person and not to a look stays when the design
// says nothing about it: shortcuts, the size of text and pointer, the applications on the strip.
func (a *App) Load(name string, dry bool) (Answer, error) {
	raw, title, shipped, err := a.open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return refuse(schema.Problem{Field: "name", Text: "there is no design with this name; `list` shows all of them"}), nil
	}
	if err != nil {
		return refuse(schema.Problem{Field: "name", Text: err.Error()}), nil
	}
	part, bad := schema.Check(raw)
	if len(bad) > 0 {
		return refuse(bad...), nil
	}
	// Icons are no reason to refuse a whole design: an older system may not have those that it names.
	if n := part.Text("icons", ""); n != "" && !a.World.HasIcons(n) {
		delete(part, "icons")
	}
	before, _, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	files, notes := a.arrive(before, part, name, shipped)
	stays := schema.Flat{}
	for p, v := range before {
		widget, _, ok := schema.Widget(p)
		if ok && (before["widgets."+widget+".design"] != nil || part["widgets."+widget+".source"] != nil) {
			continue // it came with another design, or this one has it too
		}
		if personal(p) {
			stays[p] = v
		}
	}
	notes = append(notes, tooMany(stays, part)...)
	if !dry {
		for _, f := range files {
			if err := f.Keep(a.World.Widgets()); err != nil {
				return Answer{}, err
			}
		}
	}
	ans, err := a.lay(before, part, want{design: stays.Lay(part), kind: "load", name: title, dry: dry})
	ans.Notes = append(ans.Notes, notes...)
	return ans, err
}

// open reads a design. The third result is the folder of the widgets that a ready one brings.
func (a *App) open(name string) (schema.Flat, Note, string, error) {
	if !savedName.MatchString(name) {
		return nil, Note{}, "", fs.ErrNotExist
	}
	if r, ok := a.ready(name); ok {
		d, err := flat(r.Design)
		return d, r.Title, r.widgets, err
	}
	f, err := os.Open(filepath.Join(a.savedDir(), name+".json"))
	if err != nil {
		return nil, Note{}, "", err
	}
	defer f.Close()
	d, err := schema.Read(f)
	return d, Note{TR: name, EN: name}, "", err
}

// List shows the designs that can be loaded, those of the person first.
func (a *App) List() (any, error) {
	now, _, done, err := a.begin()
	if err != nil {
		return nil, err
	}
	defer done()
	out := []Listed{}
	add := func(name, source string, title Note, about *Note, d schema.Flat) {
		d, bad := schema.Check(d)
		if len(bad) > 0 || len(schema.Whole(d)) > 0 {
			return
		}
		t, bad, err := plan.Make(a.World, full(d))
		if err != nil || len(bad) > 0 {
			return
		}
		mood := d.Text("look", "")
		if mood != "day" && mood != "night" {
			mood, _ = a.mood()
		}
		same := len(now) > 0 && !slices.ContainsFunc(schema.Changed(d, now), func(p string) bool { return !personal(p) && p != "look" })
		out = append(out, Listed{Name: name, Title: title, About: about, Source: source, Present: same, Preview: t.Look, Mood: mood})
	}
	own, _ := filepath.Glob(a.savedDir() + "/*.json")
	slices.Sort(own)
	for _, p := range own {
		name := strings.TrimSuffix(filepath.Base(p), ".json")
		if d, title, _, err := a.open(name); err == nil {
			add(name, "own", title, nil, d)
		}
	}
	seen := map[string]bool{}
	for _, dir := range a.World.Shared {
		files, _ := filepath.Glob(filepath.Join(dir, "hale/designs/*.json"))
		slices.Sort(files)
		for _, p := range files {
			name := strings.TrimSuffix(filepath.Base(p), ".json")
			r, ok := a.ready(name)
			if !ok || seen[name] {
				continue
			}
			seen[name] = true
			if d, err := flat(r.Design); err == nil {
				add(name, "hale", r.Title, &r.About, d)
			}
		}
	}
	return map[string]any{"ok": true, "designs": out}, nil
}

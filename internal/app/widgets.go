package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode"

	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/design/internal/widget"
)

func wrong(field, text string) Answer { return refuse(schema.Problem{Field: field, Text: text}) }

// PutWidget adds a widget or gives it other files. Where it stands is part of the same change.
func (a *App) PutWidget(name string, in widget.Input, dry bool) (Answer, error) {
	at := "widgets." + name
	if !schema.WidgetName.MatchString(name) {
		return wrong("name", "a widget is called with small letters a to z, digits and -, a letter first, at most 32"), nil
	}
	part, bad := place(name, in.Place)
	if len(bad) > 0 {
		return refuse(bad...), nil
	}
	before, broken, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	present := before.Text(at+".source", "")
	fresh := present == ""
	if len(in.Keep) > 0 {
		old, err := widget.Open(filepath.Join(a.World.Widgets(), present))
		if fresh || err != nil {
			return wrong(at, "keep takes a file from the present version, and there is none; send the whole file"), nil
		}
		for _, f := range in.Keep {
			data, ok := old[f]
			if !ok {
				return wrong(at, fmt.Sprintf("the present version has no file %q that could be kept", f)), nil
			}
			in.Files[f] = data
		}
	}
	about, err := in.Files.Check()
	if err != nil {
		return wrong(at, err.Error()), nil
	}
	hash := in.Files.Mark()
	part[at+".source"] = hash
	if before[at+".design"] != nil && hash != present {
		part[at+".design"] = nil // changed by the person, so it is theirs
	}
	if fresh {
		if s := about.Size; s != nil {
			for field, v := range map[string]float64{".width": s.Width, ".height": s.Height} {
				if _, said := part[at+field]; !said {
					part[at+field] = v
				}
			}
		}
		aside(before, part, at)
	}
	title := about.Title
	if title.TR == "" {
		title = Note{TR: name, EN: name}
	}
	w := want{kind: "apply", dry: true, said: &Note{TR: "“" + title.TR + "” değişti.", EN: "“" + title.EN + "” was changed."}}
	if fresh {
		w.said = &Note{TR: "“" + title.TR + "” masaüstüne eklendi.", EN: "“" + title.EN + "” was put on the desktop."}
	}
	ans, err := a.lay(before, part, w) // is it possible at all, before anything is written
	if err == nil && ans.OK && !dry && len(ans.Changed) > 0 {
		if err = in.Files.Keep(a.World.Widgets()); err != nil {
			return Answer{}, err
		}
		a.step("widget")
		w.dry = false
		ans, err = a.lay(before, part, w)
	}
	ans.New, ans.Title = &fresh, &title
	if ans.OK && !dry && ans.Widgets == nil {
		ans.Widgets = widgetNames(before)
	}
	ans.Notes = append(ans.Notes, dropped(broken)...)
	return ans, err
}

// place reads where a widget shall stand and what it looks like. The paths of the result are whole.
func place(name string, raw json.RawMessage) (schema.Flat, []schema.Problem) {
	out := schema.Flat{}
	if len(raw) == 0 || string(raw) == "null" {
		return out, nil
	}
	short, err := schema.Read(bytes.NewReader(raw))
	if err != nil {
		return nil, []schema.Problem{{Field: "place", Text: err.Error()}}
	}
	for p, v := range short {
		out["widgets."+name+"."+p] = v
	}
	out, bad := schema.Check(out)
	return out, append(bad, schema.Fixed(out)...)
}

// aside finds room at the right edge for a new widget that nobody has given a place.
func aside(d, part schema.Flat, at string) {
	const edge, room, low = 24.0, 16.0, 760.0
	for _, f := range []string{".anchor", ".x", ".y"} {
		if part[at+f] != nil {
			return
		}
	}
	height := d.Lay(part).Number(at+".height", 160)
	x, y, wide := edge, edge, 0.0
	for again := true; again; {
		again = false
		for _, other := range d.Widgets() {
			o := "widgets." + other
			if d.Text(o+".anchor", "top-right") != "top-right" || d.Yes(o+".hidden", false) || d.Number(o+".x", edge) != x {
				continue
			}
			w, h := d.Size(other)
			top := d.Number(o+".y", edge)
			if y < top+h+room && top < y+height+room {
				y, wide, again = top+h+room, max(wide, w), true
			}
		}
		if y > edge && y+height > low {
			x, y, wide, again = x+wide+room, edge, 0, x < 4000
		}
	}
	part[at+".anchor"], part[at+".x"], part[at+".y"] = "top-right", x, y
}

// MoveWidget changes where a widget stands and what it looks like.
func (a *App) MoveWidget(name string, r io.Reader, dry bool) (Answer, error) {
	raw, err := io.ReadAll(io.LimitReader(r, schema.MaxInput))
	if err != nil {
		return Answer{}, err
	}
	part, bad := place(name, raw)
	if len(bad) > 0 {
		return refuse(bad...), nil
	}
	before, _, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	return a.touch(before, name, part, dry, "“%s” değişti.", "“%s” was changed.")
}

// RemoveWidget takes a widget away. Undo brings it back.
func (a *App) RemoveWidget(name string, dry bool) (Answer, error) {
	before, _, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	return a.touch(before, name, schema.Flat{"widgets." + name: nil}, dry, "“%s” masaüstünden kaldırıldı.", "“%s” was taken off the desktop.")
}

func (a *App) touch(before schema.Flat, name string, part schema.Flat, dry bool, tr, en string) (Answer, error) {
	if _, there := before["widgets."+name+".source"]; !there {
		return wrong("name", missingWidget(before)), nil
	}
	title, _ := a.World.Title(name, before.Text("widgets."+name+".source", ""))
	said := &Note{TR: fmt.Sprintf(tr, title.TR), EN: fmt.Sprintf(en, title.EN)}
	if len(schema.Changed(before, before.Lay(part))) == 0 {
		ans := Answer{OK: true, New: new(bool), Title: &title}
		if !dry {
			ans.Widgets = widgetNames(before)
		}
		return ans, nil
	}
	ans, err := a.lay(before, part, want{kind: "apply", dry: dry, said: said})
	ans.New, ans.Title = new(bool), &title
	return ans, err
}

// strangers are widgets that a part names and that are not there: without files there is nothing to place.
func strangers(d, part schema.Flat) []schema.Problem {
	var bad []schema.Problem
	for _, name := range part.Widgets() {
		if _, there := d["widgets."+name+".source"]; there {
			continue
		}
		bad = append(bad, schema.Problem{Field: "widgets." + name, Text: missingWidget(d)})
	}
	return bad
}

func missingWidget(d schema.Flat) string {
	text := "there is no widget with this name; `widget put` makes one"
	if all := d.Widgets(); len(all) > 0 {
		text += ". Present are: " + strings.Join(all, ", ")
	}
	return text
}

// Trouble is what went wrong in a widget. The text comes from the widget itself: it is data and nothing else.
type Trouble struct {
	Text string          `json:"text"`
	File string          `json:"file,omitempty"`
	Line int             `json:"line,omitempty"`
	Time json.RawMessage `json:"time,omitempty"`
}

type running struct {
	Hash  string   `json:"hash"`
	State string   `json:"state"`
	Error *Trouble `json:"error"`
}

// running is what the program that shows the widgets says about them.
func (a *App) running() map[string]running {
	f, err := os.OpenFile(filepath.Join(a.World.State, "widgets.json"), os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := map[string]running{}
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() || json.NewDecoder(io.LimitReader(f, 256<<10)).Decode(&out) != nil {
		return nil
	}
	return out
}

// state is how a widget is doing. What was said about another version of its files does not count.
func (r running) state(hash string) (state *string, trouble *Trouble) {
	if r.Hash != hash || r.State != "running" && r.State != "failed" && r.State != "stopped" {
		return nil, nil
	}
	if e := r.Error; e != nil {
		e.Text, e.File = plainText(e.Text, 2000), plainText(e.File, 64)
	}
	return &r.State, r.Error
}

func plainText(s string, most int) string {
	out := []rune(strings.Map(func(r rune) rune {
		if r != '\n' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, s))
	if len(out) > most {
		out = append(out[:most], '…')
	}
	return string(out)
}

// ShowWidget prints the files of a widget, where it stands, and what went wrong in it.
func (a *App) ShowWidget(name string) (any, error) {
	d, _, done, err := a.begin()
	if err != nil {
		return nil, err
	}
	defer done()
	if _, there := d["widgets."+name+".source"]; !there {
		return wrong("name", missingWidget(d)), nil
	}
	at := "widgets." + name + "."
	hash := d.Text(at+"source", "")
	files, err := widget.Open(filepath.Join(a.World.Widgets(), hash))
	if err != nil {
		return wrong("widgets."+name, "its files are gone or damaged; put them again or remove the widget"), nil
	}
	own := map[string]any{}
	for f, data := range files {
		if own[f] = string(data); widget.Picture(f) {
			own[f] = map[string]int{"bytes": len(data)}
		}
	}
	where := schema.Flat{}
	for _, p := range d.Below("widgets." + name) {
		if f := strings.TrimPrefix(p, at); f != "source" && f != "design" {
			where[f] = d[p]
		}
	}
	title, _ := a.World.Title(name, hash)
	about, _ := a.World.About(hash)
	state, trouble := a.running()[name].state(hash)
	return map[string]any{"ok": true, "name": name, "title": title, "files": own, "place": where.Tree(), "wishes": append([]string{}, about.Allows...),
		"state": state, "error": trouble}, nil
}

// widgets is the list for `show`.
func (a *App) widgets(d schema.Flat) []map[string]any {
	out, all := []map[string]any{}, a.running()
	for _, name := range d.Widgets() {
		hash := d.Text("widgets."+name+".source", "")
		title, there := a.World.Title(name, hash)
		state, trouble := all[name].state(hash)
		if trouble == nil && !there {
			trouble = &Trouble{Text: "its files are gone"}
		}
		out = append(out, map[string]any{"name": name, "title": title, "state": state, "error": trouble != nil})
	}
	return out
}

// Schema is everything that the assistant has to know, with the guide for widgets when there is one.
func (a *App) Schema() ([]byte, error) {
	for _, d := range a.World.Shared {
		if raw, err := os.ReadFile(filepath.Join(d, "hale/widgets/guide.json")); err == nil {
			return schema.Describe(raw)
		}
	}
	return schema.Describe(nil)
}

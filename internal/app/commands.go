package app

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/Hale-Linux/design/internal/picture"
	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
)

// begin locks, takes back what was left half done and reads the design.
func (a *App) begin() (d schema.Flat, bad []schema.Problem, done func(), err error) {
	unlock, err := a.lock()
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() {
		if done == nil { // whatever happened, nobody else shall wait for it
			unlock()
		}
	}()
	if err = a.recover(); err == nil {
		err = a.meet()
	}
	if err == nil {
		d, bad, err = a.design()
	}
	if err != nil {
		return nil, nil, nil, err
	}
	return d, bad, unlock, nil
}

// Apply lays a part over the design.
func (a *App) Apply(r io.Reader, dry bool) (Answer, error) {
	raw, err := schema.Read(r)
	if err != nil {
		return refuse(schema.Problem{Field: "design", Text: err.Error()}), nil
	}
	part, bad := schema.Check(raw)
	if bad = append(bad, schema.Fixed(part)...); len(bad) > 0 {
		return refuse(bad...), nil
	}
	before, broken, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	wanted := part.Clone()
	maps.DeleteFunc(wanted, func(_ string, v any) bool { return v == nil })
	if bad := strangers(before, wanted); len(bad) > 0 {
		return refuse(bad...), nil
	}
	ans, err := a.lay(before, part, want{kind: "apply", dry: dry})
	ans.Notes = append(ans.Notes, dropped(broken)...)
	return ans, err
}

// lay checks and does what Apply and Load have in common. A part that names a picture or a colour means that kind of
// wallpaper, and what belongs to another kind goes.
func (a *App) lay(before, part schema.Flat, w want) (Answer, error) {
	schema.Instead(part)
	for _, one := range [][2]string{{"wallpaper.name", "wallpaper.file"}, {"wallpaper.file", "wallpaper.name"}} {
		if part[one[0]] != nil {
			if _, both := part[one[1]]; !both {
				part[one[1]] = nil
			}
			if _, said := part["wallpaper.kind"]; !said {
				part["wallpaper.kind"] = "picture"
			}
		}
	}
	if _, said := part["wallpaper.kind"]; !said && part["wallpaper.color"] != nil {
		part["wallpaper.kind"] = "color"
	}
	if w.kind != "load" {
		w.design = before.Lay(part)
	}
	kind := w.design.Text("wallpaper.kind", "sky")
	if kind != "picture" {
		delete(w.design, "wallpaper.name")
		delete(w.design, "wallpaper.file")
	}
	if kind != "color" {
		delete(w.design, "wallpaper.color")
	}
	for p, v := range part {
		w.asked = append(w.asked, p)
		if v == nil {
			w.asked = append(w.asked, before.Below(p)...)
		}
	}
	w.asked = append(w.asked, schema.Changed(before, w.design)...)
	bad := append(schema.Whole(w.design), a.missing(part)...)
	if len(bad) > 0 {
		return refuse(bad...), nil
	}
	for p := range part { // the names as they are really written
		if _, ok := w.design[p]; ok {
			w.design[p] = part[p]
		}
	}
	if file := w.design.Text("wallpaper.file", ""); file != "" && !strings.HasPrefix(file, a.World.Pictures()+"/") {
		copied, err := a.World.CopyOf(file)
		if err != nil {
			return refuse(schema.Problem{Field: "wallpaper.file", Text: err.Error()}), nil
		}
		if !w.dry {
			if err := a.copy(file, copied); err != nil {
				return Answer{}, err
			}
		}
		w.design["wallpaper.file"] = copied
	}
	answer, err := a.real(before, w)
	if n := lines(a.World, part, w.design); n != nil && answer.OK {
		answer.Notes = append(answer.Notes, *n)
	}
	return answer, err
}

// lines says that there are icons that go with thin marks on the strip, to whoever chose the marks alone.
func lines(w plan.World, part, d schema.Flat) *Note {
	if part["strip.marks"] != "line" || strings.HasPrefix(d.Text("icons", ""), plan.LineIcons) || !w.HasIcons(plan.LineIcons) {
		return nil
	}
	return &Note{TR: "Çizginin üstündeki uygulamalar ince çizgilerle duruyor, menülerdekiler renkli kaldı. Onların da çizgili olanı var: simgeler için “Hale-line”.",
		EN: "The applications on the strip are thin lines now, those in the menus kept their colours. There are lines for them too: icons “Hale-line”."}
}

func (a *App) copy(from, to string) error {
	if _, err := os.Stat(to); err == nil {
		return nil
	}
	in, _, err := picture.Open(from, a.World.Home, a.World.Run)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(a.World.Pictures(), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(a.World.Pictures(), ".new-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, io.LimitReader(in, picture.MaxBytes))
	if err = errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), to)
}

// missing looks for what a part names but this computer does not have.
func (a *App) missing(part schema.Flat) []schema.Problem {
	var bad []schema.Problem
	say := func(field, format string, args ...any) {
		bad = append(bad, schema.Problem{Field: field, Text: fmt.Sprintf(format, args...)})
	}
	var fonts []string
	for _, p := range []string{"fonts.text", "fonts.heading", "fonts.mono", "terminal.font"} {
		name := part.Text(p, "")
		if name == "" {
			continue
		}
		if fonts == nil {
			fonts = a.Fonts()
		}
		at := slices.IndexFunc(fonts, func(f string) bool { return strings.EqualFold(f, name) })
		if at < 0 {
			say(p, "the font %q is not installed. %s", name, near(name, fonts))
			continue
		}
		part[p] = fonts[at]
	}
	if n := part.Text("icons", ""); n != "" && !a.World.HasIcons(n) {
		say("icons", "there are no icons called %q here; null gives those of Hale", n)
	}
	if n := part.Text("cursor.theme", ""); n != "" && !a.World.HasPointer(n) {
		say("cursor.theme", "there is no pointer called %q here; null gives the one of Hale", n)
	}
	if n := part.Text("wallpaper.name", ""); n != "" && a.World.Installed(n) == "" {
		say("wallpaper.name", "there is no wallpaper called %q. Installed are: %s", n, strings.Join(a.World.Wallpapers(), ", "))
	}
	for _, app := range part.List("strip.apps") {
		if !a.World.HasApp(app) {
			say("strip.apps", "there is no application %s on this computer", app)
		}
	}
	for p, v := range part {
		if app, ok := strings.CutPrefix(p, "keys.app:"); ok && v != nil && v != "" && !a.World.HasApp(app) {
			say(p, "there is no application %s on this computer", app)
		}
	}
	slices.SortFunc(bad, func(x, y schema.Problem) int { return strings.Compare(x.Field, y.Field) })
	return bad
}

func near(name string, fonts []string) string {
	first, _, _ := strings.Cut(strings.ToLower(name), " ")
	var like []string
	for _, f := range fonts {
		if strings.Contains(strings.ToLower(f), first) && len(like) < 6 {
			like = append(like, f)
		}
	}
	if len(like) == 0 {
		for _, f := range []string{"Inter", "Schibsted Grotesk", "JetBrains Mono", "Noto Sans", "Noto Serif", "Noto Sans Mono", "Liberation Sans"} {
			if slices.Contains(fonts, f) {
				like = append(like, f)
			}
		}
	}
	if len(like) == 0 {
		return "Leave it out to keep the present one"
	}
	return "Possible are for example: " + strings.Join(like, ", ")
}

func dropped(bad []schema.Problem) []Note {
	var out []Note
	for _, p := range bad {
		out = append(out, Note{TR: "Kayıtlı görünümdeki “" + p.Field + "” ayarı geçerli değildi ve sayılmadı.", EN: "The setting “" + p.Field + "” in the saved look was not valid and does not count: " + p.Text + "."})
	}
	return out
}

// Refresh brings the files up to the defaults of the Hale that is running. It runs at login and does nothing when
// nothing has changed.
func (a *App) Refresh() (Answer, error) {
	d, bad, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	ans := Answer{OK: true}
	if _, e := os.Stat(a.dir("ledger.json")); len(d) > 0 || e == nil { // else nothing was ever changed here
		ans, err = a.real(d, want{design: d, kind: "refresh"})
		ans.Notes = append(ans.Notes, dropped(bad)...)
	}
	if err != nil || !ans.OK {
		return ans, err
	}
	notes, err := a.keysOfHale(d)
	ans.Notes = append(ans.Notes, notes...)
	return ans, err
}

// Reset takes fields back to the default, or everything.
func (a *App) Reset(fields []string, dry bool) (Answer, error) {
	null := schema.Flat{}
	for _, f := range fields {
		null[f] = nil
	}
	if _, bad := schema.Check(null); len(bad)+len(schema.Fixed(null)) > 0 {
		bad = append(bad, schema.Fixed(null)...)
		return refuse(bad...), nil
	}
	before, _, done, err := a.begin()
	if err != nil {
		if len(fields) > 0 || dry {
			return Answer{}, err
		}
		// A design that cannot be read is no reason not to get away from it.
		if done, err = a.lock(); err != nil {
			return Answer{}, err
		}
		if e := os.Rename(a.designFile(), a.designFile()+".broken"); e != nil && !errors.Is(e, fs.ErrNotExist) {
			done()
			return Answer{}, e
		}
		before = schema.Flat{}
	}
	defer done()
	after := schema.Flat{}
	if len(fields) > 0 {
		after = before.Lay(null)
	}
	if bad := schema.Whole(after); len(bad) > 0 {
		return refuse(bad...), nil
	}
	return a.real(before, want{design: after, asked: schema.Changed(before, after), kind: "reset", dry: dry})
}

// Undo brings back the state before a change: the last one, or the one with this id. Changes that came after it go too.
func (a *App) Undo(id string) (Answer, error) {
	before, _, done, err := a.begin()
	if err != nil {
		return Answer{}, err
	}
	defer done()
	all := a.entries()
	at := slices.IndexFunc(all, func(e entry) bool { return e.ID == id || id == "" })
	if at < 0 {
		if id == "" {
			return refuse(schema.Problem{Field: "id", Text: "there is no change to take back"}), nil
		}
		return refuse(schema.Problem{Field: "id", Text: "there is no change " + id + "; `history` lists those that can be taken back"}), nil
	}
	after, err := flat(all[at].Before)
	if err != nil {
		return Answer{}, err
	}
	changed := schema.Changed(before, after)
	if len(changed) == 0 {
		return Answer{OK: true, Widgets: widgetNames(before), Text: &Note{TR: "Görünüm zaten o zamanki gibi.", EN: "The look is already as it was then."}}, nil
	}
	back := map[string]*string{}
	for _, e := range all[:at+1] { // the oldest has the last word
		maps.Copy(back, e.Slots)
	}
	ans, err := a.real(before, want{design: after, asked: changed, kind: "undo", back: back})
	if at > 0 && ans.OK {
		ans.Notes = append(ans.Notes, Note{TR: "Ondan sonraki değişiklikler de geri alındı.", EN: "The changes that came after it were taken back as well."})
	}
	return ans, err
}

// Show tells what was chosen and what came out of it.
func (a *App) Show() (any, error) {
	d, bad, done, err := a.begin()
	if err != nil {
		return nil, err
	}
	defer done()
	out := map[string]any{"ok": true, "design": withVersion(d)}
	if len(bad) > 0 {
		out["ignored"] = bad
	}
	t, _, err := plan.Make(a.World, full(d))
	if err != nil {
		return nil, err
	}
	l, err := a.ledger()
	if err != nil {
		return nil, err
	}
	t.Look.ID = l.ID
	out["result"] = t.Look
	out["mood"], out["choice"] = a.mood()
	out["widgets"] = a.widgets(d)
	out["can_undo"] = len(a.entries()) > 0
	return out, nil
}

// full gives an empty design a field, so that there is a result: what Hale delivers.
func full(d schema.Flat) schema.Flat {
	if len(d) == 0 {
		return schema.Flat{"name": ""}
	}
	return d
}

// mood is what the desktop looks like now, and what was chosen: night, day or auto.
func (a *App) mood() (now, choice string) {
	now = "night"
	if id, _ := a.present(); id == plan.Looks["day"] {
		now = "day"
	}
	s := plan.Slot{File: "kdeglobals", Group: "KDE", Key: "AutomaticLookAndFeel"}
	v := a.World.Shipped(s.File, s.Group, s.Key)
	if own, err := a.setting(s); err == nil && own != nil {
		v = *own
	}
	if v == "true" {
		return now, "auto"
	}
	return now, now
}

// Palette prints the colours of a picture.
func (a *App) Palette(file string) (any, error) {
	f, _, err := picture.Open(file, a.World.Home, a.World.Run)
	if err == nil {
		defer f.Close()
		var p picture.Palette
		if p, err = picture.Read(f); err == nil {
			return map[string]any{"ok": true, "picture": p}, nil
		}
	}
	return refuse(schema.Problem{Field: "file", Text: err.Error()}), nil
}

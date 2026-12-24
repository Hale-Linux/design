package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Hale-Linux/design/internal/colour"
	"github.com/Hale-Linux/design/internal/live"
	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
)

// App works for one person.
type App struct {
	World   plan.World
	Desktop live.Desktop
	Fonts   func() []string // families that are installed
	Now     func() time.Time
	// KeepGrants ends what the person allowed to all widgets but these.
	KeepGrants func(names []string) error
	// Step is called after every write, so that a test can stop there.
	Step func(string)
}

func (a *App) step(what string) {
	if a.Step != nil {
		a.Step(what)
	}
}

// Note is a sentence for the person.
type Note = colour.Note

// Answer is what the commands print.
type Answer struct {
	OK      bool             `json:"ok"`
	Changed []string         `json:"changed,omitempty"`
	Notes   []Note           `json:"notes,omitempty"`
	ID      string           `json:"id,omitempty"`
	Text    *Note            `json:"text,omitempty"`
	Errors  []schema.Problem `json:"errors,omitempty"`
	// About a widget: whether it was not there before, and what it is called.
	New   *bool `json:"new,omitempty"`
	Title *Note `json:"title,omitempty"`
	// Widgets are the names of all that are there after a change. haled ends the permissions of all others.
	Widgets *[]string `json:"widgets,omitempty"`
}

func refuse(p ...schema.Problem) Answer { return Answer{Errors: p} }

// design reads what the person has chosen. A field that is not possible (the file can be edited by hand) does not count;
// it is named in the second result.
func (a *App) design() (schema.Flat, []schema.Problem, error) {
	f, err := os.Open(a.designFile())
	if errors.Is(err, fs.ErrNotExist) {
		return schema.Flat{}, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	raw, err := schema.Read(f)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w; `reset` starts anew and keeps the broken file beside it", a.designFile(), err)
	}
	d, bad := schema.Check(raw)
	maps.DeleteFunc(d, func(_ string, v any) bool { return v == nil })
	for range 20 { // each round takes out one thing that does not fit
		wrong := schema.Whole(d)
		if len(wrong) == 0 {
			_, wrong, err = plan.Make(a.World, d)
			if err != nil {
				return nil, nil, err
			}
		}
		if len(wrong) == 0 {
			break
		}
		bad = append(bad, wrong[0])
		for _, p := range d.Below(wrong[0].Field) {
			delete(d, p)
		}
	}
	return d, bad, nil
}

// want is a wish: the design as it shall be, and the fields that were asked for. For these the wish wins over what the
// person set elsewhere; everything else that they set elsewhere stays.
type want struct {
	design schema.Flat
	asked  []string
	kind   string // apply, load, reset, undo, refresh
	name   Note
	back   map[string]*string // where to go back to instead of the default, for undo
	dry    bool               // only say what would happen
	said   *Note              // the sentence for the history, when it is not one about fields
}

func (w want) isAsked(from []string) bool {
	return slices.ContainsFunc(from, func(p string) bool { return slices.Contains(w.asked, p) })
}

// real makes a wish come true.
func (a *App) real(before schema.Flat, w want) (Answer, error) {
	t, bad, err := plan.Make(a.World, w.design)
	if err != nil {
		return Answer{}, err
	}
	if len(bad) > 0 {
		return refuse(bad...), nil
	}
	l, err := a.ledger()
	if err != nil {
		return Answer{}, err
	}
	digest := t.Digest()
	ans := Answer{OK: true, Changed: schema.Changed(before, w.design)}
	if !w.dry {
		ans.Widgets = widgetNames(w.design)
	}
	if w.kind == "refresh" && digest == l.Digest && l.Todo == nil {
		a.grants(before, w)
		return ans, nil
	}
	if notes := a.about(t.Notes, w); len(notes) > 0 {
		ans.Notes = notes
	}
	here := a.Desktop.Here()
	c := change{files: map[string][]byte{}, slots: map[plan.Slot]*string{}}
	was := map[string]*string{} // for the history
	work := todo{Slots: map[string]string{}}
	if l.Todo != nil {
		work = *l.Todo
		if work.Slots == nil {
			work.Slots = map[string]string{}
		}
	}
	id := a.id(l.ID)
	was0, _, err := plan.Make(a.World, before) // tells which field a value belonged to that goes away now
	if err != nil {
		return Answer{}, err
	}
	a.filesOf(t, was0, w, &l, &c, &work)
	if err := a.slotsOf(t, was0, w, &l, &c, &work, was, here); err != nil {
		return Answer{}, err
	}
	if w.dry {
		if here {
			ans.Notes = append(ans.Notes, a.clashes(work)...)
		}
		return ans, nil
	}
	a.keepers(w, &work)
	// The design and what the desktop reads.
	if len(w.design) == 0 {
		c.files[a.designFile()], c.files[a.lookFile()] = nil, nil
	} else {
		if w.kind != "refresh" { // a file that was edited by hand stays as it is until something is changed here
			if c.files[a.designFile()], err = pretty(withVersion(w.design)); err != nil {
				return Answer{}, err
			}
		}
		t.Look.ID = id
		if c.files[a.lookFile()], err = pretty(t.Look); err != nil {
			return Answer{}, err
		}
	}
	if w.kind != "refresh" && len(ans.Changed) == 0 {
		// It was put in place once more, over what others may have changed. That is no step that could be taken back.
		if ans.Text = w.said; ans.Text == nil {
			ans.Text = &Note{TR: "Görünüm zaten böyle.", EN: "The look is already like this."}
		}
	} else if ans.ID = id; w.kind != "refresh" {
		e := entry{ID: id, Time: a.Now().UTC().Truncate(time.Second), Kind: w.kind, Changed: ans.Changed, Before: before.Tree(), After: w.design.Tree(), Slots: was}
		e.Text = sentence(w, ans.Changed)
		ans.Text = &e.Text
		if c.files[a.entryFile(id)], err = pretty(e); err != nil {
			return Answer{}, err
		}
	}
	l.Digest, l.ID = digest, id
	if err := a.keepWhole(&c, w.design, &l, id); err != nil {
		return Answer{}, err
	}
	l.Todo = nil
	if len(work.Slots)+len(work.Changed) > 0 || work.Look || work.Follow {
		l.Todo = &work
	}
	if err := a.commit(c, &l); err != nil {
		return Answer{}, err
	}
	a.clean()
	ans.Notes = append(ans.Notes, a.tell(&l, w.design, w)...)
	ans.Notes = append(ans.Notes, a.grants(before, w)...)
	return ans, nil
}

func widgetNames(d schema.Flat) *[]string {
	names := append([]string{}, d.Widgets()...)
	return &names
}

// about drops sentences about corrections that were said before: only what was asked for now is news.
func (a *App) about(notes []Note, w want) []Note {
	if w.kind == "refresh" || !slices.ContainsFunc(w.asked, func(p string) bool {
		return strings.HasPrefix(p, "colors.") || strings.HasPrefix(p, "terminal.colors.") ||
			slices.Contains([]string{"strip.islands", "strip.height", "strip.position", "fonts.scale"}, p)
	}) {
		return nil
	}
	return notes
}

func (a *App) filesOf(t, old plan.Target, w want, l *ledger, c *change, work *todo) {
	for path, data := range t.Files {
		sum := hash(data)
		now, err := os.ReadFile(path)
		if err == nil && hash(now) == sum {
			l.Files[path] = sum
			continue
		}
		if err == nil && l.Files[path] != hash(now) && !w.isAsked(t.From[path]) {
			continue // somebody has written it, so it is theirs
		}
		c.files[path], l.Files[path] = data, sum
		a.touched(path, work)
	}
	for path, sum := range l.Files {
		if _, ok := t.Files[path]; ok {
			continue
		}
		if now, err := os.ReadFile(path); err == nil && (hash(now) == sum || w.isAsked(old.From[path])) {
			c.files[path] = nil
			a.touched(path, work)
		}
		delete(l.Files, path)
	}
}

func (a *App) touched(path string, work *todo) {
	if strings.HasPrefix(path, a.World.Data) {
		work.Look = true
	} else if !strings.HasSuffix(path, "/prompt") {
		work.Follow = true
	}
}

func (a *App) slotsOf(t, old plan.Target, w want, l *ledger, c *change, work *todo, was map[string]*string, here bool) error {
	read := func(s plan.Slot) (*string, error) {
		if !s.Live() {
			return a.setting(s)
		}
		if v, ok := work.Slots[s.String()]; ok { // written, but the desktop has not heard it yet
			return &v, nil
		}
		if !here {
			return nil, live.ErrAway
		}
		v, err := a.Desktop.Read(s)
		return &v, err
	}
	put := func(s plan.Slot, v *string) {
		if !s.Live() {
			c.slots[s] = v
			if !slices.Contains(work.Changed, s.String()) {
				work.Changed = append(work.Changed, s.String())
			}
			if s.Key == "LookAndFeelPackage" || s.Key == "AutomaticLookAndFeel" {
				work.Look = true
			}
		} else if v != nil {
			work.Slots[s.String()] = *v
		}
	}
	for _, s := range slices.SortedFunc(maps.Keys(t.Slots), func(x, y plan.Slot) int { return strings.Compare(x.String(), y.String()) }) {
		v, name := t.Slots[s], s.String()
		now, err := read(s)
		away := errors.Is(err, live.ErrAway) || errors.Is(err, live.ErrNone)
		if err != nil && !away {
			return err
		}
		mine, known := l.Slots[name]
		asked := w.isAsked(v.From)
		if !asked && !away {
			if known && !same(now, &mine) {
				continue // it was changed elsewhere since we wrote it
			}
			if def, ok := plan.Default(s); !known && now != nil && (!ok || *now != def) {
				continue // it was there before us
			}
		}
		if s.Key == "LookAndFeelPackage" || s.Key == "AutomaticLookAndFeel" {
			if _, noted := l.Taken["look:"+name]; !known && !noted && now != nil {
				l.Taken["look:"+name] = *now // the choice from setting Hale up is the default of this person
			}
		}
		l.Slots[name] = v.Text
		if !away && same(now, &v.Text) {
			continue
		}
		if !away {
			was[name] = now
		}
		put(s, &v.Text)
	}
	for _, name := range slices.Sorted(maps.Keys(l.Slots)) {
		s, ok := plan.ParseSlot(name)
		if _, still := t.Slots[s]; still && ok {
			continue
		}
		mine := l.Slots[name]
		delete(l.Slots, name)
		if !ok {
			continue
		}
		now, err := read(s)
		if err != nil && !errors.Is(err, live.ErrAway) && !errors.Is(err, live.ErrNone) {
			return err
		}
		if err == nil && !same(now, &mine) && !w.isAsked(old.Slots[s].From) {
			continue
		}
		if err == nil {
			was[name] = now
		}
		put(s, a.home(s, w, l))
		delete(l.Taken, "look:"+name)
	}
	return nil
}

// home is where a slot goes when the design has nothing to say about it any more.
func (a *App) home(s plan.Slot, w want, l *ledger) *string {
	if v, ok := w.back[s.String()]; ok {
		return v
	}
	if v, ok := l.Taken["look:"+s.String()]; ok { // the look that the person chose when Hale was set up
		return &v
	}
	if def, ok := plan.Default(s); ok {
		return &def
	}
	return nil
}

// id names a change: the time and a number. It always sorts behind the one before it, also for two changes in the same
// second and when the clock was set back, because the history is in this order.
func (a *App) id(last string) string {
	if all := a.entries(); len(all) > 0 {
		last = max(last, all[0].ID)
	}
	stamp, n := a.Now().UTC().Format("20060102-150405"), 0
	if at, number, ok := cutLast(last); ok && at >= stamp {
		stamp, n = at, number+1
	}
	return fmt.Sprintf("%s-%04d", stamp, n)
}

func cutLast(id string) (stamp string, number int, ok bool) {
	at := strings.LastIndex(id, "-")
	if at < 0 {
		return "", 0, false
	}
	number, err := strconv.Atoi(id[at+1:])
	return id[:at], number, err == nil && len(id)-at == 5 && number < 9999
}

func hash(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func withVersion(d schema.Flat) map[string]any {
	t := d.Tree()
	t["version"] = 1
	return t
}

func pretty(v any) ([]byte, error) {
	raw, err := json.MarshalIndent(v, "", "  ")
	return append(raw, '\n'), err
}

func (a *App) entryFile(id string) string {
	return filepath.Join(a.dir("history"), filepath.Base(id)+".json")
}

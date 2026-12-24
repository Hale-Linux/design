package app

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Hale-Linux/design/internal/kconf"
	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
)

// What a look of KDE brings along. When a look is read, KDE takes these out of the settings of the person.
var brought = map[plan.Slot]string{ // and the field that is about it
	{File: "kdeglobals", Group: "Icons", Key: "Theme"}:                 "icons",
	{File: "kcminputrc", Group: "Mouse", Key: "cursorTheme"}:           "cursor.theme",
	{File: "kwinrc", Group: "org.kde.kdecoration2", Key: "library"}:    "windows.border",
	{File: "kwinrc", Group: "org.kde.kdecoration2", Key: "theme"}:      "windows.border",
	{File: "kwinrc", Group: "org.kde.kdecoration2", Key: "BorderSize"}: "windows.border",
	{File: "kwinrc", Group: "TabBox", Key: "LayoutName"}:               "",
	{File: "plasmarc", Group: "Theme", Key: "name"}:                    "",
	{File: "ksplashrc", Group: "KSplash", Key: "Theme"}:                "",
	{File: "kdeglobals", Group: "KDE", Key: "widgetStyle"}:             "",
}

// keepers notes what the person chose themselves, so that it can be put back.
func (a *App) keepers(w want, work *todo) {
	for s, field := range brought {
		if v, err := a.setting(s); err == nil && v != nil && *v != "" && (field == "" || !slices.Contains(w.asked, field)) {
			if work.Keep == nil {
				work.Keep = map[string]string{}
			}
			work.Keep[s.String()] = *v
		}
	}
}

// present returns the look of KDE that is in use, and whether it is one of Hale with the colours of Hale.
func (a *App) present() (id string, ours bool) {
	get := func(group, key string) string {
		for _, file := range []string{filepath.Join(a.World.Config, "kdeglobals"), filepath.Join(a.World.Config, "kdedefaults/kdeglobals")} {
			if raw, err := os.ReadFile(file); err == nil {
				if v := kconf.Parse(raw).Get(group, key); v != nil && *v != "" {
					return *v
				}
			}
		}
		return a.World.Shipped("kdeglobals", group, key)
	}
	if id = get("KDE", "LookAndFeelPackage"); id == "" {
		id = plan.Looks["night"]
	}
	scheme := get("General", "ColorScheme")
	return id, (id == plan.Looks["night"] || id == plan.Looks["day"]) && (scheme == "" || scheme == "HaleGece" || scheme == "HaleGunduz")
}

// tell brings what was written to the running desktop. What does not work now is tried again at the next login.
func (a *App) tell(l *ledger, d schema.Flat, w want) []Note {
	work := l.Todo
	if work == nil {
		return nil
	}
	later := Note{TR: "Bir kısmı bir sonraki oturumda görünecek.", EN: "Some of it will show after the next login."}
	if !a.Desktop.Here() {
		return []Note{later}
	}
	var notes []Note
	left := todo{}
	failed := func(err error) {
		fmt.Fprintln(os.Stderr, "hale-design:", err)
		if !slices.Contains(notes, later) {
			notes = append(notes, later)
		}
	}
	var changed []plan.Slot
	for _, name := range work.Changed {
		if s, ok := plan.ParseSlot(name); ok {
			changed = append(changed, s)
		}
	}
	if len(changed) > 0 {
		if err := a.Desktop.Changed(changed); err != nil {
			failed(err)
		}
	}
	if work.Look {
		id, ours := a.present()
		if ours || slices.ContainsFunc(w.asked, func(p string) bool { return strings.HasPrefix(p, "colors") || p == "look" }) {
			if !ours && id != plan.Looks["day"] {
				id = plan.Looks["night"]
			}
			if err := a.Desktop.Look(id); err != nil {
				failed(err)
				left.Look, left.Keep = true, work.Keep
			}
			if err := a.putBack(work.Keep); err != nil {
				failed(err)
			}
		}
	}
	if work.Follow || work.Look {
		if err := a.Desktop.Follow(); err != nil {
			failed(err)
			left.Follow = true
		}
	}
	free, keyNotes := a.freeKeys(*work, l, d)
	notes = append(notes, keyNotes...)
	for _, part := range []map[plan.Slot]string{free, pick(work.Slots, plan.Key), pick(work.Slots, plan.Panel), pick(work.Slots, plan.Wallpaper)} {
		if len(part) == 0 {
			continue
		}
		if err := a.Desktop.Write(part); err != nil {
			failed(err)
			for s, v := range part {
				if left.Slots == nil {
					left.Slots = map[string]string{}
				}
				left.Slots[s.String()] = v
			}
		}
		a.step("live")
	}
	l.Todo = nil
	if len(left.Slots) > 0 || left.Look || left.Follow {
		l.Todo = &left
	}
	raw, err := json.Marshal(l)
	if err == nil {
		err = put(a.dir("ledger.json"), raw)
	}
	if err != nil {
		failed(err)
	}
	return notes
}

func (a *App) putBack(keep map[string]string) error {
	var moves []move
	var slots []plan.Slot
	for _, name := range slices.Sorted(maps.Keys(keep)) {
		s, ok := plan.ParseSlot(name)
		v := keep[name]
		if now, err := a.setting(s); !ok || err != nil || same(now, &v) {
			continue
		}
		moves, slots = append(moves, move{Slot: name, After: &v}), append(slots, s)
	}
	if len(moves) == 0 {
		return nil
	}
	if err := a.settings(moves, func(m move) *string { return m.After }); err != nil {
		return err
	}
	return a.Desktop.Changed(slots)
}

func pick(all map[string]string, file string) map[plan.Slot]string {
	out := map[plan.Slot]string{}
	for name, v := range all {
		if s, ok := plan.ParseSlot(name); ok && s.File == file {
			out[s] = v
		}
	}
	return out
}

// freeKeys takes keys from whoever has them, and gives them back when the design does not need them any more. The person
// is told both ways: a key is never lost in silence.
func (a *App) freeKeys(work todo, l *ledger, d schema.Flat) (map[plan.Slot]string, []Note) {
	out := map[plan.Slot]string{}
	var notes []Note
	for _, one := range a.owners(work) {
		now, err := a.Desktop.Read(one.slot)
		if err != nil {
			continue
		}
		if v, ok := out[one.slot]; ok {
			now = v
		}
		out[one.slot] = without(now, one.key)
		if one.ours() {
			// One of Hale's own actions. Two of them never share a key in a design, so either it gets another one in this
			// same change, or the person gave it this key elsewhere; then it goes back to its usual one.
			if _, too := work.Slots[one.slot.String()]; !too {
				if out[one.slot] == "" {
					out[one.slot] = d.Text("keys."+one.slot.Key, schema.Keys[one.slot.Key])
				}
				notes = append(notes, one.moved(out[one.slot]))
			}
			continue
		}
		if _, ok := l.Taken[one.slot.String()]; !ok {
			l.Taken[one.slot.String()], _ = a.Desktop.Read(one.slot)
		}
		notes = append(notes, one.note())
	}
	used := map[string]bool{}
	for name, def := range schema.Keys {
		used[d.Text("keys."+name, def)] = true
	}
	for _, p := range d.Below("keys") {
		used[d.Text(p, "")] = true
	}
	for name, had := range l.Taken {
		s, ok := plan.ParseSlot(name)
		if !ok || s.File != plan.Key {
			continue
		}
		_, busy := out[s]
		if _, own := d["keys."+s.Key]; busy || own {
			continue
		}
		now, err := a.Desktop.Read(s)
		if err != nil {
			continue
		}
		var back []string
		for k := range strings.SplitSeq(had, "; ") {
			if k != "" && !used[k] {
				back = append(back, k)
			}
		}
		if slices.ContainsFunc(strings.Split(now, "; "), func(k string) bool { return k != "" && !slices.Contains(strings.Split(had, "; "), k) }) {
			delete(l.Taken, name) // it got another key since then: that is what the person wants
			continue
		}
		v := strings.Join(back, "; ")
		if v == had {
			delete(l.Taken, name)
		}
		if v != now {
			out[s] = v
		}
	}
	return out, notes
}

type owner struct {
	slot      plan.Slot
	key, name string
}

// ours tells whether it is one of the actions that a design knows by name.
func (o owner) ours() bool { _, ok := schema.Keys[o.slot.Key]; return ok }

func (o owner) moved(to string) Note {
	return Note{TR: fmt.Sprintf("%s daha önce “%s” içindi; onun tuşu artık %s.", o.key, o.name, to), EN: fmt.Sprintf("%s was for “%s” until now; that is %s from now on.", o.key, o.name, to)}
}

func (o owner) note() Note {
	return Note{TR: fmt.Sprintf("%s daha önce “%s” içindi, artık değil. Geri alınca eski yerine döner.", o.key, o.name),
		EN: fmt.Sprintf("%s was for “%s” until now. It goes back there when this is taken back.", o.key, o.name)}
}

func (a *App) owners(work todo) []owner {
	var out []owner
	keys := pick(work.Slots, plan.Key)
	for _, s := range slices.SortedFunc(maps.Keys(keys), func(x, y plan.Slot) int { return strings.Compare(x.Key, y.Key) }) {
		if keys[s] == "" || strings.HasPrefix(s.Key, "action:") {
			continue
		}
		for k := range strings.SplitSeq(keys[s], "; ") {
			found, err := a.Desktop.Owners(k, s)
			if err != nil {
				continue
			}
			for _, o := range slices.SortedFunc(maps.Keys(found), func(x, y plan.Slot) int { return strings.Compare(x.Key, y.Key) }) {
				out = append(out, owner{o, k, found[o]})
			}
		}
	}
	return out
}

// clashes says for a dry run which keys would be taken from whom.
func (a *App) clashes(work todo) []Note {
	var notes []Note
	for _, o := range a.owners(work) {
		if !o.ours() {
			notes = append(notes, o.note())
		}
	}
	return notes
}

func without(keys, k string) string {
	return strings.Join(slices.DeleteFunc(strings.Split(keys, "; "), func(x string) bool { return x == k }), "; ")
}

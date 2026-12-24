package app

import (
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
)

// keysOfHale makes room for the keys of Hale. A new version of Plasma can give one of them to an action of its own, and
// then ours does not hear it any more. Only an action that still has the key from its maker loses it. Plasma forgets that
// between two sessions when the action was not used, so it is done at every login. Who gives the key to that action in the
// settings takes it from ours there, and then nothing is done here.
func (a *App) keysOfHale(d schema.Flat) ([]Note, error) {
	if !a.Desktop.Here() {
		return nil, nil
	}
	var notes []Note
	free, again := map[plan.Slot]string{}, map[plan.Slot]string{}
	keys := maps.Clone(schema.Keys)
	for f := range d {
		if name, ok := strings.CutPrefix(f, "keys."); ok {
			keys[name] = d.Text(f, "")
		}
	}
	for _, name := range slices.Sorted(maps.Keys(keys)) {
		slot, k := plan.Slot{File: plan.Key, Key: name}, keys[name]
		if now, err := a.Desktop.Read(slot); err != nil || k == "" || now != k {
			continue // the person has another key for it
		}
		found, err := a.Desktop.Owners(k, slot)
		if err != nil {
			continue
		}
		for s, title := range found {
			o := owner{s, k, title}
			now, err := a.Desktop.Read(s)
			usual, err2 := a.Desktop.Usual(s)
			if o.ours() || errors.Join(err, err2) != nil || now != usual || !slices.Contains(strings.Split(now, "; "), k) {
				continue
			}
			free[s], again[slot] = without(now, k), k
			notes = append(notes, o.note())
		}
	}
	if len(free) == 0 {
		return nil, nil
	}
	return notes, errors.Join(a.Desktop.Write(free), a.Desktop.Write(again))
}

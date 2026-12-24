package app

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
)

// keysOfHale makes room for the keys of Hale. A new version of Plasma can give one of them to an action of its own, and
// then ours does not hear it any more. Only an action that still has the key from its maker loses it, and only once: who
// gives it back in the settings has chosen that.
func (a *App) keysOfHale(d schema.Flat) ([]Note, error) {
	if !a.Desktop.Here() {
		return nil, nil
	}
	l, err := a.ledger()
	if err != nil {
		return nil, err
	}
	var notes []Note
	free, again := map[plan.Slot]string{}, map[plan.Slot]string{}
	for _, name := range slices.Sorted(maps.Keys(schema.Keys)) {
		slot, k := plan.Slot{File: plan.Key, Key: name}, d.Text("keys."+name, schema.Keys[name])
		if now, err := a.Desktop.Read(slot); err != nil || k == "" || now != k {
			continue // the person has another key for it
		}
		found, err := a.Desktop.Owners(k, slot)
		if err != nil {
			continue
		}
		for s, title := range found {
			o := owner{s, k, title}
			_, before := l.Taken[s.String()]
			now, err := a.Desktop.Read(s)
			usual, err2 := a.Desktop.Usual(s)
			if o.ours() || before || errors.Join(err, err2) != nil || now != usual || !slices.Contains(strings.Split(now, "; "), k) {
				continue
			}
			l.Taken[s.String()] = now
			free[s], again[slot] = without(now, k), k
			notes = append(notes, o.note())
		}
	}
	if len(free) == 0 {
		return nil, nil
	}
	if err := errors.Join(a.Desktop.Write(free), a.Desktop.Write(again)); err != nil {
		return nil, err // nothing is noted, so the next login tries again
	}
	raw, err := json.Marshal(l)
	if err != nil {
		return nil, err
	}
	return notes, put(a.dir("ledger.json"), raw)
}

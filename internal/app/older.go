package app

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"slices"

	"github.com/Hale-Linux/design/internal/schema"
)

// format is how much the notes of hale-design know. It grows when a design can hold something that the hale-design
// before would not understand. An older one leaves the number out when it writes its notes, or writes a smaller one.
//
// A person can go back to the system before an update. The hale-design there does not know the newer fields: it drops
// them from design.json with the next change. So that nothing is lost, every change also keeps the whole design beside
// the notes, where an older one does not look. When a newer one finds that an older one has been at work, it puts back
// what that one could not know, also into the changes that were made meanwhile, so that they can be taken back.
const format = 2

// whole is the design as the newest hale-design left it.
type whole struct {
	Format int            `json:"format"`
	ID     string         `json:"id"`
	Design map[string]any `json:"design"`
}

func (a *App) wholeFile() string { return a.dir("whole.json") }

// keepWhole adds the whole design to a change.
func (a *App) keepWhole(c *change, d schema.Flat, l *ledger, id string) (err error) {
	l.Format = format
	if len(d) == 0 {
		c.files[a.wholeFile()] = nil
		return nil
	}
	c.files[a.wholeFile()], err = pretty(whole{format, id, d.Tree()})
	return err
}

// meet looks whether an older hale-design has been at work since the last change of this one.
func (a *App) meet() error {
	l, err := a.ledger()
	if err != nil || l.Format >= format {
		return err
	}
	raw, err := os.ReadFile(a.wholeFile())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var mine whole
	c := change{files: map[string][]byte{}}
	if json.Unmarshal(raw, &mine) != nil { // nothing to learn from it
		c.files[a.wholeFile()] = nil
		l.Format = format
		return a.commit(c, &l)
	}
	all, err := flat(mine.Design)
	if err != nil {
		return err
	}
	now, err := a.written()
	if err != nil {
		return err
	}
	var since []entry // the oldest first
	for _, e := range slices.Backward(a.entries()) {
		if e.ID > mine.ID {
			since = append(since, e)
		}
	}
	lost := schema.Flat{}
	if len(since) == 0 {
		if len(now) == 0 { // to the older one it was empty, and it tidied up
			now = all
		}
	} else if lost, err = a.replay(since, all, &c); err != nil {
		return err
	}
	for p, v := range lost {
		now[p] = v
	}
	if len(now) > 0 {
		if c.files[a.designFile()], err = pretty(withVersion(now)); err != nil {
			return err
		}
	}
	if err := a.keepWhole(&c, now, &l, l.ID); err != nil {
		return err
	}
	return a.commit(c, &l)
}

// written is design.json as it stands there, with fields that nobody here knows either.
func (a *App) written() (schema.Flat, error) {
	f, err := os.Open(a.designFile())
	if errors.Is(err, fs.ErrNotExist) {
		return schema.Flat{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	d, err := schema.Read(f)
	delete(d, "version")
	return d, err
}

// replay goes through the changes of an older hale-design and gives each of them what it dropped. It returns what is
// still missing after the last one.
func (a *App) replay(since []entry, all schema.Flat, c *change) (schema.Flat, error) {
	first, err := flat(since[0].Before)
	if err != nil {
		return nil, err
	}
	dropped := schema.Flat{}
	for p, v := range all {
		if _, there := first[p]; !there {
			dropped[p] = v
		}
	}
	type state struct {
		seen, lost schema.Flat // what the older one had, and what it did not know about
	}
	var states []state
	for _, e := range slices.Backward(a.entries()) { // an undo there can also go back behind a change of this one
		if before, err := flat(e.Before); err == nil && e.ID < since[0].ID {
			states = append(states, state{before, schema.Flat{}})
		}
	}
	states = append(states, state{first, dropped})
	lost := dropped
	for _, e := range since {
		before, err := flat(e.Before)
		if err != nil {
			return nil, err
		}
		after, err := flat(e.After)
		if err != nil {
			return nil, err
		}
		e.Before = joined(before, lost)
		lost = lost.Clone()
		switch {
		case e.Kind == "undo":
			for _, s := range slices.Backward(states) {
				if reflect.DeepEqual(s.seen, after) {
					lost = s.lost.Clone()
					break
				}
			}
		case len(after) == 0: // back to the default means all of it
			clear(lost)
		case e.Kind == "load":
			for p := range lost {
				if !personal(p) {
					delete(lost, p)
				}
			}
		}
		// What was chosen meanwhile takes the place of what cannot be there beside it.
		part := schema.Flat{}
		for _, p := range e.Changed {
			part[p] = after[p]
		}
		schema.Instead(part)
		for p := range part {
			for _, k := range lost.Below(p) {
				delete(lost, k)
			}
		}
		e.After = joined(after, lost)
		if c.files[a.entryFile(e.ID)], err = pretty(e); err != nil {
			return nil, err
		}
		states = append(states, state{after, lost})
	}
	return lost, nil
}

// joined is a design together with what was dropped from it.
func joined(d, more schema.Flat) map[string]any {
	d = d.Clone()
	for p, v := range more {
		if _, there := d[p]; !there {
			d[p] = v
		}
	}
	return d.Tree()
}

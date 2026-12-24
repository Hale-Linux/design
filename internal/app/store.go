// Package app is what hale-design does: it lays changes over the design of a person, writes what follows from it and
// takes it back.
package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/Hale-Linux/design/internal/kconf"
	"github.com/Hale-Linux/design/internal/plan"
)

// ledger is what hale-design has written itself. Only what is in here, and still is as it says, belongs to it.
type ledger struct {
	Files  map[string]string `json:"files"` // path and hash
	Slots  map[string]string `json:"slots"` // plan.Slot and value
	Taken  map[string]string `json:"taken"` // keys that others had before: their slot and what it held
	Dirs   []string          `json:"dirs"`  // folders that were made
	Digest string            `json:"digest"`
	ID     string            `json:"id"`
	Format int               `json:"format,omitempty"` // see older.go
	// Todo is what the running desktop has not been told yet, because it was not there or the program was stopped.
	Todo *todo `json:"todo,omitempty"`
}

type todo struct {
	Slots   map[string]string `json:"slots,omitempty"`
	Changed []string          `json:"changed,omitempty"`
	Look    bool              `json:"look,omitempty"`
	Follow  bool              `json:"follow,omitempty"`
	// Keep is what the person chose in KDE's settings and KDE forgets when a look is read again.
	Keep map[string]string `json:"keep,omitempty"`
}

func (a *App) dir(name string) string { return filepath.Join(a.World.State, "design", name) }

func (a *App) designFile() string { return filepath.Join(a.World.Config, "hale/design.json") }
func (a *App) lookFile() string   { return filepath.Join(a.World.Config, "hale/look.json") }

// lock lets one hale-design work at a time.
func (a *App) lock() (func(), error) {
	if err := os.MkdirAll(a.dir("history"), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(a.dir("lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil
}

func (a *App) ledger() (ledger, error) {
	l := ledger{Files: map[string]string{}, Slots: map[string]string{}, Taken: map[string]string{}}
	raw, err := os.ReadFile(a.dir("ledger.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return l, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &l)
	}
	return l, err
}

// put writes a file in one step. nil takes it away.
func put(path string, data []byte) error {
	if data == nil {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	path = kconf.Real(path)
	mode := fs.FileMode(0o600)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".hale-design-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err = errors.Join(err, tmp.Chmod(mode), tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// journal is what has to be done to go back to the state before a change that was not finished.
type journal struct {
	Files map[string]*[]byte `json:"files"` // nil: there was no such file
	Slots []move             `json:"slots"`
	Dirs  []string           `json:"dirs"`
}

type move struct {
	Slot   string  `json:"slot"`
	Before *string `json:"before"`
	After  *string `json:"after"`
}

// change is a set of writes that happens as a whole or not at all.
type change struct {
	files map[string][]byte // nil takes a file away
	slots map[plan.Slot]*string
}

// commit writes a change. Before the first write it notes how to go back; the note goes away with the last one. When
// the program is stopped in between, recover takes everything back at the next start.
func (a *App) commit(c change, l *ledger) error {
	j := journal{Files: map[string]*[]byte{}}
	for path := range c.files {
		old, err := os.ReadFile(path)
		switch {
		case err == nil:
			j.Files[path] = &old
		case errors.Is(err, fs.ErrNotExist):
			j.Files[path] = nil
		default:
			return err
		}
	}
	for s, after := range c.slots {
		before, err := a.setting(s)
		if err != nil {
			return err
		}
		j.Slots = append(j.Slots, move{s.String(), before, after})
	}
	slices.SortFunc(j.Slots, func(x, y move) int { return strings.Compare(x.Slot, y.Slot) })
	// Folders that have to be made are ours, and go again when they are empty.
	for path, data := range c.files {
		if data == nil {
			continue
		}
		for d := filepath.Dir(path); !slices.Contains(j.Dirs, d); d = filepath.Dir(d) {
			if _, err := os.Stat(d); err == nil {
				break
			}
			j.Dirs = append(j.Dirs, d)
		}
	}
	slices.Sort(j.Dirs)
	for _, d := range j.Dirs {
		if !slices.Contains(l.Dirs, d) {
			l.Dirs = append(l.Dirs, d)
		}
	}
	book, err := json.Marshal(l)
	if err != nil {
		return err
	}
	if old, err := os.ReadFile(a.dir("ledger.json")); err == nil {
		j.Files[a.dir("ledger.json")] = &old
	} else {
		j.Files[a.dir("ledger.json")] = nil
	}
	raw, err := json.Marshal(j)
	if err != nil {
		return err
	}
	if err := put(a.dir("pending.json"), raw); err != nil {
		return err
	}
	a.step("noted")
	err = a.write(c, j, book)
	if err != nil {
		return errors.Join(err, a.recover())
	}
	if err := put(a.dir("pending.json"), nil); err != nil {
		return err
	}
	// Folders that nothing is left in. This is only tidying, so it does not matter when it stops half way.
	for _, d := range slices.Backward(slices.Sorted(slices.Values(l.Dirs))) {
		if os.Remove(d) == nil {
			l.Dirs = slices.DeleteFunc(l.Dirs, func(x string) bool { return x == d })
		}
	}
	return nil
}

func (a *App) write(c change, j journal, book []byte) error {
	for _, d := range j.Dirs {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	for _, path := range slices.Sorted(maps.Keys(c.files)) {
		if err := put(path, c.files[path]); err != nil {
			return err
		}
		a.step(path)
	}
	if err := a.settings(j.Slots, func(m move) *string { return m.After }); err != nil {
		return err
	}
	return put(a.dir("ledger.json"), book)
}

// settings writes the slots that are in files, every file once.
func (a *App) settings(moves []move, value func(move) *string) error {
	byFile := map[string][]move{}
	for _, m := range moves {
		s, ok := plan.ParseSlot(m.Slot)
		if !ok || s.Live() {
			continue
		}
		byFile[s.File] = append(byFile[s.File], m)
	}
	for _, file := range slices.Sorted(maps.Keys(byFile)) {
		if err := a.oneFile(filepath.Join(a.World.Config, file), byFile[file], value); err != nil {
			return err
		}
		a.step(file)
	}
	return nil
}

func (a *App) oneFile(path string, moves []move, value func(move) *string) error {
	path = kconf.Real(path)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	unlock, err := kconf.Lock(path)
	if err != nil {
		return err
	}
	defer unlock()
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	f := kconf.Parse(raw)
	for _, m := range moves {
		if s, ok := plan.ParseSlot(m.Slot); ok && !f.Fixed(s.Group, s.Key) {
			f.Put(s.Group, s.Key, value(m))
		}
	}
	out := f.Bytes()
	if string(out) == string(raw) {
		return nil
	}
	return put(path, out)
}

// recover takes back a change that was not finished.
func (a *App) recover() error {
	raw, err := os.ReadFile(a.dir("pending.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var j journal
	if err := json.Unmarshal(raw, &j); err != nil {
		return fmt.Errorf("%s cannot be read: %w", a.dir("pending.json"), err)
	}
	for path, old := range j.Files {
		var data []byte
		if old != nil {
			if data = *old; data == nil {
				data = []byte{}
			}
		}
		if err := put(path, data); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	// A setting that somebody else has changed since then belongs to them.
	var back []move
	for _, m := range j.Slots {
		s, _ := plan.ParseSlot(m.Slot)
		now, err := a.setting(s)
		if err != nil {
			return err
		}
		if same(now, m.After) {
			back = append(back, m)
		}
	}
	if err := a.settings(back, func(m move) *string { return m.Before }); err != nil {
		return err
	}
	for _, d := range slices.Backward(slices.Sorted(slices.Values(j.Dirs))) {
		os.Remove(d)
	}
	return put(a.dir("pending.json"), nil)
}

// setting reads a slot that is in a file.
func (a *App) setting(s plan.Slot) (*string, error) {
	raw, err := os.ReadFile(filepath.Join(a.World.Config, s.File))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return kconf.Parse(raw).Get(s.Group, s.Key), nil
}

func same(a, b *string) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }

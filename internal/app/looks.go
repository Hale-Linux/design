package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Hale-Linux/design/internal/kconf"
	"github.com/Hale-Linux/design/internal/plan"
)

var unseen = Note{TR: "Renkler, simgeler ve pencere kenarları şu an değişemedi. Bir sonraki oturumda yeniden denenir.",
	EN: "Colours, icons and window borders could not change just now. It is tried again at the next login."}

// look lets KDE read the look again and makes sure that it is there afterwards. KDE has a second program that puts looks
// in place, the one that changes day and night by the clock. When it was in the middle of that, the last one won.
func (a *App) look(mine map[plan.Slot]string, w want, work *todo) error {
	var err error
	for range 3 {
		if err = a.hold(mine); err != nil {
			return err
		}
		id, ours := a.present()
		if !ours && !slices.ContainsFunc(w.asked, func(p string) bool { return strings.HasPrefix(p, "colors") || p == "look" }) {
			return nil
		}
		if !ours && id != plan.Looks["day"] {
			id = plan.Looks["night"]
		}
		err = a.Desktop.Look(id)
		if err == nil {
			err = a.landed(id)
		}
		if e := a.putBack(work.Keep); e != nil {
			return errors.Join(err, e)
		}
		if err == nil {
			err = a.held(mine)
		}
		if err == nil {
			return nil
		}
	}
	return err
}

// The choice between day and night, as KDE keeps it.
var choice = []plan.Slot{{File: "kdeglobals", Group: "KDE", Key: "AutomaticLookAndFeel"}, {File: "kdeglobals", Group: "KDE", Key: "LookAndFeelPackage"}}

// chosen is what the design says about day and night and what stands there now. Where the person has chosen something else
// since then, it is theirs.
func (a *App) chosen(l *ledger) map[plan.Slot]string {
	out := map[plan.Slot]string{}
	for _, s := range choice {
		if mine, ok := l.Slots[s.String()]; ok {
			if now, err := a.setting(s); err == nil && same(now, &mine) {
				out[s] = mine
			}
		}
	}
	return out
}

// strays finds what somebody else has written over it while the look was put in place.
func (a *App) strays(mine map[plan.Slot]string) (out []move, err error) {
	for _, s := range choice {
		v, ok := mine[s]
		if !ok {
			continue
		}
		now, err := a.setting(s)
		if err != nil {
			return nil, err
		}
		if !same(now, &v) {
			out = append(out, move{Slot: s.String(), After: &v})
		}
	}
	return out, nil
}

func (a *App) hold(mine map[plan.Slot]string) error {
	stray, err := a.strays(mine)
	if err != nil || len(stray) == 0 {
		return err
	}
	if err := a.settings(stray, func(m move) *string { return m.After }); err != nil {
		return err
	}
	return a.Desktop.Changed(choice)
}

func (a *App) held(mine map[plan.Slot]string) error {
	stray, err := a.strays(mine)
	if err == nil && len(stray) > 0 {
		err = fmt.Errorf("somebody else changed %s", stray[0].Slot)
	}
	return err
}

// landed compares what the look brings along with what KDE has in its defaults now. A program that ends without a
// complaint has not always done its work.
func (a *App) landed(id string) error {
	var raw []byte
	err := os.ErrNotExist
	for _, d := range append([]string{a.World.Data}, a.World.Shared...) {
		if raw, err = os.ReadFile(filepath.Join(d, "plasma/look-and-feel", id, "contents/defaults")); err == nil {
			break
		}
	}
	if err != nil {
		return err
	}
	look := kconf.Parse(raw)
	for s, field := range brought {
		want := look.Get(s.File+"]["+s.Group, s.Key)
		if field == "" || want == nil || *want == "" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(a.World.Config, "kdedefaults", s.File))
		if err != nil {
			return err
		}
		if now := kconf.Parse(raw).Get(s.Group, s.Key); !same(now, want) {
			return fmt.Errorf("the look %s is not in place: %s should be %q", id, s, *want)
		}
	}
	return nil
}

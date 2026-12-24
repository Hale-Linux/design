// Package live talks to the running desktop: Plasma, KWin and the service for keys. Everything goes through Desktop,
// so the rest of the program can be tested without one.
package live

import (
	"errors"

	"github.com/Hale-Linux/design/internal/plan"
)

// ErrAway says that there is no desktop to talk to, for example before the login.
var ErrAway = errors.New("the desktop is not running")

// ErrNone says that the running desktop does not have what a value is for.
var ErrNone = errors.New("the desktop does not have this part")

// Desktop is the running desktop.
type Desktop interface {
	// Here tells whether the desktop runs, and connects to it.
	Here() bool
	// Read returns the present value of a slot.
	Read(plan.Slot) (string, error)
	// Write changes slots of one kind together, so that the strip moves once and not four times.
	Write(map[plan.Slot]string) error
	// Owners lists whatever else listens to a key now, as slots with the names for people. except is the slot that
	// the key is meant for.
	Owners(key string, except plan.Slot) (map[plan.Slot]string, error)
	// Usual returns the key that the maker of an action gave it.
	Usual(plan.Slot) (string, error)
	// Changed tells the programs that settings were written.
	Changed([]plan.Slot) error
	// Look makes KDE read a look again, with its colours, icons, pointer and window frames.
	Look(id string) error
	// Follow makes the terminal and GTK programs follow.
	Follow() error
}

package app

import (
	"os"
	"strings"
	"testing"

	"github.com/Hale-Linux/design/internal/schema"
)

// older lets a hale-design work that has never heard of widgets, as after going back one version of the system: it drops
// what it does not know before it does anything, and does not look at whole.json. tests/older.sh does the same with
// the real program of 0.2.
func (r *rig) older(do func()) {
	r.t.Helper()
	must := func(err error) {
		r.t.Helper()
		if err != nil {
			r.t.Fatal(err)
		}
	}
	mine, err := os.ReadFile(r.wholeFile())
	must(err)
	untouched, err := os.ReadFile(r.designFile())
	must(err)
	d, err := r.written()
	must(err)
	for _, p := range d.Below("widgets") {
		delete(d, p)
	}
	raw, err := pretty(withVersion(d))
	must(err)
	if len(d) == 0 {
		raw = nil
	}
	must(put(r.designFile(), raw))
	must(put(r.wholeFile(), nil))
	do()
	if now, _ := os.ReadFile(r.designFile()); raw != nil && string(now) == string(raw) { // a login writes no design
		must(put(r.designFile(), untouched))
	}
	l, err := r.ledger()
	must(err)
	l.Format = 0
	raw, err = pretty(l)
	must(err)
	must(put(r.dir("ledger.json"), raw))
	must(put(r.wholeFile(), mine))
}

func (r *rig) present() schema.Flat {
	r.t.Helper()
	d, bad, done, err := r.begin()
	if err != nil || len(bad) > 0 {
		r.t.Fatal(bad, err)
	}
	done()
	return d
}

func TestBackToAnOlderHaleAndForthAgain(t *testing.T) {
	const first = `{"strip": {"height": 44}, "keys": {"panel": "Meta+Shift+M"}}`
	start := func(t *testing.T) *rig {
		r := newRig(t)
		r.apply(first)
		r.put("saat", saat, `{"x": 40}`)
		return r
	}
	height := func(h string) string { return `{"strip": {"height": ` + h + `}}` }
	for name, c := range map[string]struct {
		do      func(r *rig)
		widgets bool
		height  float64
	}{
		"only a login":     {func(r *rig) { r.good(r.Refresh()) }, true, 44},
		"a change":         {func(r *rig) { r.apply(height("50")) }, true, 50},
		"several changes":  {func(r *rig) { r.apply(height("50")); r.apply(height("60")); r.good(r.Undo("")) }, true, 50},
		"another design":   {func(r *rig) { r.good(r.Load("duz", false)) }, true, 0},
		"one field back":   {func(r *rig) { r.good(r.Reset([]string{"strip.height"}, false)) }, true, 0},
		"everything back":  {func(r *rig) { r.good(r.Reset(nil, false)) }, false, 0},
		"back and undone":  {func(r *rig) { r.good(r.Reset(nil, false)); r.good(r.Undo("")) }, true, 44},
		"back and chosen":  {func(r *rig) { r.good(r.Reset(nil, false)); r.apply(height("70")) }, false, 70},
		"before the first": {func(r *rig) { r.apply(height("50")); r.good(r.Undo(r.entries()[2].ID)) }, false, 0},
	} {
		t.Run(name, func(t *testing.T) {
			r := start(t)
			write(t, r.World.Shared[0]+"/hale/designs/duz.json", `{"title": {"tr": "Düz", "en": "Plain"}, "about": {"tr": "a", "en": "b"}, "design": {"look": "day"}}`)
			r.older(func() { c.do(r) })
			d := r.present()
			if got := d.Text("widgets.saat.source", "") != ""; got != c.widgets || d.Number("strip.height", 0) != c.height || got && d.Number("widgets.saat.x", 0) != 40 {
				t.Errorf("%v", d)
			}
			r.good(r.Refresh())
			if got := len(r.widgetsShown()) == 1; got != c.widgets {
				t.Error("the desktop has not heard of it")
			}
			// Everything that was done there can be taken back here, with the widget.
			if all := r.entries(); len(all) > 2 {
				r.good(r.Undo(all[len(all)-3].ID))
				if len(r.widgetsShown()) != 1 {
					t.Error("an undo lost the widget")
				}
			}
			r.good(r.Undo(r.entries()[len(r.entries())-1].ID))
			if len(r.widgetsShown()) != 0 {
				t.Error("there was no widget at the beginning")
			}
		})
	}
}

// Nothing but widgets: for the older one there is no design at all, and it takes the empty file away.
func TestOnlyWidgetsAndAnOlderHale(t *testing.T) {
	r := newRig(t)
	r.put("saat", saat, "")
	r.older(func() { r.good(r.Refresh()) })
	if _, err := os.Stat(r.designFile()); err == nil {
		t.Fatal("this does not test what it should")
	}
	r.good(r.Refresh())
	if len(r.widgetsShown()) != 1 {
		t.Error("the widget is gone")
	}
}

func TestGoingForthKilledInTheMiddle(t *testing.T) {
	for at := 1; ; at++ {
		r := newRig(t)
		r.apply(`{"strip": {"height": 44}}`)
		r.put("saat", saat, "")
		r.older(func() { r.apply(`{"strip": {"height": 50}}`) })
		n := 0
		r.Step = func(string) {
			if n++; n == at {
				panic(stopped{})
			}
		}
		until(func() { _, _ = r.Refresh() })
		r.Step = nil
		r.good(r.Refresh())
		if d := r.present(); len(r.widgetsShown()) != 1 || d.Number("strip.height", 0) != 50 {
			t.Errorf("stopped at %d: %v", at, d)
		}
		if n < at {
			break
		}
	}
}

func TestADamagedWholeFile(t *testing.T) {
	r := newRig(t)
	r.apply(`{"strip": {"height": 44}}`)
	r.older(func() { r.apply(`{"strip": {"height": 50}}`) })
	write(t, r.wholeFile(), "[")
	if d := r.present(); d.Number("strip.height", 0) != 50 {
		t.Errorf("%v", d)
	}
	if a, err := r.Apply(strings.NewReader(`{"strip": {"height": 48}}`), false); err != nil || !a.OK {
		t.Error(a, err)
	}
}

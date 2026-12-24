package app

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Hale-Linux/design/internal/schema"
)

const activity = "action:plasmashell/next activity"

func (r *rig) plasmaTakes(k, usual string) {
	r.desk.values[key(activity).String()] = k
	r.desk.names[activity] = "Walk through activities"
	r.desk.usual = map[string]string{activity: usual}
}

func TestPlasmaTakesAKeyOfHale(t *testing.T) {
	r := newRig(t)
	r.plasmaTakes("Meta+A; Meta+Tab", "Meta+A; Meta+Tab")
	if a := r.good(r.Refresh()); len(a.Notes) != 1 {
		t.Errorf("%v", a.Notes)
	}
	if got := r.desk.values[key(activity).String()]; got != "Meta+Tab" {
		t.Errorf("it has %q", got)
	}
	if got := r.desk.values[key("stream").String()]; got != "Meta+A" {
		t.Errorf("the stream has %q", got)
	}
	if _, err := os.Stat(r.dir("ledger.json")); err == nil {
		t.Error("nothing of this is a change of the design")
	}
	// Plasma has forgotten it at the next login.
	r.desk.values[key(activity).String()] = "Meta+A; Meta+Tab"
	r.good(r.Refresh())
	if got := r.desk.values[key(activity).String()]; got != "Meta+Tab" {
		t.Errorf("at the next login it has %q", got)
	}
	// Given back in the settings, which take it from the stream.
	r.desk.values[key(activity).String()], r.desk.values[key("stream").String()] = "Meta+A; Meta+Tab", ""
	if a := r.good(r.Refresh()); len(a.Notes) != 0 || r.desk.values[key(activity).String()] != "Meta+A; Meta+Tab" {
		t.Errorf("taken from the person: %v", a.Notes)
	}
}

// A design can give a key of Plasma to an application.
func TestAKeyOfADesignIsKeptFreeToo(t *testing.T) {
	r := newRig(t)
	r.desk.usual = map[string]string{"action:kwin/Overview": "Meta+W"}
	r.desk.names["action:kwin/Overview"] = "Overview"
	r.apply(`{"keys": {"terminal": "Meta+W"}}`)
	r.desk.values[key("action:kwin/Overview").String()] = "Meta+W"
	r.good(r.Refresh())
	if got := r.holders("Meta+W"); !slices.Equal(got, []string{key("terminal").String()}) {
		t.Errorf("%q have it", got)
	}
}

func TestAKeyThatThePersonChoseStays(t *testing.T) {
	r := newRig(t)
	r.plasmaTakes("Meta+A", "Meta+Tab") // chosen in the settings
	r.good(r.Refresh())
	if got := r.desk.values[key(activity).String()]; got != "Meta+A" {
		t.Errorf("it has %q", got)
	}
	r = newRig(t)
	r.plasmaTakes("Meta+A", "Meta+A")
	r.desk.values[key("stream").String()] = "Meta+J" // so nobody of Hale wants Meta+A
	r.good(r.Refresh())
	if got := r.desk.values[key(activity).String()]; got != "Meta+A" {
		t.Errorf("it has %q", got)
	}
}

func TestAKeyOfHaleGoesBackWithADesign(t *testing.T) {
	r := newRig(t)
	r.plasmaTakes("Meta+A", "Meta+A")
	r.good(r.Refresh())
	r.apply(`{"keys": {"stream": "Meta+J"}}`)
	r.good(r.Reset(nil, false))
	if got := r.desk.values[key("stream").String()]; got != "Meta+A" {
		t.Errorf("the stream has %q", got)
	}
	if got := r.desk.values[key(activity).String()]; got != "" {
		t.Errorf("both have it: %q", got)
	}
}

// allOfPlasma is a desktop in which every action of Plasma has the key that KDE gave it. Two of them are ours: the start
// button that opens the field, and what closes a window.
func allOfPlasma(t *testing.T) (*rig, []string) {
	r := newRig(t)
	raw, err := os.ReadFile("../../tests/testdata/plasma-keys.tsv")
	if err != nil {
		t.Fatal(err)
	}
	r.desk.usual = map[string]string{}
	var keys []string
	for line := range strings.Lines(string(raw)) {
		p := strings.Split(strings.TrimSpace(line), "\t")
		if len(p) != 3 || p[1] == "activate application launcher" || p[1] == "Window Close" {
			continue
		}
		name := "action:" + p[0] + "/" + p[1]
		if before := r.desk.usual[name]; before != "" {
			p[2] = before + "; " + p[2]
		} else {
			r.desk.names[name] = p[1]
		}
		r.desk.usual[name], r.desk.values[key(name).String()] = p[2], p[2]
		keys = append(keys, strings.Split(p[2], "; ")...)
	}
	slices.Sort(keys)
	return r, slices.Compact(keys)
}

func (r *rig) holders(k string) (out []string) {
	for s, v := range r.desk.values {
		if strings.HasPrefix(s, "@") && slices.Contains(strings.Split(v, "; "), k) {
			out = append(out, s)
		}
	}
	return out
}

func TestNoKeyOfHaleBelongsToPlasma(t *testing.T) {
	r, _ := allOfPlasma(t)
	r.good(r.Refresh())
	for name, k := range schema.Keys {
		if got := r.holders(k); !slices.Equal(got, []string{key(name).String()}) {
			t.Errorf("%s of %s belongs to %q", k, name, got)
		}
	}
}

func TestADesignCanTakeEveryKeyOfPlasma(t *testing.T) {
	_, all := allOfPlasma(t)
	taken := 0
	for _, k := range all {
		r, _ := allOfPlasma(t)
		r.good(r.Refresh())
		before := maps.Clone(r.desk.values)
		a, err := r.Apply(strings.NewReader(`{"keys": {"terminal": "`+k+`"}}`), false)
		if err != nil {
			t.Fatal(err)
		}
		if !a.OK {
			continue // no key for a design, for instance those that play music
		}
		if got := r.holders(k); len(got) > 1 || r.desk.values[key("terminal").String()] == k && !slices.Equal(got, []string{key("terminal").String()}) {
			t.Errorf("%s belongs to %q", k, got)
		}
		if len(a.Changed) > 0 {
			taken++
		}
		r.good(r.Reset(nil, false))
		if !maps.Equal(before, r.desk.values) {
			t.Errorf("%s: a reset does not give it back", k)
		}
	}
	if taken < 40 {
		t.Errorf("only %d keys were tried", taken)
	}
}

package app

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Hale-Linux/design/internal/plan"
)

// showRig is a person with the ready designs, and with all icons and pictures that these want.
func showRig(t *testing.T) (*rig, []string) {
	r := realRig(t)
	share := r.World.Shared[0]
	all, err := filepath.Glob("../../designs/*.json")
	if err != nil || len(all) < 8 {
		t.Fatal(all, err)
	}
	var names []string
	for _, f := range all {
		name := strings.TrimSuffix(filepath.Base(f), ".json")
		names = append(names, name)
		copyInto(t, f, share+"/hale/designs/"+name+".json")
	}
	for _, i := range []string{"Hale-line", "Hale-line-dark"} {
		write(t, share+"/icons/"+i+"/index.theme", "")
	}
	for _, w := range []string{"Hale", "HaleEclipse", "HaleFrost", "HaleRidges", "HaleSea", "HaleSky", "HaleTrails"} {
		write(t, share+"/wallpapers/"+w+"/metadata.json", "{}")
	}
	return r, names
}

var number = regexp.MustCompile(`"id": "[^"]*"`)

// sorted writes the settings of KDE as one line for each value. Their order means nothing.
func sorted(text string) string {
	var out []string
	group := ""
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, "[") {
			group = line
		} else if line != "" {
			out = append(out, group+line)
		}
	}
	slices.Sort(out)
	return strings.Join(out, "\n")
}

// outcome is everything that a person can see of a design. Each change has a number of its own.
func (r *rig) outcome() map[string]string {
	out := r.state()
	for k, v := range out {
		if strings.HasPrefix(k, ".config/") && strings.HasPrefix(strings.TrimSpace(v), "[") {
			v = sorted(v)
		}
		out[k] = strings.ReplaceAll(number.ReplaceAllString(v, ""), r.root, "")
	}
	return out
}

// What a design looks like depends on the design alone, whatever was there before.
func TestTheWayToADesignDoesNotMatter(t *testing.T) {
	_, names := showRig(t)
	bare, _ := showRig(t)
	plain := bare.outcome()
	alone := map[string]map[string]string{}
	for _, n := range names {
		r, _ := showRig(t)
		r.good(r.Load(n, false))
		alone[n] = r.outcome()
	}
	ways := map[string]func(r *rig, first string){
		"straight": func(*rig, string) {},
		"over a reset": func(r *rig, _ string) {
			r.good(r.Reset(nil, false))
			r.equal("reset", r.outcome(), plain)
		},
		"over an undo": func(r *rig, _ string) {
			r.good(r.Undo(""))
			r.equal("undo", r.outcome(), plain)
		},
		"over the undo of a reset": func(r *rig, first string) {
			r.good(r.Reset(nil, false))
			r.good(r.Undo(""))
			r.equal("undo of a reset", r.outcome(), alone[first])
		},
		"with one border before": func(r *rig, _ string) { r.apply(`{"windows": {"border": 4}, "icons": "Hale"}`) },
		"after a night change by the clock": func(r *rig, _ string) {
			r.set("kdeglobals", "KDE", "LookAndFeelPackage", plan.Looks["day"])
			if err := r.desk.Look(plan.Looks["day"]); err != nil {
				t.Fatal(err)
			}
		},
	}
	for way, between := range ways {
		for _, first := range names {
			for _, then := range names {
				t.Run(way+"/"+first+" "+then, func(t *testing.T) {
					r, _ := showRig(t)
					r.good(r.Load(first, false))
					between(r, first)
					r.good(r.Load(then, false))
					r.equal(way, r.outcome(), alone[then])
				})
			}
		}
	}
	// Once through everything in one home.
	r, _ := showRig(t)
	for _, first := range names {
		for _, then := range names {
			r.good(r.Load(first, false))
			r.good(r.Load(then, false))
			r.equal(first+" then "+then, r.outcome(), alone[then])
		}
	}
	r.good(r.Reset(nil, false))
	r.equal("in the end", r.outcome(), plain)
}

// The program that changes day and night by the clock can be in the middle of its work.
func TestSomebodyElsePutsALookInPlace(t *testing.T) {
	want, _ := showRig(t)
	want.good(want.Load("lavanta", false))
	r, _ := showRig(t)
	r.set("kdeglobals", "KDE", "AutomaticLookAndFeel", "true")
	r.apply(`{"windows": {"border": 4}}`)
	times := 0
	r.desk.rival = func() {
		if times++; times < 2 {
			r.set("kdeglobals", "KDE", "LookAndFeelPackage", plan.Looks["day"])
		}
	}
	if a := r.good(r.Load("lavanta", false)); len(a.Notes) > 0 {
		t.Errorf("%v", a.Notes)
	}
	r.equal("against a rival", r.outcome(), want.outcome())
}

func TestALookThatDidNotArriveIsTold(t *testing.T) {
	want, _ := showRig(t)
	want.good(want.Load("lavanta", false))
	for _, how := range []string{"look", "silent"} {
		r, _ := showRig(t)
		r.desk.broken = how
		if a := r.good(r.Load("lavanta", false)); !slices.Contains(a.Notes, unseen) {
			t.Errorf("%s: %v", how, a.Notes)
		}
		if a := r.good(r.Refresh()); !slices.Contains(a.Notes, unseen) {
			t.Errorf("%s: refresh says nothing: %v", how, a.Notes)
		}
		r.desk.broken = ""
		if a := r.good(r.Refresh()); len(a.Notes) > 0 {
			t.Errorf("%s: %v", how, a.Notes)
		}
		r.equal(how, r.outcome(), want.outcome())
		seen := len(r.desk.looks)
		r.good(r.Refresh())
		if len(r.desk.looks) != seen {
			t.Errorf("%s: done once more", how)
		}
	}
}

// A person with a value of their own chooses a design, KDE's program breaks down, and they choose the next one.
func TestWhatWasKeptDoesNotWinOverADesign(t *testing.T) {
	want, _ := showRig(t)
	want.good(want.Load("lavanta", false))
	r, _ := showRig(t)
	r.set("kwinrc", "org.kde.kdecoration2", "BorderSize", "None")
	r.set("kdeglobals", "Icons", "Theme", "Papirus")
	r.desk.broken = "look"
	r.apply(`{"colors": {"night": {"accent": "#7AA2F7"}}}`)
	r.desk.broken = ""
	r.good(r.Load("lavanta", false))
	r.equal("after a breakdown", r.outcome(), want.outcome())
	r.good(r.Load("gunbatimi", false))
	r.good(r.Load("lavanta", false))
	r.equal("and later", r.outcome(), want.outcome())
}

// Who changes to day in KDE's settings has chosen that; a new accent does not take it back.
func TestDayChosenElsewhereStays(t *testing.T) {
	r, _ := showRig(t)
	r.good(r.Load("lavanta", false))
	r.set("kdeglobals", "KDE", "LookAndFeelPackage", plan.Looks["day"])
	r.apply(`{"colors": {"night": {"accent": "#7AA2F7"}}}`)
	if got := r.value("kdeglobals", "KDE", "LookAndFeelPackage"); got != plan.Looks["day"] {
		t.Error(got)
	}
	if got := r.desk.looks[len(r.desk.looks)-1]; got != plan.Looks["day"] {
		t.Error(got)
	}
}

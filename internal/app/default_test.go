package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
)

// builtIn is what KDE does when Hale does not deliver a value of its own. Where the effect of a value is off, its
// other values are not seen.
var builtIn = map[string]string{
	"breezerc|Windeco|HideTitleBar": "false", "breezerc|Windeco|RoundedCorners": "true", "breezerc|Windeco|OutlineEnabled": "true",
	"kwinrc|Plugins|translucencyEnabled": "false", "kwinrc|Plugins|hale-gapsEnabled": "false", "kdeglobals|KDE|AnimationDurationFactor": "1",
	"kwinrc|Effect-translucency|Inactive": "100", "kwinrc|Effect-translucency|MoveResize": "100", "kwinrc|Script-hale-gaps|Gap": "0",
}

func copyInto(t *testing.T, from, to string) {
	t.Helper()
	raw, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	write(t, to, string(raw))
}

// realRig is a person on what theme really delivers.
func realRig(t *testing.T) *rig {
	r := newRig(t)
	share := r.World.Shared[0]
	for _, f := range []string{"kdeglobals", "kwinrc", "breezerc", "kcminputrc"} {
		copyInto(t, "../../../theme/defaults/xdg/"+f, share+"/hale/xdg/"+f)
	}
	for id, of := range map[string]string{"org.halelinux.gece.desktop": "gece", "org.halelinux.gunduz.desktop": "gunduz"} {
		copyInto(t, "../../../theme/lookandfeel/"+of+"/contents/defaults", share+"/plasma/look-and-feel/"+id+"/contents/defaults")
	}
	if err := r.desk.Look(plan.Looks["night"]); err != nil { // as the setup leaves it
		t.Fatal(err)
	}
	r.desk.looks = nil
	return r
}

func (r *rig) looks() map[string]any {
	r.t.Helper()
	raw, err := os.ReadFile(r.lookFile())
	if err != nil {
		r.t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(raw, &v); err != nil {
		r.t.Fatal(err)
	}
	delete(v, "id")
	delete(v, "name")
	return v
}

// Whoever changes one thing must not see another one change. So a design that only says what is the default anyway
// must look exactly like Hale: every default in the schema is what Hale delivers.
func TestDefaultsAreWhatHaleDelivers(t *testing.T) {
	plain := realRig(t)
	plain.apply(`{"name": "nothing but a name"}`)
	want := fmt.Sprint(plain.looks())
	clock := realRig(t)
	clock.put("saat", saat, "")
	withClock := strings.ReplaceAll(fmt.Sprint(clock.looks()), clock.root, "")
	for p, f := range schema.Fields() {
		if f.Default == nil || f.Default == "" || p == "version" {
			continue
		}
		r, want := realRig(t), want
		if field, ok := strings.CutPrefix(p, "widgets.NAME."); ok {
			p, want = "widgets.saat."+field, withClock
			r.put("saat", saat, "")
		}
		part, _ := json.Marshal(schema.Flat{p: f.Default}.Tree())
		r.apply(string(part))
		if got := strings.ReplaceAll(fmt.Sprint(r.looks()), r.root, ""); got != want {
			t.Errorf("%s: look.json is\n%s\nand not\n%s", p, got, want)
		}
		l, err := r.ledger()
		if err != nil {
			t.Fatal(err)
		}
		for name, value := range l.Slots {
			s := strings.SplitN(name, "|", 3)
			if strings.HasPrefix(s[0], "@") {
				if s[0] == plan.Key && value != schema.Keys[s[2]] {
					t.Errorf("%s: the key of %s becomes %q", p, s[2], value)
				}
				continue
			}
			shipped := r.World.Shipped(s[0], s[1], s[2])
			if shipped == "" {
				shipped = builtIn[name]
			}
			if value != shipped {
				t.Errorf("%s: %s becomes %q, Hale delivers %q", p, name, value, shipped)
			}
		}
	}
}

// What stands in look.json for somebody who chose nothing is what the desktop draws without look.json.
func TestTheDesktopHasTheSameDefaults(t *testing.T) {
	raw, err := os.ReadFile("../../../desktop/module/Design.js")
	if err != nil {
		t.Skip("the repository desktop is not beside this one")
	}
	r := realRig(t)
	r.apply(`{"name": "x"}`)
	strip := r.looks()["strip"].(map[string]any)
	for name, pattern := range map[string]string{
		"marks": `marks: one\(given\.marks, \["(\w*)"`, "clock": `clock: one\(given\.clock, \["(\w*)"`,
		"height": `height: Math\.round\(number\(given\.height, 40, 96, (\d+)\)`, "opacity": `opacity: number\(given\.opacity, 0\.35, 1, (\d)\)`,
	} {
		m := regexp.MustCompile(pattern).FindSubmatch(raw)
		if m == nil {
			t.Errorf("Design.js is written differently now: %s", name)
		} else if got := fmt.Sprint(strip[name]); got != string(m[1]) {
			t.Errorf("%s is %s here and %s in the desktop", name, got, m[1])
		}
	}
	for name, want := range map[string]any{"position": "bottom", "width": "full", "floating": false, "ground": false, "date": false, "apps": nil} {
		if strip[name] != want {
			t.Errorf("%s is %v", name, strip[name])
		}
	}
}

func TestIconsFollowTheMood(t *testing.T) {
	r := realRig(t)
	for _, name := range []string{"Hale-line", "Hale-line-dark"} {
		write(t, filepath.Join(r.World.Shared[0], "icons", name, "index.theme"), "")
	}
	for given, want := range map[string][2]string{
		"Hale": {"Hale-dark", "Hale"}, "Hale-dark": {"Hale-dark", "Hale"}, "Hale-line": {"Hale-line-dark", "Hale-line"},
		"Hale-line-dark": {"Hale-line-dark", "Hale-line"}, "Papirus": {"Papirus-Dark", "Papirus"},
	} {
		if night, day := r.World.Icons(given, "night"), r.World.Icons(given, "day"); night != want[0] || day != want[1] {
			t.Errorf("%s: %s by night, %s by day", given, night, day)
		}
	}
	// Marks alone: the matching icons are offered, not forced.
	a := r.apply(`{"strip": {"marks": "line"}}`)
	if len(a.Notes) != 1 || !strings.Contains(a.Notes[0].TR, "Hale-line") || !strings.Contains(a.Notes[0].EN, "Hale-line") {
		t.Errorf("%v", a.Notes)
	}
	if a = r.apply(`{"strip": {"marks": "line"}, "icons": "Hale-line"}`); len(a.Notes) != 0 {
		t.Errorf("%v", a.Notes)
	}
	// And another change leaves the marks as they are.
	r.apply(`{"fonts": {"scale": 1.1}}`)
	if m := r.looks()["strip"].(map[string]any)["marks"]; m != "line" {
		t.Error(m)
	}
}

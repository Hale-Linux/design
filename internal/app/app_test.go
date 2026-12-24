package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Hale-Linux/design/internal/kconf"
	"github.com/Hale-Linux/design/internal/plan"
)

func TestEverythingArrives(t *testing.T) {
	r := newRig(t)
	a := r.apply(everything)
	if len(a.Changed) < 30 || a.ID == "" || a.Text == nil {
		t.Errorf("%+v", a)
	}
	for at, want := range map[[3]string]string{
		{"kdeglobals", "General", "font"}:                   "Fira Sans,12.6,-1,5,400,0,0,0,0,0,0,0,0,0,0,1",
		{"kdeglobals", "KDE", "AutomaticLookAndFeel"}:       "false",
		{"kdeglobals", "KDE", "LookAndFeelPackage"}:         "org.halelinux.gunduz.desktop",
		{"kdeglobals", "KDE", "SingleClick"}:                "true",
		{"kdeglobals", "KDE", "AnimationDurationFactor"}:    "0.5",
		{"kwinrc", "org.kde.kdecoration2", "ButtonsOnLeft"}: "XIA",
		{"kwinrc", "Plugins", "blurEnabled"}:                "true",
		{"kwinrc", "Script-hale-gaps", "Gap"}:               "12",
		{"kwinrc", "Effect-translucency", "Inactive"}:       "90",
		{"breezerc", "Windeco", "HideTitleBar"}:             "true",
		{"kcminputrc", "Mouse", "cursorSize"}:               "32",
	} {
		if got := r.value(at[0], at[1], at[2]); got != want {
			t.Errorf("%v is %s, not %s", at, got, want)
		}
	}
	for s, want := range map[plan.Slot]string{
		{File: plan.Panel, Key: "location"}: "top", {File: plan.Panel, Key: "height"}: "44", {File: plan.Panel, Key: "length"}: "fit",
		key("panel"): "Meta+A", key("stream"): "Meta+M", key("field"): "Meta+Space", key("app:org.mozilla.firefox.desktop"): "Meta+T",
		key("action:kwin/Edit Tiles"): "",
	} {
		if got := r.desk.values[s.String()]; got != want {
			t.Errorf("%s is %q, not %q", s, got, want)
		}
	}
	if !strings.Contains(r.desk.values[plan.Slot{File: plan.Wallpaper}.String()], "wallpapers/HaleSea") {
		t.Error("no picture")
	}
	if !slices.Equal(r.desk.looks, []string{"org.halelinux.gunduz.desktop"}) || r.desk.follows != 1 {
		t.Errorf("looks %v, follows %d", r.desk.looks, r.desk.follows)
	}
	// Meta+T belonged to somebody: that is said.
	if !slices.ContainsFunc(a.Notes, func(n Note) bool {
		return strings.Contains(n.TR, "Kutucuk düzenleyici") && strings.Contains(n.EN, "Meta+T")
	}) {
		t.Errorf("%v", a.Notes)
	}
	night := filepath.Join(r.World.Data, "plasma/look-and-feel/org.halelinux.gece.desktop/contents/defaults")
	raw, _ := os.ReadFile(night)
	f := kconf.Parse(raw)
	if *f.Get("kdeglobals][Icons", "Theme") != "Papirus-Dark" || *f.Get("kwinrc][org.kde.kdecoration2", "BorderSize") != "Normal" {
		t.Errorf("%s", raw)
	}
	scheme, _ := os.ReadFile(filepath.Join(r.World.Data, "color-schemes/HaleGece.colors"))
	if !strings.Contains(string(scheme), "BackgroundNormal=26,27,38") {
		t.Error("the colours are not in the scheme")
	}
	lines, _ := filepath.Glob(filepath.Join(r.World.Data, "color-schemes/hale-line/gece-*.colors"))
	if len(lines) != 1 {
		t.Fatal("schemes for the line:", lines)
	}
	line, _ := os.ReadFile(lines[0])
	if !strings.Contains(string(line), "\nframe=122,162,247\n") || !strings.Contains(string(line), "[Colors:Window]") || strings.Contains(string(line), "[Colors:Header]") {
		t.Errorf("KWin would not see the colour of the line: %s", line)
	}
	var look plan.Look
	raw, _ = os.ReadFile(r.lookFile())
	if err := json.Unmarshal(raw, &look); err != nil || look.Moods["night"]["base"] != "#1A1B26" || look.ID != a.ID || look.Strip["height"] != 44.0 || look.Keys["calendar"] != "Meta+C" {
		t.Errorf("%v %s", err, raw)
	}
}

// The words of the strip have a ground wherever something else than the sky of the design is behind them.
func TestGroundOfTheStrip(t *testing.T) {
	for design, want := range map[string]struct {
		ground  bool
		opacity float64
	}{
		`{"colors": {"day": {"accent": "#AA3355"}}}`:                {false, 1},
		`{"wallpaper": {"kind": "picture", "name": "HaleSea"}}`:     {true, 0.6},
		`{"wallpaper": {"kind": "color", "color": "#E4E2DB"}}`:      {true, 1},
		`{"wallpaper": {"kind": "sky"}, "strip": {"opacity": 0.5}}`: {true, 0.5},
	} {
		r := newRig(t)
		r.apply(design)
		var look plan.Look
		raw, _ := os.ReadFile(r.lookFile())
		if err := json.Unmarshal(raw, &look); err != nil || look.Strip["ground"] != want.ground || look.Strip["opacity"] != want.opacity {
			t.Errorf("%s: %v %v", design, err, look.Strip)
		}
	}
}

// A plain colour goes on under the strip without an edge as long as its words can be read there.
func TestPlainColourUnderTheStrip(t *testing.T) {
	r := newRig(t)
	r.apply(`{"look": "day", "colors": {"day": {"text": "#1C1C1C"}}, "wallpaper": {"kind": "color", "color": "#E4E2DB"}}`)
	var look plan.Look
	raw, _ := os.ReadFile(r.lookFile())
	if err := json.Unmarshal(raw, &look); err != nil || look.Moods["day"]["sky"] != "#E4E2DB" || look.Moods["night"]["sky"] == "#E4E2DB" {
		t.Errorf("%v %v %v", err, look.Moods["day"]["sky"], look.Moods["night"]["sky"])
	}
}

// (d) What was there before is there again, file by file.
func TestResetGivesTheDeliveredState(t *testing.T) {
	r := newRig(t)
	before := r.state()
	r.apply(`{"colors": {"day": {"accent": "#AA3355"}}}`)
	r.apply(everything)
	r.good(r.Reset(nil, false))
	r.equal("after the reset", r.state(), before)
	if len(r.desk.looks) < 3 {
		t.Error("KDE did not read the delivered look again")
	}
}

func TestResetOfOneField(t *testing.T) {
	r := newRig(t)
	r.apply(everything)
	a := r.good(r.Reset([]string{"strip", "keys.app:org.mozilla.firefox.desktop"}, false))
	if len(a.Changed) != 7 {
		t.Errorf("%v", a.Changed)
	}
	if r.desk.values[plan.Slot{File: plan.Panel, Key: "height"}.String()] != "56" || r.desk.values[key("action:kwin/Edit Tiles").String()] != "Meta+T" {
		t.Error("not everything went back")
	}
	if r.value("kwinrc", "Plugins", "blurEnabled") != "true" {
		t.Error("too much went back")
	}
}

func TestUndo(t *testing.T) {
	r := newRig(t)
	start := r.state()
	first := r.apply(`{"fonts": {"scale": 1.5}, "strip": {"height": 60}}`)
	one := r.state()
	r.apply(everything)
	two := r.state()
	r.good(r.Reset(nil, false))
	drop := func(m map[string]string) map[string]string { delete(m, ".config/hale/look.json"); return m } // its id is new
	r.good(r.Undo(""))                                                                                    // the reset itself
	r.equal("undo of the reset", drop(r.state()), drop(two))
	all := r.entries()
	r.good(r.Undo(all[2].ID)) // everything
	r.equal("undo", drop(r.state()), drop(one))
	a := r.good(r.Undo(first.ID))
	r.equal("undo of the first", r.state(), start)
	if len(a.Notes) == 0 || !strings.Contains(a.Notes[len(a.Notes)-1].EN, "after it") {
		t.Errorf("%v", a.Notes)
	}
	for _, id := range []string{"nothing", "../../../x"} {
		if a, err := r.Undo(id); err != nil || a.OK || len(a.Errors) != 1 {
			t.Errorf("%s: %+v %v", id, a, err)
		}
	}
}

// A value that the person had in KDE's settings before comes back with undo, although a reset gives the delivered one.
func TestUndoBringsBackWhatThePersonHad(t *testing.T) {
	r := newRig(t)
	r.set("kdeglobals", "General", "font", "Mine,11")
	before := r.state()
	r.apply(`{"fonts": {"text": "Fira Sans"}}`)
	if r.value("kdeglobals", "General", "font") == "Mine,11" {
		t.Fatal("what was asked for has to win")
	}
	r.good(r.Undo(""))
	r.equal("undo", r.state(), before)
}

// (a) An update brings new defaults.
func TestUpdate(t *testing.T) {
	r := newRig(t)
	r.apply(`{"fonts": {"scale": 1.2}, "windows": {"gaps": 8, "opacity": 0.9}, "colors": {"night": {"accent": "#7AA2F7"}}, "strip": {"height": 60}}`)
	if a := r.good(r.Refresh()); len(r.desk.looks) != 1 || len(a.Changed) > 0 {
		t.Error("nothing had changed, but something was done")
	}
	// The person changes two things outside: in KDE's settings and at the strip.
	r.set("kwinrc", "Effect-translucency", "Inactive", "70")
	height := plan.Slot{File: plan.Panel, Key: "height"}.String()
	r.desk.values[height] = "72"
	// The new Hale has another font, another start screen and another gap script.
	share := r.World.Shared[0]
	write(t, share+"/hale/xdg/kdeglobals", strings.ReplaceAll(shippedGlobals, "font=Inter,10.5", "font=Neu,11"))
	for _, id := range plan.Looks {
		write(t, share+"/plasma/look-and-feel/"+id+"/contents/splash/Splash.qml", "// v2")
	}
	r.good(r.Refresh())
	if got := r.value("kdeglobals", "General", "font"); !strings.HasPrefix(got, "Neu,13.2,") {
		t.Errorf("the new font did not come, or the size went: %s", got)
	}
	splash, _ := os.ReadFile(filepath.Join(r.World.Data, "plasma/look-and-feel/org.halelinux.gece.desktop/contents/splash/Splash.qml"))
	if string(splash) != "// v2" {
		t.Error("the start screen is still the old one")
	}
	if r.value("kwinrc", "Script-hale-gaps", "Gap") != "8" || r.value("kwinrc", "Effect-translucency", "Inactive") != "70" || r.desk.values[height] != "72" {
		t.Error("something that was chosen is gone")
	}
	looks := len(r.desk.looks)
	r.good(r.Refresh())
	if len(r.desk.looks) != looks {
		t.Error("it works again at every login")
	}
	// Asked for again, the wish wins.
	r.apply(`{"strip": {"height": 60}}`)
	if r.desk.values[height] == "60" {
		t.Log("the same value again changed the strip back")
	}
	r.apply(`{"strip": {"height": 48}}`)
	if r.desk.values[height] != "48" {
		t.Error("what was asked for did not come")
	}
}

// Whoever chose other colours in KDE's settings keeps them at the next update; icons survive that a look is read again.
func TestOthersKeepTheirs(t *testing.T) {
	r := newRig(t)
	r.set("kdeglobals", "Icons", "Theme", "Papirus")
	r.apply(`{"colors": {"night": {"accent": "#7AA2F7"}}}`)
	if r.value("kdeglobals", "Icons", "Theme") != "Papirus" {
		t.Error("the icons of the person went away with the look")
	}
	r.set("kdeglobals", "General", "ColorScheme", "Nordic")
	looks := len(r.desk.looks)
	for _, id := range plan.Looks {
		write(t, r.World.Shared[0]+"/plasma/look-and-feel/"+id+"/contents/splash/Splash.qml", "// v2")
	}
	r.good(r.Refresh())
	if len(r.desk.looks) != looks || r.value("kdeglobals", "General", "ColorScheme") != "Nordic" {
		t.Error("an update took the colours of the person away")
	}
}

// Before the desktop is there, files are written and the rest waits.
func TestWithoutADesktop(t *testing.T) {
	r := newRig(t)
	r.desk.away = true
	a := r.apply(`{"strip": {"height": 60}, "keys": {"app:org.mozilla.firefox.desktop": "Meta+T"}}`)
	if len(a.Notes) != 1 || !strings.Contains(a.Notes[0].EN, "next login") {
		t.Errorf("%v", a.Notes)
	}
	r.desk.away = false
	b := r.good(r.Refresh())
	if r.desk.values[plan.Slot{File: plan.Panel, Key: "height"}.String()] != "60" || r.desk.values[key("action:kwin/Edit Tiles").String()] != "" {
		t.Error("it did not come at the next login")
	}
	if len(b.Notes) != 1 || !strings.Contains(b.Notes[0].EN, "Meta+T") {
		t.Errorf("%v", b.Notes)
	}
	// The same when one part of the desktop does not answer.
	r.desk.broken = "write"
	r.apply(`{"strip": {"height": 70}}`)
	r.desk.broken = ""
	r.good(r.Refresh())
	if r.desk.values[plan.Slot{File: plan.Panel, Key: "height"}.String()] != "70" {
		t.Error("it was not tried again")
	}
}

func TestDryRunChangesNothing(t *testing.T) {
	r := newRig(t)
	before := r.state()
	a, err := r.Apply(strings.NewReader(everything), true)
	r.good(a, err)
	if len(a.Changed) < 30 || !slices.ContainsFunc(a.Notes, func(n Note) bool { return strings.Contains(n.EN, "Meta+T") }) {
		t.Errorf("%+v", a)
	}
	r.equal("dry run", r.state(), before)
	if len(r.entries()) != 0 {
		t.Error("it is in the history")
	}
}

func TestTheHistoryEnds(t *testing.T) {
	r := newRig(t)
	for i := range Kept + 5 {
		r.apply(`{"strip": {"height": ` + string(rune('4'+i%3)) + `4}}`)
	}
	if n := len(r.entries()); n != Kept {
		t.Errorf("%d", n)
	}
}

func TestSaveLoadList(t *testing.T) {
	r := newRig(t)
	write(t, r.World.Shared[0]+"/hale/designs/sis.json", `{"title": {"tr": "Sis", "en": "Mist"}, "about": {"tr": "a", "en": "b"}, "design": {"version": 1, "name": "Sis", "look": "day", "colors": {"day": {"accent": "#335577"}}}}`)
	r.apply(everything)
	r.good(r.Save("Benim güzelim"))
	a := r.good(r.Load("sis", false))
	if a.Text.EN != "The look “Mist” was chosen." {
		t.Errorf("%v", a.Text)
	}
	d, _, err := r.design()
	if err != nil || d.Text("keys.panel", "") != "Meta+A" || d.Number("fonts.scale", 1) != 1.2 || d["windows.gaps"] != nil {
		t.Errorf("%v %v", d, err)
	}
	r.good(r.Load("Benim güzelim", false))
	if d, _, _ = r.design(); d.Number("windows.gaps", 0) != 12 {
		t.Error("the kept one did not come back")
	}
	out, err := r.List()
	if err != nil {
		t.Fatal(err)
	}
	list := out.(map[string]any)["designs"].([]Listed)
	if len(list) != 2 || !list[0].Present || list[0].Source != "own" || list[1].Name != "sis" || list[1].Present || list[1].Preview.Moods["day"]["accent"] == "" || list[1].Mood != "day" {
		t.Errorf("%+v", list)
	}
	for _, bad := range []string{"", "../x", "sis", "a/b", ".x", strings.Repeat("a", 90)} {
		if a, err := r.Save(bad); err != nil || a.OK {
			t.Errorf("saved as %q", bad)
		}
	}
	if a, err := r.Load("../../etc/passwd", false); err != nil || a.OK {
		t.Error("loaded from elsewhere")
	}
}

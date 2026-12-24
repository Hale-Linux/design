package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
)

type stopped struct{}

// until runs something and lets it be stopped by a panic with stopped, as a program that is killed.
func until(do func()) {
	defer func() {
		if x := recover(); x != nil {
			if _, ok := x.(stopped); !ok {
				panic(x)
			}
		}
	}()
	do()
}

// (b) The program is stopped after every single write. The next start must find the state before, or the whole new one.
func TestKilledInTheMiddle(t *testing.T) {
	const first = `{"fonts": {"scale": 1.1}, "colors": {"night": {"accent": "#AA3355"}}}`
	steps := 0
	r := newRig(t)
	r.apply(first)
	r.Step = func(string) { steps++ }
	r.apply(everything)
	if steps < 20 {
		t.Fatalf("only %d steps", steps)
	}
	for at := 1; at <= steps; at++ {
		r := newRig(t)
		r.apply(first)
		before := r.state()
		n, live := 0, false
		r.Step = func(what string) {
			live = what == "live"
			if n++; n == at {
				panic(stopped{})
			}
		}
		until(func() { _, _ = r.Apply(strings.NewReader(everything), false) })
		r.Step = nil
		r.good(r.Refresh())
		if live {
			d, _, err := r.design()
			if err != nil || d.Text("name", "") != "Mavi gece" || r.desk.values[plan.Slot{File: plan.Panel, Key: "height"}.String()] != "44" {
				t.Errorf("stopped at %d: it was written but the desktop never heard of it (%v)", at, err)
			}
			continue
		}
		r.equal("stopped in the middle", r.state(), before)
		if t.Failed() {
			t.Fatalf("step %d of %d", at, steps)
		}
	}
}

// While a change was half done the person changed something in KDE's settings: that stays.
func TestGoingBackLeavesOthersAlone(t *testing.T) {
	r := newRig(t)
	r.Step = func(what string) {
		if what == "kdeglobals" {
			panic(stopped{})
		}
	}
	until(func() { _, _ = r.Apply(strings.NewReader(`{"fonts": {"text": "Fira Sans"}}`), false) })
	r.Step = nil
	r.set("kdeglobals", "General", "font", "Mine,11")
	r.good(r.Refresh())
	if r.value("kdeglobals", "General", "font") != "Mine,11" || r.value("kdeglobals", "General", "menuFont") != "-" {
		t.Errorf("%s %s", r.value("kdeglobals", "General", "font"), r.value("kdeglobals", "General", "menuFont"))
	}
}

// A folder that cannot be written: nothing changes, and it is said.
func TestAWriteThatFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may write everywhere")
	}
	r := newRig(t)
	write(t, r.World.Data+"/color-schemes/Mine.colors", "x")
	if err := os.Chmod(r.World.Data+"/color-schemes", 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(r.World.Data+"/color-schemes", 0o700) })
	before := r.state()
	if a, err := r.Apply(strings.NewReader(everything), false); err == nil && a.OK {
		t.Error("it says that it worked")
	}
	r.equal("after a write that failed", r.state(), before)
}

// (e) What is refused, with the field and a sentence that says what to do.
func TestRefused(t *testing.T) {
	r := newRig(t)
	home := r.World.Home
	write(t, home+"/not.png", "text")
	write(t, r.root+"/secret.png", "x")
	before := r.state()
	for part, want := range map[string][2]string{
		`{`:               {"design", "JSON"},
		`[]`:              {"design", "JSON"},
		`null`:            {"design", "reset"},
		`{"a":1} {"b":2}`: {"design", "after"},
		`{"name": "` + strings.Repeat("x", 70000) + `"}`:        {"design", "64 KiB"},
		`{"colors": {"night": {"grond": "#111111"}}}`:           {"colors.night.grond", "colors.night.ground"},
		`{"colors": {"night": {"ground": "blue"}}}`:             {"colors.night.ground", "#1A1B26"},
		`{"colors": {"night": {"ground": "#FFFFFF"}}}`:          {"colors.night.ground", "too light"},
		`{"colors": "#111111"}`:                                 {"colors", "no such field"},
		`{"strip": {"height": "56"}}`:                           {"strip.height", "without quotes"},
		`{"strip": {"height": 31}}`:                             {"strip.height", "32 to 160"},
		`{"strip": {"height": -1e300}}`:                         {"strip.height", "32 to 160"},
		`{"strip": {"opacity": -0.1}}`:                          {"strip.opacity", "0 to 1"},
		`{"strip": {"apps": ["../../x.desktop"]}}`:              {"strip.apps", "desktop file"},
		`{"strip": {"apps": ["not.there.desktop"]}}`:            {"strip.apps", "no application"},
		`{"strip": {"visible": false}}`:                         {"strip.visible", "strip.height from 32"},
		`{"strip": {"hidden": true}}`:                           {"strip.hidden", "cannot be taken away"},
		`{"strip": {"battery": false}}`:                         {"strip.battery", "out of power"},
		`{"strip": {"tray": {"visible": false}}}`:               {"strip.tray.visible", "battery"},
		`{"stream": {"visible": false}}`:                        {"stream.visible", "taken back"},
		`{"panel": false}`:                                      {"panel", "keys.panel"},
		`{"field": {"hide": true}}`:                             {"field.hide", "keys.field"},
		`{"ring": "none"}`:                                      {"ring", "colors.night.ring"},
		`{"keys": {"reset": "Meta+X"}}`:                         {"keys.reset", "Hale Merkezi"},
		`{"lock": {"background": "#000000"}}`:                   {"lock.background", "same for everybody"},
		`{"keys": {"field": ""}}`:                               {"keys.field", "Meta+Space"},
		`{"keys": {"panel": " "}}`:                              {"keys.panel", "always keeps a key"},
		`{"keys": {"panel": "Meta"}}`:                           {"keys.panel", "belongs to the field"},
		`{"keys": {"panel": "Meta+A"}}`:                         {"keys.panel", "keys.stream"},
		`{"keys": {"terminal": "b"}}`:                           {"keys.terminal", "letter"},
		`{"keys": {"terminal": "Ctrl+C"}}`:                      {"keys.terminal", "programs"},
		`{"keys": {"terminal": "Meta+Foo"}}`:                    {"keys.terminal", "not known"},
		`{"keys": {"terminal": "#123"}}`:                        {"keys.terminal", "not a key"},
		`{"keys": {"app:nope.desktop": "Meta+B"}}`:              {"keys.app:nope.desktop", "no application"},
		`{"keys": {"app:../x.desktop": "Meta+B"}}`:              {"keys.app:../x.desktop", "no such field"},
		`{"fonts": {"scale": 3}}`:                               {"fonts.scale", "0.8 to 2"},
		`{"fonts": {"scale": 0.5}}`:                             {"fonts.scale", "0.8 to 2"},
		`{"fonts": {"text": "Comic"}}`:                          {"fonts.text", "Inter"},
		`{"fonts": {"text": "a\nb"}}`:                           {"fonts.text", "line breaks"},
		`{"fonts": {"mono": "a,b=c"}}`:                          {"fonts.mono", "signs"},
		`{"cursor": {"size": 8}}`:                               {"cursor.size", "16 to 256"},
		`{"cursor": {"theme": "Nope"}}`:                         {"cursor.theme", "no pointer"},
		`{"icons": "../../x"}`:                                  {"icons", "signs"},
		`{"icons": ".."}`:                                       {"icons", "no icons"},
		`{"wallpaper": {"file": "/etc/passwd"}}`:                {"wallpaper.file", "home folder"},
		`{"wallpaper": {"file": "` + r.root + `/secret.png"}}`:  {"wallpaper.file", "home folder"},
		`{"wallpaper": {"file": "` + home + `/../secret.png"}}`: {"wallpaper.file", "home folder"},
		`{"wallpaper": {"file": "` + home + `/not.png"}}`:       {"wallpaper.file", "PNG, JPEG"},
		`{"wallpaper": {"file": "a.png"}}`:                      {"wallpaper.file", "whole path"},
		`{"wallpaper": {"name": "Nope"}}`:                       {"wallpaper.name", "HaleSea"},
		`{"wallpaper": {"kind": "picture"}}`:                    {"wallpaper", "either"},
		`{"wallpaper": {"kind": "color"}}`:                      {"wallpaper.color", "needs a colour"},
		`{"terminal": {"colors": {"normal": ["#111111"]}}}`:     {"terminal.colors.normal", "eight"},
		`{"windows": {"blur": "yes"}}`:                          {"windows.blur", "true or false"},
		`{"version": 2}`:                                        {"version", "1 to 1"},
		`{"look": "dark"}`:                                      {"look", "night"},
	} {
		for _, dry := range []bool{true, false} {
			a, err := r.Apply(strings.NewReader(part), dry)
			if err != nil || a.OK || len(a.Errors) == 0 {
				t.Errorf("%.80s: %+v %v", part, a, err)
				continue
			}
			if e := a.Errors[0]; e.Field != want[0] || !strings.Contains(e.Text, want[1]) {
				t.Errorf("%.80s: %s: %s", part, e.Field, e.Text)
			}
		}
	}
	r.equal("after all that was refused", r.state(), before)
}

// A file that somebody edited, or a design from somewhere else, cannot take a protected part away either.
func TestEditedByHand(t *testing.T) {
	const evil = `{"version": 1, "strip": {"height": 4, "visible": false, "opacity": -1, "position": "top"},
	 "keys": {"panel": "", "field": "", "stream": "Meta+M"}, "fonts": {"scale": 9}, "cursor": {"size": 1}, "windows": {"gaps": 8}}`
	r := newRig(t)
	write(t, r.designFile(), evil)
	a := r.good(r.Refresh())
	if len(a.Notes) < 8 {
		t.Errorf("%v", a.Notes)
	}
	for s, want := range map[plan.Slot]string{
		{File: plan.Panel, Key: "height"}: "56", {File: plan.Panel, Key: "location"}: "top",
		key("field"): "Meta", key("panel"): "Meta+M", key("stream"): "Meta+A",
	} {
		if got := r.desk.values[s.String()]; got != want {
			t.Errorf("%s is %q", s, got)
		}
	}
	var look plan.Look
	raw, _ := os.ReadFile(r.lookFile())
	if err := json.Unmarshal(raw, &look); err != nil || look.Scale != 1 || look.Strip["opacity"] != 1.0 ||
		look.Strip["height"] != 56.0 || look.Keys["panel"] != "Meta+M" || look.Keys["field"] != "Meta" {
		t.Errorf("%s", raw)
	}
	if r.value("kwinrc", "Script-hale-gaps", "Gap") != "8" || r.value("kcminputrc", "Mouse", "cursorSize") != "-" {
		t.Error("what was fine should have come, and nothing else")
	}
	// The same as a design to load: it is refused as a whole.
	r = newRig(t)
	before := r.state()
	write(t, filepath.Join(r.World.Shared[0], "hale/designs/evil.json"), `{"title":{"tr":"a","en":"b"},"design":`+evil+`}`)
	b, err := r.Load("evil", false)
	if err != nil || b.OK || len(b.Errors) < 6 {
		t.Errorf("%+v %v", b, err)
	}
	r.equal("after loading it", r.state(), before)
}

func TestABrokenDesignFile(t *testing.T) {
	r := newRig(t)
	before := r.state()
	r.apply(everything)
	write(t, r.designFile(), `{"strip": `)
	if _, err := r.Refresh(); err == nil {
		t.Error("nobody said that the file is broken")
	}
	r.good(r.Reset(nil, false))
	after := r.state()
	if after[".config/hale/design.json.broken"] == "" {
		t.Error("the broken file is gone")
	}
	delete(after, ".config/hale/design.json.broken")
	delete(after, ".config/hale/")
	r.equal("reset", after, before)
}

func TestTheExampleWorks(t *testing.T) {
	raw, err := schema.Describe(nil)
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Example json.RawMessage
		Fields  map[string]map[string]any
	}
	if err := json.Unmarshal(raw, &s); err != nil || len(s.Fields) < 55 {
		t.Fatal(err, len(s.Fields))
	}
	newRig(t).apply(string(s.Example))
}

// Two ways can lead back to the same place. The second one finds nothing to do, and that is no mistake.
func TestUndoOfWhatIsAlreadySo(t *testing.T) {
	r := newRig(t)
	first := r.apply(`{"motion": "off"}`)
	r.good(r.Reset(nil, false))
	before := r.state()
	if a := r.good(r.Undo(first.ID)); a.ID != "" || a.Text == nil || len(a.Changed) > 0 {
		t.Errorf("%+v", a)
	}
	r.equal("after an undo that had nothing to do", r.state(), before)
}

// Changes in the same second, or after the clock was set back, still have an order: undo takes the last one.
func TestOrderWithoutAClock(t *testing.T) {
	for _, tick := range []time.Duration{0, -time.Hour} {
		r := newRig(t)
		r.tick = tick
		for _, scale := range []string{"1.1", "1.2", "1.3"} {
			r.apply(`{"fonts": {"scale": ` + scale + `}}`)
		}
		all := r.entries()
		if len(all) != 3 || !(all[0].ID > all[1].ID && all[1].ID > all[2].ID) {
			t.Fatalf("%v: %v", tick, all)
		}
		r.good(r.Undo(""))
		if d, _, _ := r.design(); d.Number("fonts.scale", 0) != 1.2 {
			t.Errorf("%v: %v", tick, d)
		}
		r.good(r.Undo(all[1].ID))
		if d, _, _ := r.design(); d.Number("fonts.scale", 0) != 1.1 {
			t.Errorf("%v: %v", tick, d)
		}
	}
}

// Asking for what is there already is no change: the next undo takes back the one before.
func TestTheSameOnceMore(t *testing.T) {
	r := newRig(t)
	r.apply(`{"windows": {"gaps": 10}}`)
	r.apply(`{"windows": {"gaps": 20}}`)
	a := r.apply(`{"windows": {"gaps": 20}}`)
	if a.ID != "" || a.Text == nil || a.Text.EN != "The look is already like this." {
		t.Errorf("%+v", a)
	}
	r.good(r.Undo(""))
	if got := r.value("kwinrc", "Script-hale-gaps", "Gap"); got != "10" {
		t.Errorf("after undo %s", got)
	}
}

package app

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/theme/tools/tokens"
)

func (r *rig) look() plan.Look {
	r.t.Helper()
	var l plan.Look
	raw, err := os.ReadFile(r.lookFile())
	if err == nil {
		err = json.Unmarshal(raw, &l)
	}
	if err != nil {
		r.t.Fatal(err)
	}
	return l
}

func (r *rig) panel() map[string]string {
	out := map[string]string{}
	for _, k := range []string{"location", "height", "length", "alignment", "floating", "hiding"} {
		out[k] = r.desk.values[plan.Slot{File: plan.Panel, Key: k}.String()]
	}
	return out
}

func TestShapeOfTheStrip(t *testing.T) {
	r := newRig(t)
	before := r.state()
	r.apply(`{"strip": {"position": "left", "height": 80, "length": 60, "align": "start", "margin": 12, "hiding": "dodge"}}`)
	want := map[string]string{"location": "left", "height": "80", "length": "60%", "alignment": "left", "floating": "true", "hiding": "dodgewindows"}
	if got := r.panel(); !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
	s := r.look().Strip
	for k, v := range map[string]any{"position": "left", "height": 80.0, "length": 60.0, "align": "start", "margin": 12.0, "hiding": "dodge", "floating": true} {
		if s[k] != v {
			t.Errorf("%s is %v", k, s[k])
		}
	}
	// What says the same in another way takes the place of the older wish.
	r.apply(`{"strip": {"width": "compact", "floating": false}}`)
	if p := r.panel(); p["length"] != "fit" || p["floating"] != "false" {
		t.Errorf("%v", p)
	}
	if s := r.look().Strip; s["length"] != nil || s["margin"] != nil {
		t.Errorf("%v", s)
	}
	r.good(r.Undo(""))
	if p := r.panel(); !reflect.DeepEqual(p, want) {
		t.Errorf("after undo %v", p)
	}
	r.good(r.Reset(nil, false))
	r.equal("after going back to the default", r.state(), before)
}

// A widget may be called like a part of Hale.
func TestAWidgetCalledStrip(t *testing.T) {
	r := newRig(t)
	r.put("strip", saat, `{"x": 1}`)
	r.apply(`{"widgets": {"strip": {"width": 300}}}`)
	if w := r.widgetsShown()["strip"]; w.Width != 300 {
		t.Errorf("%+v", w)
	}
}

func TestTheStripIsThickEnoughForItsWords(t *testing.T) {
	for _, c := range []struct {
		part, height string
		note         bool
	}{
		{`{"strip": {"height": 32}}`, "32", false},
		{`{"strip": {"height": 32}, "fonts": {"scale": 1.5}}`, "42", true},
		{`{"strip": {"height": 32, "position": "right"}}`, "48", true},
		{`{"strip": {"position": "right"}, "fonts": {"scale": 2}}`, "72", true},
		{`{"strip": {"height": 160}, "fonts": {"scale": 2}}`, "160", false},
	} {
		r := newRig(t)
		a := r.apply(c.part)
		note := false
		for _, n := range a.Notes {
			note = note || strings.Contains(n.EN, "pixels thick")
		}
		if got := r.panel()["height"]; got != c.height || note != c.note {
			t.Errorf("%s: %s, %v", c.part, got, a.Notes)
		}
	}
}

func TestIslands(t *testing.T) {
	r := newRig(t)
	a := r.apply(`{"strip": {"islands": [["clock"], ["field", "apps"]]}}`)
	if len(a.Notes) != 1 || !strings.Contains(a.Notes[0].EN, "network, sound and battery") {
		t.Errorf("%v", a.Notes)
	}
	got, _ := json.Marshal(r.look().Strip["islands"])
	if string(got) != `[["clock"],["field","apps","panel","tray","stream"]]` {
		t.Errorf("%s", got)
	}
	for _, bad := range []string{`[]`, `[[]]`, `"clock"`, `[["clock", "clock"]]`, `[["clock"], ["clock"]]`, `[["battery"]]`, `[[1]]`, `[["clock"],[],["tray"]]`} {
		if a, err := r.Apply(strings.NewReader(`{"strip": {"islands": `+bad+`}}`), false); err != nil || a.OK {
			t.Errorf("%s: %+v %v", bad, a, err)
		}
	}
	r.apply(`{"strip": {"islands": null}}`)
	if _, err := os.Stat(r.lookFile()); err == nil && r.look().Strip["islands"] != nil {
		t.Error("the islands stayed")
	}
}

func TestSheets(t *testing.T) {
	r := newRig(t)
	r.apply(`{"panel": {"place": "right", "width": 30, "radius": 24, "gradient": {"colors": ["#101418", "accent"], "angle": 90}, "opacity": 0.4},
		"field": {"place": "center", "width": 50}, "fonts": {"scale": 1.5}}`)
	l := r.look()
	if p := l.Panel; p == nil || p.Place != "right" || p.Width != 30 || p.Height != 0 || p.Least != [2]float64{480, 540} || p.Form == nil ||
		p.Form.Corners != [4]float64{24, 24, 24, 24} || p.Form.Gradient == nil || p.Form.Opacity != 0.4 {
		t.Errorf("%+v", p)
	}
	if f := l.Field; f == nil || f.Place != "center" || f.Width != 50 || f.Form != nil {
		t.Errorf("%+v", f)
	}
	if l.Stream != nil {
		t.Errorf("nobody asked for a stream: %+v", l.Stream)
	}
	for _, bad := range []string{`{"panel": {"visible": false}}`, `{"panel": {"width": 0}}`, `{"panel": {"place": "away"}}`, `{"field": {"height": 40}}`, `{"stream": {"width": 101}}`, `{"panel": {"radius": 65}}`} {
		if a, err := r.Apply(strings.NewReader(bad), false); err != nil || a.OK {
			t.Errorf("%s: %+v %v", bad, a, err)
		}
	}
	r.good(r.Undo(""))
	if _, err := os.Stat(r.lookFile()); err == nil && (r.look().Panel != nil || r.look().Field != nil) {
		t.Error("undo left something behind")
	}
}

// With as much ground right behind them as density says, words can be read over black and over white.
func TestDensityIsEnough(t *testing.T) {
	for _, ground := range []string{"#101418", "#FFFFFF", "accent", "#7F7F7F"} {
		r := newRig(t)
		r.apply(`{"stream": {"ground": "` + ground + `", "opacity": 0}}`)
		f := r.look().Stream.Form
		for _, m := range []struct {
			ground  string
			ink     map[string]string
			density float64
		}{{f.Ground.Night, f.Ink.Night, f.Density.Night}, {f.Ground.Day, f.Ink.Day, f.Density.Day}} {
			paper, err := tokens.Parse(m.ground)
			if err != nil || m.density <= 0 || m.density > 1 || math.IsNaN(m.density) {
				t.Fatalf("%s: %v %v", ground, m, err)
			}
			for _, behind := range []string{"#000000", "#FFFFFF"} {
				b, _ := tokens.Parse(behind)
				ink, _ := tokens.Parse(m.ink["text"])
				if c := tokens.Contrast(ink, tokens.Mix(b, paper, m.density)); c < 4.45 && m.density < 1 {
					t.Errorf("%s over %s: %.2f with %.2f", ground, behind, c, m.density)
				}
			}
		}
	}
}

// The words of a strip at the side stand on all of the sky, not on its end alone.
func TestSkyBesideTheWords(t *testing.T) {
	r := newRig(t)
	r.apply(`{"strip": {"position": "left"}, "colors": {"night": {"ground": "#101418", "sky": ["#FF8800", "#884400", "#FFEE00"]}}}`)
	l := r.look()
	text, _ := tokens.Parse(l.Moods["night"]["text"])
	night := l.Sky.(map[string]any)["night"].(map[string]any)
	for _, part := range []string{"top", "middle", "bottom"} {
		shown, _ := night[part].(string)
		c, err := tokens.Parse(shown)
		if err != nil || tokens.Contrast(text, c) < 4.45 {
			t.Errorf("%s is %s: %.2f %v", part, shown, tokens.Contrast(text, c), err)
		}
	}
}

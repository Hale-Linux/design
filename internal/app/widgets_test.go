package app

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/design/internal/widget"
)

// saat is a small widget, as `widget put` gets it.
const saat = `{"main.qml": "import QtQuick\nText { text: hale.data.time.text }", "widget.json": "{\"title\": {\"tr\": \"Saat\", \"en\": \"Clock\"}, \"data\": [\"time\"], \"seconds\": true}"}`

const dot = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

func input(files, place string) string {
	if place == "" {
		return `{"files": ` + files + `}`
	}
	return `{"files": ` + files + `, "place": ` + place + `}`
}

func (r *rig) tryPut(name, files, place string, dry bool) Answer {
	r.t.Helper()
	in, err := widget.Read(strings.NewReader(input(files, place)))
	if err != nil {
		return wrong("files", err.Error())
	}
	a, err := r.PutWidget(name, in, dry)
	if err != nil {
		r.t.Fatal(err)
	}
	return a
}

func (r *rig) put(name, files, place string) Answer {
	r.t.Helper()
	return r.good(r.tryPut(name, files, place, false), nil)
}

func (r *rig) widgetsShown() map[string]plan.Widget {
	r.t.Helper()
	out := map[string]plan.Widget{}
	raw, err := os.ReadFile(r.lookFile())
	if err != nil {
		return out
	}
	var l plan.Look
	if err := json.Unmarshal(raw, &l); err != nil {
		r.t.Fatal(err)
	}
	for _, w := range l.Widgets {
		out[w.ID] = w
	}
	return out
}

func (r *rig) kept() []string {
	found, _ := os.ReadDir(r.World.Widgets())
	var out []string
	for _, e := range found {
		out = append(out, e.Name())
	}
	return out
}

func TestAWidget(t *testing.T) {
	r := newRig(t)
	plain := r.state()
	if a := r.tryPut("saat", saat, `{"x": 40}`, true); !a.OK || !*a.New || a.Title.TR != "Saat" || len(a.Changed) == 0 || a.ID != "" || a.Widgets != nil {
		t.Errorf("%+v", a)
	}
	r.equal("dry run", r.state(), plain)

	a := r.put("saat", saat, `{"anchor": "bottom-left", "x": 40, "gradient": {"colors": ["accent", "#101010"]}, "corners": {"topLeft": 30}}`)
	if a.ID == "" || !*a.New || a.Text.TR != "“Saat” masaüstüne eklendi." || len(r.entries()) != 1 || !slices.Equal(*a.Widgets, []string{"saat"}) {
		t.Errorf("%+v", a)
	}
	w := r.widgetsShown()["saat"]
	if w.Anchor != "bottom-left" || w.X != 40 || w.Y != 24 || w.Width != 280 || w.Form.Corners != [4]float64{30, 5, 5, 5} || w.Form.Gradient == nil ||
		w.Form.Gradient.Colors.Night[1] != "#101010" || w.Form.Gradient.Colors.Night[0] == "accent" || w.Form.Ink.Day["text"] == "" || w.Path != filepath.Join(r.World.Widgets(), w.Hash) {
		t.Errorf("%+v", w)
	}
	if st, err := os.Stat(w.Path + "/main.qml"); err != nil || st.Mode().Perm() != 0o444 {
		t.Error(st, err)
	}
	// The same once more is no change.
	if a := r.put("saat", saat, ""); a.ID != "" || len(a.Changed) != 0 || *a.New || len(r.entries()) != 1 || len(*a.Widgets) != 1 {
		t.Errorf("%+v", a)
	}
	// Other files: a picture is added, the rest stays as it is.
	a = r.put("saat", `{"main.qml": {"keep": true}, "widget.json": {"keep": true}, "a.png": {"base64": "`+dot+`"}}`, "")
	if !slices.Equal(a.Changed, []string{"widgets.saat.source"}) {
		t.Errorf("%+v", a)
	}
	second := r.widgetsShown()["saat"]
	if second.Hash == w.Hash || second.X != 40 {
		t.Errorf("%+v", second)
	}
	// Moved, as the desktop does it, and moved again with the form.
	r.apply(`{"widgets": {"saat": {"x": 80, "y": 90}}}`)
	if w := r.widgetsShown()["saat"]; w.X != 80 || w.Y != 90 || w.Hash != second.Hash {
		t.Errorf("%+v", w)
	}
	r.good(r.MoveWidget("saat", strings.NewReader(`{"radius": 12, "ground": "#223344"}`), false))
	if w := r.widgetsShown()["saat"]; w.Form.Corners != [4]float64{12, 12, 12, 12} || w.Form.Gradient != nil || w.Form.Ground.Day != "#223344" {
		t.Errorf("the short form does not win: %+v", w.Form)
	}
	// Away and back.
	a = r.good(r.RemoveWidget("saat", false))
	if len(r.widgetsShown()) != 0 || len(*a.Widgets) != 0 || a.Text.EN != "“Clock” was taken off the desktop." {
		t.Errorf("%+v", a)
	}
	r.good(r.Undo(""))
	if w := r.widgetsShown()["saat"]; w.Hash != second.Hash || w.X != 80 {
		t.Errorf("%+v", w)
	}
	r.good(r.Reset(nil, false))
	r.good(r.Undo(""))
	if len(r.widgetsShown()) != 1 {
		t.Error("the undo of a reset has no widget")
	}
	r.good(r.Undo(r.entries()[len(r.entries())-1].ID))
	if len(r.widgetsShown()) != 0 {
		t.Error("before the first change there was no widget")
	}
}

func TestWidgetsRefused(t *testing.T) {
	long := strings.Repeat("a", widget.MaxText)
	about := `"widget.json": "{}"`
	for name, c := range map[string]struct{ name, files, place, says string }{
		"name":            {"Saat", saat, "", "small letters"},
		"path as a name":  {"../x", saat, "", "small letters"},
		"no page":         {"a", `{` + about + `}`, "", "main.qml is missing"},
		"no words":        {"a", `{"main.qml": "x"}`, "", "widget.json is missing"},
		"folder":          {"a", `{"main.qml": "x", ` + about + `, "a/b.qml": "x"}`, "", "no name for a file"},
		"up":              {"a", `{"main.qml": "x", ` + about + `, "a..qml": "x"}`, "", "no name for a file"},
		"hidden file":     {"a", `{"main.qml": "x", ` + about + `, ".a.qml": "x"}`, "", "no name for a file"},
		"program":         {"a", `{"main.qml": "x", ` + about + `, "a.so": "x"}`, "", "only .qml"},
		"module":          {"a", `{"main.qml": "x", ` + about + `, "qmldir": "x"}`, "", "only .qml"},
		"no picture":      {"a", `{"main.qml": "x", ` + about + `, "a.png": "x"}`, "", "not a PNG"},
		"nul":             {"a", `{"main.qml": "x\u0000", ` + about + `}`, "", "UTF-8"},
		"no text":         {"a", `{"main.qml": {"base64": "/w=="}, ` + about + `}`, "", "UTF-8"},
		"null":            {"a", `{"main.qml": null, ` + about + `}`, "", "has to be a text"},
		"large text":      {"a", `{"main.qml": "` + long + `", ` + about + `}`, "", "256 KB"},
		"keep of nothing": {"a", `{"main.qml": {"keep": true}, ` + about + `}`, "", "there is none"},
		"wish":            {"a", `{"main.qml": "x", "widget.json": "{\"allows\": [\"host:example.org\"]}"}`, "", "cannot have wishes"},
		"data":            {"a", `{"main.qml": "x", "widget.json": "{\"data\": [\"calendar\"]}"}`, "", "there is no \"calendar\""},
		"words":           {"a", `{"main.qml": "x", "widget.json": "{\"exec\": 1}"}`, "", "nothing else"},
		"title":           {"a", `{"main.qml": "x", "widget.json": "{\"title\": \"` + long[:41] + `\"}"}`, "", "1 to 40"},
		"no object":       {"a", `{"main.qml": "x", "widget.json": "null"}`, "", "has to be an object"},
		"place":           {"a", saat, `{"anchor": "middle"}`, "it can be: top-left"},
		"spelling":        {"a", saat, `{"anchor": "topRight"}`, `it is written "top-right"`},
		"source":          {"a", saat, `{"source": "` + strings.Repeat("0", 64) + `"}`, "cannot be set by itself"},
		"unknown":         {"a", saat, `{"colour": 1}`, "no such field"},
		"large above":     {"a", saat, `{"width": 1000, "layer": "above"}`, "at most 900 x 700"},
		"one colour":      {"a", saat, `{"gradient": {"colors": ["accent"]}}`, "two to four"},
		"paint":           {"a", saat, `{"ground": "url(x)"}`, "or one of"},
	} {
		r := newRig(t)
		before := r.state()
		a := r.tryPut(c.name, c.files, c.place, false)
		if a.OK || !strings.Contains(fmt.Sprint(a.Errors), c.says) {
			t.Errorf("%s: %+v", name, a)
		}
		r.equal(name, r.state(), before)
	}
	many := `{"main.qml": "x", ` + about
	for i := range widget.MaxFiles {
		many += fmt.Sprintf(`, "a%d.js": "x"`, i)
	}
	r := newRig(t)
	if a := r.tryPut("a", many+"}", "", false); a.OK || !strings.Contains(a.Errors[0].Text, "16 files") {
		t.Errorf("%+v", a)
	}
	for part, says := range map[string]string{
		`{"widgets": {"yok": {"x": 1}}}`:          "there is no widget",
		`{"widgets": {"NAME": {"x": 1}}}`:         "cannot be the name",
		`{"widgets": {"saat": {"source": null}}}`: "cannot be set by itself",
		`{"widgets": {"saat": {"design": "a"}}}`:  "cannot be set by itself",
	} {
		r.put("saat", saat, "")
		if a, err := r.Apply(strings.NewReader(part), false); err != nil || a.OK || !strings.Contains(fmt.Sprint(a.Errors), says) {
			t.Errorf("%s: %+v %v", part, a, err)
		}
	}
	if a, err := r.Reset([]string{"widgets.saat.source"}, false); err != nil || a.OK {
		t.Errorf("%+v %v", a, err)
	}
	if a, err := r.RemoveWidget("yok", false); err != nil || a.OK {
		t.Errorf("%+v %v", a, err)
	}
}

func TestRoomForWidgets(t *testing.T) {
	r := newRig(t)
	for i := range schema.MostWidgets {
		r.put(fmt.Sprintf("w%d", i), saat, "")
	}
	if a := r.tryPut("one-more", saat, "", false); a.OK || !strings.Contains(a.Errors[0].Text, "at most 12") {
		t.Errorf("%+v", a)
	}
	// Nobody said where, so none lies on another.
	all := r.widgetsShown()
	for x, a := range all {
		for y, b := range all {
			if x < y && a.X < b.X+b.Width && b.X < a.X+a.Width && a.Y < b.Y+b.Height && b.Y < a.Y+a.Height {
				t.Errorf("%s and %s lie on each other", x, y)
			}
		}
	}
	r.apply(`{"widgets": {"w0": {"width": 1920, "height": 1080}}}`)
	if a, err := r.Apply(strings.NewReader(`{"widgets": {"w1": {"height": 800}}}`), false); err != nil || a.OK || !strings.Contains(a.Errors[0].Text, "that is w0") {
		t.Errorf("%+v %v", a, err)
	}
}

// Files stay as long as something can bring them back, and not longer.
func TestFilesOfWidgetsGo(t *testing.T) {
	r := newRig(t)
	r.put("saat", saat, "")
	r.put("saat", strings.Replace(saat, "Text {", "Text { x: 1;", 1), "")
	r.good(r.RemoveWidget("saat", false))
	if n := len(r.kept()); n != 2 {
		t.Fatalf("%d versions", n)
	}
	write(t, r.World.Widgets()+"/.new-left/main.qml", "x")
	for i := range Kept {
		r.apply(fmt.Sprintf(`{"strip": {"height": %d}}`, 44+i%3))
	}
	if left := r.kept(); len(left) != 0 {
		t.Error(left)
	}
	r.put("saat", saat, "")
	r.good(r.Save("benim"))
	r.good(r.RemoveWidget("saat", false))
	for i := range Kept + 1 {
		r.apply(fmt.Sprintf(`{"strip": {"height": %d}}`, 44+i%3))
	}
	r.good(r.Load("benim", false))
	if len(r.widgetsShown()) != 1 {
		t.Error("the saved design lost its widget")
	}
	// Files that somebody took away or changed.
	hash := r.widgetsShown()["saat"].Hash
	if err := os.RemoveAll(filepath.Join(r.World.Widgets(), hash)); err != nil {
		t.Fatal(err)
	}
	r.good(r.Refresh())
	if len(r.widgetsShown()) != 0 {
		t.Error("a widget without files is shown")
	}
	r.put("saat", saat, `{"x": 25}`)
	if r.widgetsShown()["saat"].Hash != hash {
		t.Error("it did not come back")
	}
}

func TestPutKilledInTheMiddle(t *testing.T) {
	steps := 0
	r := newRig(t)
	r.apply(`{"strip": {"height": 44}}`)
	r.Step = func(string) { steps++ }
	r.put("saat", saat, "")
	for at := 1; at <= steps; at++ {
		r := newRig(t)
		r.apply(`{"strip": {"height": 44}}`)
		before := r.state()
		n := 0
		r.Step = func(string) {
			if n++; n == at {
				panic(stopped{})
			}
		}
		until(func() { r.tryPut("saat", saat, "", false) })
		r.Step = nil
		r.good(r.Refresh())
		if len(r.widgetsShown()) == 0 {
			r.clean()
			now := r.state()
			delete(now, ".local/share/hale/design/widgets/")
			delete(now, ".local/share/hale/design/")
			delete(now, ".local/share/hale/")
			delete(now, ".local/share/")
			r.equal(fmt.Sprintf("stopped at %d", at), now, before)
		}
		r.put("saat", saat, "")
	}
}

func TestShowWidget(t *testing.T) {
	r := newRig(t)
	r.put("saat", strings.Replace(saat, "{", `{"a.png": {"base64": "`+dot+`"}, `, 1), `{"x": 40, "opacity": 0.5}`)
	hash := r.widgetsShown()["saat"].Hash
	show := func() map[string]any {
		out, err := r.ShowWidget("saat")
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(out)
		var back map[string]any
		_ = json.Unmarshal(raw, &back)
		return back
	}
	s := show()
	size := base64.StdEncoding.DecodedLen(len(dot)) - 2
	if s["state"] != nil || s["error"] != nil || s["place"].(map[string]any)["x"] != 40.0 || fmt.Sprint(s["files"].(map[string]any)["a.png"]) != fmt.Sprintf("map[bytes:%d]", size) ||
		!strings.Contains(s["files"].(map[string]any)["main.qml"].(string), "QtQuick") {
		t.Errorf("%v", s)
	}
	states := r.World.State + "/widgets.json"
	write(t, states, `{"saat": {"hash": "`+hash+`", "state": "failed", "error": {"text": "x is not\u001b defined", "file": "main.qml", "line": 2, "time": 5}}}`)
	if s := show(); s["state"] != "failed" || s["error"].(map[string]any)["text"] != "x is not defined" || s["error"].(map[string]any)["line"] != 2.0 {
		t.Errorf("%v", s)
	}
	out, err := r.Show()
	if err != nil || out.(map[string]any)["widgets"].([]map[string]any)[0]["error"] != true {
		t.Errorf("%v %v", out, err)
	}
	for _, other := range []string{`{"saat": {"hash": "x", "state": "failed", "error": {"text": "old"}}}`, `[1`, ``} {
		write(t, states, other)
		if s := show(); s["error"] != nil || s["state"] != nil {
			t.Errorf("%s: %v", other, s)
		}
	}
	if a, err := r.ShowWidget("../saat"); err != nil || a.(Answer).OK {
		t.Errorf("%v %v", a, err)
	}
}

// A ready design brings widgets and takes them along again. Those of the person stay.
func TestWidgetsOfADesign(t *testing.T) {
	r := newRig(t)
	share := r.World.Shared[0] + "/hale/designs/"
	write(t, share+"sis.json", `{"title": {"tr": "Sis", "en": "Mist"}, "about": {"tr": "a", "en": "b"}, "design": {"look": "day", "widgets": {"saat": {"x": 60}, "bozuk": {"x": 1}}}}`)
	write(t, share+"duz.json", `{"title": {"tr": "Düz", "en": "Plain"}, "about": {"tr": "a", "en": "b"}, "design": {"look": "day"}}`)
	write(t, share+"sis.widgets/saat/main.qml", "Item {}")
	write(t, share+"sis.widgets/saat/widget.json", "{}")
	r.put("saat", saat, `{"x": 40}`)
	if a := r.good(r.Load("sis", false)); !slices.Contains(a.Notes, gone("bozuk")) {
		t.Errorf("%+v", a.Notes)
	}
	if w := r.widgetsShown(); len(w) != 2 || w["saat"].X != 40 || w["saat-2"].X != 60 {
		t.Errorf("%+v", w)
	}
	r.good(r.Load("sis", false))
	if w := r.widgetsShown(); len(w) != 2 {
		t.Errorf("twice: %+v", w)
	}
	r.good(r.Load("duz", false))
	if w := r.widgetsShown(); len(w) != 1 || w["saat"].X != 40 {
		t.Errorf("%+v", w)
	}
	// Once the person has changed its files it is theirs.
	r.good(r.Undo(""))
	r.put("saat-2", saat, "")
	r.good(r.Load("duz", false))
	if w := r.widgetsShown(); len(w) != 2 {
		t.Errorf("%+v", w)
	}
	for i := range 10 {
		r.put(fmt.Sprintf("w%d", i), saat, "")
	}
	if a := r.good(r.Load("sis", false)); len(r.widgetsShown()) != 12 || len(a.Notes) != 2 {
		t.Errorf("%+v", a.Notes)
	}
}

func TestAWidgetFromAFolder(t *testing.T) {
	dir := t.TempDir()
	write(t, dir+"/main.qml", "Item {}")
	write(t, dir+"/widget.json", "{}")
	if f, err := widget.Folder(dir); err != nil || len(f) != 2 {
		t.Error(f, err)
	}
	for _, link := range []func() error{
		func() error { return os.Symlink("/etc/passwd", dir+"/a.js") },
		func() error { return os.Mkdir(dir+"/a.js", 0o700) },
	} {
		if err := link(); err != nil {
			t.Fatal(err)
		}
		if _, err := widget.Folder(dir); err == nil {
			t.Error("it was read")
		}
		if err := os.Remove(dir + "/a.js"); err != nil {
			t.Fatal(err)
		}
	}
}

// Words on a widget can be read, or they get an outline.
func TestInkOfAWidget(t *testing.T) {
	r := newRig(t)
	r.apply(`{"wallpaper": {"name": "HaleSea"}}`)
	r.put("saat", saat, `{"opacity": 0}`)
	if f := r.widgetsShown()["saat"].Form; !f.Outline.Night || !f.Outline.Day {
		t.Errorf("without a ground over a picture: %+v", f)
	}
	r.good(r.MoveWidget("saat", strings.NewReader(`{"opacity": 1, "ground": "#FFFFFF"}`), false))
	if f := r.widgetsShown()["saat"].Form; f.Outline.Night || f.Ink.Night["text"] == "#FFFFFF" || f.Ink.Night["text"] == f.Ink.Night["accent"] {
		t.Errorf("night on white: %+v", f)
	}
	r.apply(`{"wallpaper": null}`)
	r.good(r.MoveWidget("saat", strings.NewReader(`{"opacity": 0, "ground": null}`), false))
	if f := r.widgetsShown()["saat"].Form; f.Outline.Night || f.Outline.Day {
		t.Errorf("over the sky of Hale: %+v", f)
	}
}

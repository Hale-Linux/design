package app

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const agenda = `{"main.qml": "import QtQuick\nItem {}", "widget.json": "{\"title\": \"Ajanda\", \"allows\": [\"calendar\"]}"}`

// told are the names that haled was given, one line for each call.
func (r *rig) told() func() []string {
	var calls []string
	r.App.KeepGrants = func(names []string) error {
		calls = append(calls, strings.Join(names, " "))
		return errors.New("haled is not there") // which is no reason not to change the look
	}
	return func() []string { out := calls; calls = nil; return out }
}

func TestGrantsEndWithTheirWidget(t *testing.T) {
	r := newRig(t)
	told := r.told()
	r.put("ajanda", agenda, "")
	r.put("saat", saat, "")
	r.apply(`{"widgets": {"ajanda": {"x": 5}}}`)
	r.put("ajanda", strings.Replace(agenda, "Item", "Text", 1), "")
	if got := told(); len(got) != 0 {
		t.Errorf("no widget has gone: %q", got)
	}
	if w := r.widgetsShown(); !slices.Equal(w["ajanda"].Allows, []string{"calendar"}) || w["saat"].Allows != nil {
		t.Errorf("%+v", w)
	}
	shown, err := r.ShowWidget("ajanda")
	if raw, _ := json.Marshal(shown); err != nil || !strings.Contains(string(raw), `"wishes":["calendar"]`) {
		t.Errorf("%s %v", raw, err)
	}
	// The person's own files of before: haled compares the wishes itself.
	r.good(r.Undo(""))
	if got := told(); len(got) != 0 {
		t.Errorf("%q", got)
	}
	r.good(r.RemoveWidget("ajanda", true))
	if got := told(); len(got) != 0 {
		t.Errorf("a dry run ends nothing: %q", got)
	}
	r.good(r.RemoveWidget("ajanda", false))
	if got := told(); !slices.Equal(got, []string{"saat"}) {
		t.Errorf("%q", got)
	}
	// It comes back without what it was allowed, also when haled had not heard that it was gone.
	a := r.good(r.Undo(""))
	if got := told(); !slices.Equal(got, []string{"saat"}) || !strings.Contains(notes(a), "“Ajanda” has no permission yet") {
		t.Errorf("%q %v", got, a.Notes)
	}
	r.good(r.Refresh())
	if got := told(); !slices.Equal(got, []string{"ajanda saat"}) {
		t.Errorf("%q", got)
	}
	r.good(r.Reset(nil, false))
	if got := told(); !slices.Equal(got, []string{""}) {
		t.Errorf("%q", got)
	}
}

func notes(a Answer) string {
	var out []string
	for _, n := range a.Notes {
		out = append(out, n.EN)
	}
	return strings.Join(out, "\n")
}

// Two ready designs can have a widget of the same name. What one was allowed is not for the other.
func TestAGrantDoesNotMoveToAnotherDesign(t *testing.T) {
	r := newRig(t)
	told := r.told()
	for name, qml := range map[string]string{"bir": "Item {}", "iki": "Text {}"} {
		at := filepath.Join(r.World.Shared[0], "hale/designs", name)
		write(t, at+".json", `{"title": {"tr": "a", "en": "b"}, "design": {"widgets": {"ajanda": {"x": 9}}}}`)
		write(t, at+".widgets/ajanda/main.qml", "import QtQuick\n"+qml)
		write(t, at+".widgets/ajanda/widget.json", `{"allows": ["calendar"]}`)
	}
	for _, name := range []string{"bir", "iki"} {
		a := r.good(r.Load(name, false))
		if got := told(); !slices.Equal(got, []string{""}) || !strings.Contains(notes(a), "has no permission yet") {
			t.Errorf("%s: %q %v", name, got, a.Notes)
		}
	}
	// Loading it once more changes nothing about it.
	r.apply(`{"windows": {"gaps": 9}}`)
	r.good(r.Load("iki", false))
	if got := told(); len(got) != 0 {
		t.Errorf("%q", got)
	}
}

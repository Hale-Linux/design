package schema

import (
	"slices"
	"strings"
	"testing"
)

func TestKeys(t *testing.T) {
	for in, want := range map[string]string{
		"meta+shift+b": "Meta+Shift+B", "Super+Enter": "Meta+Return", "Win + E": "Meta+E", "Shift+Meta+Left": "Meta+Shift+Left",
		"Meta": "Meta", "super": "Meta", "F12": "F12", "Alt+F4": "Alt+F4", "Meta++": "Meta++", "Meta+Plus": "Meta++", "Ctrl+Alt+T": "Ctrl+Alt+T",
		"Meta+1": "Meta+1", "Print": "Print", "Meta+F": "Meta+F", "Ctrl+Shift+F": "Ctrl+Shift+F",
	} {
		k, err := ParseKey(in)
		if err != nil || k.String() != want {
			t.Errorf("%s: %s %v", in, k, err)
			continue
		}
		if back := KeyName(k.Qt()); back != want {
			t.Errorf("%s comes back as %s", want, back)
		}
	}
	for _, in := range []string{"", "b", "F", "Shift+b", "Space", "Meta+Meta+B", "B+Meta", "Meta+ü", "Ctrl+C", "Alt", "Meta+Shift", "Meta+F99", "+", strings.Repeat("Meta+", 30)} {
		if k, err := ParseKey(in); err == nil {
			t.Errorf("%q became %s", in, k)
		}
	}
	// A key of somebody else that a design cannot name comes back as it was.
	const volume = 0x01000072
	if k, err := ParseKey(KeyName(volume)); err != nil || k.Qt() != volume {
		t.Error("a key got lost")
	}
}

func TestLay(t *testing.T) {
	d := Flat{"strip.height": 50.0, "strip.date": true, "keys.app:a.b.desktop": "Meta+B", "icons": "X"}
	got := d.Lay(Flat{"strip": nil, "strip.height": 60.0, "icons": nil})
	if want := []string{"icons", "strip.date", "strip.height"}; !slices.Equal(Changed(d, got), want) || got["strip.height"] != 60.0 || len(got) != 2 {
		t.Errorf("%v", got)
	}
	if tree := d.Tree(); tree["keys"].(map[string]any)["app:a.b.desktop"] != "Meta+B" {
		t.Errorf("%v", tree)
	}
}

// Every field has limits or values that its own default keeps.
func TestFields(t *testing.T) {
	for p, f := range Fields() {
		if f.About == "" && !strings.HasPrefix(p, "colors.") {
			t.Errorf("%s says nothing", p)
		}
		var v any
		switch x := f.Default.(type) {
		case nil:
			continue
		case int:
			v = float64(x)
		default:
			v = x
		}
		if v == "" {
			continue
		}
		if _, text := f.check(p, v); text != "" {
			t.Errorf("%s: its default is refused: %s", p, text)
		}
	}
}

// Limits keep words readable and parts reachable. What is only unusual is the choice of the person.
func TestUnusualIsNotForbidden(t *testing.T) {
	part := Flat{"windows.gaps": 200.0, "windows.opacity": 0.2, "terminal.size": 72.0, "terminal.padding": 200.0, "cursor.size": 256.0}
	if _, bad := Check(part); len(bad) > 0 {
		t.Error(bad)
	}
	for p, v := range map[string]float64{"windows.opacity": 0.1, "cursor.size": 15, "terminal.size": 5, "fonts.scale": 0.7} {
		if _, bad := Check(Flat{p: v}); len(bad) != 1 {
			t.Errorf("%s %v is let through", p, v)
		}
	}
}

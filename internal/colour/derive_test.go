package colour

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/theme/tools/scheme"
	"github.com/Hale-Linux/theme/tools/tokens"
)

func load(t *testing.T) *tokens.Tokens {
	t.Helper()
	k, err := tokens.Load()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// read fails when anything of a palette or of the colour schemes made from it cannot be read.
func read(t *testing.T, m Moods, k tokens.Tokens) {
	t.Helper()
	for name, x := range map[string]tokens.Mood{"night": m.Night, "day": m.Day} {
		papers := []tokens.Color{x.Base, x.Sheet, x.Panel, x.Raised}
		for ink, c := range map[string]tokens.Color{"text": x.Text, "text2": x.Text2, "text3": x.Text3, "accentText": x.AccentText, "red": x.Red, "green": x.Green, "orange": x.Orange} {
			if got := worst(c, papers); got < Least {
				t.Errorf("%s: %s has contrast %.2f", name, ink, got)
			}
		}
		for ink, c := range map[string]tokens.Color{"accent": x.Accent, "ring": x.Ring} {
			if got := worst(c, papers); got < Mark {
				t.Errorf("%s: %s has contrast %.2f", name, ink, got)
			}
		}
		for what, pair := range map[string][2]tokens.Color{"onAccent": {x.OnAccent, x.Accent}, "onAction": {x.OnAction, x.Action}} {
			if got := tokens.Contrast(pair[0], pair[1]); got < Least {
				t.Errorf("%s: %s has contrast %.2f", name, what, got)
			}
		}
	}
	k.Moods.Night, k.Moods.Day = m.Night, m.Day
	for _, s := range scheme.Both(&k) {
		for _, g := range s.Sets() {
			if got := tokens.Contrast(g.Set.Text, g.Set.Background); got < Least {
				t.Errorf("%s %s: text has contrast %.2f", s.ID, g.Name, got)
			}
		}
	}
}

// Whatever somebody asks for, it can be read. The seed is fixed, so a failure comes back.
func TestEverythingCanBeRead(t *testing.T) {
	k := load(t)
	r := rand.New(rand.NewPCG(1, 2))
	hex := func() string {
		return Write(tokens.Color{R: uint8(r.IntN(256)), G: uint8(r.IntN(256)), B: uint8(r.IntN(256)), A: 255})
	}
	made := 0
	for range 6000 {
		d := schema.Flat{}
		for _, m := range []string{"night", "day"} {
			for _, ink := range []string{"ground", "sheet", "text", "accent", "ring", "red"} {
				if r.IntN(2) == 0 {
					d["colors."+m+"."+ink] = hex()
				}
			}
		}
		m, bad := Make(d, k)
		if len(bad) > 0 {
			continue
		}
		made++
		if read(t, m, *k); t.Failed() {
			t.Fatalf("with %v", d)
		}
	}
	if made < 500 {
		t.Errorf("only %d designs were tried", made)
	}
}

func TestNothingAskedChangesNothing(t *testing.T) {
	k := load(t)
	m, bad := Make(schema.Flat{}, k)
	if len(bad) > 0 || m.Night != k.Moods.Night || m.Day != k.Moods.Day || m.NightSky != nil || len(m.Notes) > 0 {
		t.Errorf("%+v %v", m, bad)
	}
}

func TestGivenColoursStay(t *testing.T) {
	k := load(t)
	m, bad := Make(schema.Flat{"colors.night.ground": "#1A1B26", "colors.night.text": "#C0CAF5", "colors.night.accent": "#7AA2F7"}, k)
	if len(bad) > 0 || len(m.Notes) > 0 {
		t.Fatal(bad, m.Notes)
	}
	if m.Night.Base.Hex() != "#1a1b26" || m.Night.Text.Hex() != "#c0caf5" || m.Night.Accent.Hex() != "#7aa2f7" || m.Night.Ring != m.Night.Text {
		t.Errorf("%+v", Names(m.Night))
	}
	if m.Day.Base != k.Moods.Day.Base || m.Day.Accent == k.Moods.Day.Accent {
		t.Error("the day keeps its paper and takes the accent along")
	}
}

func TestUnreadableTextIsCorrectedAndSaid(t *testing.T) {
	k := load(t)
	m, bad := Make(schema.Flat{"colors.night.ground": "#202020", "colors.night.text": "#303030"}, k)
	if len(bad) > 0 {
		t.Fatal(bad)
	}
	read(t, m, *k)
	if len(m.Notes) != 1 || !strings.Contains(m.Notes[0].EN, "#303030") || !strings.Contains(m.Notes[0].TR, "okunmuyordu") {
		t.Errorf("%v", m.Notes)
	}
}

func TestNightIsDarkAndDayIsLight(t *testing.T) {
	k := load(t)
	for _, d := range []schema.Flat{{"colors.night.ground": "#FAFAFA"}, {"colors.day.ground": "#101010"}, {"colors.day.sheet": "#000000"}} {
		if _, bad := Make(d, k); len(bad) != 1 || !strings.Contains(bad[0].Text, "look") {
			t.Errorf("%v: %v", d, bad)
		}
	}
}

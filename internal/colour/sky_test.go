package colour

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// Whatever sky somebody asks for, the words of the strip can be read on its edge, or on the ground that the strip has.
func TestSkyCanBeWrittenOn(t *testing.T) {
	k := load(t)
	r := rand.New(rand.NewPCG(3, 4))
	hex := func() any {
		return Write(tokens.Color{R: uint8(r.IntN(256)), G: uint8(r.IntN(256)), B: uint8(r.IntN(256)), A: 255})
	}
	for range 4000 {
		d := schema.Flat{"strip.position": []string{"top", "bottom"}[r.IntN(2)]}
		if r.IntN(3) == 0 {
			d["strip.opacity"] = 0.8
		}
		for _, name := range []string{"night", "day"} {
			sky := []any{}
			for range 1 + r.IntN(3) {
				sky = append(sky, hex())
			}
			d["colors."+name+".sky"] = sky
			if r.IntN(2) == 0 {
				d["colors."+name+".text"], d["colors."+name+".accent"] = hex(), hex()
			}
		}
		m, bad := Make(d, k)
		if len(bad) > 0 {
			t.Fatal(bad)
		}
		read(t, m, *k)
		for name, x := range map[string]struct {
			mood tokens.Mood
			sky  map[string]tokens.Color
		}{"night": {m.Night, m.NightSky}, "day": {m.Day, m.DaySky}} {
			_, grounded := d["strip.opacity"]
			for _, edge := range []string{d.Text("strip.position", "")} {
				if grounded {
					if asked := d["colors."+name+".sky"].([]any); edge == "top" && x.sky["top"].Hex() != strings.ToLower(asked[0].(string)) {
						t.Fatalf("the sky gave way to a strip with a ground: %v", x.sky)
					}
					break
				}
				for _, paper := range []tokens.Color{x.sky[edge], tokens.Mix(x.sky[edge], x.sky["middle"], reach)} {
					for _, ink := range []tokens.Color{x.mood.Text, x.mood.Text2, x.mood.Text3} {
						if got := tokens.Contrast(ink, paper); got < Least {
							t.Fatalf("%s, %s: contrast %.2f with %v", name, edge, got, d)
						}
					}
				}
				if got := tokens.Contrast(x.mood.Ring, x.sky[edge]); got < Mark {
					t.Fatalf("%s, %s: the ring has contrast %.2f with %v", name, edge, got, d)
				}
			}
			if under := x.sky[d.Text("strip.position", "")]; !grounded && x.mood.Sky != under {
				t.Fatalf("the ground of the strip is %v on %v", x.mood.Sky, under)
			}
		}
	}
}

func TestSkyIsTaken(t *testing.T) {
	m, bad := Make(schema.Flat{"colors.night.sky": []any{"#120A2E", "#E0567A", "#1A0B22"}}, load(t))
	if len(bad)+len(m.Notes) > 0 || m.NightSky["top"].Hex() != "#120a2e" || m.NightSky["middle"].Hex() != "#e0567a" || m.NightSky["bottom"].Hex() != "#1a0b22" {
		t.Error(bad, m.Notes, m.NightSky)
	}
	m, _ = Make(schema.Flat{"colors.night.sky": []any{"#FFFFFF"}}, load(t))
	if len(m.Notes) != 1 || m.NightSky["top"].Hex() != "#ffffff" {
		t.Error("the sky has to give way under the strip, only there, and somebody has to be told:", m.Notes, m.NightSky)
	}
}

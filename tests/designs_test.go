// Package tests checks what is delivered besides the program.
package tests

import (
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hale-Linux/design/internal/app"
	"github.com/Hale-Linux/design/internal/colour"
	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// Every ready design is one that a person could have written, and nothing in it has to be corrected.
func TestReadyDesigns(t *testing.T) {
	files, _ := filepath.Glob("../designs/*.json")
	if len(files) < 6 {
		t.Fatalf("only %v", files)
	}
	k, err := tokens.Load()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]tokens.Color{}
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var r app.Ready
		if err := json.Unmarshal(raw, &r); err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		inner, _ := json.Marshal(r.Design)
		d, err := schema.Read(strings.NewReader(string(inner)))
		if err != nil {
			t.Fatal(err)
		}
		d, bad := schema.Check(d)
		if bad = append(bad, schema.Whole(d)...); len(bad) > 0 {
			t.Errorf("%s: %v", path, bad)
		}
		m, bad := colour.Make(d, k)
		if len(bad)+len(m.Notes) > 0 {
			t.Errorf("%s: %v %v", path, bad, m.Notes)
		}
		for _, words := range []string{r.Title.TR, r.Title.EN, r.About.TR, r.About.EN} {
			if words == "" || strings.ContainsAny(words, "—–") {
				t.Errorf("%s: %q", path, words)
			}
		}
		if len(d.Below("keys"))+len(d.Below("fonts.scale"))+len(d.Below("cursor.size"))+len(d.Below("strip.apps")) > 0 {
			t.Errorf("%s changes what belongs to the person", path)
		}
		look := m.Night
		if d.Text("look", "") == "day" {
			look = m.Day
		}
		for other, c := range seen {
			if far(c, look.Base) < 6 {
				t.Errorf("%s has nearly the ground of %s", path, other)
			}
		}
		seen[path] = look.Base
	}
}

func far(a, b tokens.Color) float64 {
	return math.Abs(float64(a.R)-float64(b.R)) + math.Abs(float64(a.G)-float64(b.G)) + math.Abs(float64(a.B)-float64(b.B))
}

func TestUnit(t *testing.T) {
	verify, err := exec.LookPath("systemd-analyze")
	if err != nil {
		t.Skip("systemd-analyze is not here")
	}
	out, _ := exec.Command(verify, "--user", "verify", "../systemd/hale-design.service").CombinedOutput()
	for line := range strings.Lines(string(out)) {
		if strings.Contains(line, "hale-design.service") && !strings.Contains(line, "is not executable") {
			t.Error(line)
		}
	}
}

func TestScriptForKWin(t *testing.T) {
	var m struct {
		KPlugin struct {
			ID string `json:"Id"`
		}
		Main string `json:"X-Plasma-MainScript"`
	}
	raw, err := os.ReadFile("../kwin/hale-gaps/metadata.json")
	if err == nil {
		err = json.Unmarshal(raw, &m)
	}
	if err != nil || m.KPlugin.ID != "hale-gaps" {
		t.Fatal(err, m)
	}
	if _, err := os.Stat("../kwin/hale-gaps/contents/" + m.Main); err != nil {
		t.Error(err)
	}
}

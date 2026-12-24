// Package tests checks what is delivered besides the program.
package tests

import (
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Hale-Linux/design/internal/app"
	"github.com/Hale-Linux/design/internal/colour"
	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/design/internal/widget"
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
		bring(t, strings.TrimSuffix(path, ".json")+".widgets", d)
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

// bring checks the widgets that come with a design: each has its files, says what it is, and has room of its own also on
// a small screen.
func bring(t *testing.T, folder string, d schema.Flat) {
	found, _ := filepath.Glob(folder + "/*")
	var names []string
	for _, f := range found {
		names = append(names, filepath.Base(f))
	}
	if !slices.Equal(names, d.Widgets()) {
		t.Errorf("%s has %v, and the design places %v", folder, names, d.Widgets())
		return
	}
	const width, height = 1366, 768 - 80
	type place struct{ left, top, right, bottom float64 }
	taken := map[string]place{}
	for _, name := range names {
		files, err := widget.Folder(filepath.Join(folder, name))
		if err != nil {
			t.Fatal(err)
		}
		about, err := files.Check()
		if err != nil || about.Title.TR == "" || about.Title.EN == "" || about.Title.TR == about.Title.EN || about.Size == nil || about.Size.Least == nil {
			t.Errorf("%s/%s: %+v %v", folder, name, about, err)
			continue
		}
		if len(about.Allows) > 0 {
			t.Errorf("%s/%s wishes for %v; a look must not need a permission", folder, name, about.Allows)
		}
		w, h := d.Size(name)
		if w < about.Size.Least.Width || h < about.Size.Least.Height {
			t.Errorf("%s/%s is smaller than it can be", folder, name)
		}
		at := "widgets." + name
		anchor, x, y := d.Text(at+".anchor", "top-right"), d.Number(at+".x", 24), d.Number(at+".y", 24)
		if strings.HasSuffix(anchor, "right") {
			x = width - x - w
		}
		if strings.HasPrefix(anchor, "bottom") {
			y = height - y - h
		}
		here := place{x, y, x + w, y + h}
		if here.left < 0 || here.top < 0 || here.right > width || here.bottom > height {
			t.Errorf("%s/%s does not fit on a small screen: %v", folder, name, here)
		}
		for other, p := range taken {
			if here.left < p.right && p.left < here.right && here.top < p.bottom && p.top < here.bottom {
				t.Errorf("%s: %s lies over %s", folder, name, other)
			}
		}
		taken[name] = here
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

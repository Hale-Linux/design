package plan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Hale-Linux/design/internal/colour"
	"github.com/Hale-Linux/design/internal/picture"
	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// Kinds of values in the running desktop.
const (
	Panel     = "@panel"     // edge, thickness, length, place, distance and hiding of the strip
	Wallpaper = "@wallpaper" // one value, a Paper as JSON
	Key       = "@key"       // the key of an action
)

// Defaults of the running desktop: what Hale delivers.
var defaults = map[Slot]string{
	{Panel, "", "location"}: "bottom", {Panel, "", "height"}: "56", {Panel, "", "length"}: "fill", {Panel, "", "floating"}: "false",
	{Panel, "", "alignment"}: "center", {Panel, "", "hiding"}: "none",
	{Wallpaper, "", ""}: Paper{Plugin: SkyPlugin}.String(),
}

// Default is the delivered value of a slot in the running desktop.
func Default(s Slot) (string, bool) {
	if s.File == Key {
		def, ok := schema.Keys[s.Key]
		if !ok && strings.HasPrefix(s.Key, "app:") {
			return "", true
		}
		return def, ok
	}
	v, ok := defaults[s]
	return v, ok
}

// SkyPlugin is the wallpaper of Hale.
const SkyPlugin = "org.halelinux.wallpaper"

// Paper is a wallpaper as Plasma has it.
type Paper struct {
	Plugin string            `json:"plugin"`
	Config map[string]string `json:"config,omitempty"`
}

func (p Paper) String() string {
	raw, _ := json.Marshal(p) // strings only: this cannot fail
	return string(raw)
}

func (m *maker) desk() error {
	d := m.d
	m.set(m.has("strip.position"), Panel, "", "location", d.Text("strip.position", "bottom"))
	thick := schema.Thickness(d)
	from := m.has("strip.height")
	if thick != d.Number("strip.height", 56) {
		from = append(from, m.has("strip.position", "fonts.scale")...)
	}
	m.set(from, Panel, "", "height", tokens.Number(thick))
	long := map[string]string{"full": "fill", "compact": "fit"}[d.Text("strip.width", "full")]
	if part := d.Number("strip.length", 100); part < 100 {
		long = tokens.Number(part) + "%"
	}
	m.set(m.has("strip.width", "strip.length"), Panel, "", "length", long)
	m.set(m.has("strip.width", "strip.length", "strip.align"), Panel, "", "alignment",
		map[string]string{"start": "left", "center": "center", "end": "right"}[d.Text("strip.align", "center")])
	m.set(m.has("strip.floating", "strip.margin"), Panel, "", "floating", yes(schema.Floats(d)))
	m.set(m.has("strip.hiding"), Panel, "", "hiding",
		map[string]string{"none": "none", "auto": "autohide", "dodge": "dodgewindows"}[d.Text("strip.hiding", "none")])
	from = m.has("wallpaper")
	if len(from) == 0 {
		return nil
	}
	m.set(from, Wallpaper, "", "", m.paper().String())
	return nil
}

// Sky reads whether the wallpaper of Hale can show a picture or a colour itself, with the halo over it.
func (w World) skyKnowsKinds() bool {
	raw, err := os.ReadFile(w.shared("plasma/wallpapers/" + SkyPlugin + "/contents/config/main.xml"))
	return err == nil && strings.Contains(string(raw), `name="Kind"`)
}

func (m *maker) paper() Paper {
	kind := m.d.Text("wallpaper.kind", "sky")
	own := Paper{SkyPlugin, map[string]string{"ShowState": yes(m.d.Yes("wallpaper.halo", true))}}
	able := m.skyKnowsKinds()
	if able {
		own.Config["Kind"] = kind
	}
	switch kind {
	case "picture":
		path := m.picture()
		if able {
			own.Config["Picture"] = path
			return own
		}
		return Paper{"org.kde.image", map[string]string{"Image": "file://" + path}}
	case "color":
		c := m.d.Text("wallpaper.color", "")
		if able {
			own.Config["Color"] = c
			return own
		}
		k, _ := tokens.Parse(c)
		return Paper{"org.kde.color", map[string]string{"Color": k.CSV()}}
	}
	return own
}

// picture finds the picture of the wallpaper: an installed one, or the copy of the file of the person.
func (m *maker) picture() string {
	if name := m.d.Text("wallpaper.name", ""); name != "" {
		return m.Installed(name)
	}
	file := m.d.Text("wallpaper.file", "")
	return file // the copy, see CopyOf
}

// Installed finds a wallpaper by its name.
func (w World) Installed(name string) string {
	if name == "" || strings.ContainsAny(name, "/\x00") || strings.HasPrefix(name, ".") {
		return ""
	}
	for _, d := range append([]string{w.Data}, w.Shared...) {
		p := filepath.Join(d, "wallpapers", name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// Wallpapers lists the names of the installed ones.
func (w World) Wallpapers() []string {
	var out []string
	for _, d := range append([]string{w.Data}, w.Shared...) {
		found, _ := os.ReadDir(filepath.Join(d, "wallpapers"))
		for _, e := range found {
			if !strings.HasPrefix(e.Name(), ".") && !slices.Contains(out, e.Name()) {
				out = append(out, e.Name())
			}
		}
	}
	slices.Sort(out)
	return out
}

// Pictures is where copies of the pictures of the person lie: a design outlives the file in the folder for downloads.
func (w World) Pictures() string { return filepath.Join(w.Data, "hale/design/pictures") }

// CopyOf is the name that the copy of a file gets. The same picture always gets the same.
func (w World) CopyOf(file string) (string, error) {
	f, kind, err := picture.Open(file, w.Home, w.Run)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, picture.MaxBytes)); err != nil {
		return "", err
	}
	return filepath.Join(w.Pictures(), hex.EncodeToString(h.Sum(nil))[:16]+"."+strings.Replace(kind, "jpeg", "jpg", 1)), nil
}

func (m *maker) keys() error {
	for _, p := range m.has("keys") {
		m.set([]string{p}, Key, "", strings.TrimPrefix(p, "keys."), m.d.Text(p, ""))
	}
	return nil
}

// Look is look.json, see README.md.
type Look struct {
	Version int                          `json:"version"`
	ID      string                       `json:"id"`
	Name    string                       `json:"name"`
	Look    string                       `json:"look"`
	Moods   map[string]map[string]string `json:"moods"`
	Sky     any                          `json:"sky"`
	Fonts   map[string]string            `json:"fonts"`
	Scale   float64                      `json:"scale"`
	Radius  float64                      `json:"radius"`
	Motion  map[string]float64           `json:"motion"`
	Strip   map[string]any               `json:"strip"`
	Paper   map[string]any               `json:"wallpaper"`
	Keys    map[string]string            `json:"keys"`
	Widgets []Widget                     `json:"widgets,omitempty"`
	Panel   *Sheet                       `json:"panel,omitempty"`
	Field   *Sheet                       `json:"field,omitempty"`
	Stream  *Sheet                       `json:"stream,omitempty"`
}

func (m *maker) look() error {
	d, t := m.d, m.tokens
	// Without a word about it the strip has no ground over the sky of Hale. Over anything else the words need one.
	ground, thin := len(m.has("strip.opacity", "strip.ground", "strip.gradient.colors")) > 0, 1.0
	if kind := d.Text("wallpaper.kind", "sky"); kind != "sky" {
		ground = true
		if kind == "picture" {
			thin = 0.6
		}
	}
	l := &Look{Version: 1, Name: d.Text("name", ""), Look: d.Text("look", ""),
		Moods:  map[string]map[string]string{"night": colour.Names(m.moods.Night), "day": colour.Names(m.moods.Day)},
		Sky:    m.raw["sky"],
		Fonts:  map[string]string{"heading": t.Fonts.Heading, "text": t.Fonts.Text, "mono": t.Fonts.Mono},
		Scale:  d.Number("fonts.scale", 1),
		Radius: t.Radius,
		Motion: map[string]float64{"quick": t.Motion.Quick, "normal": t.Motion.Normal, "slow": t.Motion.Slow},
		Strip: map[string]any{
			"position": d.Text("strip.position", "bottom"), "width": d.Text("strip.width", "full"), "floating": schema.Floats(d),
			"height": schema.Thickness(d), "opacity": d.Number("strip.opacity", thin), "ground": ground,
			"clock": d.Text("strip.clock", ""), "date": d.Yes("strip.date", false), "marks": d.Text("strip.marks", "color"),
		},
		Paper: map[string]any{"kind": d.Text("wallpaper.kind", "sky"), "halo": d.Yes("wallpaper.halo", true)},
		Keys:  maps.Clone(schema.Keys),
	}
	if c := d.Text("wallpaper.color", ""); c != "" {
		l.Paper["color"] = c
	}
	if apps := d.List("strip.apps"); len(m.has("strip.apps")) > 0 {
		if apps == nil {
			apps = []string{}
		}
		l.Strip["apps"] = apps
	}
	for _, p := range m.has("keys") {
		l.Keys[strings.TrimPrefix(p, "keys.")] = d.Text(p, "")
	}
	l.Widgets = m.widgets()
	m.surfaces(l)
	m.t.Look = l
	return nil
}

// HasApp tells whether an application is there, by the name of its desktop file.
func (w World) HasApp(name string) bool {
	for _, d := range append([]string{w.Data, filepath.Join(w.Data, "flatpak/exports/share"), "/var/lib/flatpak/exports/share"}, w.Shared...) {
		if _, err := os.Stat(filepath.Join(d, "applications", name)); err == nil {
			return true
		}
	}
	return false
}

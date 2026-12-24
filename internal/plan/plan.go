// Package plan works out what a design means for the files and settings of KDE, the terminal and the rest. It only
// reads. What has to be written comes from the defaults of the Hale that is running plus the choices of the person,
// so an update of Hale changes everything that the person did not touch.
package plan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Hale-Linux/design/internal/colour"
	"github.com/Hale-Linux/design/internal/kconf"
	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// World is where things lie for one person.
type World struct {
	Home, Config, Data, State string
	Run                       string   // the folder of the session, where the assistant puts pictures from a chat
	Shared                    []string // directories like /usr/share, the strongest first
}

// Find reads the places from the environment.
func Find(home string, env func(string) string) World {
	dir := func(name, or string) string {
		if d := env(name); filepath.IsAbs(d) {
			return filepath.Clean(d)
		}
		return filepath.Join(home, or)
	}
	w := World{Home: home, Config: dir("XDG_CONFIG_HOME", ".config"), Data: dir("XDG_DATA_HOME", ".local/share"),
		State: filepath.Join(home, ".local/state/hale")} // the terminal names this place, so it does not move
	if d := env("XDG_RUNTIME_DIR"); filepath.IsAbs(d) {
		w.Run = filepath.Join(d, "memo")
	}
	for d := range strings.SplitSeq(env("XDG_DATA_DIRS"), ":") {
		if filepath.IsAbs(d) {
			w.Shared = append(w.Shared, filepath.Clean(d))
		}
	}
	if len(w.Shared) == 0 {
		w.Shared = []string{"/usr/local/share", "/usr/share"}
	}
	return w
}

// shared finds a file of Hale or of the system. What the person has does not count.
func (w World) shared(name string) string {
	for _, d := range w.Shared {
		p := filepath.Join(d, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// Looks are the packages of the two moods.
var Looks = map[string]string{"night": "org.halelinux.gece.desktop", "day": "org.halelinux.gunduz.desktop"}

var schemes = map[string]string{"night": "HaleGece", "day": "HaleGunduz"}

// Slot is one value that lives somewhere: in a settings file of KDE, or, with a file that begins with @, in the
// running desktop.
type Slot struct{ File, Group, Key string }

func (s Slot) String() string { return s.File + "|" + s.Group + "|" + s.Key }

// ParseSlot reads what String wrote.
func ParseSlot(s string) (Slot, bool) {
	p := strings.SplitN(s, "|", 3)
	if len(p) != 3 {
		return Slot{}, false
	}
	return Slot{p[0], p[1], p[2]}, true
}

// Live tells that the value is in the running desktop.
func (s Slot) Live() bool { return strings.HasPrefix(s.File, "@") }

// Value is what a slot shall hold, and which fields of the design say so.
type Value struct {
	Text string
	From []string
}

// Target is everything that a design means.
type Target struct {
	Files map[string][]byte // whole files that belong to hale-design
	From  map[string][]string
	Slots map[Slot]Value
	Look  *Look // for the desktop
	Notes []colour.Note
}

// Digest changes when anything of the target does.
func (t Target) Digest() string {
	h := sha256.New()
	for _, p := range slices.Sorted(maps.Keys(t.Files)) {
		fmt.Fprintf(h, "%q %x\n", p, sha256.Sum256(t.Files[p]))
	}
	var slots []string
	for s, v := range t.Slots {
		slots = append(slots, s.String()+"="+v.Text)
	}
	slices.Sort(slots)
	raw, _ := json.Marshal(t.Look)
	fmt.Fprintf(h, "%q %s", slots, raw)
	return hex.EncodeToString(h.Sum(nil))
}

type maker struct {
	World
	d      schema.Flat
	tokens *tokens.Tokens
	raw    map[string]any // tokens.json with the changes of the design
	moods  colour.Moods
	t      *Target
}

// Make works out the target. Problems are those of the design itself.
func Make(w World, d schema.Flat) (Target, []schema.Problem, error) {
	t := Target{Files: map[string][]byte{}, From: map[string][]string{}, Slots: map[Slot]Value{}}
	if len(d) == 0 {
		return t, nil, nil
	}
	k, err := tokens.Load()
	if err != nil {
		return t, nil, err
	}
	m := maker{World: w, d: d, tokens: k, t: &t}
	var bad []schema.Problem
	if m.moods, bad = colour.Make(d, k); len(bad) > 0 {
		return t, bad, nil
	}
	t.Notes = m.moods.Notes
	if err := m.tokensOf(); err != nil {
		return t, nil, err
	}
	for _, step := range []func() error{m.colours, m.fonts, m.windows, m.terminal, m.desk, m.keys, m.look} {
		if err := step(); err != nil {
			return t, nil, err
		}
	}
	return t, nil, nil
}

// has tells whether the design says anything at or below one of the paths, and which fields these are.
func (m *maker) has(paths ...string) []string {
	var out []string
	for _, p := range paths {
		out = append(out, m.d.Below(p)...)
	}
	return out
}

func (m *maker) file(path string, data []byte, from []string) {
	m.t.Files[path], m.t.From[path] = data, from
}

// set puts a value into a slot when the design has something to say about it.
func (m *maker) set(from []string, file, group, key, value string) {
	if len(from) > 0 {
		m.t.Slots[Slot{file, group, key}] = Value{value, from}
	}
}

// Shipped reads a default of Hale; it is empty when there is none.
func (w World) Shipped(file, group, key string) string { return w.shipped(file, group, key, "") }

func (w World) shipped(file, group, key, or string) string {
	raw, err := os.ReadFile(w.shared(filepath.Join("hale/xdg", file)))
	if err != nil {
		return or
	}
	if v := kconf.Parse(raw).Get(group, key); v != nil {
		return *v
	}
	return or
}

func (m *maker) fonts() error {
	scale := m.d.Number("fonts.scale", 1)
	for _, f := range []struct{ group, key, field, or string }{
		{"General", "font", "fonts.text", "Inter,10.5,-1,5,400,0,0,0,0,0,0,0,0,0,0,1"},
		{"General", "menuFont", "fonts.text", "Inter,10.5,-1,5,400,0,0,0,0,0,0,0,0,0,0,1"},
		{"General", "toolBarFont", "fonts.text", "Inter,10.5,-1,5,400,0,0,0,0,0,0,0,0,0,0,1"},
		{"General", "smallestReadableFont", "fonts.text", "Inter,9.75,-1,5,400,0,0,0,0,0,0,0,0,0,0,1"},
		{"General", "fixed", "fonts.mono", "JetBrains Mono,10.5,-1,5,400,0,0,0,0,0,0,0,0,0,0,1"},
		{"WM", "activeFont", "fonts.text", "Inter,10.5,-1,5,500,0,0,0,0,0,0,0,0,0,0,1"},
	} {
		part := strings.Split(m.shipped("kdeglobals", f.group, f.key, f.or), ",")
		if len(part) < 3 {
			part = strings.Split(f.or, ",")
		}
		var size float64
		if _, err := fmt.Sscan(part[1], &size); err != nil {
			size = 10.5
		}
		part[0], part[1] = m.d.Text(f.field, part[0]), tokens.Number(size*scale)
		m.set(m.has(f.field, "fonts.scale"), "kdeglobals", f.group, f.key, strings.Join(part, ","))
	}
	return nil
}

func (m *maker) windows() error {
	d := m.d
	const deco, plugins = "org.kde.kdecoration2", "Plugins"
	side := m.has("windows.buttons")
	left, right := "XIA", "M"
	if d.Text("windows.buttons", "right") == "right" {
		left, right = m.shipped("kwinrc", deco, "ButtonsOnLeft", "M"), m.shipped("kwinrc", deco, "ButtonsOnRight", "IAX")
	}
	m.set(side, "kwinrc", deco, "ButtonsOnLeft", left)
	m.set(side, "kwinrc", deco, "ButtonsOnRight", right)

	m.set(m.has("windows.titlebar"), "breezerc", "Windeco", "HideTitleBar", yes(!d.Yes("windows.titlebar", true)))
	m.set(m.has("windows.radius"), "breezerc", "Windeco", "RoundedCorners", yes(d.Number("windows.radius", 5) >= 1))
	m.set(m.has("windows.border"), "breezerc", "Windeco", "OutlineEnabled", yes(d.Number("windows.border", 1) >= 1))

	m.set(m.has("windows.blur"), "kwinrc", plugins, "blurEnabled", yes(d.Yes("windows.blur", false)))
	fade := m.has("windows.opacity")
	opacity := d.Number("windows.opacity", 1)
	m.set(fade, "kwinrc", plugins, "translucencyEnabled", yes(opacity < 1))
	m.set(fade, "kwinrc", "Effect-translucency", "Inactive", tokens.Number(100*opacity))
	m.set(fade, "kwinrc", "Effect-translucency", "MoveResize", "100")
	gaps := m.has("windows.gaps")
	m.set(gaps, "kwinrc", plugins, "hale-gapsEnabled", yes(d.Number("windows.gaps", 0) > 0))
	m.set(gaps, "kwinrc", "Script-hale-gaps", "Gap", tokens.Number(d.Number("windows.gaps", 0)))

	pace := map[string]float64{"normal": 1, "fast": 0.5, "off": 0}[d.Text("motion", "normal")]
	m.set(m.has("motion"), "kdeglobals", "KDE", "AnimationDurationFactor", tokens.Number(pace))
	m.set(m.has("motion"), "breezerc", "Style", "AnimationsDuration", tokens.Number(120*pace))
	m.set(m.has("cursor.size"), "kcminputrc", "Mouse", "cursorSize", tokens.Number(d.Number("cursor.size", 24)))

	if look := d.Text("look", ""); look != "" {
		from := m.has("look")
		m.set(from, "kdeglobals", "KDE", "AutomaticLookAndFeel", yes(look == "auto"))
		if look != "auto" {
			m.set(from, "kdeglobals", "KDE", "LookAndFeelPackage", Looks[look])
		}
	}
	return nil
}

// Border turns a width into the one that the window frame of KDE has: its name there, and the pixels.
func Border(width float64) (name string, pixels float64) {
	steps := []struct {
		name string
		px   float64
	}{{"Normal", 4}, {"Large", 6}, {"VeryLarge", 8}, {"Huge", 10}, {"VeryHuge", 12}}
	if width < 2 {
		return "None", width
	}
	for i, s := range steps {
		if i == len(steps)-1 || width <= s.px+1 {
			return s.name, s.px
		}
	}
	return "None", 0
}

func yes(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

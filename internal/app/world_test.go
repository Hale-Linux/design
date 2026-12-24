package app

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Hale-Linux/design/internal/kconf"
	"github.com/Hale-Linux/design/internal/live"
	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
)

// desktop is a running desktop that keeps everything in a map.
type desktop struct {
	t       *testing.T
	away    bool
	broken  string // calls of this name fail
	rival   func() // somebody who writes while a look is put in place
	values  map[string]string
	names   map[string]string // actions of others: slot key and name for people
	usual   map[string]string // the keys from the makers of these actions
	looks   []string
	told    []plan.Slot
	follows int
	world   plan.World
}

func key(name string) plan.Slot { return plan.Slot{File: plan.Key, Key: name} }

func newDesktop(t *testing.T, w plan.World) *desktop {
	d := &desktop{t: t, world: w, values: map[string]string{}, names: map[string]string{"action:kwin/Edit Tiles": "Kutucuk düzenleyici"}}
	for _, s := range []string{"location", "height", "length", "floating", "alignment", "hiding"} {
		slot := plan.Slot{File: plan.Panel, Key: s}
		d.values[slot.String()], _ = plan.Default(slot)
	}
	paper := plan.Slot{File: plan.Wallpaper}
	d.values[paper.String()], _ = plan.Default(paper)
	for name, k := range schema.Keys {
		d.values[key(name).String()] = k
	}
	d.values[key("action:kwin/Edit Tiles").String()] = "Meta+T"
	return d
}

func (d *desktop) Here() bool { return !d.away }

func (d *desktop) Read(s plan.Slot) (string, error) {
	if d.away {
		return "", live.ErrAway
	}
	return d.values[s.String()], nil
}

func (d *desktop) Write(v map[plan.Slot]string) error {
	if d.broken == "write" {
		return errors.New("no")
	}
	for s, x := range v {
		d.values[s.String()] = x
	}
	return nil
}

func (d *desktop) Owners(k string, except plan.Slot) (map[plan.Slot]string, error) {
	out := map[plan.Slot]string{}
	for name, v := range d.values {
		s, _ := plan.ParseSlot(name)
		if s.File == plan.Key && s != except && slices.Contains(strings.Split(v, "; "), k) {
			out[s] = d.names[s.Key]
		}
	}
	return out, nil
}

func (d *desktop) Usual(s plan.Slot) (string, error) { return d.usual[s.Key], nil }

func (d *desktop) Changed(s []plan.Slot) error { d.told = append(d.told, s...); return nil }

// Look does what KDE does: what a look brings along goes into the defaults and out of the settings of the person.
func (d *desktop) Look(id string) error {
	if d.broken == "look" {
		return errors.New("no")
	}
	d.looks = append(d.looks, id)
	if d.broken == "silent" { // KDE's program ends well and has done nothing
		return nil
	}
	if d.rival != nil {
		d.rival()
	}
	raw, err := os.ReadFile(filepath.Join(d.world.Data, "plasma/look-and-feel", id, "contents/defaults"))
	if err != nil {
		if raw, err = os.ReadFile(filepath.Join(d.world.Shared[0], "plasma/look-and-feel", id, "contents/defaults")); err != nil {
			return err
		}
	}
	look := kconf.Parse(raw)
	for s := range brought {
		v := look.Get(s.File+"]["+s.Group, s.Key)
		if v == nil {
			continue
		}
		if err := edit(filepath.Join(d.world.Config, "kdedefaults", s.File), s, v); err != nil {
			return err
		}
		if err := edit(filepath.Join(d.world.Config, s.File), s, nil); err != nil {
			return err
		}
	}
	return nil
}

func edit(path string, s plan.Slot, v *string) error {
	raw, err := os.ReadFile(path)
	if err != nil && (v == nil || !errors.Is(err, fs.ErrNotExist)) {
		return nil
	}
	f := kconf.Parse(raw)
	f.Put(s.Group, s.Key, v)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, f.Bytes(), 0o600)
}

func (d *desktop) Follow() error { d.follows++; return nil }

type rig struct {
	*App
	t    *testing.T
	desk *desktop
	root string
	tick time.Duration // how much later it is every time somebody looks at the clock
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

const (
	shippedGlobals = "[General]\nfont=Inter,10.5,-1,5,400,0,0,0,0,0,0,0,0,0,0,1\nfixed=JetBrains Mono,10.5,-1,5,400,0,0,0,0,0,0,0,0,0,0,1\n\n[KDE]\nLookAndFeelPackage=org.halelinux.gece.desktop\nAutomaticLookAndFeel=false\n"
	shippedLook    = "[kdeglobals][General]\nColorScheme=X\n\n[kdeglobals][Icons]\nTheme=Hale-dark\n\n[kwinrc][org.kde.kdecoration2]\nlibrary=org.kde.breeze\nBorderSize=None\n"
)

// mine is what a person has in their settings before they ever change the design.
const mine = "[KDE]\nAutomaticLookAndFeel=false\nLookAndFeelPackage=org.halelinux.gece.desktop\nSingleClick=true\n"

func newRig(t *testing.T) *rig {
	t.Helper()
	root := t.TempDir()
	share := filepath.Join(root, "usr/share")
	write(t, share+"/hale/xdg/kdeglobals", shippedGlobals)
	write(t, share+"/hale/xdg/kwinrc", "[org.kde.kdecoration2]\nButtonsOnLeft=M\nButtonsOnRight=IAX\n")
	for _, id := range plan.Looks {
		write(t, share+"/plasma/look-and-feel/"+id+"/metadata.json", "{}")
		write(t, share+"/plasma/look-and-feel/"+id+"/contents/defaults", shippedLook)
		write(t, share+"/plasma/look-and-feel/"+id+"/contents/splash/Splash.qml", "// v1")
		write(t, share+"/plasma/look-and-feel/"+id+"/contents/splash/tokens.js", "shipped")
	}
	for _, i := range []string{"Hale", "Hale-dark", "Papirus", "Papirus-Dark"} {
		write(t, share+"/icons/"+i+"/index.theme", "")
	}
	write(t, share+"/wallpapers/HaleSea/metadata.json", "{}")
	write(t, share+"/applications/org.mozilla.firefox.desktop", "")
	home := filepath.Join(root, "home")
	write(t, home+"/.config/kdeglobals", mine)
	w := plan.Find(home, func(n string) string {
		if n == "XDG_DATA_DIRS" {
			return share
		}
		return ""
	})
	r := &rig{t: t, desk: newDesktop(t, w), root: root, tick: time.Second}
	if err := r.desk.Look(plan.Looks["night"]); err != nil { // the setup of Hale puts a look in place
		t.Fatal(err)
	}
	r.desk.looks = nil
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	r.App = &App{World: w, Desktop: r.desk, Fonts: func() []string { return []string{"Fira Sans", "Inter", "JetBrains Mono", "Schibsted Grotesk"} },
		Now: func() time.Time { now = now.Add(r.tick); return now }}
	return r
}

func (r *rig) apply(part string) Answer {
	r.t.Helper()
	a, err := r.Apply(strings.NewReader(part), false)
	return r.good(a, err)
}

func (r *rig) good(a Answer, err error) Answer {
	r.t.Helper()
	if err != nil || !a.OK {
		r.t.Fatalf("%+v, %v", a, err)
	}
	return a
}

func (r *rig) value(file, group, key string) string {
	r.t.Helper()
	v, err := r.setting(plan.Slot{File: file, Group: group, Key: key})
	if err != nil {
		r.t.Fatal(err)
	}
	if v == nil {
		return "-"
	}
	return *v
}

func (r *rig) set(file, group, key, value string) {
	r.t.Helper()
	if err := r.settings([]move{{Slot: plan.Slot{File: file, Group: group, Key: key}.String(), After: &value}}, func(m move) *string { return m.After }); err != nil {
		r.t.Fatal(err)
	}
}

// state is everything in the home folder but the notes of hale-design, and what the desktop shows.
func (r *rig) state() map[string]string {
	r.t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(r.World.Home, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(r.World.Home, p)
		if e.IsDir() {
			if rel == ".local/state/hale/design" {
				return filepath.SkipDir
			}
			if rel != "." && !strings.HasPrefix(".local/state/hale", rel) {
				out[rel+"/"] = ""
			}
			return nil
		}
		raw, err := os.ReadFile(p)
		out[rel] = string(raw)
		if filepath.Dir(rel) == ".config" { // the order inside a group means nothing to KDE
			lines := strings.Split(out[rel], "\n")
			for from, i := 0, 0; i <= len(lines); i++ {
				if i == len(lines) || strings.HasPrefix(lines[i], "[") {
					slices.Sort(lines[from:i])
					from = i + 1
				}
			}
			out[rel] = strings.TrimSpace(strings.Join(lines, "\n"))
		}
		return err
	})
	if err != nil {
		r.t.Fatal(err)
	}
	for k, v := range r.desk.values {
		if v != "" {
			out[k] = v
		}
	}
	return out
}

func (r *rig) equal(what string, got, want map[string]string) {
	r.t.Helper()
	for _, k := range slices.Sorted(maps.Keys(got)) {
		if w, ok := want[k]; !ok {
			r.t.Errorf("%s: %s should not be there: %.80q", what, k, got[k])
		} else if w != got[k] {
			r.t.Errorf("%s: %s is\n%.300s\nand not\n%.300s", what, k, got[k], w)
		}
	}
	for k := range want {
		if _, ok := got[k]; !ok {
			r.t.Errorf("%s: %s is missing", what, k)
		}
	}
}

// everything touches every kind of value there is.
const everything = `{"name": "Mavi gece", "look": "day",
 "colors": {"night": {"ground": "#1A1B26", "text": "#C0CAF5", "accent": "#7AA2F7"}},
 "fonts": {"text": "Fira Sans", "scale": 1.2}, "wallpaper": {"kind": "picture", "name": "HaleSea"},
 "strip": {"position": "top", "width": "compact", "floating": true, "height": 44, "opacity": 0.6, "apps": ["org.mozilla.firefox.desktop"]},
 "windows": {"radius": 0, "border": 4, "gaps": 12, "buttons": "left", "titlebar": false, "opacity": 0.9, "blur": true},
 "terminal": {"size": 12, "opacity": 0.8, "padding": 20, "prompt": "short"},
 "icons": "Papirus", "cursor": {"size": 32}, "motion": "fast",
 "keys": {"panel": "Meta+A", "stream": "Meta+M", "field": "Meta+Space", "app:org.mozilla.firefox.desktop": "Meta+T"}}`

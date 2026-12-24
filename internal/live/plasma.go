package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Hale-Linux/design/internal/plan"
	"github.com/godbus/dbus/v5"
)

// Plasma is the desktop of KDE.
type Plasma struct {
	Config string // the folder with the settings of the person

	bus *dbus.Conn
	env []string
}

const patience = 20 * time.Second

// Here connects to the message bus of the person and looks for Plasma there.
func (p *Plasma) Here() bool {
	if p.bus == nil {
		// Never dbus.SessionBus: it would start a bus of its own when there is none.
		at := os.Getenv("DBUS_SESSION_BUS_ADDRESS")
		if at == "" {
			dir := os.Getenv("XDG_RUNTIME_DIR")
			if dir == "" {
				dir = fmt.Sprintf("/run/user/%d", os.Getuid())
			}
			at = "unix:path=" + filepath.Join(dir, "bus")
		}
		bus, err := dbus.Connect(at)
		if err != nil {
			return false
		}
		p.bus = bus
	}
	var here bool
	err := p.bus.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, "org.kde.plasmashell").Store(&here)
	return err == nil && here
}

func (p *Plasma) call(name, path, method string, args ...any) *dbus.Call {
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	return p.bus.Object(name, dbus.ObjectPath(path)).CallWithContext(ctx, method, 0, args...)
}

// script runs a script in Plasma and returns what it printed. Values go in as JSON, never as part of the program text.
func (p *Plasma) script(body string, value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	text, err := json.Marshal(string(raw))
	if err != nil {
		return "", err
	}
	var out string
	err = p.call("org.kde.plasmashell", "/PlasmaShell", "org.kde.PlasmaShell.evaluateScript",
		"const value = JSON.parse("+string(text)+");\n"+body).Store(&out)
	return strings.TrimSpace(out), err
}

// strip finds the strip of Hale, or the first panel of somebody who has built their own.
const strip = `
const all = panels();
const strip = all.find(p => p.type === "org.halelinux.strip") || all.find(p => p.widgets().some(w => w.type.startsWith("org.halelinux."))) || all[0];
`

// edge is how long the edge of the screen is on which the strip stands.
const edge = strip + `
function edge() {
    const g = screenGeometry(Math.max(0, strip.screen));
    return strip.location === "left" || strip.location === "right" ? g.height : g.width;
}
`

const readStrip = edge + `
if (strip) {
    const part = Math.round(100 * strip.maximumLength / Math.max(1, edge()));
    print(JSON.stringify({location: String(strip.location), height: String(Math.round(strip.height)),
        length: strip.lengthMode === "fit" ? "fit" : strip.lengthMode === "custom" && part < 100 ? part + "%" : "fill",
        alignment: String(strip.alignment), hiding: String(strip.hiding), floating: String(!!strip.floating)}));
}
`

// The edge comes first: it can change the other values.
const writeStrip = edge + `
if (strip) {
    if ("location" in value) strip.location = value.location;
    if ("height" in value) strip.height = Number(value.height);
    if ("length" in value) {
        const part = parseInt(value.length, 10);
        strip.lengthMode = part > 0 ? "custom" : value.length;
        if (part > 0) {
            // The least must never be larger than the most, whatever they were before.
            const long = Math.round(edge() * part / 100);
            strip.minimumLength = Math.min(long, strip.maximumLength);
            strip.maximumLength = long;
            strip.minimumLength = long;
        }
    }
    if ("alignment" in value) strip.alignment = value.alignment;
    if ("hiding" in value) strip.hiding = value.hiding;
    if ("floating" in value) strip.floating = value.floating === "true";
    print("done");
}
`

const readPaper = `
const desktop = desktops()[0];
if (desktop) {
    const names = {"org.halelinux.wallpaper": ["ShowState", "Kind", "Picture", "Color"], "org.kde.image": ["Image"], "org.kde.color": ["Color"]};
    const config = {};
    desktop.currentConfigGroup = ["Wallpaper", desktop.wallpaperPlugin, "General"];
    for (const name of names[desktop.wallpaperPlugin] || []) {
        const v = desktop.readConfig(name, "");
        if (String(v) !== "") config[name] = String(v);
    }
    print(JSON.stringify({plugin: desktop.wallpaperPlugin, config: config}));
}
`

const writePaper = `
for (const desktop of desktops()) {
    desktop.wallpaperPlugin = value.plugin;
    desktop.currentConfigGroup = ["Wallpaper", value.plugin, "General"];
    const names = {"org.halelinux.wallpaper": {ShowState: "true", Kind: "sky", Picture: "", Color: ""}};
    const config = Object.assign({}, names[value.plugin] || {}, value.config || {});
    for (const name in config) desktop.writeConfig(name, config[name]);
    desktop.reloadConfig();
}
print("done");
`

func (p *Plasma) Read(s plan.Slot) (string, error) {
	if !p.Here() {
		return "", ErrAway
	}
	switch s.File {
	case plan.Panel:
		out, err := p.script(readStrip, nil)
		if err != nil {
			return "", err
		}
		var v map[string]string
		if out == "" || json.Unmarshal([]byte(out), &v) != nil {
			return "", ErrNone
		}
		return v[s.Key], nil
	case plan.Wallpaper:
		out, err := p.script(readPaper, nil)
		if err != nil {
			return "", err
		}
		var v plan.Paper
		if out == "" || json.Unmarshal([]byte(out), &v) != nil {
			return "", ErrNone
		}
		return v.String(), nil
	case plan.Key:
		return p.readKey(s.Key)
	}
	return "", errors.New("unknown slot " + s.String())
}

func (p *Plasma) Write(values map[plan.Slot]string) error {
	if !p.Here() {
		return ErrAway
	}
	var errs []error
	panel := map[string]string{}
	for _, s := range slices.SortedFunc(maps.Keys(values), func(a, b plan.Slot) int { return strings.Compare(a.String(), b.String()) }) {
		v := values[s]
		switch s.File {
		case plan.Panel:
			panel[s.Key] = v
		case plan.Wallpaper:
			errs = append(errs, p.done(writePaper, json.RawMessage(v)))
		case plan.Key:
			errs = append(errs, p.writeKey(s.Key, v))
		}
	}
	if len(panel) > 0 {
		errs = append(errs, p.done(writeStrip, panel))
		if panel["location"] != "" || panel["height"] != "" {
			// The strip is right in any case, so this is no reason to try all of it again.
			if err := p.room(); err != nil {
				fmt.Fprintln(os.Stderr, "hale-design: windows under the strip:", err)
			}
		}
	}
	return errors.Join(errs...)
}

func (p *Plasma) done(body string, value any) error {
	out, err := p.script(body, value)
	if err == nil && !strings.Contains(out, "done") {
		return fmt.Errorf("%w: %.200s", ErrNone, out)
	}
	return err
}

// Look runs KDE's own program for it, which knows everything that hangs on a look.
func (p *Plasma) Look(id string) error {
	if !p.Here() {
		return ErrAway
	}
	return p.run("plasma-apply-lookandfeel", "--keep-auto", "--apply", id)
}

// Follow is the last step of a new look: the files are complete now. Everybody hears of the icons once more, because
// some programs read them while KDE was still writing.
func (p *Plasma) Follow() error {
	err := p.run("/usr/libexec/hale/hale-mood")
	if !p.Here() {
		return errors.Join(err, ErrAway)
	}
	err = errors.Join(err, icons(p.Config, time.Now(), p.bus.Emit))
	if info, e := os.Stat(filepath.Join(p.Config, "kwinrulesrc")); e == nil && time.Since(info.ModTime()) < patience {
		// The line around windows has a new colour. KWin draws it before it reads the rule with that colour, so it has to
		// be told twice, and what it hears within 200 ms counts as once. The calls of hale-mood can fall together with ours.
		time.Sleep(350 * time.Millisecond)
		err = errors.Join(err, p.call("org.kde.KWin", "/KWin", "org.kde.KWin.reconfigure").Err)
	}
	return err
}

// icons tells everybody of the icons when the files are complete. The first message goes out twice: on hearing it, the
// loader of icons asks Qt for the name of the theme, and the part of KDE that answers for Qt reads the new name only
// after that. So the loader is always one message behind, and only the second one brings it the present name.
func icons(config string, now time.Time, emit func(path dbus.ObjectPath, name string, values ...any) error) error {
	err := renew(filepath.Join(config, "kdedefaults/kdeglobals"), now)
	for range 2 {
		err = errors.Join(err, emit("/KIconLoader", "org.kde.KIconLoader.iconChanged", int32(0)))
	}
	return errors.Join(err, emit("/kdeglobals", "org.kde.kconfig.notify.ConfigChanged", map[string][][]byte{"Icons": {[]byte("Theme")}}))
}

// renew gives a file a time of change that it did not have before. Programs of KDE read the defaults again only when
// that time differs, in milliseconds. KDE writes them several times within one tick of the clock for files, so one that
// read in between would keep what is half done until the next change.
func renew(file string, now time.Time) error {
	info, err := os.Stat(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if least := info.ModTime().Add(2 * time.Millisecond); now.Before(least) {
		now = least
	}
	return os.Chtimes(file, now, now)
}

func (p *Plasma) run(name string, args ...string) error {
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	c := exec.CommandContext(ctx, name, args...)
	c.Env = p.session()
	out, err := c.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %.300s", filepath.Base(name), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// session adds what a program with a window needs. The assistant starts this one from a service without a screen; the
// manager of the session knows the rest.
func (p *Plasma) session() []string {
	if p.env != nil {
		return p.env
	}
	p.env = os.Environ()
	if os.Getenv("WAYLAND_DISPLAY") != "" || p.bus == nil {
		return p.env
	}
	v, err := p.bus.Object("org.freedesktop.systemd1", "/org/freedesktop/systemd1").GetProperty("org.freedesktop.systemd1.Manager.Environment")
	if err != nil {
		return p.env
	}
	all, _ := v.Value().([]string)
	for _, e := range all {
		name, _, _ := strings.Cut(e, "=")
		if slices.Contains([]string{"WAYLAND_DISPLAY", "DISPLAY", "XAUTHORITY", "QT_QPA_PLATFORM", "LANG", "LANGUAGE"}, name) ||
			strings.HasPrefix(name, "XDG_") || strings.HasPrefix(name, "KDE_") {
			p.env = append(p.env, e)
		}
	}
	return p.env
}

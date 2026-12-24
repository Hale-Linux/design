package live

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
	"github.com/godbus/dbus/v5"
)

const accel, accelPath = "org.kde.kglobalaccel", "/kglobalaccel"

// sequence is a QKeySequence: up to four keys one after the other, of which we use one.
type sequence struct{ Keys []int32 }

func keysOf(value string) ([]sequence, error) {
	out := []sequence{}
	for one := range strings.SplitSeq(value, "; ") {
		if one == "" {
			continue
		}
		k, err := schema.ParseKey(one)
		if err != nil {
			return nil, err
		}
		out = append(out, sequence{[]int32{k.Qt(), 0, 0, 0}})
	}
	return out, nil
}

// text writes keys the way of schema.Key. A key that a design cannot name is written as its number.
func text(all []sequence) string {
	var out []string
	for _, s := range all {
		if len(s.Keys) > 0 && s.Keys[0] != 0 {
			out = append(out, schema.KeyName(s.Keys[0]))
		}
	}
	slices.Sort(out)
	return strings.Join(out, "; ")
}

// The widgets of the strip that have a key, and the actions that go before them.
var widgets = map[string]string{"panel": "org.halelinux.panel", "field": "org.halelinux.field", "stream": "org.halelinux.flow", "calendar": "org.halelinux.clock"}

// action finds what a key of the design belongs to: an action of the service for keys, as component and name.
func (p *Plasma) action(name string) (component, action string, err error) {
	if app, ok := strings.CutPrefix(name, "app:"); ok {
		return app, "_launch", nil
	}
	if a, ok := strings.CutPrefix(name, "action:"); ok {
		component, action, ok = strings.Cut(a, "/")
		if !ok {
			return "", "", errors.New("unknown action " + a)
		}
		return component, action, nil
	}
	switch name {
	case "terminal":
		return "Alacritty.desktop", "_launch", nil
	case "close":
		return "kwin", "Window Close", nil
	}
	var components [][]string
	if err := p.call(accel, accelPath, "org.kde.KGlobalAccel.allMainComponents").Store(&components); err != nil {
		return "", "", err
	}
	for _, c := range components {
		if len(c) == 0 {
			continue
		}
		var actions [][]string
		if p.call(accel, accelPath, "org.kde.KGlobalAccel.allActionsForComponent", []string{c[0], "", "", ""}).Store(&actions) != nil {
			continue
		}
		for _, a := range actions {
			if len(a) > 1 && a[1] == "hale-"+name {
				return a[0], a[1], nil
			}
		}
	}
	if name == "field" {
		return "plasmashell", "activate application launcher", nil
	}
	return "", "", ErrNone
}

func (p *Plasma) readKey(name string) (string, error) {
	component, action, err := p.action(name)
	if l, ok := p.late(component, action); ok {
		return l.key, nil
	}
	if errors.Is(err, ErrNone) && widgets[name] != "" {
		out, err := p.script(strip+`if (strip) for (const w of strip.widgets()) if (w.type === value) print("key:" + w.globalShortcut);`, widgets[name])
		if err != nil {
			return "", err
		}
		keys, ok := strings.CutPrefix(out, "key:")
		if !ok {
			return "", ErrNone
		}
		return normal(keys), nil
	}
	if err != nil {
		return "", err
	}
	var now []sequence
	err = p.call(accel, accelPath, "org.kde.KGlobalAccel.shortcutKeys", []string{component, action, "", ""}).Store(&now)
	return text(now), err
}

func normal(keys string) string {
	if k, err := schema.ParseKey(keys); err == nil {
		return k.String()
	}
	return keys
}

func (p *Plasma) writeKey(name, value string) error {
	keys, err := keysOf(value)
	if err != nil {
		return err
	}
	component, action, err := p.action(name)
	if errors.Is(err, ErrNone) && widgets[name] != "" {
		return p.done(strip+`if (strip) for (const w of strip.widgets()) if (w.type === value[0]) { w.globalShortcut = ""; w.globalShortcut = value[1]; print("done"); }`, []string{widgets[name], value})
	}
	if err != nil {
		return err
	}
	id := []string{component, action, component, action}
	l, late := p.late(component, action)
	if late {
		id = []string{component, action, l.of, l.name}
	}
	if action == "_launch" || late {
		// An application gets its place in the service when somebody asks for it; the names come from its desktop file.
		if err := p.call(accel, accelPath, "org.kde.KGlobalAccel.doRegister", id).Err; err != nil {
			return err
		}
	}
	if err := p.call(accel, accelPath, "org.kde.KGlobalAccel.setForeignShortcutKeys", id, keys).Err; err != nil {
		return err
	}
	now, err := p.readKey(name)
	if err == nil && now != value {
		return fmt.Errorf("the key of %s is %q and not %q", name, now, value)
	}
	return err
}

// later is an action that Plasma registers only when somebody uses it for the first time. It would take its key then.
type later struct{ component, action, of, name, key string }

var laters = []later{
	{"plasmashell", "next activity", "Plasma", "Walk through activities", "Meta+A"},
	{"plasmashell", "previous activity", "Plasma", "Walk through activities (Reverse)", "Meta+Shift+A"},
}

// late finds one of them, as long as Plasma has not registered it.
func (p *Plasma) late(component, action string) (later, bool) {
	at := slices.IndexFunc(laters, func(l later) bool { return l.component == component && l.action == action })
	if at < 0 {
		return later{}, false
	}
	var known [][]string
	if p.call(accel, accelPath, "org.kde.KGlobalAccel.allActionsForComponent", []string{component, "", "", ""}).Store(&known) != nil {
		return later{}, false
	}
	return laters[at], !slices.ContainsFunc(known, func(a []string) bool { return len(a) > 1 && a[1] == action })
}

// Usual returns the key that the maker of an action gave it.
func (p *Plasma) Usual(s plan.Slot) (string, error) {
	if !p.Here() {
		return "", ErrAway
	}
	component, action, err := p.action(s.Key)
	if err != nil {
		return "", err
	}
	if l, ok := p.late(component, action); ok {
		return l.key, nil
	}
	var usual []sequence
	err = p.call(accel, accelPath, "org.kde.KGlobalAccel.defaultShortcutKeys", []string{component, action, "", ""}).Store(&usual)
	return usualOf(component, action, text(usual)), err
}

// usualOf fills in the key from the maker where Plasma gives an action its key without calling it the usual one.
func usualOf(component, action, told string) string {
	for _, l := range laters {
		if told == "" && l.component == component && l.action == action {
			return l.key
		}
	}
	return told
}

// info is KGlobalShortcutInfo.
type info struct {
	Action, ActionName, Component, ComponentName, Context, ContextName string
	Keys, Defaults                                                     []int32
}

// Owners asks who listens to a key.
func (p *Plasma) Owners(key string, except plan.Slot) (map[plan.Slot]string, error) {
	if !p.Here() {
		return nil, ErrAway
	}
	k, err := schema.ParseKey(key)
	if err != nil {
		return nil, err
	}
	var found []info
	err = p.call(accel, accelPath, "org.kde.KGlobalAccel.globalShortcutsByKey", sequence{[]int32{k.Qt(), 0, 0, 0}}, struct{ Type int32 }{0}).Store(&found)
	var none dbus.Error
	if err != nil && !(errors.As(err, &none) && none.Name == "org.kde.kglobalaccel.NoSuchComponent") {
		return nil, err
	}
	out := map[plan.Slot]string{}
	for _, f := range found {
		slot := plan.Slot{File: plan.Key, Key: p.known(f, k.String())}
		if slot == except {
			continue
		}
		name := f.ActionName
		if f.Action == "_launch" || name == "" {
			name = f.ComponentName
		}
		out[slot] = name
	}
	for _, l := range laters {
		slot := plan.Slot{File: plan.Key, Key: "action:" + l.component + "/" + l.action}
		if _, late := p.late(l.component, l.action); late && l.key == k.String() && slot != except {
			out[slot] = l.name
		}
	}
	return out, nil
}

// known finds the name under which a design has an action, if it can have it.
func (p *Plasma) known(f info, key string) string {
	switch {
	case f.Component == "Alacritty.desktop" && f.Action == "_launch":
		return "terminal"
	case f.Action == "_launch":
		return "app:" + f.Component
	}
	for name := range schema.Keys {
		component, action, err := p.action(name)
		if err == nil && component == f.Component && action == f.Action {
			return name
		}
		// The action of a widget has a number for a name, so its key tells which one it is.
		if errors.Is(err, ErrNone) && strings.HasPrefix(f.Action, "activate widget ") {
			if now, err := p.readKey(name); err == nil && now == key {
				return name
			}
		}
	}
	return "action:" + f.Component + "/" + f.Action
}

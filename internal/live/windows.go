package live

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// The window manager keeps windows where they are when the strip comes to their side, and it would cover their title
// lines or their sides. Those that hang over the edge of the screen were put there by the person and stay.
const makeRoom = `for (const w of workspace.windowList()) {
    if (!w.normalWindow || w.fullScreen || w.tile || !w.moveable || !w.output) continue;
    const s = w.output.geometry, a = workspace.clientArea(KWin.MaximizeArea, w), g = w.frameGeometry;
    const top = g.y >= s.y && g.y < a.y, bottom = g.y + g.height <= s.y + s.height && g.y + g.height > a.y + a.height;
    const left = g.x >= s.x && g.x < a.x, right = g.x + g.width <= s.x + s.width && g.x + g.width > a.x + a.width;
    if (!top && !bottom && !left && !right) continue;
    const height = w.resizeable && (top || bottom) ? Math.min(g.height, a.height) : g.height;
    const width = w.resizeable && (left || right) ? Math.min(g.width, a.width) : g.width;
    w.frameGeometry = {x: left ? a.x : right ? Math.max(a.x, a.x + a.width - width) : g.x,
        y: top ? a.y : bottom ? Math.max(a.y, a.y + a.height - height) : g.y, width: width, height: height};
}`

// room moves windows out from under the strip. The strip needs a moment for its new place, on slow computers a longer one.
func (p *Plasma) room() error {
	for _, wait := range []time.Duration{250 * time.Millisecond, 500 * time.Millisecond} {
		time.Sleep(wait)
		if err := p.windows(makeRoom); err != nil {
			return err
		}
	}
	return nil
}

// windows runs a script in the window manager once.
func (p *Plasma) windows(script string) error {
	f, err := os.CreateTemp(os.Getenv("XDG_RUNTIME_DIR"), "hale-design-*.js")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(script)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	name := filepath.Base(f.Name())
	var number int32
	if err := p.call("org.kde.KWin", "/Scripting", "org.kde.kwin.Scripting.loadScript", f.Name(), name).Store(&number); err != nil {
		return err
	}
	err = p.call("org.kde.KWin", fmt.Sprintf("/Scripting/Script%d", number), "org.kde.kwin.Script.run").Err
	return errors.Join(err, p.call("org.kde.KWin", "/Scripting", "org.kde.kwin.Scripting.unloadScript", name).Err)
}

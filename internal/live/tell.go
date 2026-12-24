package live

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/Hale-Linux/design/internal/plan"
	"github.com/godbus/dbus/v5"
)

// Changed sends the signals that KDE's own settings send, so that nobody has to log in again.
func (p *Plasma) Changed(slots []plan.Slot) error {
	if !p.Here() {
		return ErrAway
	}
	var errs []error
	send := func(path, signal string, args ...any) {
		errs = append(errs, p.bus.Emit(dbus.ObjectPath(path), signal, args...))
	}
	files := map[string]map[string][][]byte{}
	has := func(file string, keys ...string) bool {
		return slices.ContainsFunc(slots, func(s plan.Slot) bool { return s.File == file && (len(keys) == 0 || slices.Contains(keys, s.Key)) })
	}
	for _, s := range slots {
		if s.Live() {
			continue
		}
		if files[s.File] == nil {
			files[s.File] = map[string][][]byte{}
		}
		group := strings.ReplaceAll(s.Group, "][", "\x1d") // how KDE joins a group and the one below it
		files[s.File][group] = append(files[s.File][group], []byte(s.Key))
	}
	for file, groups := range files {
		send("/"+file, "org.kde.kconfig.notify.ConfigChanged", groups)
	}
	if has("kdeglobals", "AutomaticLookAndFeel", "LookAndFeelPackage") {
		p.settle()
	}
	const settings = "org.kde.KGlobalSettings.notifyChange"
	if has("kdeglobals", "font", "fixed", "activeFont") {
		send("/KDEPlatformTheme", "org.kde.KDEPlatformTheme.refreshFonts")
		send("/KGlobalSettings", settings, int32(1), int32(0))
	}
	if has("kdeglobals", "AnimationDurationFactor") {
		send("/KGlobalSettings", settings, int32(3), int32(0))
	}
	if has("kcminputrc") {
		send("/KGlobalSettings", settings, int32(5), int32(0))
	}
	if has("breezerc") {
		send("/BreezeStyle", "org.kde.Breeze.Style.reparseConfiguration")
		send("/BreezeDecoration", "org.kde.Breeze.Style.reparseConfiguration")
	}
	if has("kwinrc") || has("breezerc") || has("kdeglobals", "AnimationDurationFactor", "activeFont") {
		errs = append(errs, p.call("org.kde.KWin", "/KWin", "org.kde.KWin.reconfigure").Err)
		if has("kwinrc", "Inactive", "translucencyEnabled") {
			// It answers with an error when the effect has just been switched off, which is as it should be.
			_ = p.call("org.kde.KWin", "/Effects", "org.kde.kwin.Effects.reconfigureEffect", "translucency").Err
		}
	}
	if has("kwinrc", "hale-gapsEnabled") {
		errs = append(errs, p.closeGaps())
	}
	return errors.Join(errs...)
}

// closeGaps takes the distance away from windows that stand side by side when the script that made it was switched off:
// a script that ends cannot clean up behind itself.
func (p *Plasma) closeGaps() error {
	var on bool
	if err := p.call("org.kde.KWin", "/Scripting", "org.kde.kwin.Scripting.isScriptLoaded", "hale-gaps").Store(&on); err != nil || on {
		return err
	}
	const script = `for (const w of workspace.windowList()) {
    let t = w.tile;
    while (t && t.parent) t = t.parent;
    if (t && t !== workspace.tilingForScreen(w.output).rootTile) t.padding = 0;
}`
	return p.windows(script)
}

// settle waits until the program that changes day and night by the clock has followed. It takes one message after the
// other, so the answer to a question comes after everything that it was told before. Nobody there is fine as well.
func (p *Plasma) settle() {
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	_ = p.bus.Object("org.kde.kded6", "/kded").CallWithContext(ctx, "org.kde.kded6.loadedModules", dbus.FlagNoAutoStart).Err
}

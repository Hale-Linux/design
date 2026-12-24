package live

import (
	"context"
	"time"

	"github.com/godbus/dbus/v5"
)

// KeepGrants tells haled which widgets are still there; it ends the grants of all others.
func KeepGrants(names []string) error {
	bus, err := dbus.ConnectSystemBus()
	if err != nil {
		return err
	}
	defer bus.Close()
	ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	const haled = "org.halelinux.System1"
	return bus.Object(haled, "/org/halelinux/System1").CallWithContext(ctx, haled+".KeepWidgetGrants", dbus.FlagNoAutoStart, names).Err
}

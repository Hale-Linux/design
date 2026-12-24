package live

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

func TestRenewedFileHasAnotherTime(t *testing.T) {
	file := filepath.Join(t.TempDir(), "kdeglobals")
	if err := renew(file, time.Now()); err != nil {
		t.Fatalf("no file is no fault: %v", err)
	}
	if err := os.WriteFile(file, []byte("[Icons]\nTheme=Hale\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, _ := os.Stat(file)
	was := before.ModTime()
	for name, now := range map[string]time.Time{"the same moment": was, "a clock that went back": was.Add(-time.Hour), "later": was.Add(time.Second)} {
		if err := os.Chtimes(file, was, was); err != nil {
			t.Fatal(err)
		}
		if err := renew(file, now); err != nil {
			t.Fatal(err)
		}
		after, _ := os.Stat(file)
		if after.ModTime().UnixMilli() <= was.UnixMilli() {
			t.Errorf("%s: %v is not after %v", name, after.ModTime(), was)
		}
	}
	if text, _ := os.ReadFile(file); string(text) != "[Icons]\nTheme=Hale\n" {
		t.Errorf("the content changed: %q", text)
	}
}

// The loader of icons is always one message behind, see icons.
func TestIconsAreToldTwiceAfterTheFiles(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "kdedefaults/kdeglobals")
	if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o700), os.WriteFile(file, nil, 0o600)); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(time.Hour).Truncate(time.Millisecond)
	var told []string
	err := icons(dir, now, func(_ dbus.ObjectPath, name string, _ ...any) error {
		if info, err := os.Stat(file); err != nil || !info.ModTime().Equal(now) {
			t.Errorf("%s went out before the file was ready", name)
		}
		told = append(told, name)
		return nil
	})
	const icon = "org.kde.KIconLoader.iconChanged"
	if err != nil || len(told) < 2 || told[0] != icon || told[1] != icon {
		t.Errorf("%v %v", told, err)
	}
}

func TestLateActionsAreInTheListOfPlasma(t *testing.T) {
	raw, err := os.ReadFile("../../tests/testdata/plasma-keys.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range laters {
		if !strings.Contains(string(raw), l.component+"\t"+l.action+"\t"+l.key+"\n") {
			t.Errorf("%s has no %s there", l.action, l.key)
		}
	}
}

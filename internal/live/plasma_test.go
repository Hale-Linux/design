package live

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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

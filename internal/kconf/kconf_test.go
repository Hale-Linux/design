package kconf

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const example = "# mine\n[General]\nfont=Inter,10\nName[tr]=Ad\n\n[KDE]\nlocked[$i]=1\nSingleClick=false\n\n[Libinput][Defaults]\nx=1\n"

func text(s string) *string { return &s }

func TestChangesNothingElse(t *testing.T) {
	f := Parse([]byte(example))
	f.Put("General", "font", text("Fira,11"))
	f.Put("General", "Name", text("n"))
	f.Put("New", "a", text("b"))
	f.Put("Libinput][Defaults", "y", text("2"))
	want := "# mine\n[General]\nfont=Fira,11\nName[tr]=Ad\nName=n\n\n[KDE]\nlocked[$i]=1\nSingleClick=false\n\n[Libinput][Defaults]\nx=1\ny=2\n\n[New]\na=b\n"
	if got := string(f.Bytes()); got != want {
		t.Errorf("got\n%s", got)
	}
	f.Put("General", "font", text("Inter,10"))
	f.Put("General", "Name", nil)
	f.Put("New", "a", nil)
	f.Put("Libinput][Defaults", "y", nil)
	if got := string(f.Bytes()); got != example {
		t.Errorf("there and back:\n%s", got)
	}
}

// The first start of Hale appends a group that may be there already.
func TestAGroupThatComesTwice(t *testing.T) {
	const twice = "[KDE]\nSingleClick=true\nLook=a\n\n[X]\ny=1\n\n[KDE]\nLook=b\n"
	f := Parse([]byte(twice))
	if v := f.Get("KDE", "Look"); v == nil || *v != "b" {
		t.Error("the later one counts")
	}
	f.Put("KDE", "Look", text("c"))
	f.Put("KDE", "New", text("1"))
	if v := f.Get("KDE", "Look"); v == nil || *v != "c" {
		t.Error("the new value does not count")
	}
	f.Put("KDE", "New", nil)
	f.Put("KDE", "Look", text("b"))
	if got := string(f.Bytes()); got != twice {
		t.Errorf("%s", got)
	}
	f.Put("KDE", "Look", nil)
	if got := string(f.Bytes()); got != "[KDE]\nSingleClick=true\n\n[X]\ny=1\n" {
		t.Errorf("%q", got)
	}
}

func TestGet(t *testing.T) {
	f := Parse([]byte(example + "x=3\n[KDE]\n"))
	if v := f.Get("Libinput][Defaults", "x"); v == nil || *v != "3" {
		t.Error("the last one counts")
	}
	if f.Get("General", "Name") != nil {
		t.Error("a translation is not the value")
	}
	if !f.Fixed("KDE", "locked") || f.Fixed("KDE", "SingleClick") {
		t.Error("locked values")
	}
	if !Parse([]byte("[KDE][$i]\na=1\n")).Fixed("KDE", "b") {
		t.Error("a locked group")
	}
	empty := Parse(nil)
	empty.Put("A", "b", text("c"))
	empty.Put("A", "b", nil)
	if len(empty.Bytes()) != 0 {
		t.Errorf("%q", empty.Bytes())
	}
}

// KDE itself reads what was written.
func TestKDEReadsIt(t *testing.T) {
	kread, err := exec.LookPath("kreadconfig6")
	if err != nil {
		t.Skip("kreadconfig6 is not here")
	}
	path := filepath.Join(t.TempDir(), "x")
	f := Parse([]byte(example))
	f.Put("Libinput][Defaults][Touchpad", "Speed", text("0.5"))
	if err := os.WriteFile(path, f.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(kread, "--file", path, "--group", "Libinput", "--group", "Defaults", "--group", "Touchpad", "--key", "Speed").Output()
	if err != nil || string(out) != "0.5\n" {
		t.Errorf("%q %v", out, err)
	}
}

func TestLockOfADeadProgramIsNoObstacle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kdeglobals")
	c := exec.Command("true")
	if err := c.Run(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".lock", []byte("999999999\nkded6\nhale\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	unlock, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
	if _, err := os.Stat(path + ".lock"); !os.IsNotExist(err) {
		t.Error("the lock stayed")
	}
}

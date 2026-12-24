package picture

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// screen is a dark desktop with a bar at the top, a light text and a few pixels of blue.
func screen() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 800, 450))
	fill := func(r image.Rectangle, c color.RGBA) { draw.Draw(img, r, image.NewUniform(c), image.Point{}, draw.Src) }
	fill(img.Bounds(), color.RGBA{0x1a, 0x1b, 0x26, 255})
	fill(image.Rect(0, 0, 800, 30), color.RGBA{0x41, 0x48, 0x68, 255})
	fill(image.Rect(300, 200, 340, 212), color.RGBA{0x7a, 0xa2, 0xf7, 255})
	return img
}

func save(t *testing.T, path string, img image.Image) {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPaletteOfAScreen(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "a.png")
	save(t, path, screen())
	f, _, err := Open(path, home)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p, err := Read(f)
	if err != nil {
		t.Fatal(err)
	}
	if p.Mood != "night" || p.Colors[0].Color != "#1A1B26" || p.Colors[0].Share < 0.9 || p.Colors[1].Place != "top" {
		t.Errorf("%+v", p)
	}
	if len(p.Edge) != 3 || p.Edge[1] != "#1A1B26" || p.Edge[2] != "#1A1B26" {
		t.Errorf("edge %v", p.Edge)
	}
	if len(p.Accents) == 0 || p.Accents[0].Color != "#7AA2F7" || p.Accents[0].Place != "centre" {
		t.Errorf("accents %+v", p.Accents)
	}
}

// bomb is a small file that says it has 60000 × 60000 pixels.
func bomb() []byte {
	head := []byte("IHDR\x00\x00\xea\x60\x00\x00\xea\x60\x08\x02\x00\x00\x00")
	b := append([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0d"), head...)
	return binary.BigEndian.AppendUint32(b, crc32.ChecksumIEEE(head))
}

func TestWhatIsRefused(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(filepath.Join(home, "dir"), 0o700); err != nil {
		t.Fatal(err)
	}
	in := func(n string) string { return filepath.Join(home, n) }
	save(t, filepath.Join(root, "outside.png"), screen())
	save(t, in("fine.png"), screen())
	for name, data := range map[string][]byte{"text.png": []byte("hello"), "bomb.png": bomb(), "empty.png": nil} {
		if err := os.WriteFile(in(name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "outside.png"), in("link.png")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(in("pipe.png"), 0o600); err != nil {
		t.Fatal(err)
	}
	big, err := os.Create(in("big.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := big.Truncate(MaxBytes + 1); err != nil {
		t.Fatal(err)
	}
	big.Close()
	for path, want := range map[string]string{
		in("fine.png"): "", "fine.png": "whole path", in("no.png"): "no such file", in("../outside.png"): "home folder",
		in("link.png"): "home folder", "/etc/passwd": "home folder", in("dir"): "not a file", in("pipe.png"): "not a file",
		in("text.png"): "PNG, JPEG", in("empty.png"): "PNG, JPEG", in("bomb.png"): "too large", in("big.png"): "at most 64",
	} {
		f, _, err := Open(path, home)
		if f != nil {
			f.Close()
		}
		if (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", path, err, want)
		}
	}
}

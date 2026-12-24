// Package widget reads the files of a widget, checks them and keeps them under a name made from their content.
package widget

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"unicode/utf8"
)

// Limits of the files of one widget.
const (
	MaxFiles = 16
	MaxText  = 256 << 10
	MaxAll   = 1 << 20
	MaxInput = 3 << 19 // as JSON, where a picture is a third larger
	MaxSide  = 2048    // of a picture
)

const (
	page  = "main.qml"
	about = "widget.json"
)

var (
	fileName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	kinds    = []string{".qml", ".js", ".svg", ".png"}
	tooLarge = errors.New("the files of a widget are at most 1 MB together")
)

// Files are the files of a widget.
type Files map[string][]byte

// Input is what `widget put` reads.
type Input struct {
	Files Files
	Keep  []string        // files that stay as they are
	Place json.RawMessage // the schema knows about it
}

// Read takes the input apart. The files are not checked yet: some of them may have to come from the present version.
func Read(r io.Reader) (Input, error) {
	out := Input{Files: Files{}}
	raw, err := io.ReadAll(io.LimitReader(r, MaxInput+1))
	if err != nil {
		return out, err
	}
	if len(raw) > MaxInput {
		return out, tooLarge
	}
	var in struct {
		Files map[string]json.RawMessage `json:"files"`
		Place json.RawMessage            `json:"place"`
	}
	if err := strict(raw, &in); err != nil {
		return out, fmt.Errorf(`it has to be {"files": {"main.qml": "…", "widget.json": "…"}, "place": {…}}: %w`, err)
	}
	out.Place = in.Place
	for _, name := range slices.Sorted(maps.Keys(in.Files)) {
		v := in.Files[name]
		var text *string
		if json.Unmarshal(v, &text) == nil && text != nil {
			out.Files[name] = []byte(*text)
			continue
		}
		var coded struct {
			Base64 *string `json:"base64"`
			Keep   bool    `json:"keep"`
		}
		if strict(v, &coded) != nil || coded.Keep == (coded.Base64 != nil) {
			return out, fmt.Errorf(`%s has to be a text, {"base64": "…"}, or {"keep": true} for the one that is there`, short(name))
		}
		if coded.Keep {
			out.Keep = append(out.Keep, name)
			continue
		}
		if out.Files[name], err = base64.StdEncoding.DecodeString(*coded.Base64); err != nil {
			return out, fmt.Errorf("%s is not base64", short(name))
		}
	}
	return out, nil
}

func strict(raw []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		return err
	}
	if d.More() {
		return errors.New("there is something after the end")
	}
	return nil
}

// Folder reads a widget from a folder. Links and further folders do not belong into one.
func Folder(dir string) (Files, error) {
	list, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.New("there is no such folder, or it cannot be read")
	}
	if len(list) > MaxFiles {
		return nil, fmt.Errorf("a widget has at most %d files", MaxFiles)
	}
	out, size := Files{}, 0
	for _, e := range list {
		data, err := plain(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		if size += len(data); size > MaxAll {
			return nil, tooLarge
		}
		out[e.Name()] = data
	}
	return out, nil
}

// plain reads a file without following a link and without waiting for a pipe.
func plain(path string) ([]byte, error) {
	wrong := fmt.Errorf("%s is no plain file that can be read; a widget has no folders and no links", short(filepath.Base(path)))
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, wrong
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() {
		return nil, wrong
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxAll+1))
	if err != nil {
		return nil, wrong
	}
	return data, nil
}

// Picture tells that a file is not a text.
func Picture(name string) bool { return filepath.Ext(name) == ".png" }

// Check says what is wrong with the files, and reads widget.json.
func (f Files) Check() (About, error) {
	var a About
	if len(f) > MaxFiles {
		return a, fmt.Errorf("a widget has at most %d files", MaxFiles)
	}
	for _, name := range []string{page, about} {
		if _, ok := f[name]; !ok {
			return a, errors.New("the file " + name + " is missing")
		}
	}
	text, all := 0, 0
	for _, name := range slices.Sorted(maps.Keys(f)) {
		data := f[name]
		if !fileName.MatchString(name) || strings.Contains(name, "..") {
			return a, fmt.Errorf("%s is no name for a file: letters, digits, . - and _, at most 64, and no folders", short(name))
		}
		if name != about && !slices.Contains(kinds, filepath.Ext(name)) {
			return a, fmt.Errorf("%s: a widget has only .qml, .js, .svg and .png files beside widget.json", name)
		}
		all += len(data)
		if Picture(name) {
			c, err := png.DecodeConfig(bytes.NewReader(data))
			if err != nil {
				return a, fmt.Errorf("%s is not a PNG picture that can be read", name)
			}
			if c.Width > MaxSide || c.Height > MaxSide {
				return a, fmt.Errorf("%s has more than %d pixels on a side", name, MaxSide)
			}
			continue
		}
		text += len(data)
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return a, fmt.Errorf("%s is not a text in UTF-8", name)
		}
	}
	if text > MaxText {
		return a, errors.New("the texts of a widget are at most 256 KB together")
	}
	if all > MaxAll {
		return a, tooLarge
	}
	return Words(f[about])
}

// Mark is the name of this very content.
func (f Files) Mark() string {
	h := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(f)) {
		fmt.Fprintf(h, "%d %s %d\n", len(name), name, len(f[name]))
		h.Write(f[name])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Keep writes the files into a folder below dir, named after their content. It is there as a whole or not at all.
func (f Files) Keep(dir string) error {
	to := filepath.Join(dir, f.Mark())
	if _, err := Open(to); err == nil {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(dir, ".new-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for name, data := range f {
		file, err := os.OpenFile(filepath.Join(tmp, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o444)
		if err != nil {
			return err
		}
		_, err = file.Write(data)
		if err = errors.Join(err, file.Sync(), file.Close()); err != nil {
			return err
		}
	}
	if err := os.Chmod(tmp, 0o755); err != nil { // the program that shows them runs apart from everything else
		return err
	}
	if err := os.RemoveAll(to); err != nil { // one that somebody has damaged
		return err
	}
	return os.Rename(tmp, to)
}

// Open reads files that were kept. Their name has to fit what is in them.
func Open(dir string) (Files, error) {
	if st, err := os.Lstat(dir); err != nil || !st.IsDir() {
		return nil, fs.ErrNotExist
	}
	f, err := Folder(dir)
	if err == nil && f.Mark() != filepath.Base(dir) {
		err = fs.ErrInvalid
	}
	return f, err
}

func short(s string) string {
	if r := []rune(s); len(r) > 64 {
		s = string(r[:64]) + "…"
	}
	return fmt.Sprintf("%q", s)
}

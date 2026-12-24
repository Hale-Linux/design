// Package kconf changes single values in the settings files of KDE and leaves every other byte as it is.
package kconf

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// File is one settings file in memory.
type File struct{ lines []string }

// Parse never fails: a line that is not understood is kept.
func Parse(b []byte) *File {
	s := strings.TrimSuffix(string(b), "\n")
	if s == "" {
		return &File{}
	}
	return &File{strings.Split(s, "\n")}
}

// Bytes writes the file.
func (f *File) Bytes() []byte {
	if len(f.lines) == 0 {
		return nil
	}
	return []byte(strings.Join(f.lines, "\n") + "\n")
}

// part is a stretch of lines below one header. A group can come more than once in a file; what comes later counts.
type part struct{ from, to int }

// parts finds a group. The name of a group below another one is "Libinput][Defaults".
func (f *File) parts(name string) (out []part) {
	in := false
	for i, l := range f.lines {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "[") {
			continue
		}
		if in {
			out[len(out)-1].to = i
		}
		if in = strings.TrimSuffix(l, "[$i]") == "["+name+"]"; in {
			out = append(out, part{i + 1, len(f.lines)})
		}
	}
	return out
}

func (f *File) find(group, key string) (at int, value, options string) {
	at = -1
	for _, p := range f.parts(group) {
		for i := p.from; i < p.to; i++ {
			k, v, ok := strings.Cut(f.lines[i], "=")
			k, opt, _ := strings.Cut(strings.TrimSpace(k), "[")
			if !ok || strings.HasPrefix(k, "#") || k != key || opt != "" && !strings.HasPrefix(opt, "$") {
				continue // a translation, key[tr], is another entry
			}
			at, value, options = i, strings.TrimSpace(v), opt
		}
	}
	return at, value, options
}

// Get returns a value, and nil when there is none.
func (f *File) Get(group, key string) *string {
	at, v, opt := f.find(group, key)
	if at < 0 || strings.Contains(opt, "$d") {
		return nil
	}
	return &v
}

// Fixed tells whether the owner of the computer has locked a value.
func (f *File) Fixed(group, key string) bool {
	if _, _, opt := f.find(group, key); strings.Contains(opt, "i]") && strings.HasPrefix(opt, "$") {
		return true
	}
	for _, l := range f.lines {
		l = strings.TrimSpace(l)
		if l == "[$i]" || l == "["+group+"][$i]" {
			return true
		}
	}
	return false
}

// Put sets a value, or takes the entry away with nil. A group that becomes empty goes as well.
func (f *File) Put(group, key string, value *string) {
	at, _, _ := f.find(group, key)
	if value == nil {
		if at < 0 {
			return
		}
		for ; at >= 0; at, _, _ = f.find(group, key) { // in case it stands there twice
			f.lines = append(f.lines[:at], f.lines[at+1:]...)
		}
		f.tidy(group)
		return
	}
	line := key + "=" + *value
	if at >= 0 {
		f.lines[at] = line
		return
	}
	all := f.parts(group)
	if len(all) == 0 {
		if len(f.lines) > 0 && strings.TrimSpace(f.lines[len(f.lines)-1]) != "" {
			f.lines = append(f.lines, "")
		}
		f.lines = append(f.lines, "["+group+"]", line)
		return
	}
	from, to := all[len(all)-1].from, all[len(all)-1].to
	for to > from && strings.TrimSpace(f.lines[to-1]) == "" {
		to--
	}
	f.lines = append(f.lines[:to], append([]string{line}, f.lines[to:]...)...)
}

func (f *File) tidy(group string) {
	for _, p := range slices.Backward(f.parts(group)) {
		if slices.ContainsFunc(f.lines[p.from:p.to], func(l string) bool { return strings.TrimSpace(l) != "" }) {
			continue
		}
		from := p.from - 1
		if p.to == len(f.lines) { // it was the last one: the empty line before it goes too
			for from > 0 && strings.TrimSpace(f.lines[from-1]) == "" {
				from--
			}
		}
		f.lines = append(f.lines[:from], f.lines[p.to:]...)
	}
}

// Lock keeps programs of KDE from writing the file at the same time. They use the lock files of Qt: the number of the
// process, its name and the name of the computer, on a line each. It waits two seconds and then goes on, as KDE does.
func Lock(path string) (unlock func(), err error) {
	name := path + ".lock"
	host, _ := os.Hostname()
	for range 40 {
		f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_, err = fmt.Fprintf(f, "%d\nhale-design\n%s\n", os.Getpid(), host)
			return func() { os.Remove(name) }, errors.Join(err, f.Close())
		}
		if !os.IsExist(err) {
			return nil, err
		}
		if raw, err := os.ReadFile(name); err == nil {
			pid, _ := strconv.Atoi(strings.TrimSpace(strings.SplitN(string(raw), "\n", 2)[0]))
			if pid > 0 && errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
				os.Remove(name) // whoever locked it is gone
				continue
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	return func() {}, nil
}

// Real follows links, so that a settings file that lives elsewhere (people link them) stays a link.
func Real(path string) string {
	if r, err := filepath.EvalSymlinks(path); err == nil {
		return r
	}
	if to, err := os.Readlink(path); err == nil { // it points to a file that does not exist yet
		if !filepath.IsAbs(to) {
			to = filepath.Join(filepath.Dir(path), to)
		}
		return to
	}
	return path
}

package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Hale-Linux/design/internal/schema"
)

// Kept is how many changes can be taken back.
const Kept = 100

// entry is one change, with what was there before.
type entry struct {
	ID      string             `json:"id"`
	Time    time.Time          `json:"time"`
	Kind    string             `json:"kind"`
	Text    Note               `json:"text"`
	Changed []string           `json:"changed"`
	Before  map[string]any     `json:"before,omitempty"`
	After   map[string]any     `json:"after,omitempty"`
	Slots   map[string]*string `json:"slots,omitempty"`
}

func (a *App) entries() []entry {
	names, _ := filepath.Glob(a.dir("history") + "/*.json")
	slices.Sort(names)
	var out []entry
	for _, n := range slices.Backward(names) { // the newest first
		var e entry
		if raw, err := os.ReadFile(n); err == nil && json.Unmarshal(raw, &e) == nil && e.ID+".json" == filepath.Base(n) {
			out = append(out, e)
		}
	}
	return out
}

func flat(tree map[string]any) (schema.Flat, error) {
	raw, err := json.Marshal(tree)
	if err != nil || tree == nil {
		return schema.Flat{}, err
	}
	return schema.Read(strings.NewReader(string(raw)))
}

// History lists the changes, the newest first.
func (a *App) History() any {
	out := []entry{}
	for _, e := range a.entries() {
		e.Before, e.After, e.Slots = nil, nil, nil
		out = append(out, e)
	}
	return map[string]any{"ok": true, "history": out}
}

// clean forgets the oldest changes, and pictures and widgets that no design knows any more.
func (a *App) clean() {
	all := a.entries()
	for i, e := range all {
		if i >= Kept {
			os.Remove(a.entryFile(e.ID))
		}
	}
	kept := map[string][]os.DirEntry{}
	for _, dir := range []string{a.World.Pictures(), a.World.Widgets()} {
		if found, _ := os.ReadDir(dir); len(found) > 0 {
			kept[dir] = found
		}
	}
	if len(kept) == 0 {
		return
	}
	var known strings.Builder
	files := []string{a.designFile(), a.wholeFile()}
	for _, dir := range []string{a.dir("history"), a.savedDir()} {
		more, _ := filepath.Glob(dir + "/*.json")
		files = append(files, more...)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return // better keep one too many
		}
		known.Write(raw)
	}
	for dir, found := range kept {
		for _, p := range found {
			if !strings.Contains(known.String(), p.Name()) {
				os.RemoveAll(filepath.Join(dir, p.Name()))
			}
		}
	}
}

var groups = []struct{ prefix, tr, en string }{
	{"look", "gece ve gündüz", "night and day"}, {"colors", "renkler", "colours"}, {"fonts", "yazılar", "text"},
	{"wallpaper", "duvar kağıdı", "wallpaper"}, {"strip", "masaüstündeki çizgi", "the strip"}, {"panel", "yan panel", "the side panel"},
	{"field", "arama alanı", "the field"}, {"stream", "akış", "the stream"}, {"widgets", "masaüstündeki parçalar", "the widgets"}, {"windows", "pencereler", "windows"},
	{"terminal", "komut penceresi", "the window for commands"}, {"icons", "simgeler", "icons"}, {"cursor", "imleç", "the pointer"},
	{"motion", "hareketler", "motion"}, {"keys", "kısayollar", "shortcuts"}, {"name", "adı", "its name"},
}

// sentence says for the stream and for Hale Merkezi what a change did.
func sentence(w want, changed []string) Note {
	switch {
	case w.said != nil:
		return *w.said
	case w.kind == "reset" && len(w.design) == 0:
		return Note{TR: "Görünüm varsayılana döndü.", EN: "The look went back to the default."}
	case w.kind == "load":
		return Note{TR: fmt.Sprintf("“%s” görünümü seçildi.", w.name.TR), EN: fmt.Sprintf("The look “%s” was chosen.", w.name.EN)}
	}
	var tr, en []string
	for _, g := range groups {
		if slices.ContainsFunc(changed, func(p string) bool { return p == g.prefix || strings.HasPrefix(p, g.prefix+".") }) {
			tr, en = append(tr, g.tr), append(en, g.en)
		}
	}
	parts := Note{TR: strings.Join(tr, ", "), EN: strings.Join(en, ", ")}
	switch w.kind {
	case "undo":
		return Note{TR: "Görünümdeki değişiklik geri alındı: " + parts.TR + ".", EN: "A change of the look was taken back: " + parts.EN + "."}
	case "reset":
		return Note{TR: "Varsayılana döndü: " + parts.TR + ".", EN: "Back to the default: " + parts.EN + "."}
	}
	return Note{TR: "Görünüm değişti: " + parts.TR + ".", EN: "The look changed: " + parts.EN + "."}
}

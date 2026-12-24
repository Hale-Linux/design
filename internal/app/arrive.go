package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/Hale-Linux/design/internal/schema"
	"github.com/Hale-Linux/design/internal/widget"
)

// arrive gets the widgets of a design ready that is being loaded. Those of a ready design lie beside it and are marked,
// because they go again with it; when the person has one of the same name, the new one gets another. A design that the
// person has saved names versions that were kept.
func (a *App) arrive(before, part schema.Flat, design, shipped string) (files []widget.Files, notes []Note) {
	for _, name := range part.Widgets() {
		at := "widgets." + name
		if shipped == "" {
			if _, err := os.Stat(filepath.Join(a.World.Widgets(), part.Text(at+".source", "-"), "main.qml")); err != nil {
				drop(part, at)
				notes = append(notes, gone(name))
			}
			continue
		}
		f, err := widget.Folder(filepath.Join(shipped, name))
		if err == nil {
			_, err = f.Check()
		}
		if err != nil { // an older or newer Hale may ship something else; that is no reason to refuse the design
			drop(part, at)
			notes = append(notes, gone(name))
			continue
		}
		files = append(files, f)
		part[at+".source"], part[at+".design"] = f.Mark(), design
		to := name
		for i := 2; taken(before, to) || to != name && part["widgets."+to+".source"] != nil; i++ {
			to = fmt.Sprintf("%.28s-%d", name, i)
		}
		if to != name {
			for _, p := range part.Below(at) {
				part["widgets."+to+p[len(at):]] = part[p]
				delete(part, p)
			}
		}
	}
	return files, notes
}

func taken(d schema.Flat, name string) bool {
	return d["widgets."+name+".source"] != nil && d["widgets."+name+".design"] == nil
}

func drop(d schema.Flat, at string) {
	for _, p := range d.Below(at) {
		delete(d, p)
	}
}

func gone(name string) Note {
	return Note{TR: "Bu görünümdeki “" + name + "” parçası artık bulunmuyor, onsuz yüklendi.", EN: "The widget “" + name + "” of this look is not there any more, so it came without it."}
}

// tooMany takes widgets of the design out again until they fit beside those of the person.
func tooMany(stays, part schema.Flat) []Note {
	var notes []Note
	for _, name := range slices.Backward(part.Widgets()) {
		at := "widgets." + name
		if !slices.ContainsFunc(schema.Whole(stays.Lay(part)), func(p schema.Problem) bool { _, _, ok := schema.Widget(p.Field); return ok }) {
			break
		}
		drop(part, at)
		notes = append(notes, Note{TR: "Senin parçalarının yanında yer kalmadığı için “" + name + "” gelmedi.", EN: "There was no room for “" + name + "” beside your own widgets."})
	}
	return notes
}

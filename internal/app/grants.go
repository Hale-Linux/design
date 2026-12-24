package app

import (
	"slices"

	"github.com/Hale-Linux/design/internal/schema"
)

// grants ends what the person allowed to widgets that are not there any more. haled knows a grant by the name of the
// widget, so one that comes with a design or back with an undo starts without: nobody was asked about that one.
// A put is different, there haled asks itself. When haled cannot be reached the change stays, and the next login ends
// the grants of those that are gone.
func (a *App) grants(before schema.Flat, w want) []Note {
	keep, ended := []string{}, w.kind == "refresh"
	var notes []Note
	for _, name := range w.design.Widgets() {
		at := "widgets." + name
		was, is := before.Text(at+".source", ""), w.design.Text(at+".source", "")
		foreign := before[at+".design"] != nil || w.design[at+".design"] != nil
		if w.kind == "apply" || w.kind == "refresh" || was == is || was != "" && !foreign {
			keep = append(keep, name)
			continue
		}
		ended = true
		if about, ok := a.World.About(is); ok && len(about.Allows) > 0 {
			title, _ := a.World.Title(name, is)
			notes = append(notes, Note{TR: "“" + title.TR + "” henüz izin almadı, bu yüzden bir kısmı boş kalabilir. Yardımcıya söylersen sana sorar.",
				EN: "“" + title.EN + "” has no permission yet, so a part of it may stay empty. Tell the assistant, and it will ask you."})
		}
	}
	for _, name := range before.Widgets() {
		ended = ended || !slices.Contains(keep, name)
	}
	if ended && a.KeepGrants != nil {
		_ = a.KeepGrants(keep)
	}
	return notes
}

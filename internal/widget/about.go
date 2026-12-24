package widget

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Hale-Linux/design/internal/colour"
)

// Data is what a widget can show without asking the person.
var Data = []string{"time", "battery", "cpu", "memory", "disk", "net", "volume"}

// Size of a widget in pixels.
type Size struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Least  *Size   `json:"least,omitempty"`
}

func (s Size) possible() bool {
	return s.Width >= 40 && s.Width <= 8000 && s.Height >= 24 && s.Height <= 8000 && (s.Least == nil || s.Least.Least == nil && s.Least.possible())
}

// About is widget.json. The program that shows widgets reads the rest of it.
type About struct {
	Title colour.Note // empty when it has none
	Size  *Size       // what it wants to be at first
}

// Words reads widget.json.
func Words(raw []byte) (About, error) {
	var a About
	var in struct {
		Title   json.RawMessage `json:"title"`
		Data    []string        `json:"data"`
		Every   *int            `json:"every"`
		Seconds bool            `json:"seconds"`
		Clicks  bool            `json:"clicks"`
		Size    *Size           `json:"size"`
		Allows  []string        `json:"allows"`
	}
	if len(raw) > 16<<10 {
		return a, errors.New("widget.json is at most 16 KB")
	}
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
		return a, errors.New(`widget.json has to be an object: {"title": {"tr": "…", "en": "…"}, "data": ["time"]}`)
	}
	if err := strict(raw, &in); err != nil {
		return a, fmt.Errorf("widget.json has title, data, every, seconds, clicks, size and nothing else: %w", err)
	}
	if len(in.Allows) > 0 { // until haled asks the person and keeps the answer
		return a, errors.New("a widget cannot have wishes (allows) yet: there is no way to ask the person for them. " +
			"Leave allows out; without it a widget can show " + strings.Join(Data, ", ") + " and the colours of the design")
	}
	for _, d := range in.Data {
		if !slices.Contains(Data, d) {
			return a, fmt.Errorf("data in widget.json: there is no %s; possible are %s", short(d), strings.Join(Data, ", "))
		}
	}
	if in.Every != nil && (*in.Every < 1 || *in.Every > 3600) {
		return a, errors.New("every in widget.json is a whole number of 1 to 3600 seconds")
	}
	if in.Size != nil && !in.Size.possible() {
		return a, errors.New(`size in widget.json has width and height, at least 40 x 24 and at most 8000 pixels, and maybe "least" with the same two`)
	}
	a.Size = in.Size
	if in.Title == nil {
		return a, nil
	}
	var one string
	if json.Unmarshal(in.Title, &one) == nil {
		a.Title = colour.Note{TR: one, EN: one}
	} else if strict(in.Title, &a.Title) != nil {
		return a, errors.New(`title in widget.json has to be a text or {"tr": "…", "en": "…"}`)
	}
	for _, s := range []string{a.Title.TR, a.Title.EN} {
		if strings.TrimSpace(s) == "" || utf8.RuneCountInString(s) > 40 || strings.ContainsFunc(s, unicode.IsControl) {
			return a, errors.New("title in widget.json has 1 to 40 letters in each language, without line breaks")
		}
	}
	return a, nil
}

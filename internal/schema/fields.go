package schema

import (
	"encoding/json"
	"strings"
)

// Limits that keep the protected parts usable.
const (
	MinStrip, MaxStrip     = 32, 160
	MinScale, MaxScale     = 0.8, 2
	MinPointer, MaxPointer = 16, 256
)

type kind string

const (
	text    kind = "text"
	number  kind = "number"
	whole   kind = "whole number"
	yes     kind = "true or false"
	colour  kind = "colour"
	list    kind = "list"
	key     kind = "key"
	paint   kind = "colour or its name"
	source  kind = "set by itself"
	islands kind = "list of lists"
)

// Field is one choice.
type Field struct {
	Kind    kind     `json:"type"`
	Values  []string `json:"values,omitempty"`
	Min     *float64 `json:"min,omitempty"`
	Max     *float64 `json:"max,omitempty"`
	Default any      `json:"default,omitempty"`
	About   string   `json:"about"`
}

func between(k kind, low, high float64, def any, about string) Field {
	return Field{Kind: k, Min: &low, Max: &high, Default: def, About: about}
}

func one(def, about string, values ...string) Field {
	return Field{Kind: text, Values: values, Default: def, About: about}
}

var inks = map[string]string{
	"ground": "behind everything: the paper of files and text, and what the sky is made from",
	"sheet":  "sheets, menus and dialogs that lie on the ground",
	"text":   "what is written",
	"accent": "links, the chosen thing, buttons, folders",
	"ring":   "the ring and the line of Hale",
	"red":    "errors", "green": "success", "orange": "warnings",
	"frame": "the line around the window in use, see windows.border; the accent when border is 4 or more",
}

// Keys are the actions with a key, and their defaults.
var Keys = map[string]string{
	"field": "Meta", "panel": "Meta+M", "stream": "Meta+A", "calendar": "Meta+C", "terminal": "Meta+Return", "close": "Alt+F4",
}

// Fields returns every field but keys.app:NAME.
func Fields() map[string]Field {
	f := map[string]Field{
		"version": between(whole, 1, 1, 1, "always 1"),
		"name":    {Kind: text, About: "what the person calls this design, at most 60 letters"},
		"look":    one("", "day, night, or auto: by the clock. Without it the choice of the person stays", "auto", "night", "day"),

		"fonts.text":    {Kind: text, Default: "Inter", About: "family for everything; it must be installed"},
		"fonts.heading": {Kind: text, Default: "Schibsted Grotesk", About: "family for headings"},
		"fonts.mono":    {Kind: text, Default: "JetBrains Mono", About: "family with letters of equal width"},
		"fonts.scale":   between(number, MinScale, MaxScale, 1, "size of all text"),

		"wallpaper.kind":  one("sky", "sky: the moving sky of Hale in the colours of the design; picture: wallpaper.name or wallpaper.file; color: wallpaper.color", "sky", "picture", "color"),
		"wallpaper.name":  {Kind: text, About: "a wallpaper that is installed: Hale, HaleEclipse, HaleFrost, HaleRidges, HaleSea, HaleSky, HaleTrails, or another"},
		"wallpaper.file":  {Kind: text, About: "a PNG, JPEG or WebP file in the home folder, whole path; it is copied"},
		"wallpaper.color": {Kind: colour, About: "one plain colour"},
		"wallpaper.halo":  {Kind: yes, Default: true, About: "whether the ring in the sky shows what the assistant is doing"},

		"strip.position": one("bottom", "edge of the screen", "bottom", "top", "left", "right"),
		"strip.width":    one("full", "compact: only as wide as what stands on it, in the middle", "full", "compact"),
		"strip.floating": {Kind: yes, Default: false, About: "keeps a distance from the edge"},
		"strip.height":   between(whole, MinStrip, MaxStrip, 56, "how thick it is, in pixels. With large text, and at the left or right, it needs more and gets it"),
		"strip.clock":    one("", "without it as the language of the person has it", "24h", "12h"),
		"strip.date":     {Kind: yes, Default: false, About: "the day beside the time"},
		"strip.apps":     {Kind: list, About: "desktop files of the applications on the strip, in order, at most 12"},
		"strip.marks":    one("color", "color: applications with their own icons; line: as thin marks in one colour. The icons called Hale-line go with it", "color", "line"),

		"windows.radius":   between(whole, 0, 20, 5, "corners. Sheets of Hale take every value; the windows themselves stay a little round (about 5 pixels): KDE makes them square only with 0, windows.titlebar false and windows.border 0 together"),
		"windows.border":   between(whole, 0, 12, 1, "line around windows in pixels. Possible are 0, 1, 4, 6, 8, 10 and 12, others are rounded"),
		"windows.gaps":     between(whole, 0, 200, 0, "distance between windows that are put side by side, and to the edge of the screen"),
		"windows.buttons":  one("right", "side of the buttons that close, maximise and minimise", "right", "left"),
		"windows.titlebar": {Kind: yes, Default: true, About: "false hides the line with the title; windows are then closed with the key and moved with Meta and the mouse. Programs that draw their own title keep it"},
		"windows.opacity":  between(number, 0.2, 1, 1, "of windows that are not in use; the window in use is always whole"),
		"windows.blur":     {Kind: yes, Default: false, About: "what lies behind something translucent is blurred: the strip and the sheets of Hale. Behind the window for commands it stays sharp, so give that at least 0.85 when windows lie on top of each other"},

		"terminal.colors.background": {Kind: colour, About: "without it the ground"},
		"terminal.colors.foreground": {Kind: colour, About: "without it the text"},
		"terminal.colors.normal":     {Kind: list, About: "eight colours: black, red, green, yellow, blue, magenta, cyan, white"},
		"terminal.colors.bright":     {Kind: list, About: "the same eight, brighter"},
		"terminal.font":              {Kind: text, About: "without it fonts.mono"},
		"terminal.size":              between(number, 6, 72, 10.5, "of its letters, in points"),
		"terminal.opacity":           between(number, 0.3, 1, 1, "of its ground"),
		"terminal.padding":           between(whole, 0, 200, nil, "pixels between the letters and the edge"),
		"terminal.prompt":            one("hale", "how it asks for the next command. hale: the ring, and above it where and what; short: all in one line; plain: folder and $", "hale", "short", "plain"),

		"icons":        {Kind: text, Default: "Hale", About: "an icon theme that is installed; a dark and a light version are used by themselves. Hale: the applications with their own icons; Hale-line: drawn with thin lines"},
		"cursor.theme": {Kind: text, About: "a theme of the pointer that is installed"},
		"cursor.size":  between(whole, MinPointer, MaxPointer, 24, "pixels"),
		"motion":       one("normal", "how fast things move", "normal", "fast", "off"),
	}
	for _, mood := range []string{"night", "day"} {
		for ink, about := range inks {
			f["colors."+mood+"."+ink] = Field{Kind: colour, About: about}
		}
		f["colors."+mood+".sky"] = Field{Kind: list, About: "one to three colours of the sky behind everything, from top to bottom. It may shine; at the edge of " +
			"the strip its words have to be readable, unless strip.opacity gives them a ground. Without it the sky is made from ground and accent. It shows with wallpaper.kind sky"}
	}
	for name, def := range Keys {
		f["keys."+name] = Field{Kind: key, Default: def, About: keyAbout[name]}
	}
	surfaceFields(f)
	widgetFields(f)
	return f
}

var keyAbout = map[string]string{
	"field": "opens the field, the place to look for things and to ask. It always has a key", "panel": "opens the assistant at the side. It always has a key",
	"stream": "opens the stream, where everything that was done can be taken back", "calendar": "opens the calendar",
	"terminal": "opens the window for commands", "close": "closes the window in use",
}

// appKey is the field for the key of an application.
var appKey = Field{Kind: key, About: "opens an application: keys.app:NAME.desktop; an empty text means no key"}

func find(p string) (Field, bool) {
	if name, ok := strings.CutPrefix(p, "keys.app:"); ok {
		return appKey, desktopFile.MatchString(name)
	}
	if strings.HasPrefix(p, "widgets."+anyWidget) {
		return Field{}, false
	}
	f, ok := fields[general(p)]
	return f, ok
}

var fields = Fields()

// Protected says in a sentence each what can look different but never goes away.
var Protected = []string{
	"the ring and the field", "the way to the assistant: its key and the panel at the side", "the stream with its way to take things back",
	"network, sound, battery and notifications", "the way to the settings", "the word that says what the assistant is doing",
	"the way back to the default (Hale Merkezi, page Görünüm / Look)",
}

// Describe writes the whole schema for the assistant.
// guide is the reference for the files of a widget, as the program that shows them delivers it. It may be missing.
func Describe(guide []byte) ([]byte, error) {
	all := Fields()
	all["keys.app:NAME.desktop"] = appKey
	for p := range all {
		if at, ok := strings.CutPrefix(p, "widgets."+anyWidget+"."); ok && (at == "source" || at == "design") {
			delete(all, p)
		}
	}
	out := map[string]any{
		"about": "A design holds only what differs from the default. Send the fields that shall change to `apply`; dots mean objects inside objects, " +
			"null takes a field back. Colours are #RRGGBB. Colours that are not given are derived, so ground, text and accent are enough; " +
			"words that could not be read are corrected and the answer says so. night colours are dark, day colours are light. " +
			"To follow a picture: `palette FILE` for its colours, then choose look, colours, wallpaper, strip, windows, terminal. `edge` are the colours of its wallpaper from top to bottom: they belong into colors.night.sky or colors.day.sky, and a flat ground is wallpaper.kind color. Something new on the desktop, like a clock, a meter or a note, is a widget: `widget put NAME` with its files, then widgets.NAME for its place and form. Windows side by side: windows.gaps. The shape of strip, panel, field, stream and of every widget: radius or corners, ground or gradient, border, shadow, opacity. A strip in several pieces: strip.islands. A thin coloured frame: windows.border 4 and colors.*.accent.",
		"example": json.RawMessage(`{"name": "Mavi gece", "look": "night", "colors": {"night": {"ground": "#1A1B26", "text": "#C0CAF5", "accent": "#7AA2F7"}},` +
			` "strip": {"position": "top", "height": 44}, "windows": {"gaps": 12, "border": 4}, "keys": {"app:org.mozilla.firefox.desktop": "Meta+B"}}`),
		"fields": all,
		"protected": map[string]any{
			"parts": Protected,
			"rule":  "These can look different but cannot be hidden or removed. Offer to make them smaller, quieter or to move them instead.",
		},
		"not possible": []string{
			"corners of windows rounder than about 5 pixels", "borders with a colour gradient", "windows that arrange themselves (gaps apply to windows put side by side by hand or with Meta and the arrows)",
			"widgets that read files or the network, or that take the keyboard", "the look of the login, the lock screen and of the question for a permission: they are the same for everybody",
		},
	}
	if json.Valid(guide) {
		out["widgets"] = json.RawMessage(guide)
	}
	return json.MarshalIndent(out, "", "  ")
}

package plan

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Hale-Linux/brand"
	"github.com/Hale-Linux/design/internal/colour"
	"github.com/Hale-Linux/design/internal/kconf"
	"github.com/Hale-Linux/terminal/palette"
	"github.com/Hale-Linux/theme/tools/gtk"
	"github.com/Hale-Linux/theme/tools/ink"
	"github.com/Hale-Linux/theme/tools/qml"
	"github.com/Hale-Linux/theme/tools/scheme"
	"github.com/Hale-Linux/theme/tools/tokens"
)

var titles = map[string][3]string{ // name of the files, the name people read, for the terminal
	"night": {"gece", "Hale Gece", "night"}, "day": {"gunduz", "Hale Gündüz", "day"},
}

// tokensOf puts the choices into the tokens, so that everything made from the tokens follows.
func (m *maker) tokensOf() error {
	m.tokens.Moods.Night, m.tokens.Moods.Day = m.moods.Night, m.moods.Day
	m.tokens.Radius = m.d.Number("windows.radius", m.tokens.Radius)
	m.tokens.Fonts.Text = m.d.Text("fonts.text", m.tokens.Fonts.Text)
	m.tokens.Fonts.Heading = m.d.Text("fonts.heading", m.tokens.Fonts.Heading)
	m.tokens.Fonts.Mono = m.d.Text("fonts.mono", m.tokens.Fonts.Mono)
	pace := map[string]float64{"normal": 1, "fast": 0.5, "off": 0}[m.d.Text("motion", "normal")]
	m.tokens.Motion.Quick *= pace
	m.tokens.Motion.Normal *= pace
	m.tokens.Motion.Slow *= pace

	if err := json.Unmarshal(tokens.Raw(), &m.raw); err != nil {
		return err
	}
	moods, _ := m.raw["moods"].(map[string]any)
	moods["night"], moods["day"] = colour.Names(m.moods.Night), colour.Names(m.moods.Day)
	sky, _ := m.raw["sky"].(map[string]any)
	for name, given := range map[string]map[string]tokens.Color{"night": m.moods.NightSky, "day": m.moods.DaySky} {
		if given == nil {
			continue
		}
		out := map[string]string{}
		for k, c := range given {
			out[k] = colour.Write(c)
		}
		sky[name] = out
	}
	return nil
}

// colours makes what turns with day and night: colour schemes and the two looks. They have the names of those of Hale
// and lie in the home folder, where KDE looks first. So everything that switches between day and night goes on
// working without knowing about designs.
func (m *maker) colours() error {
	ink0, frame := m.has("colors"), m.has("windows.border")
	paint := slices.Concat(ink0, frame)
	if len(ink0) > 0 || m.d.Number("windows.border", 1) >= 4 {
		for _, s := range scheme.Both(m.tokens) {
			mood, f := "day", m.moods.DayFrame
			if s.Dark {
				mood, f = "night", m.moods.NightFrame
			}
			if f == nil {
				x := m.moods.Day
				if s.Dark {
					x = m.moods.Night
				}
				f = colour.Lines(m.d, x, mood)
			}
			if f != nil {
				line := s
				line.Frame, line.FrameInactive = &f.Active, &f.Inactive
				// KWin keeps what it has read of a scheme under its name, so other colours need another name.
				raw := headless(line.File())
				h := sha256.Sum256(raw)
				m.file(filepath.Join(m.Data, "color-schemes/hale-line", titles[mood][0]+"-"+hex.EncodeToString(h[:4])+".colors"), raw, paint)
			}
			m.file(filepath.Join(m.Data, "color-schemes", s.ID+".colors"), s.File(), paint)
		}
	}
	if len(ink0) > 0 {
		for _, i := range ink.Both(m.tokens) {
			raw, err := i.Editor()
			if err != nil {
				return err
			}
			// The editor takes the newer one of two themes with the same name.
			raw = bytes.Replace(raw, []byte(`"revision": 1`), []byte(`"revision": 1000`), 1)
			m.file(filepath.Join(m.Data, "org.kde.syntax-highlighting/themes/hale-"+i.Mood+".theme"), raw, ink0)
		}
	}
	if len(ink0)+len(m.has("windows.radius")) > 0 {
		m.file(filepath.Join(m.State, "look/gtk.css"), gtk.CSS(m.tokens), m.has("colors", "windows.radius"))
	}
	return m.packages(m.has("colors", "windows.border", "icons", "cursor.theme", "motion"))
}

// headless takes the colours for headers out of a colour scheme. KWin looks at the colour of the line around windows
// only in a scheme without them. Only the window manager uses it: hale-mood tells it to.
func headless(raw []byte) []byte {
	var out []byte
	skip := false
	for line := range bytes.Lines(raw) {
		if line[0] == '[' {
			skip = bytes.HasPrefix(line, []byte("[Colors:Header]"))
		}
		if !skip {
			out = append(out, line...)
		}
	}
	return out
}

// packages lays a copy of the two looks over those of Hale. KDE reads the names of icons, pointer and window frame from
// there whenever the mood changes, and would forget them if they stood in the settings of the person.
func (m *maker) packages(from []string) error {
	if len(from) == 0 {
		return nil
	}
	js, err := json.Marshal(m.raw)
	if err != nil {
		return err
	}
	splash, err := qml.Tokens(js)
	if err != nil {
		return err
	}
	for mood, id := range Looks {
		root := m.shared("plasma/look-and-feel/" + id)
		if root == "" {
			return fmt.Errorf("the look %s of Hale is not installed", id)
		}
		to := filepath.Join(m.Data, "plasma/look-and-feel", id)
		err := filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil || strings.HasPrefix(rel, "contents/previews/") { // they show Hale as it is delivered
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			switch rel {
			case "contents/defaults":
				data = m.defaults(mood, data)
			case "contents/splash/tokens.js":
				data = splash
			}
			m.file(filepath.Join(to, rel), data, from)
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (m *maker) defaults(mood string, shipped []byte) []byte {
	f := kconf.Parse(shipped)
	put := func(group, key, value string) { f.Put(group, key, &value) }
	if name := m.d.Text("icons", ""); name != "" {
		put("kdeglobals][Icons", "Theme", m.Icons(name, mood))
	}
	if name := m.d.Text("cursor.theme", ""); name != "" {
		put("kcminputrc][Mouse", "cursorTheme", name)
	}
	if len(m.has("windows.border")) > 0 {
		name, _ := Border(m.d.Number("windows.border", 1))
		put("kwinrc][org.kde.kdecoration2", "BorderSize", name)
	}
	return f.Bytes()
}

// LineIcons are the icons of Hale that show applications as line drawings.
const LineIcons = "Hale-line"

// Icons finds the version of an icon theme that fits a mood.
func (w World) Icons(name, mood string) string {
	base := name
	for _, end := range []string{"-dark", "-light", "-Dark", "-Light"} {
		base = strings.TrimSuffix(base, end)
	}
	tries := []string{base + "-light", base + "-Light", base}
	if mood == "night" {
		tries = []string{base + "-dark", base + "-Dark"}
	}
	for _, t := range append(tries, name) {
		if w.HasIcons(t) {
			return t
		}
	}
	return name
}

// HasIcons tells whether an icon theme is there.
func (w World) HasIcons(name string) bool { return w.themed(name, "index.theme") }

// HasPointer tells whether a theme of the pointer is there.
func (w World) HasPointer(name string) bool {
	return w.themed(name, "cursors") || w.themed(name, "cursors_scalable")
}

func (w World) themed(name, what string) bool {
	if name == "" || strings.ContainsAny(name, "/\x00") || name == ".." {
		return false
	}
	for _, d := range append([]string{filepath.Join(w.Home, ".icons"), filepath.Join(w.Data, "icons")}, w.icons()...) {
		if _, err := os.Stat(filepath.Join(d, name, what)); err == nil {
			return true
		}
	}
	return false
}

func (w World) icons() []string {
	var out []string
	for _, d := range w.Shared {
		out = append(out, filepath.Join(d, "icons"))
	}
	return out
}

func (m *maker) terminal() error {
	if s := m.d.Text("terminal.prompt", ""); s != "" {
		m.file(filepath.Join(m.State, "look/prompt"), []byte(s+"\n"), m.has("terminal.prompt"))
	}
	from := m.has("colors", "terminal.colors", "terminal.font", "terminal.size", "terminal.opacity", "terminal.padding", "fonts.mono", "fonts.scale", "windows.blur")
	if len(from) == 0 {
		return nil
	}
	for mood, name := range titles {
		x, paper := m.moods.Night, m.moods.Night.Base
		if mood == "day" {
			x, paper = m.moods.Day, m.moods.Day.Sheet
		}
		var b bytes.Buffer
		if len(m.has("colors", "terminal.colors")) > 0 {
			b.Write(m.paint(mood, name, x, paper))
		}
		if len(m.has("terminal.font", "fonts.mono")) > 0 {
			family := m.d.Text("terminal.font", m.d.Text("fonts.mono", "JetBrains Mono"))
			for _, style := range [][2]string{{"normal", "Regular"}, {"bold", "Bold"}, {"italic", "Italic"}, {"bold_italic", "Bold Italic"}} {
				fmt.Fprintf(&b, "\n[font.%s]\nfamily = %q\nstyle = %q\n", style[0], family, style[1])
			}
		}
		if len(m.has("terminal.size", "fonts.scale")) > 0 {
			fmt.Fprintf(&b, "\n[font]\nsize = %s\n", tokens.Number(m.d.Number("terminal.size", 10.5)*m.d.Number("fonts.scale", 1)))
		}
		if len(m.has("terminal.opacity", "terminal.padding")) > 0 {
			b.WriteString("\n[window]\n")
			fmt.Fprintf(&b, "opacity = %s\n", tokens.Number(m.d.Number("terminal.opacity", 1)))
			if len(m.has("terminal.padding")) > 0 {
				p := tokens.Number(m.d.Number("terminal.padding", 12))
				fmt.Fprintf(&b, "padding = { x = %s, y = %s }\n", p, p)
			}
			fmt.Fprintf(&b, "blur = %s\n", yes(m.d.Yes("windows.blur", false)))
		}
		m.file(filepath.Join(m.State, "look", name[0]+".toml"), b.Bytes(), from)
	}
	return nil
}

// paint makes the sixteen colours. Colours that the design gives for them are taken as they are, but only for the mood
// that they fit: a dark ground would make the letters of the day vanish.
func (m *maker) paint(mood string, name [3]string, x tokens.Mood, paper tokens.Color) []byte {
	given := func(p string) *tokens.Color {
		if s := m.d.Text(p, ""); s != "" {
			if c, err := tokens.Parse(s); err == nil {
				return &c
			}
		}
		return nil
	}
	dark := paper.Luminance() < 0.18
	ground := given("terminal.colors.background")
	fits := ground == nil || (ground.Luminance() < 0.18) == dark
	if ground != nil && !fits && m.d.Text("look", "") == mood {
		fits = true // a dark window on a light desktop, asked for in so many words
	}
	if ground != nil && fits {
		paper = *ground
	}
	if c := given("terminal.colors.foreground"); c != nil && fits {
		x.Text = *c
	}
	if tokens.Contrast(x.Text, paper) < colour.Least {
		was := x.Text
		x.Text = scheme.Readable(x.Text, paper, black(paper), colour.Good)
		if fits && given("terminal.colors.foreground") != nil {
			m.t.Notes = append(m.t.Notes, colour.Note{
				TR: fmt.Sprintf("Komut penceresinde yazı zeminde okunmuyordu, %s yerine %s oldu.", was.Hex(), x.Text.Hex()),
				EN: fmt.Sprintf("In the window for commands the text could not be read on its ground, so %s became %s.", was.Hex(), x.Text.Hex()),
			})
		}
	}
	p := palette.Make(name[0], name[1], moodOf(x), toBrand(paper), paper.Luminance() < 0.18)
	if fits {
		for i, list := range [][]string{m.d.List("terminal.colors.normal"), m.d.List("terminal.colors.bright")} {
			for n, s := range list {
				c, err := tokens.Parse(s)
				if err != nil || n > 7 {
					continue
				}
				// Black and white are grounds as often as letters; the others are only letters.
				if n > 0 && n < 7 {
					c = scheme.Readable(c, paper, x.Text, 3)
				}
				if i == 0 {
					p.Normal[n] = toBrand(c)
				} else {
					p.Bright[n] = toBrand(c)
				}
			}
		}
	}
	return p.Alacritty()
}

func black(paper tokens.Color) tokens.Color {
	if paper.Luminance() > 0.18 {
		return tokens.Color{A: 255}
	}
	return tokens.Color{R: 255, G: 255, B: 255, A: 255}
}

func toBrand(c tokens.Color) brand.Color { return brand.Color{R: c.R, G: c.G, B: c.B, A: c.A} }

func moodOf(x tokens.Mood) brand.Mood {
	b := toBrand
	return brand.Mood{Sky: b(x.Sky), Base: b(x.Base), Sheet: b(x.Sheet), Panel: b(x.Panel), Raised: b(x.Raised), Hover: b(x.Hover),
		Text: b(x.Text), Text2: b(x.Text2), Text3: b(x.Text3), Bronze: b(x.Bronze), Accent: b(x.Accent), AccentText: b(x.AccentText),
		OnAccent: b(x.OnAccent), Selection: b(x.Selection), Ring: b(x.Ring), Red: b(x.Red), Green: b(x.Green), Orange: b(x.Orange),
		Hairline: b(x.Hairline), Border: b(x.Border), Shadow: b(x.Shadow), Action: b(x.Action), OnAction: b(x.OnAction)}
}

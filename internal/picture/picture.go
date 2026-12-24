// Package picture reads pictures that a person shows: for the palette of a design and as a wallpaper.
package picture

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // the formats of photographs and of pictures of a screen
	_ "image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"syscall"

	_ "golang.org/x/image/webp"
)

// Limits of a picture. The pixels are what would fill the memory.
const (
	MaxBytes  = 64 << 20
	MaxSide   = 16384
	MaxPixels = 80 << 20
)

// Open checks that a file is a picture inside one of the folders and returns it open, together with its format.
func Open(path string, folders ...string) (*os.File, string, error) {
	if !filepath.IsAbs(path) {
		return nil, "", errors.New("the whole path of the file is needed, beginning with /")
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, "", errors.New("there is no such file, or it cannot be read")
	}
	if !slices.ContainsFunc(folders, func(dir string) bool {
		dir, err := filepath.EvalSymlinks(dir)
		if err != nil || dir == "/" {
			return false
		}
		rel, err := filepath.Rel(dir, real)
		return err == nil && filepath.IsLocal(rel)
	}) {
		return nil, "", errors.New("only pictures in the home folder of the person can be used; copy it there first")
	}
	// Without waiting: a pipe with nobody at its other end would hold the program for ever.
	f, err := os.OpenFile(real, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, "", errors.New("the file cannot be read")
	}
	kind, err := check(f)
	if err != nil {
		f.Close()
		return nil, "", err
	}
	return f, kind, nil
}

func check(f *os.File) (string, error) {
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return "", errors.New("this is not a file with a picture")
	}
	if st.Size() > MaxBytes {
		return "", fmt.Errorf("the picture has %d MB, at most %d are possible; make it smaller first", st.Size()>>20, MaxBytes>>20)
	}
	c, kind, err := image.DecodeConfig(f)
	if err != nil {
		return "", errors.New("this is not a picture that can be read; possible are PNG, JPEG and WebP")
	}
	if c.Width < 1 || c.Height < 1 || c.Width > MaxSide || c.Height > MaxSide || c.Width*c.Height > MaxPixels {
		return "", fmt.Errorf("the picture has %d × %d pixels, that is too large; make it smaller first", c.Width, c.Height)
	}
	_, err = f.Seek(0, io.SeekStart)
	return kind, err
}

// Colour is one of the main colours of a picture.
type Colour struct {
	Color string  `json:"color"`
	Share float64 `json:"share"` // of the picture, 0 to 1
	Place string  `json:"place"` // where most of it is
}

// Palette is what `palette` prints.
type Palette struct {
	Width   int      `json:"width"`
	Height  int      `json:"height"`
	Mood    string   `json:"mood"`
	Colors  []Colour `json:"colors"`
	Accents []Colour `json:"accents"` // strong colours, also when there is little of them
	Edge    []string `json:"edge"`    // along the border of the picture from top to bottom, where the wallpaper shows
}

type spot struct {
	l, a, b float64
	x, y    float64
}

// Read finds the main colours.
func Read(r io.Reader) (Palette, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return Palette{}, errors.New("the picture is broken")
	}
	size := img.Bounds()
	out := Palette{Width: size.Dx(), Height: size.Dy(), Colors: []Colour{}, Accents: []Colour{}}
	var spots []spot
	across := max(1, int(math.Sqrt(float64(size.Dx())*float64(size.Dy())/40000)))
	light := 0.0
	for y := size.Min.Y; y < size.Max.Y; y += across {
		for x := size.Min.X; x < size.Max.X; x += across {
			r, g, b, a := img.At(x, y).RGBA()
			if a < 0x8000 {
				continue
			}
			s := lab(float64(r)/float64(a), float64(g)/float64(a), float64(b)/float64(a))
			s.x, s.y = float64(x-size.Min.X)/float64(size.Dx()), float64(y-size.Min.Y)/float64(size.Dy())
			spots = append(spots, s)
			light += s.l
		}
	}
	if len(spots) == 0 {
		return out, errors.New("the picture is empty")
	}
	out.Edge = edge(spots)
	out.Mood = "night"
	if light/float64(len(spots)) > 0.62 {
		out.Mood = "day"
	}
	groups := group(spots)
	slices.SortStableFunc(groups, func(a, b []spot) int { return cmp.Compare(len(b), len(a)) })
	for _, g := range groups {
		if c := describe(g, len(spots)); c.Share >= 0.005 && len(out.Colors) < 10 {
			out.Colors = append(out.Colors, c)
		}
	}
	// An accent is strong and rare: a few words and a button in a picture of a screen.
	slices.SortStableFunc(groups, func(a, b []spot) int { return cmp.Compare(strength(b), strength(a)) })
	for _, g := range groups {
		if s := middle(g); math.Hypot(s.a, s.b) > 0.055 && float64(len(g)) >= max(3, 0.0004*float64(len(spots))) && len(out.Accents) < 6 {
			out.Accents = append(out.Accents, describe(g, len(spots)))
		}
	}
	return out, nil
}

// edge gives three colours, for the upper, the middle and the lower part of the border. A window or a strip that
// reaches the border there covers less than half of it as a rule, so the most frequent colour counts.
func edge(spots []spot) []string {
	out := []string{}
	for i := range 3 {
		var part []spot
		for _, s := range spots {
			side := s.x < 0.012 || s.x > 0.988
			if float64(i)/3 <= s.y && s.y < float64(i+1)/3 && (side || i == 0 && s.y < 0.008 || i == 2 && s.y > 0.992) {
				part = append(part, s)
			}
		}
		if len(part) == 0 {
			continue
		}
		groups := group(part)
		most := slices.MaxFunc(groups, func(a, b []spot) int { return cmp.Compare(len(a), len(b)) })
		out = append(out, describe(most, len(spots)).Color)
	}
	return out
}

func strength(g []spot) float64 {
	s := middle(g)
	return math.Hypot(s.a, s.b) * math.Pow(float64(len(g)), 0.15)
}

// group puts spots together that look alike: first into small boxes, then every box to the largest one near it.
func group(spots []spot) [][]spot {
	boxes := map[[3]int][]spot{}
	for _, s := range spots {
		k := [3]int{int(math.Floor(s.l / 0.05)), int(math.Floor(s.a / 0.03)), int(math.Floor(s.b / 0.03))}
		boxes[k] = append(boxes[k], s)
	}
	keys := make([][3]int, 0, len(boxes))
	for k := range boxes {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b [3]int) int {
		return cmp.Or(cmp.Compare(len(boxes[b]), len(boxes[a])), slices.Compare(a[:], b[:]))
	})
	var groups [][]spot
	var centres []spot
	for _, k := range keys {
		c := middle(boxes[k])
		at, near := -1, 0.075
		for i, o := range centres {
			if d := math.Sqrt((c.l-o.l)*(c.l-o.l) + 2*(c.a-o.a)*(c.a-o.a) + 2*(c.b-o.b)*(c.b-o.b)); d < near {
				at, near = i, d
			}
		}
		if at < 0 {
			groups, centres = append(groups, boxes[k]), append(centres, c)
			continue
		}
		groups[at] = append(groups[at], boxes[k]...)
	}
	return groups
}

func middle(g []spot) (m spot) {
	for _, s := range g {
		m.l, m.a, m.b, m.x, m.y = m.l+s.l, m.a+s.a, m.b+s.b, m.x+s.x, m.y+s.y
	}
	n := float64(len(g))
	return spot{m.l / n, m.a / n, m.b / n, m.x / n, m.y / n}
}

func describe(g []spot, all int) Colour {
	m := middle(g)
	// The colour of the picture nearest to the middle, not a mixture that is nowhere in it.
	best, near := g[0], math.Inf(1)
	for _, s := range g {
		if d := (s.l-m.l)*(s.l-m.l) + (s.a-m.a)*(s.a-m.a) + (s.b-m.b)*(s.b-m.b); d < near {
			best, near = s, d
		}
	}
	return Colour{Color: hex(best), Share: math.Round(float64(len(g))/float64(all)*1000) / 1000, Place: place(g)}
}

func place(g []spot) string {
	var cells [9]int
	for _, s := range g {
		cells[min(2, int(s.y*3))*3+min(2, int(s.x*3))]++
	}
	most, used := 0, 0
	for i, n := range cells {
		if n > cells[most] {
			most = i
		}
		if float64(n) > 0.05*float64(len(g)) {
			used++
		}
	}
	if used >= 7 {
		return "everywhere"
	}
	row := func(r int) int { return cells[r*3] + cells[r*3+1] + cells[r*3+2] }
	col := func(c int) int { return cells[c] + cells[c+3] + cells[c+6] }
	for i, name := range []string{"top", "middle", "bottom"} {
		if n := row(i); float64(n) > 0.7*float64(len(g)) && float64(cells[i*3+1]) < 0.7*float64(n) {
			return name
		}
	}
	for i, name := range []string{"left", "centre", "right"} {
		if n := col(i); float64(n) > 0.7*float64(len(g)) && float64(cells[3+i]) < 0.7*float64(n) {
			return name
		}
	}
	return []string{"top left", "top", "top right", "left", "centre", "right", "bottom left", "bottom", "bottom right"}[most]
}

func lab(r, g, b float64) spot {
	lin := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	r, g, b = lin(r), lin(g), lin(b)
	x := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	y := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	z := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return spot{l: 0.2104542553*x + 0.7936177850*y - 0.0040720468*z,
		a: 1.9779984951*x - 2.4285922050*y + 0.4505937099*z, b: 0.0259040371*x + 0.7827717662*y - 0.8086757660*z}
}

func hex(s spot) string {
	cube := func(v float64) float64 { return v * v * v }
	x := cube(s.l + 0.3963377774*s.a + 0.2158037573*s.b)
	y := cube(s.l - 0.1055613458*s.a - 0.0638541728*s.b)
	z := cube(s.l - 0.0894841775*s.a - 1.2914855480*s.b)
	enc := func(v float64) int {
		v = min(max(v, 0), 1)
		if v <= 0.0031308 {
			v *= 12.92
		} else {
			v = 1.055*math.Pow(v, 1/2.4) - 0.055
		}
		return int(math.Round(v * 255))
	}
	return fmt.Sprintf("#%02X%02X%02X", enc(4.0767416621*x-3.3077115913*y+0.2309699292*z),
		enc(-1.2684380046*x+2.6097574011*y-0.3413193965*z), enc(-0.0041960863*x-0.7034186147*y+1.7076147010*z))
}

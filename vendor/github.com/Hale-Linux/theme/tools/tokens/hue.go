package tokens

import "math"

// Kin returns the colour that looks as light and as strong as c but has another hue, in degrees of the
// OKLCH circle (30 red, 90 yellow, 145 green, 200 cyan, 250 blue, 330 magenta). The brand has no blue;
// where a program needs one, it is made from a colour the brand has.
func Kin(c Color, hue float64) Color {
	l, a, b := c.oklab()
	chroma, h := math.Hypot(a, b), hue*math.Pi/180
	for ; chroma > 0; chroma -= 0.002 { // less strong where the screen cannot show it
		if k, ok := fromOKLab(l, chroma*math.Cos(h), chroma*math.Sin(h)); ok {
			return k
		}
	}
	k, _ := fromOKLab(l, 0, 0)
	return k
}

func (c Color) oklab() (l, a, b float64) {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	r, g, bl := lin(c.R), lin(c.G), lin(c.B)
	x := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*bl)
	y := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*bl)
	z := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*bl)
	return 0.2104542553*x + 0.7936177850*y - 0.0040720468*z,
		1.9779984951*x - 2.4285922050*y + 0.4505937099*z,
		0.0259040371*x + 0.7827717662*y - 0.8086757660*z
}

// fromOKLab also tells whether an sRGB screen can show the colour.
func fromOKLab(l, a, b float64) (Color, bool) {
	cube := func(v float64) float64 { return v * v * v }
	x := cube(l + 0.3963377774*a + 0.2158037573*b)
	y := cube(l - 0.1055613458*a - 0.0638541728*b)
	z := cube(l - 0.0894841775*a - 1.2914855480*b)
	fits := true
	enc := func(v float64) uint8 {
		if v < -0.0005 || v > 1.0005 {
			fits = false
		}
		v = min(max(v, 0), 1)
		if v <= 0.0031308 {
			v *= 12.92
		} else {
			v = 1.055*math.Pow(v, 1/2.4) - 0.055
		}
		return uint8(math.Round(v * 255))
	}
	return Color{
		enc(4.0767416621*x - 3.3077115913*y + 0.2309699292*z),
		enc(-1.2684380046*x + 2.6097574011*y - 0.3413193965*z),
		enc(-0.0041960863*x - 0.7034186147*y + 1.7076147010*z),
		255,
	}, fits
}

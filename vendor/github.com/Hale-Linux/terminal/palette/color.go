package palette

import (
	"math"

	"github.com/Hale-Linux/brand"
)

// mix lies on the straight way from a to b: 0 is a, 1 is b.
func mix(a, b brand.Color, t float64) brand.Color {
	f := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return brand.Color{R: f(a.R, b.R), G: f(a.G, b.G), B: f(a.B, b.B), A: 255}
}

// readable moves c towards ink until it can be read on paper, and not further.
func readable(c, paper, ink brand.Color, want float64) brand.Color {
	for t := 0.0; t < 1; t += 0.02 {
		if m := mix(c, ink, t); brand.Contrast(m, paper) >= want {
			return m
		}
	}
	return ink
}

// kin looks as light as c but has another hue: 200 cyan, 250 blue, 330 magenta, in degrees of the
// OKLCH circle, and it is as strong as c times strength. The brand has no such colours, programs in a
// terminal need them.
func kin(c brand.Color, hue, strength float64) brand.Color {
	l, a, b := oklab(c)
	h := hue * math.Pi / 180
	for chroma := math.Hypot(a, b) * strength; chroma > 0; chroma -= 0.002 { // weaker where the screen cannot show it
		if k, ok := fromOklab(l, chroma*math.Cos(h), chroma*math.Sin(h)); ok {
			return k
		}
	}
	k, _ := fromOklab(l, 0, 0)
	return k
}

// apart is how different two colours look; 0.02 can just be seen side by side.
func apart(x, y brand.Color) float64 {
	l1, a1, b1 := oklab(x)
	l2, a2, b2 := oklab(y)
	return math.Hypot(l1-l2, math.Hypot(a1-a2, b1-b2))
}

func oklab(c brand.Color) (l, a, b float64) {
	v := c.Linear()
	x := math.Cbrt(0.4122214708*v[0] + 0.5363325363*v[1] + 0.0514459929*v[2])
	y := math.Cbrt(0.2119034982*v[0] + 0.6806995451*v[1] + 0.1073969566*v[2])
	z := math.Cbrt(0.0883024619*v[0] + 0.2817188376*v[1] + 0.6299787005*v[2])
	return 0.2104542553*x + 0.7936177850*y - 0.0040720468*z,
		1.9779984951*x - 2.4285922050*y + 0.4505937099*z,
		0.0259040371*x + 0.7827717662*y - 0.8086757660*z
}

// fromOklab reports false when the colour lies outside of what sRGB can show.
func fromOklab(l, a, b float64) (brand.Color, bool) {
	x := math.Pow(l+0.3963377774*a+0.2158037573*b, 3)
	y := math.Pow(l-0.1055613458*a-0.0638541728*b, 3)
	z := math.Pow(l-0.0894841775*a-1.2914855480*b, 3)
	ok := true
	part := func(v float64) uint8 {
		if v < -0.0005 || v > 1.0005 {
			ok = false
		}
		return uint8(math.Round(brand.FromLinear(min(max(v, 0), 1)) * 255))
	}
	c := brand.Color{
		R: part(4.0767416621*x - 3.3077115913*y + 0.2309699292*z),
		G: part(-1.2684380046*x + 2.6097574011*y - 0.3413193965*z),
		B: part(-0.0041960863*x - 0.7034186147*y + 1.7076147010*z),
		A: 255,
	}
	return c, ok
}

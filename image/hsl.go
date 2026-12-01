package image

import (
	"github.com/jphsd/graphics2d/color"
	"image"
)

// Wrappers around the HSL color functions Boost/Tone, Cooler/Warmer, Tint/Shade and Complement

// Boost creates a new RGBA image by saturating the src by 10%.
func Boost(rect Rectangle, src Image, sp Point) *RGBA {
	return hslfunc(0, rect, src, sp)
}

// Tone creates a new RGBA image by adding 10% gray to the src.
func Tone(rect Rectangle, src Image, sp Point) *RGBA {
	return hslfunc(1, rect, src, sp)
}

// Cooler creates a new RGBA image by moving the src by 10% towards cyan.
func Cooler(rect Rectangle, src Image, sp Point) *RGBA {
	return hslfunc(2, rect, src, sp)
}

// Warmer creates a new RGBA image by moving the src by 10% towards red.
func Warmer(rect Rectangle, src Image, sp Point) *RGBA {
	return hslfunc(3, rect, src, sp)
}

// Tint creates a new RGBA image by adding 10% white to the src.
func Tint(rect Rectangle, src Image, sp Point) *RGBA {
	return hslfunc(4, rect, src, sp)
}

// Shade creates a new RGBA image by adding 10% black to the src.
func Shade(rect Rectangle, src Image, sp Point) *RGBA {
	return hslfunc(5, rect, src, sp)
}

// Complement creates a new RGBA image using the complement of the src.
func Complement(rect Rectangle, src Image, sp Point) *RGBA {
	return hslfunc(6, rect, src, sp)
}

func hslfunc(f int, rect Rectangle, src Image, sp Point) *RGBA {
	res := image.NewRGBA(rect)

	// Calculate actual overlap
	rect = rect.Intersect(src.Bounds().Add(rect.Min.Sub(sp)))

	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			var c color.Color
			c = src.At(x+sp.X, y+sp.Y)
			switch f {
			case 0:
				c = color.Boost(c)
			case 1:
				c = color.Tone(c)
			case 2:
				c = color.Cooler(c)
			case 3:
				c = color.Warmer(c)
			case 4:
				c = color.Tint(c)
			case 5:
				c = color.Shade(c)
			case 6:
				c = color.Complement(c)
			}
			res.Set(x, y, c)
		}
	}
	return res
}

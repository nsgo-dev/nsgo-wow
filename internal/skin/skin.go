// Package skin draws the Hub's brass, enamel and parchment surfaces at build
// time. One texture serves the whole panel and is only used by Hub_Options.
package skin

import (
	"encoding/binary"
	"math"
	"sync"
)

const width, height = 1024, 512

// Atlas returns a bottom-up, uncompressed 32-bit TGA for the WoW client.
var Atlas = sync.OnceValue(drawAtlas)

type canvas []byte

func (c canvas) pixel(x, y, rgb, light int) {
	i := 18 + 4*((height-1-y)*width+x)
	for k := 0; k < 3; k++ {
		c[i+k] = byte(min(255, max(0, ((rgb>>(8*k))&255)+light)))
	}
	c[i+3] = 255
}
func grain(x, y int) int {
	v := uint32(x*373 + y*719)
	v = (v ^ (v >> 7)) * 2654435761
	return int(v>>29) - 4
}
func (c canvas) plate(x, y, w, h, cut, base, shine int, border ...int) {
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			u, v := min(i, w-1-i), min(j, h-1-j)
			if u+v < cut {
				continue
			}
			d := min(u, v, (u+v-cut)*2/3)
			rgb := base
			light := grain(i, j)/2 + shine*(h-2*j)/h
			if d < len(border) {
				rgb = border[d]
				if j > h/2 && v <= u {
					light -= 19
				}
				if u < v && i > w/2 {
					light -= 9
				}
			} else if d < len(border)+4 {
				light -= 4 * (len(border) + 4 - d)
			}
			c.pixel(x+i, y+j, rgb, light)
		}
	}
}
func (c canvas) rivet(x, y, r int) {
	for j := -r; j <= r; j++ {
		for i := -r; i <= r; i++ {
			d := i*i + j*j
			if d > r*r {
				continue
			}
			if d > (r-1)*(r-1) {
				c.pixel(x+i, y+j, 0x180f0b, 0)
			} else {
				c.pixel(x+i, y+j, 0xb88a4f, -(i+j)*66/r)
			}
		}
	}
}

// A faceted compass rose inside concentric turned brass rings.
func (c canvas) crest(x, y int) {
	for j := -39; j <= 39; j++ {
		for i := -39; i <= 39; i++ {
			r := math.Hypot(float64(i), float64(j))
			if r > 39 {
				continue
			}
			a := math.Atan2(float64(j), float64(i))
			light := int(-float64(i+j)*0.65) + grain(i, j)
			color := 0x160f09
			switch {
			case r > 37:
			case r > 36:
				color = 0xffda87
			case r > 33:
				color = 0xa67837
			case r > 31:
				color = 0x402712
			case r > 30:
				color = 0xffda87
			default:
				color = 0x510f0b
				light += int(26 - r)
				if r > 25 && math.Cos(a*32) > .85 {
					color = 0xd49742
				}
				angle := math.Remainder(a, math.Pi/4)
				reach := 28.0
				if math.Cos(4*a) < 0 {
					reach = 19
				}
				if r*(math.Cos(angle)+math.Abs(math.Sin(angle))*(reach/8-1)) < reach {
					color = 0xffe69b
					if angle > 0 {
						color = 0xc78027
					}
				}
				if r < 9 {
					color = 0x4d260c
				}
				if r < 7 {
					color = 0xf7ba43
				}
				if r < 5 {
					color = 0xfff5ae
				}
			}
			c.pixel(x+i, y+j, color, light)
		}
	}
}
func drawAtlas() []byte {
	c := make(canvas, 18+4*width*height)
	c[2] = 2
	binary.LittleEndian.PutUint16(c[12:], width)
	binary.LittleEndian.PutUint16(c[14:], height)
	c[16], c[17] = 32, 8
	metal := []int{0x0e0c0b, 0x665c4d, 0xaca18a, 0x584f44, 0x393638, 0x252226, 0x131112, 0x80603c, 0xe2b773, 0x7a542c, 0x21170f, 0x0e0d0d}
	c.plate(3, 11, 760, 468, 11, 0x35302c, 7, metal...)
	c.plate(13, 21, 740, 51, 2, 0x3d3734, 20, 0x171312, 0x746354, 0x292728)
	c.plate(16, 73, 734, 393, 1, 0x332f2e, 9, 0x110e0b, 0x7d6342, 0x1b1715)
	c.plate(397, 123, 341, 331, 5, 0x292625, 6, 0x514841, 0x151313, 0x3a3430)
	for y := 122; y < 455; y++ {
		c.pixel(389, y, 0x141213, 0)
		c.pixel(390, y, 0x605445, 0)
	}
	for _, y := range []int{18, 471} {
		for _, x := range []int{12, 753} {
			c.rivet(x, y, 5)
		}
	}
	c.plate(7, 8, 251, 63, 8, 0xe9c282, 17, 0x211609, 0x935728, 0xffdb8f, 0xb17732, 0x8b5129)
	for i := 13; i < 251; i++ {
		for j := 14; j < 65; j++ {
			d := min(i-13, 250-i, j-14, 64-j)
			if d < 2 {
				continue
			}
			c.pixel(i, j, 0xf5d59b, grain(i, j)-max(0, 14-d)*4)
		}
	}
	c.crest(51, 39)
	// The right strip stores reusable surfaces. Rows are separated by gutters.
	for _, s := range []struct {
		y, h, cut, base, shine int
		rim                    []int
	}{
		{2, 58, 3, 0x231e1b, 6, []int{0x15110e, 0x716050, 0x362d24}},
		{64, 58, 3, 0x543619, 12, []int{0x23160b, 0xffce70, 0xa46927, 0x583817}},
		{126, 40, 3, 0x211e1e, 9, []int{0x120e0c, 0x514640, 0x2c2521}},
		{170, 40, 3, 0x604225, 20, []int{0x211308, 0xd7aa68, 0x785730}},
		{214, 32, 6, 0x831a11, 21, []int{0x0f0b09, 0xa48151, 0x462c1f, 0x390906, 0xb5381b}},
		{250, 34, 2, 0x191818, 4, []int{0x645344, 0x100d0b}},
		{288, 34, 3, 0x3e342b, 10, []int{0x14110f, 0x887051, 0x42362d}},
	} {
		c.plate(772, s.y, 248, s.h, s.cut, s.base, s.shine, s.rim...)
	}
	return c
}

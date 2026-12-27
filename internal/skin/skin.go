// Package skin packs the control center's artwork and controls into one
// texture. Only the Hub options component uses it.
package skin

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"image/png"
	"math"
	"sync"
)

const width, height = 1024, 512

//go:embed observatory.png
var sky []byte

var Atlas = sync.OnceValue(drawAtlas)

type canvas []byte

func blendColor(a, b int, t float64) int {
	t = max(0, min(1, t))
	out := 0
	for k := 0; k < 24; k += 8 {
		out |= int(float64(a>>k&255)*(1-t)+float64(b>>k&255)*t+.5) << k
	}
	return out
}

func offset(x, y int) int { return 18 + 4*((height-1-y)*width+x) }
func (c canvas) blend(x, y, rgb int, alpha float64) {
	if alpha <= 0 {
		return
	}
	i := offset(x, y)
	old := float64(c[i+3]) / 255 * (1 - alpha)
	a := alpha + old
	for k := 0; k < 3; k++ {
		c[i+k] = byte((float64(rgb>>(8*k)&255)*alpha+float64(c[i+k])*old)/a + .5)
	}
	c[i+3] = byte(255*a + .5)
}
func (c canvas) rect(x, y, w, h, r, top, bottom, border int) {
	for j := 0; j < h; j++ {
		fill := blendColor(top, bottom, float64(j)/float64(h))
		for i := 0; i < w; i++ {
			dx := float64(max(0, r-min(i, w-1-i)))
			dy := float64(max(0, r-min(j, h-1-j)))
			d := float64(r) + .45 - math.Hypot(dx, dy)
			rgb := fill
			if border != 0 {
				rgb = blendColor(border, fill, d-.5)
			}
			c.blend(x+i, y+j, rgb, min(1, d))
		}
	}
}

// Keep the focal point at the right of the banner and reserve a quiet
// left margin for localized headings. Average four samples per texel.
func (c canvas) panorama() {
	img, err := png.Decode(bytes.NewReader(sky))
	if err != nil {
		panic(err)
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < 244; y++ {
		for x := 0; x < width; x++ {
			bg := blendColor(0x172740, 0x10192c, float64(y)/244)
			rgb := bg
			if x >= 352 {
				var r, g, b uint32
				for j := 0; j < 2; j++ {
					for i := 0; i < 2; i++ {
						cr, cg, cb, _ := img.At(((x-352)*4+2*i+1)*w/(672*4), (4*y+2*j+1)*h/(336*4)).RGBA()
						r += cr
						g += cg
						b += cb
					}
				}
				col := int(r>>10)<<16 | int(g>>10)<<8 | int(b>>10)
				t := min(1, float64(x-352)/320)
				fade := min(1, float64(244-y)/65)
				rgb = blendColor(bg, col, t*t*(3-2*t)*fade)
			}
			c.blend(x, y, rgb, 1)
		}
	}
}

func (c canvas) copyArt(x, y, w, h int) {
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			src := offset(i*1024/w, j*244/h)
			dst := offset(x+i, y+j)
			copy(c[dst:dst+4], c[src:src+4])
		}
	}
}
func (c canvas) bar(x, y, w, h, color int) { c.rect(x, y, w, h, min(h/2, 3), color, color, 0) }
func (c canvas) miniature(x int, sidebar bool) {
	y := 335
	c.rect(x, y, 300, 168, 9, 0x101a2b, 0x0b1220, 0x324059)
	if sidebar {
		c.rect(x+2, y+2, 66, 164, 6, 0x15243a, 0x101b2b, 0)
		c.bar(x+10, y+10, 11, 10, 0x65ead6)
		c.bar(x+26, y+13, 29, 4, 0xe0f6ff)
		c.bar(x+9, y+26, 51, 9, 0x243854)
		for i := 0; i < 9; i++ {
			yy := y + 43 + i*13
			if i == 1 {
				c.bar(x+6, yy-3, 56, 12, 0x215258)
			}
			c.bar(x+12, yy, 6, 6, 0x75cfd2)
			c.bar(x+23, yy+1, 23+(i*5)%14, 3, 0x9cacbe)
		}
		x += 69
		c.copyArt(x, y+19, 228, 43)
		c.bar(x+9, y+36, 62, 5, 0xd9f7ff)
		for i := 0; i < 3; i++ {
			yy := y + 65 + i*32
			c.rect(x+9, yy, 209, 28, 4, 0x1b2b43, 0x19283e, 0)
			c.bar(x+15, yy+5, 42, 3, 0xb6cce7)
			for j := 0; j < 3; j++ {
				col := 0x344760
				if j == i {
					col = 0x28666a
				}
				c.bar(x+15+j*66, yy+13, 63, 10, col)
			}
		}
	} else {
		c.copyArt(x+3, y+4, 294, 41)
		c.rect(x+155, y+58, 135, 101, 5, 0x1d2c43, 0x15243a, 0)
		c.bar(x+164, y+67, 52, 5, 0xe0eefc)
		for i := 0; i < 4; i++ {
			c.bar(x+165, y+80+i*14, 116, 10, 0x283953)
			c.bar(x+170, y+84+i*14, 45, 2, 0x99b1d1)
		}
		c.bar(x+165, y+140, 54, 11, 0x48bdb6)
		c.bar(x+225, y+140, 55, 11, 0x334861)
		for i := 0; i < 8; i++ {
			xx, yy := x+10+i%2*71, y+58+i/2*24
			color := 0x23334b
			if i == 0 {
				color = 0x225961
			}
			c.bar(xx, yy, 67, 21, color)
			c.bar(xx+5, yy+5, 11, 11, []int{0x67dacf, 0xa597ed, 0x7dbcec, 0xe3ba78}[i%4])
			c.bar(xx+21, yy+7, 35, 3, 0xb6cde7)
			c.bar(xx+21, yy+13, 20, 2, 0x698098)
		}
		c.bar(x+14, y+19, 58, 6, 0xc8f4fe)
	}
	for i := 0; i < 5; i++ {
		yy := y + 45
		if sidebar {
			yy = y + 6
		}
		col := 0x49637d
		if i == 0 {
			col = 0x57d2c6
		}
		c.bar(x+10+i*42, yy, 35, 4, col)
	}
}

// Output a bottom-up, uncompressed BGRA texture with straight alpha.
func drawAtlas() []byte {
	c := make(canvas, 18+4*width*height)
	c[2] = 2
	binary.LittleEndian.PutUint16(c[12:], width)
	binary.LittleEndian.PutUint16(c[14:], height)
	c[16], c[17] = 32, 8
	c.panorama()
	for i := 0; i < 50+len(moreSymbols); i++ {
		c.symbol(i)
	}
	c.miniature(2, false)
	c.miniature(307, true)
	// Normal button, active, input, card, selected card, hover, accent and rail.
	for i, p := range [][3]int{
		{0x243651, 0x1b2b43, 0x3b506a}, {0x215453, 0x163946, 0x56d8c5},
		{0x0b1526, 0x101c30, 0x2c405a}, {0x1a2b44, 0x142239, 0x2b405b},
		{0x21495a, 0x173547, 0x5bdbc8}, {0x386381, 0x225162, 0x91e2de},
		{0x65e2cf, 0x44bcb8, 0x8cf2df}, {0x1c494e, 0x183446, 0x275360},
	} {
		c.rect(614+i%2*205, 333+i/2*44, 201, 40, 7, p[0], p[1], p[2])
	}
	return c
}

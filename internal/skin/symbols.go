package skin

import (
	"math"
	"strings"
)

// Each symbol occupies a 34px square in the atlas. Paths use a 24-unit
// coordinate system. IDs are stable when the packager selects a subset.
var symbols = strings.Fields(`home memory Cell Ready Bags Gear Map Pulse Auras Cast Combat Compare Currency Dialogue Encounter Finder Inventory Keys Ledger Locks Mail Market Marks Meter Missions Orders Pets Pins Plates Quests Range Rare Slots Stats Tooltip Trade Vendor Whisper World`)

// 39–49 are reserved for navigation.
var moreSymbols = strings.Fields("Bridge Cooldowns Vault Upgrade Sets Reputation Mounts Story Coords Chat")

func Symbol(id string) int {
	id = strings.TrimPrefix(id, "NSGo")
	for i, key := range symbols {
		if key == id {
			return i
		}
	}
	for i, key := range moreSymbols {
		if key == id {
			return 50 + i
		}
	}
	return 0
}

func (c canvas) symbol(id int) {
	x0, y0 := id%30*34, 248+id/30*34
	color := []int{0x74e6dc, 0xa9baff, 0x93d3ff, 0xffc88f, 0xc8abff, 0x9ee0b5}[id%6]
	if id >= 39 && id < 50 {
		color = 0x9bc1d9
	}
	// Fractional coverage keeps diagonals clean at both navigation sizes.
	stamp := func(x, y int, d float64) {
		if d < 1 {
			c.blend(x0+x, y0+y, color, math.Min(1, 1-d))
		}
	}
	circle := func(cx, cy, r float64) {
		for y := 0; y < 34; y++ {
			for x := 0; x < 34; x++ {
				d := math.Hypot(float64(x)+.5-17-(cx-12)*1.25, float64(y)+.5-17-(cy-12)*1.25)
				stamp(x, y, math.Abs(d-r*1.25)-.85)
			}
		}
	}
	line := func(p ...float64) {
		for i := 2; i < len(p); i += 2 {
			ax, ay := (p[i-2]-12)*1.25+17, (p[i-1]-12)*1.25+17
			dx, dy := (p[i]-p[i-2])*1.25, (p[i+1]-p[i-1])*1.25
			for y := 0; y < 34; y++ {
				for x := 0; x < 34; x++ {
					u, v := float64(x)+.5-ax, float64(y)+.5-ay
					t := math.Max(0, math.Min(1, (u*dx+v*dy)/(dx*dx+dy*dy)))
					stamp(x, y, math.Hypot(u-t*dx, v-t*dy)-.85)
				}
			}
		}
	}
	star := func() { line(12, 1, 14.6, 9.4, 23, 12, 14.6, 14.6, 12, 23, 9.4, 14.6, 1, 12, 9.4, 9.4, 12, 1) }
	switch id {
	case 0:
		line(3, 6, 21, 6)
		line(3, 12, 21, 12)
		line(3, 18, 21, 18)
		line(8, 3, 8, 9)
		line(16, 9, 16, 15)
		line(10, 15, 10, 21)
	case 1:
		line(5, 5, 19, 5, 19, 19, 5, 19, 5, 5)
		line(9, 9, 15, 9, 15, 15, 9, 15, 9, 9)
		for i := 8.; i <= 16; i += 4 {
			line(i, 2, i, 5)
			line(i, 19, i, 22)
			line(2, i, 5, i)
			line(19, i, 22, i)
		}
	case 2:
		circle(9, 7, 4)
		line(2, 20, 3, 16, 6, 14, 12, 14, 15, 16, 16, 20)
		line(16, 4, 19, 6, 19, 9, 16, 11)
		line(18, 14, 21, 16, 22, 20)
	case 3:
		circle(12, 12, 9)
		line(7, 12, 11, 16, 17, 8)
	case 4, 16:
		line(4, 7, 20, 7, 21, 21, 3, 21, 4, 7)
		line(8, 10, 8, 5, 10, 3, 14, 3, 16, 5, 16, 10)
		if id == 16 {
			line(8, 15, 16, 15)
		}
	case 5:
		line(12, 2, 21, 6, 20, 14, 17, 18, 12, 22, 7, 18, 4, 14, 3, 6, 12, 2)
		line(12, 6, 12, 17)
	case 6:
		line(2, 5, 9, 2, 15, 5, 22, 2, 22, 19, 15, 22, 9, 19, 2, 22, 2, 5)
		line(9, 2, 9, 19)
		line(15, 5, 15, 22)
	case 7:
		line(1, 12, 6, 12, 9, 3, 14, 21, 17, 12, 23, 12)
	case 8:
		star()
		circle(18, 5, 1)
		circle(5, 19, 1)
	case 9:
		line(13, 2, 4, 14, 11, 14, 10, 22, 21, 9, 14, 9, 16, 2, 13, 2)
	case 10:
		line(3, 3, 8, 4, 20, 20)
		line(21, 3, 16, 4, 4, 20)
		line(3, 14, 10, 20)
		line(21, 14, 14, 20)
	case 11, 35:
		line(3, 7, 20, 7, 15, 2)
		line(21, 17, 4, 17, 9, 22)
		if id == 11 {
			line(12, 10, 12, 14)
		}
	case 12, 18, 21:
		circle(12, 12, 9)
		if id == 12 {
			circle(12, 12, 5)
		} else {
			line(12, 7, 12, 13, 16, 15)
		}
	case 13, 37:
		line(3, 3, 21, 3, 21, 17, 11, 17, 5, 22, 5, 17, 3, 17, 3, 3)
		line(7, 8, 17, 8)
		line(7, 12, 13, 12)
	case 14:
		line(5, 16, 2, 13, 2, 8, 6, 3, 18, 3, 22, 8, 22, 13, 18, 16, 18, 21, 6, 21, 6, 16, 5, 16)
		circle(8, 11, 1.5)
		circle(16, 11, 1.5)
		line(12, 18, 12, 21)
	case 15, 39:
		circle(10, 10, 7)
		line(15, 15, 22, 22)
	case 17:
		circle(16, 8, 6)
		line(12, 12, 3, 21, 7, 21, 7, 18, 10, 18, 10, 15, 13, 15)
	case 19:
		line(4, 10, 20, 10, 20, 21, 4, 21, 4, 10)
		line(7, 10, 7, 6, 10, 3, 14, 3, 17, 6, 17, 10)
		line(12, 14, 12, 17)
	case 20:
		line(2, 5, 22, 5, 22, 19, 2, 19, 2, 5, 12, 13, 22, 5)
	case 22, 30:
		circle(12, 12, 8)
		line(12, 1, 12, 6)
		line(12, 18, 12, 23)
		line(1, 12, 6, 12)
		line(18, 12, 23, 12)
		if id == 30 {
			circle(12, 12, 2)
		}
	case 23, 33:
		line(4, 19, 4, 13)
		line(9, 19, 9, 8)
		line(14, 19, 14, 11)
		line(19, 19, 19, 3)
	case 24:
		line(4, 22, 4, 3, 12, 3, 14, 5, 21, 5, 21, 16, 13, 16, 11, 14, 4, 14)
	case 25, 29, 43:
		line(5, 3, 19, 3, 19, 21, 5, 21, 5, 3)
		line(9, 8, 15, 8)
		line(9, 12, 15, 12)
		line(9, 16, 12, 16)
	case 26:
		circle(5, 10, 2)
		circle(10, 5, 2)
		circle(16, 5, 2)
		circle(20, 11, 2)
		line(6, 18, 10, 12, 14, 12, 18, 18, 17, 21, 7, 21, 6, 18)
	case 27:
		circle(12, 10, 3)
		line(12, 22, 4, 12, 4, 7, 8, 3, 16, 3, 20, 7, 20, 12, 12, 22)
	case 28:
		line(2, 6, 22, 6, 22, 12, 2, 12, 2, 6)
		line(8, 17, 16, 17)
		line(14, 6, 14, 12)
	case 31:
		line(3, 9, 8, 4, 16, 4, 21, 9, 12, 21, 3, 9, 21, 9)
		line(9, 9, 12, 21, 15, 9)
	case 32, 41:
		for _, x := range []float64{3, 14} {
			for _, y := range []float64{3, 14} {
				line(x, y, x+7, y, x+7, y+7, x, y+7, x, y)
			}
		}
	case 34:
		circle(12, 12, 9)
		line(12, 11, 12, 17)
		circle(12, 7, .5)
	case 36:
		line(3, 9, 6, 3, 18, 3, 21, 9, 3, 9)
		line(5, 9, 5, 21, 19, 21, 19, 9)
		line(10, 21, 10, 14, 14, 14, 14, 21)
	case 38:
		circle(12, 12, 10)
		line(2, 12, 22, 12)
		line(12, 2, 8, 8, 8, 16, 12, 22, 16, 16, 16, 8, 12, 2)
	case 40:
		color = 0x8aeee6
		circle(12, 12, 8)
		color = 0xf2dcb0
		star()
	case 42:
		line(3, 4, 21, 4, 21, 20, 3, 20, 3, 4)
		line(9, 4, 9, 20)
	case 44:
		line(4, 4, 20, 20)
		line(20, 4, 4, 20)
	case 45:
		line(15, 5, 8, 12, 15, 19)
	case 46:
		line(9, 5, 16, 12, 9, 19)
	case 47:
		color = 0xbffdf1
		line(3, 12, 9, 18, 21, 5)
	case 48:
		line(3, 8, 12, 3, 21, 8, 12, 13, 3, 8)
		line(3, 13, 12, 18, 21, 13)
		line(3, 17, 12, 22, 21, 17)
	case 50:
		circle(6, 12, 4)
		circle(18, 12, 4)
		line(6, 12, 18, 12)
	case 51:
		circle(12, 13, 8)
		line(12, 13, 16, 9)
		line(10, 2, 14, 2)
		line(12, 2, 12, 5)
	case 52:
		line(3, 9, 6, 4, 18, 4, 21, 9, 21, 20, 3, 20, 3, 9, 21, 9)
		line(10, 9, 10, 14, 14, 14, 14, 9)
	case 53:
		line(5, 12, 12, 5, 19, 12)
		line(5, 19, 12, 12, 19, 19)
	case 54:
		line(8, 3, 12, 7, 16, 3, 22, 8, 18, 12, 16, 10, 16, 21, 8, 21, 8, 10, 6, 12, 2, 8, 8, 3)
	case 55:
		circle(12, 9, 6)
		circle(12, 9, 2)
		line(8, 14, 6, 22, 12, 19, 18, 22, 16, 14)
	case 56:
		line(5, 21, 8, 15, 5, 16, 2, 13, 10, 5, 9, 2, 15, 5, 19, 10, 21, 21, 5, 21)
		circle(11, 9, .7)
	case 57:
		line(4, 3, 19, 3, 19, 20, 4, 20, 4, 3)
		line(8, 3, 8, 20)
		line(12, 8, 16, 8)
		line(12, 12, 16, 12)
	case 58:
		circle(12, 12, 7)
		line(12, 2, 12, 8)
		line(12, 16, 12, 22)
		line(2, 12, 8, 12)
		line(16, 12, 22, 12)
	case 59:
		line(3, 4, 21, 4, 21, 16, 12, 16, 6, 21, 6, 16, 3, 16, 3, 4)
		line(7, 8, 17, 8)
		line(7, 12, 14, 12)
	case 49:
		color = 0x80e9e0
		star()
	}
}

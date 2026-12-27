package skin

import "testing"

func TestAtlas(t *testing.T) {
	c := Atlas()
	if len(c) != 18+4*width*height || c[2] != 2 || c[16] != 32 || c[17] != 8 {
		t.Fatal("invalid TGA format")
	}
	for i := 0; i < 50+len(moreSymbols); i++ {
		if i < len(symbols) && Symbol("NSGo"+symbols[i]) != i {
			t.Fatalf("wrong symbol for %s", symbols[i])
		}
		if i >= 50 && Symbol("NSGo"+moreSymbols[i-50]) != i {
			t.Fatal(i)
		}
		x, y := i%30*34, 248+i/30*34
		opaque := 0
		for j := 0; j < 34; j++ {
			for k := 0; k < 34; k++ {
				if c[offset(x+k, y+j)+3] > 127 {
					opaque++
				}
			}
		}
		if opaque < 50 || opaque > 1000 {
			t.Errorf("icon %d has %d opaque pixels", i, opaque)
		}
	}
	for i := 0; i < 8; i++ {
		x, y := 614+i%2*205, 333+i/2*44
		if c[offset(x, y)+3] != 0 || c[offset(x+100, y+20)+3] != 255 {
			t.Errorf("invalid sprite %d", i)
		}
	}
}

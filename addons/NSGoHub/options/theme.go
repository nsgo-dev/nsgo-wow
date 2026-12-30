package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Atlas coordinates follow internal/skin. Sample texel centers so that
// bilinear filtering never pulls another icon into a small button.
func crop(t V, x, y, w, h float64) {
	t.Do("SetTexCoord", (x+0.5)/1024, (x+w-0.5)/1024, (y+0.5)/512, (y+h-0.5)/512)
}
func tex(parent V, layer string, x, y, w, h float64) V {
	t := parent.Do("CreateTexture", nil, layer)
	place(t, parent, x, y, w, h)
	t.Do("SetTexture", "Interface\\AddOns\\NSGoHub_Options\\Suite.tga")
	return t
}
func setSymbol(t V, index float64) {
	row := Number(Call("math.floor", index/30))
	crop(t, (index-30*row)*34, 248+row*34, 34, 34)
}
func symbol(parent V, x, y, size, index float64) V {
	t := tex(parent, "ARTWORK", x, y, size, size)
	setSymbol(t, index)
	return t
}
func sprite(t V, index int) {
	crop(t, 614+Number(index%2)*205, 333+Number(Call("math.floor", index/2))*44, 201, 40)
}
func surface(parent V, x, y, w, h float64, index int) V {
	t := tex(parent, "BACKGROUND", x, y, w, h)
	t.Do("SetDrawLayer", "BACKGROUND", 2)
	sprite(t, index)
	return t
}
func panel(parent V, x, y, w, h float64) {
	// Stretch the solid middle independently to preserve corner radii.
	crop(tex(parent, "BACKGROUND", x, y, w, 10), 819, 377, 201, 10)
	crop(tex(parent, "BACKGROUND", x, y+10, w, h-20), 819, 387, 201, 20)
	crop(tex(parent, "BACKGROUND", x, y+h-10, w, 10), 819, 407, 201, 10)
}
func scene(parent V, x, y, w, h float64) {
	// Crop around the skyline instead of flattening the moon for short banners.
	height := Number(Call("math.min", 244, h*1024/w))
	crop(tex(parent, "BORDER", x, y, w, h), 0, (244-height)*0.32, 1024, height)
}
func box(parent V, x, y, w, h, r, g, b float64) V {
	t := parent.Do("CreateTexture", nil, "BACKGROUND")
	place(t, parent, x, y, w, h)
	t.Do("SetColorTexture", r, g, b, 1)
	return t
}
func backdrop(parent V, w, h float64) {
	box(parent, 0, 0, w, h, 0.23, 0.34, 0.46).Do("SetDrawLayer", "BACKGROUND", -4)
	box(parent, 1, 1, w-2, h-2, 0.057, 0.093, 0.158).Do("SetDrawLayer", "BACKGROUND", -3)
}
func label(parent V, font string, x, y, w, h float64, align string) V {
	t := parent.Do("CreateFontString", nil, "OVERLAY", font)
	place(t, parent, x, y, w, h)
	t.Do("SetJustifyH", align)
	t.Do("SetWordWrap", false)
	t.Do("SetShadowOffset", 0, 0)
	t.Do("SetTextColor", 0.92, 0.96, 1)
	return t
}
func ink(parent V, font string, x, y, w, h float64, align, title string) V {
	t := label(parent, font, x, y, w, h, align)
	t.Do("SetText", title)
	return t
}
func muted(t V) { t.Do("SetTextColor", 0.65, 0.74, 0.85) }
func accent(t V) {
	if themeName() == "gold" {
		t.Do("SetTextColor", 1, 0.82, 0.44)
	} else if themeName() == "violet" {
		t.Do("SetTextColor", 0.84, 0.73, 1)
	} else {
		t.Do("SetTextColor", 0.47, 0.91, 0.84)
	}
}
func paint(b V, active bool) {
	t := b.Get("caption")
	bg := b.Get("bg")
	bg.Do("Show")
	if bg.Get("SetVertexColor").Has() {
		if active && themeName() == "gold" {
			bg.Do("SetVertexColor", 1, 0.72, 0.38)
		} else if active && themeName() == "violet" {
			bg.Do("SetVertexColor", 1, 0.62, 1)
		} else {
			bg.Do("SetVertexColor", 1, 1, 1)
		}
	}
	if b.Get("rail").Has() {
		b.Get("rail").Do("SetShown", active)
		bg.Do("SetShown", active)
		sprite(bg, 7)
		if active {
			accent(t)
		} else {
			t.Do("SetTextColor", 0.76, 0.82, 0.91)
		}
	} else if b.Get("section").Has() {
		b.Get("underline").Do("SetShown", active)
		bg.Do("Hide")
		if active {
			accent(t)
		} else {
			muted(t)
		}
	} else if active {
		sprite(bg, 1)
		accent(t)
	} else {
		sprite(bg, 0)
		t.Do("SetTextColor", 0.86, 0.91, 0.98)
	}
}
func flat(parent V, x, y, w, h float64, title string, click V) V {
	b := Call("CreateFrame", "Button", nil, parent)
	place(b, parent, x, y, w, h)
	b.Set("bg", surface(b, 0, 0, w, h, 0))
	b.Set("caption", ink(b, "GameFontNormal", 4, 0, w-8, h, "CENTER", title))
	paint(b, false)
	glow := tex(b, "HIGHLIGHT", 0, 0, w, h)
	sprite(glow, 5)
	glow.Do("SetAlpha", 0.36)
	b.Set("glow", glow)
	b.Do("SetScript", "OnClick", click)
	return b
}
func utility(x, y, w float64, title string, index float64, click V) {
	b := flat(root, x, y, w, 34, title, click)
	symbol(b, 10, 8, 18, index)
	t := b.Get("caption")
	t.Do("ClearAllPoints")
	place(t, b, 31, 0, w-36, 34)
}
func toolbar(x, y, closeX, closeY float64) {
	utility(x, y, 113, L("setup"), 48, Wrap(showSetup))
	utility(x+121, y, 113, L("manage"), 41, Wrap(manage))
	utility(x+242, y, 127, L("changes"), 43, Wrap(func() { selectItem("changes") }))
	b := flat(root, closeX, closeY, 34, 34, "", Wrap(func() { root.Do("Hide") }))
	symbol(b, 7, 7, 20, 44)
}

// One direct entry in either layout. A search is always passed as
// search text. The action is selected from the local suite registry.
func bridgeLink(x, y float64) {
	button := flat(root, x, y, 146, 34, L("bridge"), Wrap(func() {
		meta := registry.Get("NSGoBridge")
		if !meta.Has() || Call("InCombatLockdown").Has() {
			return
		}
		arg := "catalog"
		if query != "" {
			arg = Cat("catalog ", query)
		}
		remember("NSGoBridge")
		root.Do("Hide")
		meta.Get("execute").Invoke(arg)
	}))
	symbol(button, 10, 7, 20, 50)
	t := button.Get("caption")
	t.Do("ClearAllPoints")
	place(t, button, 32, 0, 109, 34)
	root.Set("hub_bridge", button)
}
func brand(parent V, x, y float64) {
	symbol(parent, x, y, 48, 40)
	ink(parent, "GameFontNormalHuge", x+56, y-3, 133, 34, "LEFT", "NSGo")
	accent(ink(parent, "GameFontHighlightSmall", x+57, y+30, 140, 16, "LEFT", Cat("v", cfg.Get("version"))))
}

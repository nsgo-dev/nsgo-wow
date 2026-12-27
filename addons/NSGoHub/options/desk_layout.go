package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Each page reuses the same widgets. Keep labels outside the interactive
// hit regions so toggles, section names and read-only values stay distinct.
func position(i int, x, y, w float64) {
	b := desk.Get(i)
	b.Do("ClearAllPoints")
	place(b, desk, x, y, w, 35)
	b.Get("glow").Do("SetSize", w, 35)
	b.Get("bg").Do("SetSize", w, 35)
	t := b.Get("caption")
	t.Do("ClearAllPoints")
	place(t, b, 4, 0, w-8, 35)
}
func caption(i int, x, y, w float64, text string) {
	t := desk.Get("headings").Get(i)
	if !t.Has() {
		t = label(desk, "GameFontNormal", x, y, w, 35, "CENTER")
		desk.Get("headings").Set(i, t)
	}
	t.Do("ClearAllPoints")
	place(t, desk, x, y, w, 35)
	t.Do("SetText", text)
	accent(t)
	t.Do("Show")
}
func placeGroup(start, count int, y float64) {
	w := 552 / Number(count)
	i := 0
	for i < count {
		position(start+i, 152+Number(i)*w, y, w-8)
		i++
	}
}
func profileLayout() {
	caption(1, 22, 117, 116, L("scope"))
	placeGroup(1, 2, 117)
	caption(2, 22, 166, 116, L("presetGroup"))
	placeGroup(3, 3, 166)
	placeGroup(6, 3, 208)
	caption(3, 22, 262, 116, L("appearanceTheme"))
	placeGroup(9, 3, 262)
	caption(4, 22, 313, 116, L("gameFrames"))
	placeGroup(12, 1, 313)
	caption(5, 22, 364, 116, L("transfer"))
	placeGroup(13, 2, 364)
	caption(6, 24, 412, 672, L("importHint"))
}
func shortcutLayout() {
	caption(1, 24, 106, 331, L("favorites"))
	caption(2, 364, 106, 331, L("recent"))
	i := 1
	for i <= 16 {
		position(i, 24+Number((i-1)%2)*340, 144+Number(Call("math.floor", (i-1)/2))*39, 331)
		i++
	}
}
func bindName(key string) string {
	mod := "Shift"
	if Call("string.sub", key, 1, 1) == Wrap("c") {
		mod = "Ctrl"
	} else if Call("string.sub", key, 1, 1) == Wrap("a") {
		mod = "Alt"
	}
	side := L("leftClick")
	if Call("string.sub", key, -1) == Wrap("2") {
		side = L("rightClick")
	}
	return Cat(mod, " + ", side)
}
func editorLayout() {
	caption(1, 24, 103, 445, L("bindingGroup"))
	position(17, 480, 103, 215)
	i := 1
	for i <= 6 {
		position(i, 24+Number((i-1)%2)*340, 142+Number(Call("math.floor", (i-1)/2))*41, 331)
		i++
	}
	caption(5, 22, 342, 116, L("auraGroup"))
	placeGroup(13, 3, 342)
	caption(6, 22, 404, 116, L("spellID"))
	position(16, 152, 404, 544)
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func region(y, h float64, title string) V {
	panel(root, 239, y, 762, h)
	symbol(root, 255, y+10, 19, 49)
	return ink(root, "GameFontNormal", 281, y+10, 680, 20, "LEFT", title)
}
func turn(step int) {
	if page+step >= 0 && Number(page+step) < pages {
		page = page + step
		draw()
	}
}
func createDark() {
	shell("NSGoHubDarkPanel", 1024, 700)
	backdrop(root, 1024, 700)
	box(root, 1, 1, 214, 698, 0.045, 0.074, 0.13)
	box(root, 215, 1, 1, 698, 0.15, 0.225, 0.32)
	brand(root, 19, 14)
	workspaceBar(241, 18)
	toolbar(577, 18, 965, 18)
	searchBox()
	categories()
	i := 1
	for i <= 16 {
		b := flat(root, 13, 124+Number(i-1)*31, 190, 30, "", Wrap(choose))
		b.Set("rail", symbol(b, 165, 7, 16, 46))
		b.Set("icon", symbol(b, 9, 4, 22, 0))
		t := b.Get("caption")
		t.Do("ClearAllPoints")
		place(t, b, 41, 0, 126, 30)
		t.Do("SetJustifyH", "LEFT")
		tiles.Set(i, b)
		i++
	}
	root.Do("EnableMouseWheel", true)
	root.Do("SetScript", "OnMouseWheel", func(self V, delta float64) {
		if delta < 0 {
			turn(1)
		} else {
			turn(-1)
		}
	})
	empty = ink(root, "GameFontHighlight", 14, 301, 186, 42, "CENTER", L("empty"))
	box(root, 15, 633, 184, 1, 0.13, 0.2, 0.29)
	previous = flat(root, 15, 650, 40, 32, "", Wrap(func() { turn(-1) }))
	symbol(previous, 10, 6, 20, 45)
	next = flat(root, 160, 650, 40, 32, "", Wrap(func() { turn(1) }))
	symbol(next, 10, 6, 20, 46)
	pager = ink(root, "GameFontNormal", 58, 650, 98, 32, "CENTER", "")
	muted(pager)
	scene(root, 216, 110, 807, 149)
	bridgeLink(835, 142)
	heading = ink(root, "GameFontNormalHuge", 259, 138, 470, 42, "LEFT", "")
	hint = ink(root, "GameFontHighlight", 259, 183, 414, 48, "LEFT", "")
	hint.Do("SetTextColor", 0.8, 0.87, 0.96)
	hint.Do("SetWordWrap", true)
	root.Set("infoGroup", region(267, 105, ""))
	i = 1
	for i <= 3 {
		x := 259 + Number(i-1)*242
		line := Table()
		t := ink(root, "GameFontHighlightSmall", x, 304, 233, 19, "LEFT", "")
		muted(t)
		line.Set("text", t)
		line.Set("bg", surface(root, x, 327, 234, 30, 2))
		line.Set("value", ink(root, "GameFontHighlight", x+10, 327, 214, 30, "LEFT", ""))
		lines.Set(i, line)
		i++
	}
	root.Set("actionGroup", region(384, 133, L("options")))
	i = 1
	for i <= 12 {
		b := flat(root, 0, 0, 172, 34, "", Wrap(runControl))
		if i <= 5 {
			b.Set("mark", symbol(b, 6, 7, 20, 47))
		}
		controls.Set(i, b)
		i++
	}
	region(529, 113, L("appearance"))
	scaleSlider()
	flat(root, 567, 576, 118, 34, L("defaultScale"), Wrap(func() { adjust(root, 0) }))
	flat(root, 695, 576, 128, 34, L("center"), Wrap(func() { root.Do("ClearAllPoints"); root.Do("SetPoint", "CENTER") }))
	flat(root, 833, 576, 147, 34, L("switchClassic"), Wrap(func() { applyLayout("classic", scaleValue()) }))
	status = ink(root, "GameFontHighlightSmall", 242, 652, 746, 29, "LEFT", "")
	muted(status)
}
func darkSections() {
	root.Get("infoGroup").Do("SetText", L("overview"))
	root.Get("actionGroup").Do("SetText", L("options"))
	if selected == "NSGoCell" && registry.Get(selected).Has() {
		root.Get("infoGroup").Do("SetText", L("frames"))
		root.Get("actionGroup").Do("SetText", L("sizeGroup"))
	} else if selected == "empty" {
		root.Get("infoGroup").Do("SetText", L("filters"))
		root.Get("actionGroup").Do("SetText", L("search"))
	} else if selected == "home" {
		root.Get("actionGroup").Do("SetText", L("language"))
	} else if selected == "changes" {
		root.Get("infoGroup").Do("SetText", L("changes"))
	} else if selected == "memory" {
		root.Get("infoGroup").Do("SetText", L("memory"))
	} else {
		root.Get("infoGroup").Do("SetText", L("display"))
	}
}
func darkControl(b V, i int, highlight bool) {
	// Lay out controls by function, sharing command IDs with the classic UI.
	x := 259.0
	y := 445.0
	w := 173.0
	if selected == "NSGoCell" && registry.Get(selected).Has() {
		if i <= 6 {
			w = 114
			x = x + Number(i-1)*121
			y = 315
		} else {
			w = 234
			x = x + Number((i-7)%3)*243
			y = 426 + Number(Call("math.floor", (i-7)/3))*43
		}
	} else {
		x = x + Number((i-1)%4)*182
		if i <= 8 && registry.Get(selected).Has() && (registry.Get(selected).Get("mode1").Has() || selected == "NSGoPulse" || selected == "NSGoMap") {
			y = 426
		}
		if selected == "NSGoGear" || selected == "NSGoBags" {
			y = 426
		}
		if i >= 9 && (controls.Get(5).Do("IsShown").Has() || controls.Get(7).Do("IsShown").Has()) {
			y = 469
		}
	}
	if i <= 5 {
		b.Get("mark").Do("Hide")
	}
	alignControl(b, x, y, w, highlight)
}

// Preview the percentage while dragging. Resize on release so the track
// does not move underneath the cursor.
func scaleSlider() {
	ink(root, "GameFontNormal", 259, 568, 182, 20, "LEFT", L("size"))
	root.Set("scaleText", ink(root, "GameFontHighlight", 441, 568, 86, 20, "RIGHT", ""))
	slider := Call("CreateFrame", "Slider", nil, root)
	root.Set("zoom", slider)
	place(slider, root, 259, 590, 268, 20)
	slider.Do("SetOrientation", "HORIZONTAL")
	slider.Do("SetMinMaxValues", 75, 130)
	slider.Do("SetValueStep", 5)
	slider.Do("SetObeyStepOnDrag", true)
	box(slider, 0, 8, 268, 4, 0.22, 0.34, 0.46)
	slider.Set("progress", box(slider, 0, 8, 122, 4, 0.32, 0.8, 0.76))
	thumb := slider.Do("CreateTexture", nil, "OVERLAY")
	thumb.Do("SetSize", 12, 16)
	thumb.Do("SetColorTexture", 0.65, 1, 0.92, 1)
	slider.Do("SetThumbTexture", thumb)
	slider.Do("SetScript", "OnValueChanged", func(self V, n float64) {
		self.Get("progress").Do("SetWidth", 6+(n-75)*256/55)
		self.Do("GetParent").Get("scaleText").Do("SetText", Format("%d%%", n))
	})
	slider.Do("SetScript", "OnMouseUp", func(self V) {
		if !Call("InCombatLockdown").Has() {
			ensurePrefs().Set("hubScale", self.Do("GetValue"))
		}
		sizePanel()
	})
	ink(root, "GameFontHighlightSmall", 259, 611, 70, 18, "LEFT", "75%")
	ink(root, "GameFontHighlightSmall", 457, 611, 70, 18, "RIGHT", "130%")
}

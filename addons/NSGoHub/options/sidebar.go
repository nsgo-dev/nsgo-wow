package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// The sidebar uses only solid colors and game fonts. The classic atlas
// stays unloaded until a player actually opens the classic layout.
func box(parent V, x, y, w, h, r, g, b float64) V {
	t := parent.Do("CreateTexture", nil, "BACKGROUND")
	place(t, parent, x, y, w, h)
	t.Do("SetColorTexture", r, g, b, 1)
	return t
}
func ink(parent V, font string, x, y, w, h float64, align, title string) V {
	t := label(parent, font, x, y, w, h, align)
	t.Do("SetTextColor", 0.96, 0.79, 0.29)
	t.Do("SetText", title)
	return t
}
func paint(b V, active bool) {
	if active {
		b.Get("edge").Do("SetColorTexture", 0.97, 0.77, 0.17, 1)
		b.Get("fill").Do("SetColorTexture", 0.225, 0.18, 0.075, 1)
		b.Get("caption").Do("SetTextColor", 1, 0.96, 0.85)
	} else {
		b.Get("edge").Do("SetColorTexture", 0.022, 0.022, 0.025, 1)
		b.Get("fill").Do("SetColorTexture", 0.105, 0.105, 0.115, 1)
		b.Get("caption").Do("SetTextColor", 0.96, 0.79, 0.29)
	}
}
func flat(parent V, x, y, w, h float64, title string, click V) V {
	b := Call("CreateFrame", "Button", nil, parent)
	place(b, parent, x, y, w, h)
	edge := b.Do("CreateTexture", nil, "BACKGROUND")
	edge.Do("SetAllPoints")
	b.Set("edge", edge)
	fill := b.Do("CreateTexture", nil, "BORDER")
	fill.Do("SetPoint", "TOPLEFT", b, "TOPLEFT", 1, -1)
	fill.Do("SetPoint", "BOTTOMRIGHT", b, "BOTTOMRIGHT", -1, 1)
	b.Set("fill", fill)
	b.Set("caption", ink(b, "GameFontNormal", 4, 0, w-8, h, "CENTER", title))
	paint(b, false)
	glow := b.Do("CreateTexture", nil, "HIGHLIGHT")
	glow.Do("SetAllPoints")
	glow.Do("SetColorTexture", 1, 0.79, 0.18, 0.13)
	b.Do("SetScript", "OnClick", click)
	return b
}
func region(y, h float64, title string) V {
	box(root, 211, y, 741, h, 0.026, 0.026, 0.03)
	box(root, 212, y+1, 739, h-2, 0.055, 0.055, 0.062)
	return ink(root, "GameFontNormal", 227, y+7, 693, 20, "LEFT", title)
}
func turn(step int) {
	if page+step >= 0 && Number(page+step) < pages {
		page = page + step
		draw()
	}
}
func createDark() {
	shell("NSGoHubDarkPanel", 972, 620)
	box(root, 0, 0, 972, 620, 0.013, 0.013, 0.016)
	box(root, 2, 2, 968, 616, 0.078, 0.078, 0.086)
	box(root, 2, 2, 190, 616, 0.046, 0.046, 0.053)
	box(root, 192, 2, 1, 616, 0.008, 0.008, 0.01)
	box(root, 2, 2, 968, 2, 0.91, 0.7, 0.17)
	box(root, 193, 54, 776, 1, 0.012, 0.012, 0.016)
	ink(root, "GameFontNormalHuge", 13, 9, 168, 38, "CENTER", "|cfff5f5f5NS|r|cff39a3ecGo|r")
	ink(root, "GameFontHighlightSmall", 9, 46, 175, 19, "CENTER", L("suite"))
	ink(root, "GameFontNormal", 211, 14, 108, 30, "LEFT", Cat("NSGo   v", cfg.Get("version")))
	flat(root, 330, 15, 110, 30, L("setup"), Wrap(showSetup))
	flat(root, 444, 15, 110, 30, L("manage"), Wrap(manage))
	flat(root, 558, 15, 116, 30, L("changes"), Wrap(func() { selectItem("changes") }))
	flat(root, 921, 15, 31, 30, "×", Wrap(func() { root.Do("Hide") }))
	searchBox()
	categories()
	i := 1
	for i <= 16 {
		b := flat(root, 9, 73+Number(i-1)*30, 175, 28, "", Wrap(choose))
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
	empty = ink(root, "GameFontHighlight", 10, 245, 173, 42, "CENTER", L("empty"))
	previous = flat(root, 9, 574, 46, 30, "<", Wrap(func() { turn(-1) }))
	next = flat(root, 138, 574, 46, 30, ">", Wrap(func() { turn(1) }))
	pager = ink(root, "GameFontNormal", 56, 574, 81, 30, "CENTER", "")
	heading = ink(root, "GameFontNormalLarge", 216, 112, 721, 29, "LEFT", "")
	hint = ink(root, "GameFontHighlight", 216, 142, 720, 36, "LEFT", "")
	hint.Do("SetTextColor", 0.78, 0.78, 0.8)
	hint.Do("SetWordWrap", true)
	root.Set("infoGroup", region(191, 98, ""))
	i = 1
	for i <= 3 {
		x := 227 + Number(i-1)*238
		line := Table()
		line.Set("text", ink(root, "GameFontNormal", x, 220, 229, 20, "LEFT", ""))
		line.Set("bg", box(root, x, 242, 229, 30, 0.12, 0.12, 0.13))
		value := ink(root, "GameFontHighlight", x+8, 242, 213, 30, "LEFT", "")
		value.Do("SetTextColor", 0.94, 0.94, 0.95)
		line.Set("value", value)
		lines.Set(i, line)
		i++
	}
	root.Set("actionGroup", region(302, 143, L("options")))
	i = 1
	for i <= 12 {
		b := flat(root, 0, 0, 172, 34, "", Wrap(runControl))
		if i <= 5 {
			check := b.Do("CreateTexture", nil, "ARTWORK")
			place(check, b, 7, 10, 14, 14)
			check.Do("SetColorTexture", 0.02, 0.02, 0.02, 1)
			b.Set("check", check)
			mark := b.Do("CreateTexture", nil, "OVERLAY")
			place(mark, b, 9, 12, 10, 10)
			mark.Do("SetColorTexture", 0.97, 0.77, 0.17, 1)
			b.Set("mark", mark)
		}
		controls.Set(i, b)
		i++
	}
	region(458, 104, L("appearance"))
	scaleSlider()
	flat(root, 520, 502, 120, 34, L("defaultScale"), Wrap(func() { adjust(root, 0) }))
	flat(root, 647, 502, 131, 34, L("center"), Wrap(func() { root.Do("ClearAllPoints"); root.Do("SetPoint", "CENTER") }))
	flat(root, 785, 502, 150, 34, L("switchClassic"), Wrap(func() { applyLayout("classic", scaleValue()) }))
	status = ink(root, "GameFontHighlightSmall", 216, 574, 719, 28, "LEFT", "")
	status.Do("SetTextColor", 0.65, 0.66, 0.69)
}
func darkSections() {
	root.Get("infoGroup").Do("SetText", L("overview"))
	root.Get("actionGroup").Do("SetText", L("options"))
	if selected == "NSGoCell" && registry.Get(selected).Has() {
		root.Get("infoGroup").Do("SetText", L("frames"))
		root.Get("actionGroup").Do("SetText", L("sizeGroup"))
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
	x := 227.0
	y := 348.0
	w := 172.0
	if selected == "NSGoCell" && registry.Get(selected).Has() {
		if i <= 6 {
			w = 113
			x = x + Number(i-1)*119
			y = 229
		} else {
			w = 229
			x = x + Number((i-7)%3)*238
			y = 341 + Number(Call("math.floor", (i-7)/3))*44
		}
	} else {
		index := (i - 1) % 4
		x = x + Number(index)*179
		if i >= 9 && i <= 12 && controls.Get(5).Do("IsShown").Has() {
			y = 389
		}
	}
	b.Do("ClearAllPoints")
	place(b, root, x, y, w, 34)
	if i <= 5 {
		b.Get("check").Do("Hide")
		b.Get("mark").Do("Hide")
	}
	b.Get("caption").Do("ClearAllPoints")
	place(b.Get("caption"), b, 4, 0, w-8, 34)
	b.Get("caption").Do("SetJustifyH", "CENTER")
	paint(b, highlight)
	b.Do("Show")
}

// Preview the percentage while dragging. Resize on release so the track
// does not move underneath the cursor.
func scaleSlider() {
	ink(root, "GameFontNormal", 227, 490, 182, 20, "LEFT", L("size"))
	root.Set("scaleText", ink(root, "GameFontHighlight", 409, 490, 86, 20, "RIGHT", ""))
	slider := Call("CreateFrame", "Slider", nil, root)
	root.Set("zoom", slider)
	place(slider, root, 227, 513, 268, 20)
	slider.Do("SetOrientation", "HORIZONTAL")
	slider.Do("SetMinMaxValues", 75, 130)
	slider.Do("SetValueStep", 5)
	slider.Do("SetObeyStepOnDrag", true)
	box(slider, 0, 5, 268, 10, 0.16, 0.16, 0.17)
	thumb := slider.Do("CreateTexture", nil, "OVERLAY")
	thumb.Do("SetSize", 12, 16)
	thumb.Do("SetColorTexture", 0.98, 0.76, 0.14, 1)
	slider.Do("SetThumbTexture", thumb)
	slider.Do("SetScript", "OnValueChanged", func(self V, n float64) {
		self.Do("GetParent").Get("scaleText").Do("SetText", Format("%d%%", n))
	})
	slider.Do("SetScript", "OnMouseUp", func(self V) {
		if !Call("InCombatLockdown").Has() {
			World.Get("NSGoRuntimeDB").Set("hubScale", self.Do("GetValue"))
		}
		sizePanel()
	})
	ink(root, "GameFontHighlightSmall", 227, 534, 70, 18, "LEFT", "75%")
	ink(root, "GameFontHighlightSmall", 425, 534, 70, 18, "RIGHT", "130%")
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func place(widget, parent V, x, y, w, h float64) {
	widget.Do("SetSize", w, h)
	widget.Do("SetPoint", "TOPLEFT", parent, "TOPLEFT", x, -y)
}
func skin(widget V, offset, h float64) {
	widget.Do("SetTexCoord", 772.5/1024, 1019.5/1024, (offset+0.5)/512, (offset+h-0.5)/512)
}
func surface(parent V, x, y, w, h, offset, sourceH float64) V {
	tex := parent.Do("CreateTexture", nil, "BACKGROUND")
	place(tex, parent, x, y, w, h)
	tex.Do("SetTexture", "Interface\\AddOns\\NSGoHub_Options\\Suite.tga")
	if offset == 0 {
		tex.Do("SetTexCoord", 0, 0.75, 0, 480.0/512)
	} else {
		skin(tex, offset, sourceH)
	}
	return tex
}
func label(parent V, font string, x, y, w, h float64, align string) V {
	t := parent.Do("CreateFontString", nil, "OVERLAY", font)
	place(t, parent, x, y, w, h)
	t.Do("SetJustifyH", align)
	t.Do("SetWordWrap", false)
	t.Do("SetTextColor", 1, 0.84, 0.52)
	return t
}
func button(x, y, w, h float64, title string, offset, sourceH float64, click V) V {
	b := Call("CreateFrame", "Button", nil, root)
	place(b, root, x, y, w, h)
	b.Set("bg", surface(b, 0, 0, w, h, offset, sourceH))
	t := label(b, "GameFontNormal", 4, 0, w-8, h, "CENTER")
	t.Do("SetText", title)
	b.Set("caption", t)
	glow := b.Do("CreateTexture", nil, "HIGHLIGHT")
	glow.Do("SetAllPoints")
	glow.Do("SetColorTexture", 1, 0.74, 0.23, 0.16)
	b.Do("SetScript", "OnClick", click)
	return b
}
func tile(x, y float64) V {
	b := button(x, y, 168, 58, "", 2, 58, Wrap(choose))
	t := b.Get("caption")
	t.Do("ClearAllPoints")
	place(t, b, 54, 6, 110, 24)
	t.Do("SetJustifyH", "LEFT")
	small := label(b, "GameFontHighlightSmall", 54, 29, 108, 19, "LEFT")
	small.Do("SetTextColor", 0.77, 0.71, 0.62)
	b.Set("hint", small)
	icon := b.Do("CreateTexture", nil, "ARTWORK")
	place(icon, b, 9, 10, 38, 38)
	b.Set("icon", icon)
	return b
}
func searchBox() {
	x := 571.0
	y := 29.0
	w := 134.0
	if dark {
		x = 686
		y = 15
		w = 225
		box(root, x, y, w, 30, 0.115, 0.115, 0.12)
	} else {
		surface(root, x, y, w, 31, 250, 34)
	}
	search = Call("CreateFrame", "EditBox", nil, root)
	place(search, root, x+8, y, w-40, 30)
	search.Do("SetFontObject", "GameFontHighlight")
	search.Do("SetAutoFocus", false)
	search.Do("SetMaxLetters", 40)
	placeholder = label(root, "GameFontHighlight", x+8, y, w-39, 30, "LEFT")
	placeholder.Do("SetTextColor", 0.64, 0.58, 0.5)
	placeholder.Do("SetText", L("search"))
	clearText := Wrap(func() { search.Do("SetText", ""); search.Do("ClearFocus") })
	var clear V
	if dark {
		clear = flat(root, x+w-28, y+2, 26, 26, "×", clearText)
	} else {
		clear = button(x+w-29, y+2, 27, 27, "×", 288, 34, clearText)
	}
	root.Set("clearSearch", clear)
	clear.Do("Hide")
	search.Do("SetScript", "OnTextChanged", func(self V) {
		value := Text(Call("string.lower", self.Do("GetText")))
		placeholder.Do("SetShown", value == "")
		clear.Do("SetShown", value != "")
		if value == query {
			return
		}
		query = value
		if selected == "changes" {
			selected = ""
		}
		page = 0
		draw()
	})
	search.Do("SetScript", "OnEscapePressed", func(self V) { self.Do("SetText", ""); self.Do("ClearFocus") })
	search.Do("SetScript", "OnEnterPressed", func(self V) { self.Do("ClearFocus") })
}
func shell(name string, w, h float64) {
	root = Call("CreateFrame", "Frame", name, World.Get("UIParent"))
	root.Do("SetSize", w, h)
	root.Do("SetFrameStrata", "DIALOG")
	root.Do("SetPoint", "CENTER")
	root.Do("SetClampedToScreen", true)
	root.Do("SetMovable", true)
	root.Do("EnableMouse", true)
	root.Do("RegisterForDrag", "LeftButton")
	root.Do("SetScript", "OnDragStart", func(self V) { self.Do("StartMoving") })
	root.Do("SetScript", "OnDragStop", func(self V) { self.Do("StopMovingOrSizing") })
	if World.Get("UISpecialFrames").Has() {
		Call("table.insert", World.Get("UISpecialFrames"), name)
	}
}
func create() {
	shell("NSGoHubPanel", 768, 480)
	surface(root, 0, 0, 768, 480, 0, 0)
	title := label(root, "GameFontNormalLarge", 90, 16, 160, 46, "CENTER")
	title.Do("SetTextColor", 0.24, 0.115, 0.035)
	title.Do("SetShadowOffset", 0, 0)
	title.Do("SetText", L("suite"))
	button(267, 29, 96, 31, L("changes"), 214, 32, Wrap(func() { selectItem("changes") }))
	button(368, 29, 98, 31, L("manage"), 214, 32, Wrap(manage))
	button(469, 29, 96, 31, L("setup"), 214, 32, Wrap(showSetup))
	button(712, 28, 33, 32, "|cffffe2c4×|r", 214, 32, Wrap(func() { root.Do("Hide") }))
	searchBox()
	categories()
	i := 1
	for i <= 8 {
		col := (i - 1) % 2
		row := Number(Call("math.floor", (i-1)/2))
		tiles.Set(i, tile(29+Number(col)*179, 129+70*row))
		i++
	}
	empty = label(root, "GameFontHighlight", 28, 210, 346, 36, "CENTER")
	empty.Do("SetText", L("empty"))
	previous = button(38, 415, 98, 30, L("prev"), 288, 34, Wrap(func() {
		if page > 0 {
			page--
			draw()
		}
	}))
	next = button(267, 415, 98, 30, L("next"), 288, 34, Wrap(func() {
		if Number(page+1) < pages {
			page++
			draw()
		}
	}))
	pager = label(root, "GameFontNormal", 139, 415, 126, 30, "CENTER")
	heading = label(root, "GameFontNormalLarge", 414, 132, 309, 30, "LEFT")
	hint = label(root, "GameFontHighlightSmall", 414, 161, 311, 35, "LEFT")
	hint.Do("SetWordWrap", true)
	hint.Do("SetTextColor", 0.82, 0.77, 0.69)
	i = 1
	for i <= 3 {
		y := 202 + Number(i-1)*52
		line := Table()
		line.Set("text", label(root, "GameFontNormal", 414, y, 308, 19, "LEFT"))
		line.Set("bg", surface(root, 413, y+20, 310, 29, 250, 34))
		value := label(root, "GameFontHighlight", 422, y+20, 292, 29, "LEFT")
		value.Do("SetTextColor", 0.93, 0.91, 0.86)
		line.Set("value", value)
		lines.Set(i, line)
		i++
	}
	i = 1
	for i <= 12 {
		x := 414 + Number((i-1)%2)*157
		y := 202 + Number(Call("math.floor", (i-1)/2))*36
		if i >= 9 {
			y = y + 12
		}
		controls.Set(i, button(x, y, 151, 31, "", 288, 34, Wrap(runControl)))
		i++
	}
	status = label(root, "GameFontHighlightSmall", 414, 427, 310, 22, "LEFT")
	status.Do("SetTextColor", 0.84, 0.76, 0.61)
}

func categories() {
	tab(1, L("all"), "")
	tab(2, L("combatTab"), "Combat")
	tab(3, L("group"), "Group")
	tab(4, L("daily"), "Daily")
	tab(5, L("mapTab"), "Map")
	tab(6, L("ui"), "UI")
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func place(widget, parent V, x, y, w, h float64) {
	widget.Do("SetSize", w, h)
	widget.Do("SetPoint", "TOPLEFT", parent, "TOPLEFT", x, -y)
}
func tile(x, y float64) V {
	b := flat(root, x, y, 205, 74, "", Wrap(choose))
	t := b.Get("caption")
	t.Do("ClearAllPoints")
	place(t, b, 62, 11, 138, 25)
	t.Do("SetJustifyH", "LEFT")
	small := label(b, "GameFontHighlightSmall", 62, 37, 136, 22, "LEFT")
	muted(small)
	b.Set("hint", small)
	b.Set("icon", symbol(b, 14, 18, 38, 0))
	return b
}
func searchBox() {
	x := 28.0
	y := 82.0
	w := 234.0
	if dark {
		x = 15
		y = 78
		w = 186
	}
	surface(root, x, y, w, 34, 2).Do("SetDrawLayer", "ARTWORK")
	symbol(root, x+9, y+7, 20, 39)
	search = Call("CreateFrame", "EditBox", nil, root)
	place(search, root, x+34, y, w-64, 34)
	search.Do("SetFontObject", "GameFontHighlight")
	search.Do("SetAutoFocus", false)
	search.Do("SetMaxLetters", 40)
	placeholder = label(root, "GameFontHighlight", x+34, y, w-39, 34, "LEFT")
	muted(placeholder)
	placeholder.Do("SetText", L("search"))
	clearText := Wrap(func() { search.Do("SetText", ""); search.Do("ClearFocus") })
	clear := flat(root, x+w-30, y+4, 26, 26, "×", clearText)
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
	shell("NSGoHubPanel", 900, 598)
	backdrop(root, 900, 598)
	scene(root, 1, 1, 898, 135)
	brand(root, 24, 18)
	ink(root, "GameFontNormalLarge", 193, 22, 295, 40, "LEFT", L("suite"))
	toolbar(275, 82, 848, 16)
	searchBox()
	categories()
	i := 1
	for i <= 8 {
		tiles.Set(i, tile(24+Number((i-1)%2)*216, 199+Number(Call("math.floor", (i-1)/2))*84))
		i++
	}
	empty = ink(root, "GameFontHighlight", 24, 340, 420, 40, "CENTER", L("empty"))
	previous = flat(root, 24, 544, 106, 33, L("prev"), Wrap(func() { turn(-1) }))
	next = flat(root, 339, 544, 106, 33, L("next"), Wrap(func() { turn(1) }))
	pager = label(root, "GameFontNormal", 140, 544, 189, 33, "CENTER")
	muted(pager)
	panel(root, 464, 199, 412, 378)
	heading = label(root, "GameFontNormalLarge", 486, 214, 367, 30, "LEFT")
	hint = label(root, "GameFontHighlightSmall", 486, 247, 367, 37, "LEFT")
	hint.Do("SetWordWrap", true)
	muted(hint)
	i = 1
	for i <= 3 {
		y := 295 + Number(i-1)*51
		ln := Table()
		t := label(root, "GameFontNormal", 486, y, 367, 19, "LEFT")
		accent(t)
		ln.Set("text", t)
		ln.Set("bg", surface(root, 486, y+19, 367, 28, 2))
		ln.Set("value", label(root, "GameFontHighlight", 496, y+19, 347, 28, "LEFT"))
		lines.Set(i, ln)
		i++
	}
	i = 1
	for i <= 12 {
		controls.Set(i, flat(root, 0, 0, 178, 34, "", Wrap(runControl)))
		i++
	}
	status = label(root, "GameFontHighlightSmall", 486, 543, 368, 25, "LEFT")
	muted(status)
}
func categories() {
	tab(1, L("all"), "")
	tab(2, L("combatTab"), "Combat")
	tab(3, L("group"), "Group")
	tab(4, L("daily"), "Daily")
	tab(5, L("mapTab"), "Map")
	tab(6, L("ui"), "UI")
}

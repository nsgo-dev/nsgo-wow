package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var catalog V
var registry = World.Get("NSGoWoW").Get("registry")
var root V
var rows V
var footer V
var page = 0.0

func button(title string, x, y, w float64) V {
	b := Call("CreateFrame", "Button", nil, root, "UIPanelButtonTemplate")
	b.Do("SetSize", w, 24)
	b.Do("SetPoint", "TOPLEFT", x, y)
	b.Do("SetText", title)
	return b
}
func label(font string, x, y float64) V {
	l := root.Do("CreateFontString", nil, "OVERLAY", font)
	l.Do("SetPoint", "TOPLEFT", x, y)
	l.Do("SetTextColor", 0.9, 0.94, 1)
	return l
}
func draw() {
	n := Number(catalog.Get("count"))
	i := 1.0
	for i <= 8 {
		row := rows.Get(i)
		id := catalog.Get(Text(page*8 + i))
		meta := registry.Get(id)
		row.Get("name").Do("SetText", "")
		row.Get("hint").Do("SetText", "")
		b := row.Get("open")
		b.Do("SetShown", meta.Has())
		if meta.Has() {
			row.Get("name").Do("SetText", Format("|cff62dfc0%s|r    %s", meta.Get("category"), meta.Get("title")))
			row.Get("hint").Do("SetText", Cat("/", meta.Get("command")))
			b.Set("plugin", meta)
		} else if id.Has() {
			row.Get("name").Do("SetText", Cat("|cff8798aa", id, "    ", L("unloaded"), "|r"))
		}
		i++
	}
	footer.Do("SetText", Format(L("footer"), n, page+1))
}
func open(self V) {
	meta := self.Get("plugin")
	root.Do("Hide")
	meta.Get("execute").Invoke(meta.Get("action"))
}
func create() {
	root = World.Get("NSGoWoW").Get("panel").Invoke(440, 388)
	root.Do("SetPoint", "CENTER")
	root.Do("SetFrameStrata", "DIALOG")
	label("GameFontNormalLarge", 20, -20).Do("SetText", Cat("|cff62dfc0NSGo|r   ", L("title")))
	button(L("close"), 362, -14, 60).Do("SetScript", "OnClick", func() { root.Do("Hide") })
	rows = Table()
	i := 1.0
	for i <= 8 {
		y := -58 - (i-1)*36
		row := Table()
		row.Set("name", label("GameFontNormal", 20, y))
		row.Set("hint", label("GameFontHighlightSmall", 227, y))
		b := button(L("open"), 346, y+5, 76)
		b.Do("SetScript", "OnClick", open)
		row.Set("open", b)
		rows.Set(i, row)
		i++
	}
	footer = label("GameFontHighlightSmall", 20, -355)
	button(L("prev"), 280, -348, 70).Do("SetScript", "OnClick", func() {
		if page > 0 {
			page--
			draw()
		}
	})
	button(L("next"), 352, -348, 70).Do("SetScript", "OnClick", func() {
		if (page+1)*8 < Number(catalog.Get("count")) {
			page++
			draw()
		}
	})
}
func toggle(list V) {
	catalog = list
	if root.Has() && root.Do("IsShown").Has() {
		root.Do("Hide")
		return
	}
	if !root.Has() {
		create()
	}
	draw()
	root.Do("Show")
	return
}
func main() { World.Set(Name, toggle) }

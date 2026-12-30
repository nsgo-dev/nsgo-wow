package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")
var registry = suite.Get("registry")
var dock V

func db() V { return suite.Get("db").Invoke(Name) }

func index(id, mode V) int {
	list := db()
	i := 1
	for list.Get(i).Has() {
		e := list.Get(i)
		if e.Get("id") == id && e.Get("mode") == mode {
			return i
		}
		i++
	}
	return 0
}

// Saved buttons only resolve to a currently registered module and mode.
// Commands and arguments from the search box are never executed.
func launch(id, mode V) {
	m := registry.Get(id)
	if !m.Has() || id == Wrap(Name) || Call("InCombatLockdown").Has() {
		return
	}
	if !m.Get("mode1").Has() {
		if id == Wrap("NSGoCell") {
			m.Get("execute").Invoke("20")
		} else if id == Wrap("NSGoPulse") {
			m.Get("execute").Invoke("stats")
		} else {
			m.Get("execute").Invoke("")
		}
		return
	}
	i := 1
	for i <= 5 {
		if mode.Has() && m.Get(Cat("mode", i)) == mode {
			m.Get("execute").Invoke(mode)
			return
		}
		i++
	}
}
func label(m, mode V) string {
	if m.Get("mode1").Has() {
		return Text(m.Get("messages").Get(mode))
	}
	if m.Get("id") == Wrap("NSGoCell") {
		return L("preview")
	}
	if m.Get("id") == Wrap("NSGoPulse") {
		return L("stats")
	}
	return L("launch")
}
func button(i int) V {
	b := Call("CreateFrame", "Button", nil, dock)
	b.Do("SetPoint", "TOPLEFT", 12+Number(i-1)*86, -6)
	b.Do("SetSize", 82, 44)
	icon := b.Do("CreateTexture", nil, "ARTWORK")
	icon.Do("SetPoint", "TOP", 0, 0)
	icon.Do("SetSize", 23, 23)
	b.Set("icon", icon)
	t := b.Do("CreateFontString", nil, "OVERLAY", "GameFontHighlightSmall")
	t.Do("SetPoint", "BOTTOM", 0, 0)
	t.Do("SetSize", 82, 19)
	t.Do("SetWordWrap", false)
	b.Set("title", t)
	hover := b.Do("CreateTexture", nil, "HIGHLIGHT")
	hover.Do("SetAllPoints")
	hover.Do("SetColorTexture", 0.25, 0.9, 0.8, 0.2)
	b.Do("SetScript", "OnClick", func(self V) { launch(self.Get("id"), self.Get("mode")) })
	return b
}
func available(e V) bool {
	id := e.Get("id")
	m := registry.Get(id)
	if !m.Has() || id == Wrap(Name) {
		return false
	}
	if !m.Get("mode1").Has() {
		return e.Get("mode") == Wrap("")
	}
	i := 1
	for i <= 5 && m.Get(Cat("mode", i)).Has() {
		if m.Get(Cat("mode", i)) == e.Get("mode") {
			return true
		}
		i++
	}
	return false
}
func restore() {
	list := db()
	if !list.Get(1).Has() {
		list.Set("restore", nil)
		if dock.Has() {
			dock.Do("Hide")
		}
		return
	}
	list.Set("restore", true)
	if !dock.Has() {
		dock = suite.Get("panel").Invoke(108, 56)
		dock.Do("SetPoint", "TOP", 0, -54)
		dock.Do("SetScript", "OnDragStop", func(self V) {
			self.Do("StopMovingOrSizing")
			list.Set("left", self.Do("GetLeft"))
			list.Set("bottom", self.Do("GetBottom"))
		})
		if list.Get("left").Has() && list.Get("bottom").Has() {
			dock.Do("ClearAllPoints")
			dock.Do("SetPoint", "BOTTOMLEFT", World.Get("UIParent"), "BOTTOMLEFT", list.Get("left"), list.Get("bottom"))
		}
		suite.Set("quickDock", dock)
	}
	i := 1
	visible := 0
	for i <= 8 {
		e := list.Get(i)
		if e.Has() && available(e) {
			m := registry.Get(e.Get("id"))
			visible++
			if !dock.Get(visible).Has() {
				dock.Set(visible, button(visible))
			}
			b := dock.Get(visible)
			b.Set("id", e.Get("id"))
			b.Set("mode", e.Get("mode"))
			b.Get("icon").Do("SetTexture", Cat("Interface\\Icons\\", m.Get("icon")))
			title := Text(m.Get("messages").Get("caption"))
			if m.Get("mode1").Has() {
				title = label(m, e.Get("mode"))
			}
			b.Get("title").Do("SetText", title)
			b.Do("Show")
		}
		i++
	}
	i = visible + 1
	for i <= 8 && dock.Get(i).Has() {
		dock.Get(i).Do("Hide")
		i++
	}
	dock.Do("SetWidth", 20+visible*86)
	dock.Do("SetShown", visible > 0)
}
func entry(b, id, mode V) {
	m := registry.Get(id)
	if !m.Has() || id == Wrap(Name) {
		return
	}
	caption := m.Get("messages").Get("caption")
	action := label(m, mode)
	terms := Cat(caption, " ", action, " /", m.Get("command"), " ", mode, " ", id)
	if !suite.Get("matches").Invoke(terms, b.Get("query")).Has() {
		return
	}
	key := Table()
	key.Set("id", id)
	key.Set("mode", mode)
	text := action
	if b.Get("choice") == Wrap(2) {
		text = L("add")
		if index(id, mode) > 0 {
			text = L("remove")
		}
		caption = Wrap(Cat(caption, " · ", action))
	} else if b.Get("choice") == Wrap(3) {
		caption = Wrap(Cat(caption, " · ", action))
		text = L("close")
		if b.Get("mode") == Wrap("pinned") {
			text = L("first")
		}
	}
	b.Get("row").Invoke(caption, text, key)
	b.Get("icon").Invoke(Cat("Interface\\Icons\\", m.Get("icon")))
}
func render(b V, mode string) {
	i := 1
	if mode == "pinned" {
		list := db()
		labels := Table()
		labels.Set(1, L("option1"))
		labels.Set(2, L("remove"))
		labels.Set(3, L("first"))
		b.Set("filterLabels", labels)
		for i <= 8 && list.Get(i).Has() {
			e := list.Get(i)
			if available(e) {
				entry(b, e.Get("id"), e.Get("mode"))
			} else {
				name := Cat(e.Get("id"), " · ", e.Get("mode"))
				if suite.Get("matches").Invoke(name, b.Get("query")).Has() {
					value := L("unavailable")
					if b.Get("choice") == Wrap(2) {
						value = L("remove")
					}
					b.Get("row").Invoke(name, value, e)
				}
			}
			i++
		}
		b.Set("filterHint", Format(L("count"), i-1))
		return
	}
	order := suite.Get("order")
	for order.Get(i).Has() {
		id := order.Get(i)
		m := registry.Get(id)
		win := suite.Get("windows").Get(id)
		if mode == "open" || b.Get("choice") == Wrap(3) {
			if win.Has() {
				entry(b, id, win.Get("mode"))
			}
		} else if mode == "catalog" && m.Get("mode1").Has() {
			j := 1
			for j <= 5 && m.Get(Cat("mode", j)).Has() {
				entry(b, id, m.Get(Cat("mode", j)))
				j++
			}
		} else {
			first := m.Get("mode1")
			if !first.Has() {
				first = Wrap("")
			}
			entry(b, id, first)
		}
		i++
	}
}
func pick(e V, mode string, b V) {
	id := e.Get("id")
	arg := e.Get("mode")
	if mode == "pinned" && b.Get("choice") != Wrap(2) {
		if !available(e) {
			Call("print", L("unavailable"))
			return
		}
		if b.Get("choice") == Wrap(3) {
			n := index(id, arg)
			if n > 1 {
				list := db()
				prior := list.Get(n)
				Call("table.remove", list, n)
				Call("table.insert", list, 1, prior)
				restore()
			}
			return
		}
	}
	if b.Get("choice") == Wrap(2) {
		list := db()
		n := index(id, arg)
		if n > 0 {
			Call("table.remove", list, n)
		} else if !list.Get(8).Has() {
			Call("table.insert", list, e)
		} else {
			Call("print", L("limit"))
			return
		}
		restore()
	} else if b.Get("choice") == Wrap(3) {
		if suite.Get("windows").Get(id).Has() {
			registry.Get(id).Get("execute").Invoke("hide")
		}
	} else {
		b.Do("Hide")
		launch(id, arg)
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Filter", true)
	Private.Set("Switch", func(b V) { b.Set("choice", 1) })
	Private.Set("Pick", pick)
	Private.Set("Restore", restore)
}

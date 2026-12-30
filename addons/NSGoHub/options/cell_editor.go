package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func dimension(db V, key string, base float64) float64 {
	if db.Get(key).Has() {
		return Number(db.Get(key))
	}
	return base
}
func pair(i int, key, title string, n float64) {
	x := 24 + Number(i-7)*114
	position(i, x, 282, 40)
	position(i+1, x+175, 282, 40)
	caption(2+(i-7)/2, x+40, 282, 135, Cat(title, "   ", n))
	entry(i, "-", Cat(key, "-"), false)
	entry(i+1, "+", Cat(key, "+"), false)
}
func cellEditor() {
	desk.Get("note").Do("SetText", L("editHint"))
	if !registry.Get("NSGoCell").Has() || !World.Get("NSGoCellDB").Has() {
		desk.Get("help").Do("SetText", L("unloaded"))
		return
	}
	editorLayout()
	db := World.Get("NSGoCellDB")
	i := 1
	for i <= 6 {
		mod := "shift"
		if i > 4 {
			mod = "alt"
		} else if i > 2 {
			mod = "ctrl"
		}
		key := Cat(mod, (i-1)%2+1)
		id := db.Get("bindings").Get(key)
		spell := "—"
		if id.Has() {
			spell = Text(id)
			label := Call("C_Spell.GetSpellName", id)
			if label.Has() {
				spell = Cat(label, "  ·  ", id)
			}
		}
		entry(i, Cat(bindName(key), "     ", spell), key, key == binding)
		i++
	}
	entry(17, Cat(L("columns"), "   ", dimension(db, "columns", 8)), "columns", false)
	pair(7, "width", L("width"), dimension(db, "width", 114))
	pair(9, "height", L("height"), dimension(db, "height", 44))
	pair(11, "gap", L("gap"), dimension(db, "gap", 3))
	entry(13, L("debuff"), "all", db.Get("auras") == Wrap("all"))
	entry(14, L("dispel"), "dispel", db.Get("auras") == Wrap("dispel"))
	entry(15, L("auraOff"), "off", !db.Get("auras").Has())
	entry(16, Cat(L("bindSpell"), "  ·  ", bindName(binding)), "bind", true)
	desk.Get("input").Do("Show")
	desk.Get("help").Do("Hide")
}
func setBinding() {
	if Call("InCombatLockdown").Has() || !registry.Get("NSGoCell").Has() {
		return
	}
	value := desk.Get("input").Do("GetText")
	if Number(Call("string.len", value)) > 10 || !Call("string.match", value, "^%d+$").Has() || Number(value) > 2147483647 || Number(value) > 0 && !Call("C_Spell.GetSpellName", Number(value)).Has() {
		desk.Get("note").Do("SetText", L("bindError"))
		return
	}
	registry.Get("NSGoCell").Get("execute").Invoke(Cat("bind ", binding, " ", value))
	desk.Get("input").Do("SetText", "")
	refreshDesk()
}
func editCell(key string) {
	db := World.Get("NSGoCellDB")
	if key == "columns" {
		registry.Get("NSGoCell").Get("execute").Invoke("columns")
		refreshDesk()
		return
	}
	if key == "bind" {
		setBinding()
		return
	}
	if key == "all" || key == "dispel" || key == "off" {
		if key == "off" {
			db.Set("auras", nil)
		} else {
			db.Set("auras", key)
		}
	} else if Call("string.match", key, "%d$").Has() {
		binding = key
		desk.Get("input").Do("SetText", "")
		refreshDesk()
		if desk.Get("input").Get("SetFocus").Has() {
			desk.Get("input").Do("SetFocus")
		}
		return
	} else {
		field := Text(Call("string.sub", key, 1, -2))
		step := 4.0
		low := 92.0
		high := 200.0
		base := 114.0
		if field == "height" {
			base = 44
			low = 40
			high = 80
			step = 2
		} else if field == "gap" {
			base = 3
			low = 1
			high = 16
			step = 1
		}
		if Call("string.sub", key, -1) == Wrap("-") {
			step = -step
		}
		db.Set(field, Call("math.max", low, Call("math.min", high, dimension(db, field, base)+step)))
	}
	registry.Get("NSGoCell").Get("execute").Invoke("layout")
	refreshDesk()
}

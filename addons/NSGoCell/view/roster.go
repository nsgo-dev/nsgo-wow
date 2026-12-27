package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var groups = Table()
var ranks = Table()

func window() {
	root = World.Get("NSGoWoW").Get("panel").Invoke(174, 100)
	root.Do("SetScript", "OnDragStart", func(self V) {
		if !db.Get("lock").Has() && !Call("InCombatLockdown").Has() {
			self.Do("StartMoving")
		}
	})
	root.Do("SetScript", "OnDragStop", func(self V) {
		if Call("InCombatLockdown").Has() {
			return
		}
		self.Do("StopMovingOrSizing")
		db.Set("x", self.Do("GetLeft"))
		db.Set("y", Number(self.Do("GetTop"))-Number(World.Get("UIParent").Do("GetHeight"))/Number(self.Do("GetScale")))
	})
	root.Set("title", label(root, 8, -10, "TOPLEFT"))
	tool(root, L("preview"), 6, Wrap(func() { execute("test") }))
}
func rank(u string) int {
	role := safe(Call("UnitGroupRolesAssigned", u))
	if Text(role) == "TANK" {
		return 1
	}
	if Text(role) == "HEALER" {
		return 2
	}
	return 3
}
func add(u string, g float64) {
	if !Call("UnitExists", u).Has() {
		return
	}
	if g < 1 || g > 8 || groups.Get(g).Get(5).Has() {
		g = 1
		for g <= 8 && groups.Get(g).Get(5).Has() {
			g++
		}
		if g > 8 {
			return
		}
	}
	group := groups.Get(g)
	i := 1
	for group.Get(i).Has() {
		i++
	}
	if db.Get("sort").Has() {
		r := rank(u)
		ranks.Set(u, r)
		for i > 1 && Number(ranks.Get(group.Get(i-1))) > Number(r) {
			group.Set(i, group.Get(i-1))
			i--
		}
	}
	group.Set(i, u)
}
func collect(raid bool) {
	i := 1.0
	for i <= 8 {
		if !groups.Get(i).Has() {
			groups.Set(i, Table())
		}
		j := 1
		for j <= 5 && groups.Get(i).Get(j).Has() {
			groups.Get(i).Set(j, nil)
			j++
		}
		i++
	}
	n := Number(Call("GetNumGroupMembers"))
	if raid {
		i = 1
		for i <= n && i <= 40 {
			group := safe(Nth(3, Call("GetRaidRosterInfo", i)))
			g := 0.0
			if group.Has() {
				g = Number(group)
			}
			add(Cat("raid", i), g)
			i++
		}
	} else {
		add("player", 1)
		i = 1
		for i < n && i <= 4 {
			add(Cat("party", i), 1)
			i++
		}
	}
}
func bindings(f V) {
	i := 1
	for i <= 6 {
		key := modifiers.Get(i)
		mod := modifiers.Get(key)
		id := db.Get("bindings").Get(key)
		button := (i-1)%2 + 1
		attr := Cat(mod, "-spell", button)
		if f.Do("GetAttribute", attr) != id {
			var kind V
			if id.Has() {
				kind = Wrap("spell")
			}
			f.Do("SetAttribute", Cat(mod, "-type", button), kind)
			f.Do("SetAttribute", attr, id)
		}
		i++
	}
}
func place(f, u V, x, y, w, h float64) {
	f.Set("token", u)
	units.Set(u, f)
	f.Do("SetAttribute", "unit", u)
	bindings(f)
	f.Do("ClearAllPoints")
	f.Do("SetPoint", "TOPLEFT", root, "TOPLEFT", x, -y)
	f.Do("SetSize", w, h)
	f.Get("who").Do("SetWidth", w-28)
	bottom := 2
	if db.Get("power").Has() {
		bottom = 6
	}
	f.Get("hp").Do("SetPoint", "BOTTOMRIGHT", -2, bottom)
	f.Get("power").Do("SetShown", db.Get("power"))
	f.Do("Show")
	refresh(f, 4)
}
func draw() {
	if Call("InCombatLockdown").Has() {
		return
	}
	redraw = false
	if db.Get("auras").Has() && !db.Get("hidden").Has() {
		if !events.Get("tracksAuras").Has() {
			events.Do("RegisterEvent", "UNIT_AURA")
			events.Set("tracksAuras", true)
		}
	} else if events.Get("tracksAuras").Has() {
		events.Do("UnregisterEvent", "UNIT_AURA")
		events.Set("tracksAuras", nil)
	}
	if db.Get("hidden").Has() {
		if root.Has() {
			root.Do("Hide")
		}
		return
	}
	if !root.Has() {
		window()
	}
	raid := Call("IsInRaid").Has()
	prefix := "party"
	if raid {
		prefix = "raid"
	}
	collect(raid)
	width := Number(cfg.Get(Cat(prefix, "width")))
	height := Number(cfg.Get(Cat(prefix, "height")))
	gap := Number(cfg.Get(Cat(prefix, "gap")))
	if db.Get("width").Has() {
		width = Number(db.Get("width"))
		if !raid {
			width = Number(Call("math.max", 164, width))
		}
	}
	if db.Get("height").Has() {
		height = Number(db.Get("height"))
	}
	if db.Get("gap").Has() {
		gap = Number(db.Get("gap"))
	}
	left := Number(cfg.Get(Cat(prefix, "x")))
	top := Number(cfg.Get(Cat(prefix, "y")))
	start := top + Number(cfg.Get(Cat(prefix, "head"))) + gap
	i := 1.0
	for i <= active {
		f := slots.Get(i)
		units.Set(f.Get("token"), nil)
		f.Set("dirty", nil)
		i++
	}
	old := active
	active = 0
	columns := 0.0
	limit := 8.0
	if db.Get("columns") == Wrap(2) || db.Get("columns") == Wrap(4) {
		limit = Number(db.Get("columns"))
	}
	band := start - top + 5*(height+gap) + gap
	bottom := start
	g := 1
	for g <= 8 {
		group := groups.Get(g)
		header := headers.Get(g)
		if group.Get(1).Has() {
			x := left + Number(Call("math.fmod", columns, limit))*(width+gap)
			offset := Number(Call("math.floor", columns/limit)) * band
			columns++
			if !header.Has() {
				header = label(root, 0, 0, "TOPLEFT")
				headers.Set(g, header)
			}
			header.Do("ClearAllPoints")
			header.Do("SetPoint", "TOPLEFT", root, "TOPLEFT", x+2, -top-offset)
			header.Do("SetText", Cat("|cff62dfc0", L("group"), g, "|r"))
			header.Do("Show")
			i = 1
			for i <= 5 && group.Get(i).Has() {
				active++
				if !slots.Get(active).Has() {
					slots.Set(active, createCell(root, true))
				}
				place(slots.Get(active), group.Get(i), x, start+offset+(i-1)*(height+gap), width, height)
				end := start + offset + i*(height+gap) - gap
				if end > bottom {
					bottom = end
				}
				i++
			}
		} else if header.Has() {
			header.Do("Hide")
		}
		g++
	}
	i = active + 1
	for i <= old {
		slots.Get(i).Do("Hide")
		i++
	}
	w := 2*left + Number(Call("math.min", columns, limit))*(width+gap) - gap
	root.Do("SetSize", w, bottom+left)
	root.Do("SetScale", Call("math.min", db.Get("scale"), (Number(World.Get("UIParent").Do("GetWidth"))-24)/w, (Number(World.Get("UIParent").Do("GetHeight"))-24)/(bottom+left)))
	root.Do("ClearAllPoints")
	root.Do("SetPoint", "TOPLEFT", World.Get("UIParent"), "TOPLEFT", db.Get("x"), db.Get("y"))
	root.Get("title").Do("SetText", Cat("|cff62dfc0NSGo|r  Cell   ", active))
	root.Do("SetShown", active > 0)
}

func unitEvent(event string) { events.Do("RegisterEvent", event); masks.Set(event, 4) }
func schedule() {
	if !scheduled {
		scheduled = true
		events.Do("SetScript", "OnUpdate", flush)
	}
}
func flush(self V) {
	self.Do("SetScript", "OnUpdate", nil)
	scheduled = false
	if redraw && !Call("InCombatLockdown").Has() {
		draw()
		return
	}
	if db.Get("hidden").Has() {
		return
	}
	i := 1.0
	for i <= active {
		f := slots.Get(i)
		if f.Get("dirty").Has() {
			refresh(f, Number(f.Get("dirty")))
			f.Set("dirty", nil)
		}
		if f.Get("auraDirty").Has() {
			aura(f, f.Get("token"))
		}
		i++
	}
}
func onEvent(self V, event string, unit V) {
	if !db.Has() || db.Get("hidden").Has() {
		return
	}
	if masks.Get(event).Has() {
		f := units.Get(safe(unit))
		if !f.Has() {
			return
		}
		mask := Number(masks.Get(event))
		if mask == 5 {
			if !db.Get("auras").Has() {
				return
			}
			f.Set("auraDirty", true)
			schedule()
			return
		}
		if mask == 2 && !db.Get("power").Has() {
			return
		}
		current := f.Get("dirty")
		if current.Has() {
			if Number(current) == 4 || Number(current) == mask {
				return
			}
			if mask < 4 {
				mask = 3
			}
		}
		f.Set("dirty", mask)
	} else {
		i := 1.0
		for i <= active {
			slots.Get(i).Set("dirty", 4)
			i++
		}
	}
	schedule()
}

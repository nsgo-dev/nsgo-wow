package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func readSlot(i int) string { return readSlotAt(Number(i)) }
func readSlotAt(i float64) string {
	if !Call("C_ActionBar.HasAction", i).Has() {
		return "—"
	}
	if World.Get("GetActionInfo").Has() {
		kind, id := Results2(Call("GetActionInfo", i))
		if suite.Get("safe").Invoke(kind).Has() && suite.Get("safe").Invoke(id).Has() {
			return Cat(Text(kind), " ", Text(id))
		}
	}
	return Text(Call("C_ActionBar.GetActionTexture", i))
}
func describe(key V) string {
	if !key.Has() || key == Wrap("—") {
		return L("emptySlot")
	}
	kind, id := Results2(Call("string.match", key, "^(%a+) (%d+)$"))
	var name V
	if id.Has() {
		if kind == Wrap("spell") && World.Get("C_Spell").Has() {
			name = Call("C_Spell.GetSpellName", Number(id))
		} else if kind == Wrap("item") && World.Get("C_Item").Has() && World.Get("C_Item").Get("GetItemNameByID").Has() {
			name = Call("C_Item.GetItemNameByID", Number(id))
		} else if kind == Wrap("macro") && World.Get("GetMacroInfo").Has() {
			name = Call("GetMacroInfo", Number(id))
		}
	}
	if suite.Get("safe").Invoke(name).Has() && name.Has() {
		return Text(name)
	}
	return Text(key)
}
func slotName(i int) string {
	return Format(L("slot"), Call("math.floor", Number(i-1)/12+1), (i-1)%12+1)
}
func texture(i int) V {
	if World.Get("C_ActionBar").Get("GetActionTexture").Has() {
		icon := Call("C_ActionBar.GetActionTexture", i)
		if suite.Get("safe").Invoke(icon).Has() {
			return icon
		}
	}
	return Wrap(nil)
}
func clear(b V) {
	if b.Get("slotGrid").Has() {
		b.Get("slotGrid").Do("Hide")
	}
	b.Set("limit", 9)
}
func reset(b V) {
	quitDraft(b)
	clear(b)
	b.Set("slotStyle", nil)
	b.Set("slotSelect", nil)
}
func tile(b V, i int) V {
	g := b.Get("slotGrid")
	if g.Get(i).Has() {
		return g.Get(i)
	}
	col := Number((i - 1) % 12)
	line := Number(Call("math.floor", Number(i-1)/12))
	if col == 0 {
		t := g.Do("CreateFontString", nil, "OVERLAY", "GameFontHighlightSmall")
		t.Do("SetPoint", "TOPLEFT", 2, -line*23-4)
		t.Do("SetText", line+1)
	}
	f := Call("CreateFrame", "Button", nil, g)
	f.Do("SetPoint", "TOPLEFT", 27+col*27, -line*23)
	f.Do("SetSize", 23, 21)
	f.Set("slot", i)
	f.Do("RegisterForDrag", "LeftButton")
	f.Do("SetScript", "OnDragStart", func(self V) { dragSlot(b, self, false) })
	f.Do("SetScript", "OnReceiveDrag", func(self V) { dragSlot(b, self, true) })
	f.Set("address", slotName(i))
	base := f.Do("CreateTexture", nil, "BACKGROUND")
	base.Do("SetAllPoints")
	f.Set("base", base)
	icon := f.Do("CreateTexture", nil, "ARTWORK")
	icon.Do("SetPoint", "CENTER")
	icon.Do("SetSize", 18, 18)
	f.Set("image", icon)
	f.Do("SetScript", "OnEnter", func(self V) {
		tip := World.Get("GameTooltip")
		if tip.Has() && tip.Get("SetAction").Has() && !Call("InCombatLockdown").Has() {
			tip.Do("SetOwner", self, "ANCHOR_RIGHT")
			tip.Do("SetText", self.Get("address"))
			if self.Get("actionKey") != Wrap("—") {
				tip.Do("SetAction", self.Get("slot"))
			}
			tip.Do("Show")
		}
	})
	f.Do("SetScript", "OnLeave", func(self V) {
		tip := World.Get("GameTooltip")
		if tip.Has() && tip.Do("IsOwned", self).Has() {
			tip.Do("Hide")
		}
	})
	f.Do("SetScript", "OnClick", func(self V) {
		if !Call("InCombatLockdown").Has() {
			if self.Get("actionKey") == b.Get("slotSelect") || self.Get("actionKey") == Wrap("—") {
				b.Set("slotSelect", nil)
			} else {
				b.Set("slotSelect", self.Get("actionKey"))
			}
			suite.Get("update").Invoke(Name)
		}
	})
	g.Set(i, f)
	return f
}
func render(b V, mode string) {
	clear(b)
	b.Get("footer").Invoke(L("mapView"), L("rows"), L("repeats"), "")
	if Call("InCombatLockdown").Has() {
		b.Get("row").Invoke(L("blocked"), "")
		return
	}
	if !World.Get("C_ActionBar").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	if mode == "bar" {
		listBars(b, db)
		return
	}
	if mode == "save" {
		previewSlots(b, db)
		return
	}
	keys := Table()
	count := Table()
	used := 0
	duplicates := 0
	i := 1
	for i <= 120 {
		key := readSlot(i)
		keys.Set(i, key)
		if key != "—" {
			used++
			if count.Get(key).Has() {
				duplicates++
				count.Set(key, Number(count.Get(key))+1)
			} else {
				count.Set(key, 1)
			}
		}
		i++
	}
	message := Format(L("usage"), used, 120-used, duplicates)
	all := mode == "layout" || mode == "diff" && !db.Get("time").Has()
	if mode == "diff" && !db.Get("time").Has() {
		message = L("noneSaved")
	}
	grid := all && (b.Get("slotStyle") == Wrap(1) || !b.Get("slotStyle").Has() && mode == "diff")
	if b.Get("slotSelect").Has() && !count.Get(b.Get("slotSelect")).Has() {
		b.Set("slotSelect", nil)
	}
	if grid {
		if !b.Get("slotGrid").Has() {
			g := Call("CreateFrame", "Frame", nil, b)
			g.Do("SetSize", 356, 230)
			g.Do("SetPoint", "TOPLEFT", 10, -70)
			b.Set("slotGrid", g)
		}
		b.Get("slotGrid").Do("Show")
		b.Set("limit", 120)
		i = 1
		for i <= 9 {
			b.Get("rows").Get(i).Do("Hide")
			i++
		}
	}
	i = 1
	for i <= 120 {
		key := keys.Get(i)
		old := db.Get(i)
		name := describe(key)
		label := slotName(i)
		multi := count.Get(key).Has() && Number(count.Get(key)) > 1
		if grid {
			t := tile(b, i)
			t.Set("actionKey", key)
			t.Get("image").Do("SetTexture", texture(i))
			match := suite.Get("matches").Invoke(Cat(label, " ", name, " ", key), b.Get("find")).Has()
			if match {
				b.Set("n", Number(b.Get("n"))+1)
			}
			if key == b.Get("slotSelect") {
				t.Get("base").Do("SetColorTexture", 0.15, 1, 0.86, 1)
				message = Format(L("repeatCount"), name, count.Get(key))
			} else if multi {
				t.Get("base").Do("SetColorTexture", 1, 0.65, 0.18, 1)
			} else {
				t.Get("base").Do("SetColorTexture", 0.13, 0.21, 0.32, 1)
			}
			if match && (!b.Get("slotSelect").Has() || key == b.Get("slotSelect")) {
				t.Do("SetAlpha", 1)
			} else {
				t.Do("SetAlpha", 0.18)
			}
		} else if all && (b.Get("slotStyle") != Wrap(3) || multi) || mode == "gaps" && key == Wrap("—") || mode == "diff" && old.Has() && old != key {
			if mode == "diff" && old.Has() {
				label = Cat(label, "  ", describe(old), " →")
			}
			if mode == "gaps" && old.Has() && old != Wrap("—") {
				name = L("missing")
				label = Cat(label, "  ", describe(old))
			}
			if multi {
				name = Cat(name, " ×", count.Get(key))
			}
			b.Get("row").Invoke(label, name)
			b.Get("icon").Invoke(texture(i))
		}
		i++
	}
	if grid && b.Get("n") == Wrap(0) {
		b.Get("slotGrid").Do("Hide")
	}
	if !grid && (mode == "layout" && b.Get("slotStyle") != Wrap(3) || mode == "gaps") {
		b.Get("row").Invoke(L("filled"), Cat(used, " / 120"))
		b.Get("row").Invoke(L("duplicate"), duplicates)
	}
	if mode == "diff" && db.Get("time").Has() && b.Get("n") == Wrap(0) && b.Get("find") == Wrap("") {
		message = L("unchanged")
	}
	b.Get("note").Do("SetText", message)
}
func pick(token V, mode string, b V) {
	if mode == "bar" {
		toggleBar(token)
		return
	}
	if mode != "save" || Call("InCombatLockdown").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	if token == Wrap(2) {
		quitDraft(b)
		b.Set("draft", db.Get("undo"))
		return
	}
	if token != Wrap(1) {
		return
	}
	quitDraft(b)
	i := 1
	for i <= 120 {
		db.Set(i, readSlot(i))
		i++
	}
	db.Set("time", Call("date", "%Y-%m-%d %H:%M"))
}
func main() {
	Private.Set("Restore", restoreBar)
	Private.Set("Operate", parseDraft)
	Private.Set("Event", func(b V, event string) bool { return event == "ACTIONBAR_SLOT_CHANGED" && b.Get("applying").Has() })
	Private.Set("Confirm", disarm)
	Private.Set("Render", render)
	Private.Set("Pick", pick)
	Private.Set("Switch", func(b V, mode string) {
		reset(b)
		if b.Get("query") == Wrap("grid") {
			b.Set("slotStyle", 1)
			b.Set("query", "")
		}
	})
	Private.Set("Release", reset)
	Private.Set("ActionButton", func(b V, i int) {
		if b.Get("mode") == Wrap("save") {
			slotActions(b, i)
			return
		}
		if b.Get("mode") == Wrap("bar") {
			if !Call("InCombatLockdown").Has() {
				suite.Get("db").Invoke(Name).Set("barStyle", i)
				restoreBar()
			}
			return
		}
		if b.Get("mode") != Wrap("layout") {
			suite.Get("registry").Get(Name).Get("execute").Invoke("layout")
		}
		b.Set("slotSelect", nil)
		b.Set("slotStyle", i)
	})
}

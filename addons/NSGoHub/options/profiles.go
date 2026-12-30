package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func prefs() V {
	char := World.Get("NSGoHubDB")
	if char.Has() && char.Get("personal").Has() {
		return char
	}
	return World.Get("NSGoRuntimeDB")
}
func ensurePrefs() V {
	if !prefs().Has() {
		World.Set("NSGoRuntimeDB", Table())
	}
	return prefs()
}
func listOf(key string) V {
	db := ensurePrefs()
	if !db.Get(key).Has() {
		db.Set(key, Table())
	}
	return db.Get(key)
}
func findKey(list V, id string) int {
	i := 1
	for list.Get(i).Has() {
		if Text(list.Get(i)) == id {
			return i
		}
		i++
	}
	return 0
}
func remember(id string) {
	if !registry.Get(id).Has() {
		return
	}
	list := listOf("recent")
	i := findKey(list, id)
	if i > 0 {
		Call("table.remove", list, i)
	}
	Call("table.insert", list, 1, id)
	list.Set(9, nil)
}
func updatePin() {
	b := root.Get("pin")
	b.Do("SetShown", registry.Get(selected).Has())
	if !registry.Get(selected).Has() {
		return
	}
	pinned := findKey(listOf("favorites"), selected) > 0
	b.Get("caption").Do("SetText", L("pin"))
	if pinned {
		b.Get("caption").Do("SetText", L("unpin"))
	}
	paint(b, pinned)
}
func togglePin() {
	if !registry.Get(selected).Has() || Call("InCombatLockdown").Has() {
		return
	}
	list := listOf("favorites")
	i := findKey(list, selected)
	if i > 0 {
		Call("table.remove", list, i)
	} else if list.Get(8).Has() {
		status.Do("SetText", L("favoritesFull"))
		return
	} else {
		Call("table.insert", list, selected)
	}
	updatePin()
}
func shortcuts() {
	shortcutLayout()
	desk.Get("note").Do("SetText", L("pinHint"))
	fav := listOf("favorites")
	recent := listOf("recent")
	i := 1
	for i <= 8 {
		a := fav.Get(i)
		b := recent.Get(i)
		if a.Has() && names.Get(a).Has() {
			entry(2*i-1, Cat("★    ", names.Get(a).Get("name")), Text(a), true)
		}
		if b.Has() && names.Get(b).Has() {
			entry(2*i, Cat(i, "    ", names.Get(b).Get("name")), Text(b), false)
		}
		i++
	}
	if !fav.Get(1).Has() {
		entry(1, L("noFavorites"), "", false)
	}
	if !recent.Get(1).Has() {
		entry(2, L("noRecent"), "", false)
	}
	desk.Get("help").Do("SetText", L("welcome"))
}
func themeName() string {
	if prefs().Has() && prefs().Get("theme").Has() {
		return Text(prefs().Get("theme"))
	}
	return "teal"
}
func profiles() {
	db := ensurePrefs()
	profileLayout()
	desk.Get("note").Do("SetText", L("profileHint"))
	entry(1, L("account"), "account", !db.Get("personal").Has())
	entry(2, L("character"), "character", db.Get("personal").Has())
	entry(3, L("preset"), "starter", false)
	entry(4, L("role"), "role", false)
	entry(5, L("tank"), "tank", false)
	entry(6, L("healer"), "healer", false)
	entry(7, L("damageRole"), "damage", false)
	entry(8, L("explore"), "explore", false)
	entry(9, L("teal"), "teal", themeName() == "teal")
	entry(10, L("gold"), "gold", themeName() == "gold")
	entry(11, L("violet"), "violet", themeName() == "violet")
	entry(12, flag(L("skin"), db.Get("skin").Has()), "skin", db.Get("skin").Has())
	entry(13, L("exportProfile"), "export", false)
	entry(14, L("importProfile"), "import", false)

	desk.Get("input").Do("Show")
	desk.Get("help").Do("Hide")
}
func exportCode() string {
	layout := "classic"
	if layoutName() == "dark" {
		layout = "dark"
	}
	flagValue := 0
	if prefs().Get("skin").Has() {
		flagValue = 1
	}
	return Cat("NS1:", layout, ":", scaleValue(), ":", themeName(), ":", flagValue, ":", Call("table.concat", listOf("favorites"), ","))
}

// Accept a bounded data format. A pasted profile never dispatches commands.
func importCode(code string) bool {
	if Number(Call("string.len", code)) > 450 {
		return false
	}
	pattern := "^NS1:(%a+):(%d+):(%a+):([01]):([%w,]*)$"
	layout := Call("string.match", code, pattern)
	if !layout.Has() || (Text(layout) != "classic" && Text(layout) != "dark") {
		return false
	}
	scale := Number(Nth(2, Call("string.match", code, pattern)))
	theme := Text(Nth(3, Call("string.match", code, pattern)))
	if scale < 75 || scale > 130 || Number(Call("math.fmod", scale, 5)) != 0 || (theme != "teal" && theme != "gold" && theme != "violet") {
		return false
	}
	ids := Nth(5, Call("string.match", code, pattern))
	list := Table()
	rest := ids
	id := Call("string.match", rest, "^[^,]+")
	for id.Has() {
		if !registry.Get(id).Has() || id == Wrap("NSGoHub") || list.Get(8).Has() || findKey(list, Text(id)) > 0 {
			return false
		}
		Call("table.insert", list, id)
		rest = Call("string.sub", rest, Number(Call("string.len", id))+2)
		id = Call("string.match", rest, "^[^,]+")
	}
	if Call("table.concat", list, ",") != ids {
		return false
	}
	db := ensurePrefs()
	db.Set("layout", layout)
	db.Set("hubScale", scale)
	db.Set("theme", theme)
	db.Set("skin", Text(Nth(4, Call("string.match", code, pattern))) == "1")
	db.Set("favorites", list)
	return true
}
func recommend(kind string) {
	classPreset := kind == "role"
	if classPreset {
		role := Text(Call("UnitGroupRolesAssigned", "player"))
		if World.Get("GetSpecialization").Has() && World.Get("GetSpecializationRole").Has() {
			spec := Call("GetSpecialization")
			if spec.Has() {
				role = Text(Call("GetSpecializationRole", spec))
			}
		}
		kind = "damage"
		if role == "HEALER" {
			kind = "healer"
		} else if role == "TANK" {
			kind = "tank"
		}
	}
	set := "Cell Bags Gear Map Pulse"
	if kind == "healer" {
		set = "Cell Auras Meter Ready Encounter Range"
	} else if kind == "tank" {
		set = "Cell Ready Encounter Plates Marks Gear"
	} else if kind == "damage" {
		set = "Meter Cast Auras Encounter Keys Gear"
	} else if kind == "explore" {
		set = "Map Pins Rare World Quests Inventory"
	}
	if classPreset {
		class := Text(Nth(2, Call("UnitClass", "player")))
		if class == "HUNTER" || class == "WARLOCK" {
			set = Cat(set, " Pets Range")
		} else if class == "MAGE" || class == "PRIEST" || class == "EVOKER" {
			set = Cat(set, " Cast Range")
		} else if class == "ROGUE" || class == "WARRIOR" || class == "DEATHKNIGHT" || class == "DEMONHUNTER" {
			set = Cat(set, " Plates Combat")
		} else {
			set = Cat(set, " Auras Stats")
		}
	}
	items := Table()
	part := Call("string.match", set, "^%a+")
	for part.Has() {
		id := Cat("NSGo", part)
		if registry.Get(id).Has() && findKey(items, id) == 0 && !items.Get(8).Has() {
			Call("table.insert", items, id)
		}
		set = Text(Call("string.sub", set, Number(Call("string.len", part))+2))
		part = Call("string.match", set, "^%a+")
	}
	if items.Get(1).Has() {
		ensurePrefs().Set("favorites", items)
	}
}
func profileClick(key string) {
	input := desk.Get("input")
	if key == "export" {
		input.Do("SetText", exportCode())
		if input.Get("HighlightText").Has() {
			input.Do("SetFocus")
			input.Do("HighlightText")
		}
		return
	}
	if key == "import" {
		if !importCode(Text(input.Do("GetText"))) {
			desk.Get("note").Do("SetText", L("invalid"))
			return
		}
	} else if key == "account" || key == "character" {
		char := suite.Get("db").Invoke("NSGoHub")
		if key == "character" && !char.Get("favorites").Has() {
			code := exportCode()
			char.Set("personal", true)
			importCode(code)
		}
		char.Set("personal", key == "character")
	} else if key == "gold" || key == "violet" || key == "teal" {
		ensurePrefs().Set("theme", key)
	} else if key == "skin" {
		ensurePrefs().Set("skin", !ensurePrefs().Get("skin").Has())
	} else {
		recommend(key)
	}
	if suite.Get("paintBoards").Has() {
		suite.Get("paintBoards").Invoke()
	}
	if suite.Get("restyle").Has() {
		suite.Get("restyle").Invoke()
	}
	refreshDesk()
	desk.Get("note").Do("SetText", L("savedProfile"))
}

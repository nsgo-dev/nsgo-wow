package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func field(i int, title, value string) {
	line := lines.Get(i)
	line.Get("text").Do("SetText", title)
	line.Get("text").Do("Show")
	line.Get("value").Do("SetText", value)
	line.Get("value").Do("Show")
	line.Get("bg").Do("Show")
}
func control(i int, text, command string, highlight bool) {
	b := controls.Get(i)
	b.Get("caption").Do("SetText", text)
	b.Set("arg", command)
	if dark {
		darkControl(b, i, highlight)
		return
	}
	x := 486 + Number((i-1)%2)*189
	y := 295 + Number(Call("math.floor", (i-1)/2))*41
	w := 178.0
	if i >= 7 && selected == "NSGoCell" {
		x = 486 + Number((i-7)%3)*125
		y = 431 + Number(Call("math.floor", (i-7)/3))*44
		w = 117
	}
	alignControl(b, x, y, w, highlight)
}
func alignControl(b V, x, y, w float64, highlight bool) {
	b.Do("ClearAllPoints")
	place(b, root, x, y, w, 34)
	b.Get("bg").Do("SetSize", w, 34)
	b.Get("glow").Do("SetSize", w, 34)
	b.Get("caption").Do("ClearAllPoints")
	place(b.Get("caption"), b, 4, 0, w-8, 34)
	b.Get("caption").Do("SetJustifyH", "CENTER")
	paint(b, highlight)
	b.Do("Show")
}
func flag(title string, on bool) string {
	if on {
		return Cat(title, "  |cff71e4cc", L("on"), "|r")
	}
	return Cat(title, "  |cff9babc0", L("off"), "|r")
}
func runControl(b V) {
	arg := Text(b.Get("arg"))
	if arg == "@manage" {
		manage()
		return
	}
	if arg == "@back" {
		group = ""
		page = 0
		query = ""
		selected = "home"
		search.Do("SetText", "")
		draw()
		return
	}
	if arg == "@refresh" {
		details()
		return
	}
	if Call("InCombatLockdown").Has() {
		status.Do("SetText", L("combat"))
		return
	}
	if selected == "home" || selected == "memory" {
		registry.Get("NSGoHub").Get("execute").Invoke(arg)
		details()
		if selected == "home" {
			status.Do("SetText", L("apply"))
		}
		return
	}
	meta := registry.Get(selected)
	if !meta.Has() {
		return
	}
	if meta.Get("mode1").Has() && arg != "hide" {
		root.Do("Hide")
	}
	if selected == "NSGoCell" && (arg == "5" || arg == "20" || arg == "40") {
		root.Do("Hide")
	}
	meta.Get("execute").Invoke(arg)
	if root.Do("IsShown").Has() {
		details()
	}
}
func home() {
	heading.Do("SetText", L("general"))
	hint.Do("SetText", L("welcome"))
	build := "—"
	if World.Get("GetBuildInfo").Has() {
		build = Cat(Call("GetBuildInfo"), ".", Nth(2, Call("GetBuildInfo")))
	}
	field(1, L("suiteVersion"), Text(cfg.Get("version")))
	field(2, L("gameVersion"), build)
	db := World.Get("NSGoRuntimeDB")
	lang := "auto"
	if db.Has() && db.Get("language").Has() {
		lang = Text(db.Get("language"))
	}
	locale := Text(World.Get("NSGoWoW").Get("locale").Invoke())
	current := "English"
	if locale == "zhCN" {
		current = L("simplified")
	} else if locale == "zhTW" {
		current = L("traditional")
	}
	field(3, L("language"), current)
	control(9, L("auto"), "lang auto", lang == "auto")
	control(10, "English", "lang enUS", lang == "enUS")
	control(11, L("simplified"), "lang zhCN", lang == "zhCN")
	control(12, L("traditional"), "lang zhTW", lang == "zhTW")
	status.Do("SetText", "github.com/nsgo-dev/nsgo-wow")
}
func usage() {
	heading.Do("SetText", L("memory"))
	hint.Do("SetText", L("shared"))
	if !World.Get("UpdateAddOnMemoryUsage").Has() || !World.Get("GetAddOnMemoryUsage").Has() {
		status.Do("SetText", L("noMemory"))
		return
	}
	Call("UpdateAddOnMemoryUsage")
	core := Number(Call("GetAddOnMemoryUsage", "NSGoRuntime"))
	hub := Number(Call("GetAddOnMemoryUsage", "NSGoHub")) + Number(Call("GetAddOnMemoryUsage", "NSGoHub_Options"))
	other := 0.0
	i := 1.0
	for i <= Number(catalog.Get("count")) {
		id := catalog.Get(Text(i))
		if registry.Get(id).Has() {
			other = other + Number(Call("GetAddOnMemoryUsage", id))
			opt := Cat(id, "_Options")
			if World.Get(opt).Has() {
				other = other + Number(Call("GetAddOnMemoryUsage", opt))
			}
		}
		i++
	}
	field(1, L("suite"), Format("%.1f KiB", core+hub+other))
	field(2, L("runtime"), Format("%.1f KiB", core))
	field(3, L("modules"), Format("%.1f KiB", other))
	control(9, L("refresh"), "@refresh", true)
	control(10, L("report"), "mem", false)
	status.Do("SetText", Format("NSGo Hub    %.1f KiB", hub))
}
func cellToggle(i int, title, command string, enabled bool) {
	if !dark {
		control(i, flag(title, enabled), command, false)
		return
	}
	control(i, title, command, enabled)
	b := controls.Get(i)

	b.Get("mark").Do("SetShown", enabled)
	b.Get("caption").Do("ClearAllPoints")
	place(b.Get("caption"), b, 28, 0, 83, 34)
	b.Get("caption").Do("SetJustifyH", "LEFT")
	if !enabled {
		b.Get("caption").Do("ClearAllPoints")
		place(b.Get("caption"), b, 4, 0, 106, 34)
		b.Get("caption").Do("SetJustifyH", "CENTER")
		muted(b.Get("caption"))
	}
}
func cell() {
	db := World.Get("NSGoCellDB")
	if !db.Has() {
		db = Table()
	}
	cellToggle(1, L("show"), "", !db.Get("hidden").Has())
	cellToggle(2, L("lock"), "lock", db.Get("lock").Has())
	cellToggle(3, L("power"), "power", db.Get("power").Has())
	cellToggle(4, L("percent"), "percent", db.Get("percent").Has())
	cellToggle(5, L("sort"), "sort", db.Get("sort").Has())
	control(6, L("reset"), "reset", false)
	control(7, L("small"), "small", dark && db.Get("scale").Has() && Number(db.Get("scale")) < 1)
	control(8, L("normal"), "normal", dark && (!db.Get("scale").Has() || Number(db.Get("scale")) == 1))
	control(9, L("large"), "large", dark && db.Get("scale").Has() && Number(db.Get("scale")) > 1)
	control(10, Format(L("preview"), 5), "5", !dark)
	control(11, Format(L("preview"), 20), "20", !dark)
	control(12, Format(L("preview"), 40), "40", !dark)
}
func details() {
	i := 1
	for i <= 3 {
		line := lines.Get(i)
		line.Get("text").Do("Hide")
		line.Get("value").Do("Hide")
		line.Get("bg").Do("Hide")
		i++
	}
	i = 1
	for i <= 12 {
		controls.Get(i).Do("Hide")
		i++
	}
	status.Do("SetText", "")
	if dark {
		darkSections()
	}
	if selected == "home" {
		home()
		return
	}
	if selected == "memory" {
		usage()
		return
	}
	if selected == "changes" {
		heading.Do("SetText", L("changes"))
		hint.Do("SetText", Cat("NSGo   v", cfg.Get("version")))
		field(1, L("classic"), L("newTiles"))
		field(2, L("dark"), L("newNav"))
		field(3, L("setup"), L("newSetup"))
		control(9, L("back"), "@back", false)
		return
	}
	item := names.Get(selected)
	heading.Do("SetText", item.Get("name"))
	meta := registry.Get(selected)
	if !meta.Has() {
		hint.Do("SetText", L("unloaded"))
		control(1, L("manage"), "@manage", true)
		status.Do("SetText", L("manageHint"))
		return
	}
	hint.Do("SetText", Format("%s     /%s      v%s", meta.Get("category"), meta.Get("command"), meta.Get("version")))
	status.Do("SetText", meta.Get("title"))
	if meta.Get("mode1").Has() {
		about := Private.Get("messages").Get(Cat(selected, "About"))
		if about.Has() {
			hint.Do("SetText", about)
		}
		field(1, L("launch"), Cat("/", meta.Get("command"), "   ·   v", meta.Get("version")))
		if dark {
			windows := World.Get("NSGoWoW").Get("windows")
			if windows.Has() && windows.Get(selected).Has() {
				field(2, L("window"), L("visible"))
				field(3, L("activeMode"), Text(meta.Get("messages").Get(windows.Get(selected).Get("mode"))))
			} else {
				field(2, L("window"), L("hidden"))
				field(3, L("activeMode"), "—")
			}
		}
		i = 1
		for i <= 4 {
			mode := meta.Get(Cat("mode", i))
			if mode.Has() {
				control(i+4, Text(meta.Get("messages").Get(mode)), Text(mode), i == 1)
			}
			i++
		}
		control(9, L("hideWindow"), "hide", false)
		return
	}
	if selected == "NSGoCell" {
		cell()
		return
	}
	if selected == "NSGoMap" {
		value := "—"
		if World.Get("NSGoMapDB").Has() {
			value = Text(World.Get("NSGoMapDB"))
		}
		field(1, L("saved"), value)
		control(5, L("location"), "", true)
		control(6, L("save"), "save", false)
		control(7, L("recall"), "show", false)
		control(8, L("clear"), "clear", false)
	} else if selected == "NSGoPulse" {
		db := World.Get("NSGoPulseDB")
		field(1, L("display"), flag(L("NSGoPulse"), db.Has() && db.Get("visible").Has()))
		control(5, L("on"), "on", true)
		control(6, L("off"), "off", false)
		control(7, L("reset"), "reset", false)
	} else if selected == "NSGoReady" {
		field(1, L("party"), Text(Call("math.max", 1, Call("GetNumGroupMembers"))))
		control(5, L("roles"), "", false)
		control(6, L("start"), "start", true)
		status.Do("SetText", L("leader"))
	} else if selected == "NSGoBags" || selected == "NSGoGear" {
		if selected == "NSGoBags" {
			free := 0.0
			bag := 0
			for bag <= 4 {
				free = free + Number(Call("C_Container.GetContainerNumFreeSlots", bag))
				bag++
			}
			field(1, L("free"), Text(free))
			field(2, L("reagents"), Text(Call("C_Container.GetContainerNumFreeSlots", 5)))
			field(3, L("alert"), L("bagsAlert"))
		} else {
			field(1, L("alert"), L("gearAlert"))
		}
		control(9, L("report"), "", true)
		control(10, L("refresh"), "@refresh", false)
	} else {
		control(1, L("open"), Text(meta.Get("action")), true)
	}
}

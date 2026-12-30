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
	if selected == "NSGoBags" || selected == "NSGoGear" {
		x = 486 + Number((i-5)%2)*189
		y = 401 + Number(Call("math.floor", (i-5)/2))*34
	} else if i >= 5 && registry.Get(selected).Has() && (registry.Get(selected).Get("mode1").Has() || selected == "NSGoMap" || selected == "NSGoReady" || selected == "NSGoPulse") {
		// The second field ends at 393. Leave a gutter before the mode buttons.
		y = 405 + Number(Call("math.floor", (i-5)/2))*43
	} else if i >= 7 && selected == "NSGoCell" {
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
	if arg == "@wear" && registry.Get("NSGoStats").Has() && !Call("InCombatLockdown").Has() {
		root.Do("Hide")
		registry.Get("NSGoStats").Get("execute").Invoke("wear")
		return
	}
	if arg == "@bagGrid" && registry.Get("NSGoInventory").Has() && !Call("InCombatLockdown").Has() {
		root.Do("Hide")
		registry.Get("NSGoInventory").Get("execute").Invoke("")
		return
	}
	if arg == "@diagnostics" {
		openDesk(3)
		return
	}
	if arg == "@manage" {
		manage()
		return
	}
	if arg == "@back" || arg == "@reset" {
		group = ""
		page = 0
		query = ""
		selected = "home"
		search.Do("SetText", "")
		search.Do("ClearFocus")
		placeholder.Do("Show")
		root.Get("clearSearch").Do("Hide")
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
	remember(selected)
	if arg == "@scene" && meta.Get("scene").Has() {
		db := suite.Get("db").Invoke(selected)
		db.Set("autoOpen", !db.Get("autoOpen").Has())
		details()
		return
	}
	if meta.Get("mode1").Has() {
		if arg != "hide" {
			root.Do("Hide")
		}
		meta.Get("execute").Invoke(arg)
		return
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
	control(11, L("diagnostics"), "@diagnostics", false)
	control(12, L("checkSuite"), "check", false)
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
	control(7, L("small"), "small", db.Get("scale").Has() && Number(db.Get("scale")) < 1)
	control(8, L("normal"), "normal", !db.Get("scale").Has() || Number(db.Get("scale")) == 1)
	control(9, L("large"), "large", db.Get("scale").Has() && Number(db.Get("scale")) > 1)
	control(10, Format(L("preview"), 5), "5", false)
	control(11, Format(L("preview"), 20), "20", false)
	control(12, Format(L("preview"), 40), "40", false)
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
	if selected == "empty" {
		heading.Do("SetText", L("empty"))
		hint.Do("SetText", L("trySearch"))
		tab := 1
		for tab <= 6 {
			b := tabs.Get(tab)
			if Text(b.Get("section")) == group {
				field(1, L("filterGroup"), Text(b.Get("caption").Do("GetText")))
			}
			tab++
		}
		if query != "" {
			field(2, L("search"), Text(Call("string.gsub", search.Do("GetText"), "|", "||")))
		}
		control(9, L("resetFilters"), "@reset", true)
		return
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
		field(1, L("search"), L("newTiles"))
		field(2, L("mapTab"), L("newNav"))
		field(3, L("diagnostics"), L("newSetup"))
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
		windows := suite.Get("windows")
		active := ""
		title := L("hidden")
		if windows.Has() && windows.Get(selected).Has() {
			active = Text(windows.Get(selected).Get("mode"))
			title = Text(meta.Get("messages").Get(active))
		}
		if dark {
			if active != "" {
				field(2, L("window"), L("visible"))
				field(3, L("activeMode"), title)
			} else {
				field(2, L("window"), L("hidden"))
				field(3, L("activeMode"), "—")
			}
		} else {
			field(2, L("activeMode"), title)
		}
		i = 1
		for i <= 4 {
			mode := meta.Get(Cat("mode", i))
			if mode.Has() {
				control(i+4, Text(meta.Get("messages").Get(mode)), Text(mode), Text(mode) == active)
			}
			i++
		}
		if meta.Get("mode5").Has() {
			fifth := meta.Get("mode5")
			control(10, Text(meta.Get("messages").Get(fifth)), Text(fifth), Text(fifth) == active)
		}
		if selected == "NSGoInventory" && active == "" {
			control(10, L("bagGrid"), "grid", false)
		}
		if selected == "NSGoSlots" && active == "" {
			control(9, L("barGrid"), "layout grid", false)
		}
		if meta.Get("scene").Has() {
			db := World.Get(Cat(selected, "DB"))
			enabled := db.Has() && db.Get("autoOpen").Has()
			control(9, flag(L("autoOpen"), enabled), "@scene", enabled)
			if active != "" && !meta.Get("mode5").Has() {
				control(10, L("hideWindow"), "hide", false)
			}
		} else if active != "" {
			control(9, L("hideWindow"), "hide", false)
		}
		return
	}
	if selected == "NSGoCell" {
		cell()
		return
	}
	if selected == "NSGoMap" {
		value := "—"
		if World.Get("NSGoMapDB").Has() {
			mark := World.Get("NSGoMapDB")
			if Call("type", mark) == Wrap("table") {
				mark = mark.Get("text")
			}
			value = Text(mark)
		}
		field(1, L("saved"), value)
		control(5, L("location"), "", true)
		control(6, L("save"), "save", false)
		control(7, L("recall"), "show", false)
		control(8, L("clear"), "clear", false)
		control(9, L("navigate"), "go", false)
		control(10, L("undoMark"), "undo", false)
	} else if selected == "NSGoPulse" {
		db := World.Get("NSGoPulseDB")
		visible := db.Has() && db.Get("visible").Has()
		field(1, L("display"), flag(L("NSGoPulse"), visible))
		control(5, L("on"), "on", visible)
		control(6, L("off"), "off", !visible)
		control(7, L("reset"), "reset", false)
		control(8, L("compact"), "compact", db.Has() && db.Get("compact").Has())
		control(9, L("peak"), "stats", false)
		control(10, L("clearStats"), "clear", false)
		count := meta.Get("count")
		if count.Has() && Number(count.Invoke("samples")) > 0 {
			field(2, L("peak"), Format("%.0f FPS   /   %d ms   ·   %d", count.Invoke("low"), count.Invoke("peak"), count.Invoke("samples")))
		}
	} else if selected == "NSGoReady" {
		field(1, L("party"), Text(Call("math.max", 1, Call("GetNumGroupMembers"))))
		control(5, L("roles"), "", false)
		control(6, L("start"), "start", true)
		control(7, L("missing"), "missing", false)
		control(8, L("refresh"), "@refresh", false)
		count := meta.Get("count")
		if count.Has() && Number(count.Invoke("ready")) >= 0 {
			field(2, L("counts"), Format("%d   /   %d   /   %d", count.Invoke("ready"), count.Invoke("no"), count.Invoke("waiting")))
		}
		status.Do("SetText", L("leader"))
	} else if selected == "NSGoBags" || selected == "NSGoGear" {
		limit := meta.Get("count").Invoke("threshold")
		alert := L("off")
		if selected == "NSGoBags" {
			count := meta.Get("count")
			free := count.Invoke("free")
			bags := Format("%d / %d", free, count.Invoke("all"))
			reagents := Format("%d / %d", Call("C_Container.GetContainerNumFreeSlots", 5), Call("C_Container.GetContainerNumSlots", 5))
			if dark {
				field(1, L("free"), bags)
				field(3, L("reagents"), reagents)
			} else {
				field(1, L("free"), Cat(bags, "   ·   ", L("reagents"), "   ", reagents))
			}
			if Number(limit) > 0 {
				alert = Format(L("belowSlots"), limit)
			}
			field(2, L("alert"), alert)
		} else {
			value := "—"
			if meta.Get("count").Has() {
				minimum := Number(meta.Get("count").Invoke("minimum"))
				if minimum >= 0 {
					value = Format("%d%%", minimum)
				}
			}
			field(1, L("minimum"), value)
			if Number(limit) > 0 {
				alert = Format(L("belowWear"), limit)
			}
			field(2, L("alert"), alert)
		}
		if selected == "NSGoBags" && registry.Get("NSGoInventory").Has() {
			control(5, L("bagGrid"), "@bagGrid", true)
		} else if selected == "NSGoGear" && registry.Get("NSGoStats").Has() {
			control(5, L("wearView"), "@wear", true)
		}
		db := World.Get(Cat(selected, "DB"))
		control(6, L("widget"), "widget", db.Has() && db.Get("widget").Has())
		control(7, L("disableLimit"), "off", Number(limit) == 0)
		control(8, L("defaultLimit"), "default", false)
		control(9, L("report"), "", true)
		control(10, L("refresh"), "@refresh", false)
		control(11, L("limit"), "next", false)
		control(12, L("breakdown"), "detail", false)
	} else {
		control(1, L("open"), Text(meta.Get("action")), true)
	}
}

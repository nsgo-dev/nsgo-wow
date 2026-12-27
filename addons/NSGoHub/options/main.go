package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var cfg = Config()
var registry = World.Get("NSGoWoW").Get("registry")
var catalog V
var root V
var tiles = Table()
var tabs = Table()
var lines = Table()
var controls = Table()
var names = Table()
var items = Table()
var matches = Table()
var heading V
var hint V
var status V
var search V
var placeholder V
var pager V
var previous V
var next V
var empty V
var query = ""
var group = ""
var selected = "home"
var page = 0
var pages = 1.0

func tab(index float64, title, key string) {
	b := button(19+(index-1)*121.5, 75, 120.5, 39, title, 126, 40, Wrap(func() {
		group = key
		page = 0
		selected = ""
		search.Do("ClearFocus")
		draw()
	}))
	b.Set("section", key)
	tabs.Set(index, b)
}

func add(id, name, command, icon, section string) {
	item := Table()
	item.Set("id", id)
	item.Set("name", name)
	item.Set("command", command)
	item.Set("section", section)
	item.Set("icon", Cat("Interface\\Icons\\", icon))
	item.Set("terms", Call("string.lower", Cat(name, " ", id, " ", command, " ", section)))
	names.Set(id, item)
	Call("table.insert", items, item)
}
func populate() {
	items = Table()
	add("home", L("general"), "/nswow", "INV_Misc_Gear_01", "UI")
	appendCategory(false)
	add("memory", L("memory"), "/nswow mem", "INV_Misc_Book_09", "UI")
	appendCategory(true)
}
func appendCategory(board bool) {
	i := 1.0
	for i <= Number(catalog.Get("count")) {
		id := Text(catalog.Get(Text(i)))
		if cfg.Get(Cat(id, "Board")).Has() == board {
			caption := Private.Get("messages").Get(id)
			if !caption.Has() {
				caption = Wrap(Text(Call("string.sub", id, 5)))
			}
			icon := cfg.Get(Cat(id, "Icon"))
			if !icon.Has() || Text(icon) == "" {
				icon = Wrap("INV_Misc_EngGizmos_19")
			}
			section := cfg.Get(Cat(id, "Group"))
			if Text(section) != "Daily" && Text(section) != "Group" && Text(section) != "Map" && Text(section) != "Combat" {
				section = Wrap("UI")
			}
			cmd := L("unloaded")
			meta := registry.Get(id)
			if meta.Has() {
				cmd = Cat("/", meta.Get("command"))
			}
			add(id, Text(caption), cmd, Text(icon), Text(section))

		}
		i++
	}
}
func choose(b V) { selectItem(Text(b.Get("id"))) }
func selectItem(id string) {
	search.Do("ClearFocus")
	selected = id
	draw()
}
func draw() {
	total := 0
	i := 1
	for items.Get(i).Has() {
		item := items.Get(i)
		if (group == "" || Text(item.Get("section")) == group) && (query == "" || Call("string.find", item.Get("terms"), query, 1, true).Has()) {
			total++
			matches.Set(total, item)
		}
		i++
	}
	pages = Number(Call("math.max", 1, Call("math.ceil", Number(total)/8)))
	if Number(page) >= pages {
		page = 0
	}
	visible := false
	i = 1
	for i <= 8 {
		b := tiles.Get(i)
		index := page*8 + i
		b.Do("SetShown", index <= total)
		if index <= total {
			item := matches.Get(index)
			b.Set("id", item.Get("id"))
			b.Get("caption").Do("SetText", item.Get("name"))
			b.Get("hint").Do("SetText", item.Get("command"))
			b.Get("icon").Do("SetTexture", item.Get("icon"))
			if Text(item.Get("id")) == selected {
				visible = true
			}
		}
		i++
	}
	if !visible && selected != "changes" {
		if total > 0 {
			selected = Text(matches.Get(page*8 + 1).Get("id"))
		} else {
			selected = "home"
		}
	}
	i = 1
	for i <= 8 {
		b := tiles.Get(i)
		if Text(b.Get("id")) == selected {
			skin(b.Get("bg"), 64, 58)
		} else {
			skin(b.Get("bg"), 2, 58)
		}
		i++
	}
	i = 1
	for i <= 6 {
		b := tabs.Get(i)
		if Text(b.Get("section")) == group {
			skin(b.Get("bg"), 170, 40)
		} else {
			skin(b.Get("bg"), 126, 40)
		}
		i++
	}
	empty.Do("SetShown", total == 0)
	previous.Do("SetEnabled", page > 0)
	if page == 0 {
		previous.Do("SetAlpha", 0.52)
	} else {
		previous.Do("SetAlpha", 1)
	}
	if Number(page+1) >= pages {
		next.Do("SetAlpha", 0.52)
	} else {
		next.Do("SetAlpha", 1)
	}
	next.Do("SetEnabled", Number(page+1) < pages)
	pager.Do("SetText", Format("%d  /  %d", page+1, pages))
	details()
}
func manage() {
	if Call("InCombatLockdown").Has() {
		status.Do("SetText", L("combat"))
		return
	}
	if World.Get("AddonList").Has() && World.Get("ShowUIPanel").Has() {
		root.Do("Hide")
		Call("ShowUIPanel", World.Get("AddonList"))
	} else {
		status.Do("SetText", L("manageHint"))
	}
}
func toggle(list V, force bool) {
	catalog = list
	if !force && root.Has() && root.Do("IsShown").Has() {
		root.Do("Hide")
		return
	}
	if !root.Has() {
		create()
	}
	parent := World.Get("UIParent")
	root.Do("SetScale", Call("math.min", 1, (Number(parent.Do("GetWidth"))-20)/768, (Number(parent.Do("GetHeight"))-20)/480))
	populate()
	draw()
	root.Do("Show")
}
func main() { World.Set(Name, toggle) }

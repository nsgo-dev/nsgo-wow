package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var cfg = Config()
var suite = World.Get("NSGoWoW")
var registry = suite.Get("registry")
var indexed = 0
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
var dark bool
var perPage = 8
var locate bool
var classicRoot V
var darkRoot V

func tab(index float64, title, key string) {
	click := Wrap(func() {
		group = key
		page = 0
		selected = ""
		search.Do("ClearFocus")
		draw()
	})
	x := 24.0
	y := 140.0
	span := 142.0
	if dark {
		x = 239
		y = 66
		span = 127
	}
	b := flat(root, x+(index-1)*span, y, span-3, 40, title, click)
	b.Set("underline", box(b, 12, 38, span-27, 2, 0.38, 0.88, 0.81))
	b.Set("section", key)
	tabs.Set(index, b)
}

func add(id, name, command, icon, section string) {
	item := Table()
	item.Set("id", id)
	item.Set("name", name)
	item.Set("command", command)
	item.Set("section", section)
	item.Set("icon", Number(icon))
	terms := Cat(name, " ", id, " ", command, " ", section)
	aliases := cfg.Get(Cat(id, "Aliases"))
	if aliases.Has() {
		terms = Cat(terms, aliases)
	}
	meta := registry.Get(id)
	if meta.Has() {
		terms = Cat(terms, " ", meta.Get("category"))
		i := 1
		for i <= 4 {
			mode := meta.Get(Cat("mode", i))
			if mode.Has() {
				terms = Cat(terms, " ", command, " ", mode, " ", meta.Get("messages").Get(mode))
			}
			i++
		}
	}
	item.Set("terms", Call("string.lower", terms))
	names.Set(id, item)
	Call("table.insert", items, item)
}
func populate() {
	// Registration order is append-only. Both layouts share the same
	// search index, including modules added after the first open.
	order := suite.Get("order")
	if items.Get(1).Has() && !order.Get(indexed+1).Has() {
		return
	}
	for order.Get(indexed + 1).Has() {
		indexed++
	}
	items = Table()
	add("home", L("general"), "/nswow", "0", "UI")
	appendCategory(false)
	add("memory", L("memory"), "/nswow mem", "1", "UI")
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
			icon := cfg.Get(Cat(id, "Symbol"))
			if !icon.Has() || Text(icon) == "" {
				icon = Wrap("0")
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
	remember(id)
	draw()
}
func matchesTerms(terms V, filter string) bool {
	for filter != "" {
		word := Call("string.match", filter, "^%S+")
		if !word.Has() || !Call("string.find", terms, word, 1, true).Has() {
			return false
		}
		filter = Text(Call("string.gsub", filter, "^%S+%s*", ""))
	}
	return true
}
func draw() {
	root.Get("hub_bridge").Do("SetShown", registry.Get("NSGoBridge").Has())
	filter := Text(Call("string.match", query, "^%s*(.-)%s*$"))
	total := 0
	i := 1
	for items.Get(i).Has() {
		item := items.Get(i)
		if (group == "" || Text(item.Get("section")) == group) && matchesTerms(item.Get("terms"), filter) {
			total++
			matches.Set(total, item)
			if locate && Text(item.Get("id")) == selected {
				page = (total - 1 - (total-1)%perPage) / perPage
			}
		}
		i++
	}
	locate = false
	pages = Number(Call("math.max", 1, Call("math.ceil", Number(total)/Number(perPage))))
	if Number(page) >= pages {
		page = 0
	}
	visible := false
	i = 1
	for i <= perPage {
		b := tiles.Get(i)
		index := page*perPage + i
		b.Do("SetShown", index <= total)
		if index <= total {
			item := matches.Get(index)
			b.Set("id", item.Get("id"))
			b.Get("caption").Do("SetText", item.Get("name"))
			if !dark {
				b.Get("hint").Do("SetText", item.Get("command"))
			}
			setSymbol(b.Get("icon"), Number(item.Get("icon")))
			if Text(item.Get("id")) == selected {
				visible = true
			}
		}
		i++
	}
	if !visible && selected != "changes" {
		if total > 0 {
			selected = Text(matches.Get(page*perPage + 1).Get("id"))
		} else {
			selected = "empty"
		}
	}
	i = 1
	for i <= perPage {
		b := tiles.Get(i)
		paint(b, Text(b.Get("id")) == selected)
		i++
	}
	i = 1
	for i <= 6 {
		b := tabs.Get(i)
		paint(b, Text(b.Get("section")) == group)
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
	updatePin()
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

// Keep only one active set of references. Each presentation allocates
// its controls on first use and reuses them on subsequent switches.
func activate(sidebar bool) {
	if root.Has() && dark == sidebar {
		return
	}
	if root.Has() {
		root.Do("Hide")
	}
	dark = sidebar
	perPage = 8
	root = classicRoot
	if dark {
		perPage = 16
		root = darkRoot
	}
	if !root.Has() {
		tiles = Table()
		tabs = Table()
		lines = Table()
		controls = Table()
		if dark {
			createDark()
			darkRoot = root
		} else {
			create()
			classicRoot = root
		}
		edit := search
		root.Do("SetScript", "OnHide", func() { edit.Do("ClearFocus") })
		root.Set("hub_tiles", tiles)
		root.Set("hub_tabs", tabs)
		root.Set("hub_lines", lines)
		root.Set("hub_controls", controls)
		root.Set("hub_heading", heading)
		root.Set("hub_hint", hint)
		root.Set("hub_status", status)
		root.Set("hub_search", search)
		root.Set("hub_placeholder", placeholder)
		root.Set("hub_pager", pager)
		root.Set("hub_previous", previous)
		root.Set("hub_next", next)
		root.Set("hub_empty", empty)
	} else {
		tiles = root.Get("hub_tiles")
		tabs = root.Get("hub_tabs")
		lines = root.Get("hub_lines")
		controls = root.Get("hub_controls")
		heading = root.Get("hub_heading")
		hint = root.Get("hub_hint")
		status = root.Get("hub_status")
		search = root.Get("hub_search")
		placeholder = root.Get("hub_placeholder")
		pager = root.Get("hub_pager")
		previous = root.Get("hub_previous")
		next = root.Get("hub_next")
		empty = root.Get("hub_empty")
	}
	locate = true
}
func toggle(list V, kind string) {
	catalog = list
	if desk.Has() && desk.Do("IsShown").Has() {
		desk.Do("Hide")
		if kind == "toggle" {
			return
		}
	}
	if kind == "setup" || kind == "welcome" {
		showSetup()
		return
	}
	if kind == "classic" || kind == "dark" {
		applyLayout(kind, scaleValue())
		return
	}
	if wizard.Has() && wizard.Do("IsShown").Has() {
		restoreHub = false
		wizard.Do("Hide")
	}
	if kind == "toggle" && root.Has() && root.Do("IsShown").Has() {
		root.Do("Hide")
		return
	}
	showHub()
}
func showHub() {
	activate(layoutName() == "dark")
	sizePanel()
	populate()
	search.Do("SetText", query)
	placeholder.Do("SetShown", query == "")
	root.Get("clearSearch").Do("SetShown", query != "")
	draw()
	root.Do("Show")
}
func main() {
	World.Set(Name, toggle)
	suite.Set("boardChanged", func(id string) {
		if selected == id && root.Has() && root.Do("IsShown").Has() {
			details()
		}
	})
}

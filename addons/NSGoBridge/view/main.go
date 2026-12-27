package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

// Only known, locally registered slash handlers can be launched. User text
// is used exclusively for searching. No automatic loading or enable changes.
var catalog = Table()

func add(id, related, key, alias string) {
	e := Table()
	e.Set("id", id)
	e.Set("related", related)
	e.Set("key", key)
	e.Set("alias", alias)
	Call("table.insert", catalog, e)
}
func loaded(id V) bool {
	api := World.Get("C_AddOns")
	if !api.Has() || !api.Get("IsAddOnLoaded").Has() {
		return false
	}
	_, yes := Results2(Call("C_AddOns.IsAddOnLoaded", id))
	return yes.Has()
}
func available(e V) bool {
	key := e.Get("key")
	if Text(key) == "" || !Call("C_AddOns.DoesAddOnExist", e.Get("id")).Has() || !loaded(e.Get("id")) {
		return false
	}
	slash := World.Get(Cat("SLASH_", key, "1"))
	return slash.Has() && Call("string.lower", slash) == e.Get("alias") && Call("type", World.Get("SlashCmdList").Get(key)) == Wrap("function")
}
func render(b V, mode string) {
	api := World.Get("C_AddOns")
	if !api.Has() || !api.Get("DoesAddOnExist").Has() {
		return
	}
	choice := Number(b.Get("choice"))
	i := 1
	for catalog.Get(i).Has() {
		e := catalog.Get(i)
		id := e.Get("id")
		related := e.Get("related")
		exists := Call("C_AddOns.DoesAddOnExist", id).Has()
		active := exists && loaded(id)
		meta := suite.Get("registry").Get(related)
		if (mode == "catalog" || mode == "installed" && exists || mode == "loaded" && active || mode == "overlap" && active && meta.Has()) && suite.Get("matches").Invoke(Cat(id, " ", related, " ", e.Get("alias")), b.Get("query")).Has() {
			state := L("absent")
			if active {
				state = L("running")
			} else if exists {
				state = L("idle")
			}
			if choice == 2 {
				if available(e) {
					state = Text(e.Get("alias"))
				} else {
					state = "—"
				}
			} else if choice == 3 || mode == "overlap" {
				state = "—"
				if meta.Has() {
					state = Cat("/", meta.Get("command"))
				}
			}
			b.Get("row").Invoke(id, state, e)
		}
		i++
	}
}
func pick(e V, mode string, b V) {
	id := e.Get("id")
	meta := suite.Get("registry").Get(e.Get("related"))
	choice := Number(b.Get("choice"))
	if choice == 2 {
		if !available(e) {
			Call("print", L("blocked"))
			return
		}
		if !Call("pcall", World.Get("SlashCmdList").Get(e.Get("key")), "").Has() {
			Call("print", L("failed"))
		}
	} else if choice == 3 {
		if !meta.Has() {
			Call("print", L("noModule"))
			return
		}
		if meta.Get("id") == Wrap("NSGoCell") {
			meta.Get("execute").Invoke("test")
		} else {
			meta.Get("execute").Invoke("")
		}
	} else {
		info := Text(id)
		if Call("C_AddOns.DoesAddOnExist", id).Has() && World.Get("C_AddOns").Get("GetAddOnMetadata").Has() {
			version := Call("C_AddOns.GetAddOnMetadata", id, "Version")
			if version.Has() {
				info = Cat(info, "  ", version)
			}
		}
		if Call("C_AddOns.DoesAddOnExist", id).Has() && loaded(id) && World.Get("UpdateAddOnMemoryUsage").Has() && World.Get("GetAddOnMemoryUsage").Has() {
			Call("UpdateAddOnMemoryUsage")
			usage := Call("GetAddOnMemoryUsage", id)
			if usage.Has() {
				info = Cat(info, "  ·  ", Format("%.1f KiB", usage))
			}
		}
		if available(e) {
			info = Cat(info, "  ", e.Get("alias"))
		}
		if meta.Has() {
			info = Cat(info, "  ·  ", L("pair"), "  /", meta.Get("command"))
		}
		Call("print", info)
	}
}
func main() {
	cfg := Config()
	i := 1
	for cfg.Get(Cat(i, "id")).Has() {
		alias := ""
		if cfg.Get(Cat(i, "alias")).Has() {
			alias = Text(cfg.Get(Cat(i, "alias")))
		}
		add(Text(cfg.Get(Cat(i, "id"))), Text(cfg.Get(Cat(i, "related"))), Text(cfg.Get(Cat(i, "key"))), alias)
		i++
	}
	Private.Set("Render", render)
	Private.Set("Filter", true)
	Private.Set("Pick", pick)
}

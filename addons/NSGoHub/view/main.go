package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var catalog = Config()
var registry = World.Get("NSGoWoW").Get("registry")

// A separately installed plugin can join an existing profile at login.
var indexed = 0
var known V

func discover() {
	if !known.Has() {
		known = Table()
		i := 1.0
		for i <= Number(catalog.Get("count")) {
			known.Set(catalog.Get(Text(i)), true)
			i++
		}
		known.Set(Name, true)
	}
	order := World.Get("NSGoWoW").Get("order")
	for order.Get(indexed + 1).Has() {
		indexed++
		id := order.Get(indexed)
		if !known.Get(id).Has() {
			n := Number(catalog.Get("count")) + 1
			catalog.Set(Text(n), id)
			catalog.Set("count", Text(n))
			known.Set(id, true)
		}
	}
}

// Only a first visit or an explicit request loads the setup UI.
var offered bool
var deferred bool

func showOptions(kind string) {
	if Call("InCombatLockdown").Has() {
		if kind == "welcome" {
			deferred = true
		} else {
			Call("print", L("combat"))
		}
		return
	}
	opt := Cat(Name, "_Options")
	if !World.Get(opt).Has() {
		Call("C_AddOns.LoadAddOn", opt)
	}
	if !World.Get(opt).Has() {
		Call("print", L("noPanel"))
		return
	}
	discover()
	offered = true
	deferred = false
	World.Get(opt).Invoke(catalog, kind)
}
func action(kind, arg string) {
	if kind == "pause" {
		// Never load options for a combat event. Dismiss the dashboard
		// without reopening it when combat ends.
		panel := World.Get("NSGoHubPanel")
		if panel.Has() {
			panel.Do("Hide")
		}
		sidebar := World.Get("NSGoHubDarkPanel")
		if sidebar.Has() {
			sidebar.Do("Hide")
		}
		desk := World.Get("NSGoWorkspace")
		if desk.Has() {
			desk.Do("Hide")
		}
		setup := World.Get("NSGoHubSetup")
		if setup.Has() && setup.Do("IsShown").Has() {
			setup.Do("Hide")
			deferred = true
		}
		return
	}
	if kind == "resume" {
		if deferred {
			showOptions("welcome")
		}
		return
	}
	if kind == "welcome" {
		if !offered {
			db := activePrefs()
			if !db.Has() || (Text(db.Get("layout")) != "classic" && Text(db.Get("layout")) != "dark") {
				showOptions(kind)
			}
			offered = true
		}
		return
	}
	if kind == "setup" || kind == "dark" || kind == "classic" || kind == "toggle" || kind == "open" {
		showOptions(kind)
		return
	}
	if kind == "attach" {
		attachMenu()
		restyle()
		return
	}
	if kind == "language" {
		db := World.Get("NSGoRuntimeDB")
		if !db.Has() {
			db = Table()
			World.Set("NSGoRuntimeDB", db)
		}
		if arg == "lang auto" {
			db.Set("language", nil)
		} else {
			db.Set("language", Call("string.sub", arg, 6))
		}
		Call("print", L("apply"))
		return
	}
	discover()
	if kind == "audit" {
		auditModes()
		return
	}
	if kind == "check" {
		checkSuite()
		return
	}
	total := 0.0
	if kind == "mem" {
		if !World.Get("UpdateAddOnMemoryUsage").Has() || !World.Get("GetAddOnMemoryUsage").Has() {
			Call("print", L("noMemory"))
			return
		}
		Call("UpdateAddOnMemoryUsage")
		runtimeKB := Number(Call("GetAddOnMemoryUsage", "NSGoRuntime"))
		hub := Number(Call("GetAddOnMemoryUsage", Name))
		if World.Get(Cat(Name, "_Options")).Has() {
			hub = hub + Number(Call("GetAddOnMemoryUsage", Cat(Name, "_Options")))
		}
		total = runtimeKB + hub
		Call("print", Format("NSGo Runtime  %.1f KiB    Hub  %.1f KiB", runtimeKB, hub))
	}
	i := 1.0
	for i <= Number(catalog.Get("count")) {
		id := catalog.Get(Text(i))
		meta := registry.Get(id)
		if !meta.Has() {
			Call("print", Cat(id, "  ", L("unloaded")))
		} else if kind == "mem" {
			mem := Number(Call("GetAddOnMemoryUsage", id))
			opt := Cat(id, "_Options")
			if World.Get(opt).Has() {
				mem = mem + Number(Call("GetAddOnMemoryUsage", opt))
			}
			total = total + mem
			Call("print", Format("%s  %.1f KiB", id, mem))
		} else {
			Call("print", Format("%s  %s    /%s", meta.Get("title"), meta.Get("version"), meta.Get("command")))
		}
		i++
	}
	if kind == "mem" {
		Call("print", Format(L("total"), total))
	}
}
func main() { Private.Set("Action", action); World.Get("NSGoWoW").Set("restyle", restyle) }

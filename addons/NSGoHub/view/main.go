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
func action(kind, arg string) {
	if kind == "attach" {
		attachMenu()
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
	total := 0.0
	if kind == "toggle" || kind == "open" {
		opt := Cat(Name, "_Options")
		if !World.Get(opt).Has() {
			Call("C_AddOns.LoadAddOn", opt)
		}
		if World.Get(opt).Has() {
			World.Get(opt).Invoke(catalog, kind == "open")
		} else {
			Call("print", L("noPanel"))
		}
		return
	}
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
func main() { Private.Set("Action", action) }

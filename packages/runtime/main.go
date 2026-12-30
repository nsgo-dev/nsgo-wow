// The shared runtime owns the interpreter code and the suite registry.
// Each call to start creates a private environment for one plugin.
package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var run = VM()
var registry = Table()
var suite = Table()
var order = Table()
var events = Table()
var frame V

func subscribe(event string, dispatch V, fn int) {
	registerEvent(event, Wrap(func() { dispatch.Invoke(fn) }))
}
func registerEvent(event string, fn V) {
	listeners := events.Get(event)
	if !listeners.Has() {
		listeners = Table()
		events.Set(event, listeners)
		frame.Do("RegisterEvent", event)
	}
	Call("table.insert", listeners, fn)
}
func deliver(self V, event string, arg1, arg2, arg3, arg4, arg5 V) {
	callbacks := events.Get(event)
	i := 1
	for callbacks.Get(i).Has() {
		if event == "ENCOUNTER_START" || event == "ENCOUNTER_END" {
			Call("xpcall", func() { callbacks.Get(i).Invoke(self, event, arg1, arg2, arg3, arg4, arg5) }, Call("geterrorhandler"))
		} else {
			Call("xpcall", callbacks.Get(i), Call("geterrorhandler"))
		}
		i++
	}
}
func panel(width, height float64) V {
	return makePanel(width, height, Wrap(nil))
}
func makePanel(width, height float64, name V) V {
	root := Call("CreateFrame", "Frame", name, World.Get("UIParent"))
	root.Do("SetSize", width, height)
	root.Do("SetClampedToScreen", true)
	root.Do("SetMovable", true)
	root.Do("EnableMouse", true)
	root.Do("RegisterForDrag", "LeftButton")
	root.Do("SetScript", "OnDragStart", func(self V) { self.Do("StartMoving") })
	root.Do("SetScript", "OnDragStop", func(self V) { self.Do("StopMovingOrSizing") })
	bg := root.Do("CreateTexture", nil, "BACKGROUND")
	bg.Do("SetAllPoints")
	bg.Do("SetColorTexture", 0.032, 0.056, 0.09, 0.96)
	root.Set("surface", bg)
	edge := root.Do("CreateTexture", nil, "BORDER")
	edge.Do("SetPoint", "TOPLEFT")
	edge.Do("SetPoint", "TOPRIGHT")
	edge.Do("SetHeight", 2)
	root.Set("accentEdge", edge)
	edge.Do("SetColorTexture", 0.24, 0.87, 0.74, 1)
	return root
}

func command(meta, callback V) {
	key := Cat("NSGOWOW_", Call("string.upper", meta.Get("id")))
	World.Set(Cat("SLASH_", key, "1"), Cat("/", meta.Get("command")))
	World.Get("SlashCmdList").Set(key, callback)
	meta.Set("execute", callback)
}

func start(meta V, implementation V, program V) {
	id := Text(meta.Get("id"))
	meta.Set("messages", implementation.Get("messages"))
	meta.Set("count", implementation.Get("Count"))
	meta.Set("category", implementation.Get("messages").Get("category"))
	if implementation.Get("deferred").Has() {
		meta.Set("view", implementation)
	}
	registry.Set(id, meta)
	if implementation.Get("EncounterEvent").Has() {
		registerEvent("ENCOUNTER_START", implementation.Get("EncounterEvent"))
		registerEvent("ENCOUNTER_END", implementation.Get("EncounterEvent"))
	}
	Call("table.insert", order, id)

	// Keep dispatch references in the VM host, separate from the view. A
	// registration-only program can be collected as soon as main returns.
	run.Invoke(program, func(dispatch V) V {
		host := Table()
		host.Set("Count", implementation.Get("Count"))
		host.Set("Signal", implementation.Get("Signal"))
		if meta.Get("mode1").Has() {
			host.Set("Panel", func() {
				command(meta, Wrap(func(arg string) {
					openBoard(meta, implementation, Text(Call("string.match", arg, "^%s*(.-)%s*$")))
				}))
			})
			host.Set("RefreshOn", func(event string) {
				if !implementation.Get("events").Has() {
					implementation.Set("events", Table())
				}
				Call("table.insert", implementation.Get("events"), event)
			})
			host.Set("Action", func(kind, arg string) {
				if kind == "scene" {
					meta.Set("scene", arg)
				} else if kind == "arrive" || kind == "depart" {
					scene(meta, implementation, kind)
				} else if kind == "open" {
					openBoard(meta, implementation, arg)
				} else if kind == "observe" || kind == "observeLoaded" {
					if kind == "observe" && !Call("InCombatLockdown").Has() {
						loadView(meta, implementation)
					}
					if implementation.Get("Observe").Has() {
						implementation.Get("Observe").Invoke(arg)
					}
				} else if kind == "restore" {
					db := World.Get(Cat(id, "DB"))
					if db.Has() && (db.Get("restore").Has() || id == "NSGoChat" && db.Get("muteEnabled").Has()) && loadView(meta, implementation) && implementation.Get("Restore").Has() {
						implementation.Get("Restore").Invoke()
					}
				} else if kind == "update" {
					updateBoard(id)
				}
			})
		} else {
			host.Set("Action", implementation.Get("Action"))
		}
		host.Set("On", func(event string, fn int) { subscribe(event, dispatch, fn) })
		host.Set("Slash", func(fn int) {
			command(meta, Wrap(func(arg string) { dispatch.Invoke(fn, Call("string.match", arg, "^%s*(.-)%s*$")) }))
		})
		host.Set("Print", World.Get("print"))
		host.Set("Notify", func(key string) { Call("print", implementation.Get("messages").Get(key)) })
		host.Set("Itoa", World.Get("tostring"))
		host.Set("Combat", func() bool { return Call("InCombatLockdown").Has() })
		return host
	})
}
func main() {
	frame = Call("CreateFrame", "Frame")
	frame.Do("SetScript", "OnEvent", deliver)
	suite.Set("locale", locale)
	suite.Set("paintBoards", func() {
		i := 1
		for windows.Has() && order.Get(i).Has() {
			b := windows.Get(order.Get(i))
			if b.Has() {
				paintSelection(b)
				if b.Get("choice").Has() {
					paintFilters(b)
				}
				present(b)
			}
			i++
		}
	})
	suite.Set("safe", safe)
	suite.Set("update", updateBoard)
	suite.Set("coin", func(amount V) V {
		if World.Get("C_CurrencyInfo").Has() && World.Get("C_CurrencyInfo").Get("GetCoinTextureString").Has() {
			return Call("C_CurrencyInfo.GetCoinTextureString", amount)
		}
		return Call("GetCoinTextureString", amount)
	})
	suite.Set("matches", func(name, query V) bool {
		return Text(query) == "" || Call("string.find", Call("string.lower", Text(name)), Call("string.lower", query), 1, true).Has()
	})
	suite.Set("position", mapPosition)
	suite.Set("fields", fields)
	suite.Set("mapName", mapName)
	suite.Set("waypoint", waypoint)
	suite.Set("time", clock)
	suite.Set("showModel", showModel)
	suite.Set("hideModel", hideModel)
	suite.Set("db", settings)
	suite.Set("clearAccountView", clearAccountView)
	suite.Set("accountAction", accountAction)
	suite.Set("accountControls", accountControls)
	suite.Set("panel", panel)
	suite.Set("smallButton", tool)
	suite.Set("floating", floating)
	suite.Set("start", start)
	suite.Set("registry", registry)
	suite.Set("order", order)
	World.Set("NSGoWoW", suite)
}

func locale() string {
	db := World.Get("NSGoRuntimeDB")
	if db.Has() && db.Get("language").Has() {
		return Text(db.Get("language"))
	}
	if World.Get("GetLocale").Has() {
		return Text(Call("GetLocale"))
	}
	return "enUS"
}

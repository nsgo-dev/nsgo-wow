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
	listeners := events.Get(event)
	if !listeners.Has() {
		listeners = Table()
		events.Set(event, listeners)
		frame.Do("RegisterEvent", event)
	}
	Call("table.insert", listeners, func() { dispatch.Invoke(fn) })
}
func deliver(self V, event string) {
	callbacks := events.Get(event)
	i := 1
	for callbacks.Get(i).Has() {
		Call("xpcall", callbacks.Get(i), Call("geterrorhandler"))
		i++
	}
}
func panel(width, height float64) V {
	root := Call("CreateFrame", "Frame", nil, World.Get("UIParent"))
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
	edge := root.Do("CreateTexture", nil, "BORDER")
	edge.Do("SetPoint", "TOPLEFT")
	edge.Do("SetPoint", "TOPRIGHT")
	edge.Do("SetHeight", 2)
	edge.Do("SetColorTexture", 0.24, 0.87, 0.74, 1)
	return root
}

func start(meta V, implementation V, program V) {
	id := Text(meta.Get("id"))
	slash := Text(meta.Get("command"))
	meta.Set("messages", implementation.Get("messages"))
	meta.Set("category", implementation.Get("messages").Get("category"))
	registry.Set(id, meta)
	Call("table.insert", order, id)

	run.Invoke(program, func(dispatch V) V {
		implementation.Set("On", func(event string, fn int) {
			subscribe(event, dispatch, fn)
		})
		implementation.Set("Slash", func(fn int) {
			key := Cat("NSGOWOW_", Call("string.upper", id))
			callback := func(arg string) { dispatch.Invoke(fn, Call("string.match", arg, "^%s*(.-)%s*$")) }
			World.Set(Cat("SLASH_", key, "1"), Cat("/", slash))
			World.Get("SlashCmdList").Set(key, callback)
			meta.Set("execute", callback)
		})
		implementation.Set("Print", World.Get("print"))
		implementation.Set("Notify", func(key string) { Call("print", implementation.Get("messages").Get(key)) })
		implementation.Set("Itoa", World.Get("tostring"))
		implementation.Set("Combat", func() bool { return Call("InCombatLockdown").Has() })
		return implementation
	})
}
func main() {
	frame = Call("CreateFrame", "Frame")
	frame.Do("SetScript", "OnEvent", deliver)
	suite.Set("locale", locale)
	suite.Set("panel", panel)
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

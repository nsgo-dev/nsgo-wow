package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")
var events V
var enabled bool
var log = Table()

func received(self V, event string, msg, sender V) {
	if !enabled || !suite.Get("safe").Invoke(msg).Has() || !suite.Get("safe").Invoke(sender).Has() || !msg.Has() || !sender.Has() {
		return
	}
	entry := Table()
	entry.Set("name", sender)
	entry.Set("text", msg)
	entry.Set("time", Call("date", "%H:%M"))
	Call("table.insert", log, 1, entry)
	log.Set(31, nil)
	suite.Get("update").Invoke(Name)
}
func render(b V, mode string) {
	if mode == "on" && !enabled {
		if !events.Has() {
			events = Call("CreateFrame", "Frame")
			events.Do("SetScript", "OnEvent", received)
		}
		events.Do("RegisterEvent", "CHAT_MSG_WHISPER")
		enabled = true
	} else if mode == "off" && enabled {
		events.Do("UnregisterAllEvents")
		enabled = false
		log = Table()
	}
	if !enabled {
		b.Get("row").Invoke(L("state"), L("no"))
		return
	}
	b.Get("row").Invoke(L("state"), L("yes"))
	i := 1
	for log.Get(i).Has() {
		entry := log.Get(i)
		b.Get("row").Invoke(Cat(entry.Get("time"), "   ", entry.Get("name")), entry.Get("text"), entry)
		i++
	}
}
func pick(entry V, mode string) {
	Call("print", Cat(entry.Get("time"), "   ", entry.Get("name"), "  ", entry.Get("text")))
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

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
	seen := Table()
	i := 1
	choice := Number(b.Get("choice"))
	for log.Get(i).Has() {
		entry := log.Get(i)
		name := entry.Get("name")
		query := b.Get("query")
		if choice != 3 && suite.Get("matches").Invoke(name, query).Has() || choice != 2 && suite.Get("matches").Invoke(entry.Get("text"), query).Has() {
			if mode == "senders" {
				if !seen.Get(name).Has() {
					seen.Set(name, true)
					matches := 0
					j := 1
					for log.Get(j).Has() {
						if log.Get(j).Get("name") == name {
							matches++
						}
						j++
					}
					b.Get("row").Invoke(name, Cat(matches, "  ·  ", entry.Get("time")), entry)
				}
			} else {
				b.Get("row").Invoke(Cat(entry.Get("time"), "   ", name), entry.Get("text"), entry)
			}
		}
		i++
	}
}
func pick(entry V, mode string) {
	if mode == "senders" {
		name := entry.Get("name")
		if suite.Get("safe").Invoke(name).Has() && name.Has() && !Call("string.find", name, "[%s|/]").Has() {
			util := World.Get("ChatFrameUtil")
			if util.Has() && util.Get("OpenChat").Has() {
				util.Get("OpenChat").Invoke(Cat("/w ", name, " "))
			} else if World.Get("ChatFrame_OpenChat").Has() {
				Call("ChatFrame_OpenChat", Cat("/w ", name, " "))
			}
		}
		return
	}
	Call("print", Cat(entry.Get("time"), "   ", entry.Get("name"), "  ", entry.Get("text")))
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

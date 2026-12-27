package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func show(b V, unit string) {
	if !Call("UnitExists", unit).Has() {
		return
	}
	name := Call("UnitCastingInfo", unit)
	if !suite.Get("safe").Invoke(name).Has() || name.Has() {
		b.Get("row").Invoke(name, Cat(unit, "  ", L("cast")))
		return
	}
	channel := Call("UnitChannelInfo", unit)
	if !suite.Get("safe").Invoke(channel).Has() || channel.Has() {
		b.Get("row").Invoke(channel, Cat(unit, "  ", L("channel")))
	}
}
func render(b V, mode string) {
	if !World.Get("UnitCastingInfo").Has() {
		return
	}
	if mode == "units" {
		show(b, "player")
		show(b, "target")
		show(b, "focus")
		return
	}
	i := 1
	for i <= 5 {
		show(b, Cat("boss", i))
		i++
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Tick", 0.2)
}

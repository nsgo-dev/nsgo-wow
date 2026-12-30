package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("C_UnitAuras").Has() {
		return
	}
	unit := "player"
	filter := "HARMFUL"
	if mode == "buffs" {
		filter = "HELPFUL"
	} else if mode == "target" || mode == "focus" {
		unit = mode
	}
	if !Call("UnitExists", unit).Has() {
		return
	}
	i := 1
	for i <= 80 {
		aura := Call("C_UnitAuras.GetAuraDataByIndex", unit, i, filter)
		if !aura.Has() {
			break
		}
		var elapsed V
		t := L("active")
		choice := Number(b.Get("choice"))
		visible := choice == 1
		finish := aura.Get("expirationTime")
		if suite.Get("safe").Invoke(finish).Has() && finish.Has() && Number(finish) > 0 {
			left := Number(Call("math.max", 0, Number(finish)-Number(Call("GetTime"))))
			t = Text(suite.Get("time").Invoke(left))
			elapsed = Wrap(left)
			visible = visible || choice == 2 && left <= 30 || choice == 3 && left <= 10
		}
		name := aura.Get("name")
		if visible && (Text(b.Get("query")) == "" || suite.Get("safe").Invoke(name).Has() && suite.Get("matches").Invoke(name, b.Get("query")).Has()) {
			count := aura.Get("applications")
			if suite.Get("safe").Invoke(count).Has() && count.Has() && Number(count) > 1 {
				t = Cat(Format(L("stacks"), count), "   ", t)
			}
			b.Get("row").Invoke(name, t)
			b.Get("progress").Invoke(elapsed, aura.Get("duration"))
			if suite.Get("safe").Invoke(aura.Get("icon")).Has() {
				b.Get("icon").Invoke(aura.Get("icon"))
			}
		}
		i++
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Tick", 1)
}

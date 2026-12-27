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
	} else if mode == "target" {
		unit = "target"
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
		t := L("active")
		finish := aura.Get("expirationTime")
		if suite.Get("safe").Invoke(finish).Has() && finish.Has() && Number(finish) > 0 {
			t = Text(suite.Get("time").Invoke(Call("math.max", 0, Number(finish)-Number(Call("GetTime")))))
		}
		b.Get("row").Invoke(aura.Get("name"), t)
		i++
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Tick", 1)
}

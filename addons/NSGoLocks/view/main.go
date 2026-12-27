package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func render(b V, mode string) {
	if !World.Get("GetNumSavedInstances").Has() {
		return
	}
	i := 1.0
	for i <= Number(Call("GetNumSavedInstances")) {
		raid := Nth(8, Call("GetSavedInstanceInfo", i)).Has()
		if Nth(5, Call("GetSavedInstanceInfo", i)).Has() && (mode == "boss" || (raid && mode == "raid") || (!raid && mode == "dungeon")) {
			name := Call("GetSavedInstanceInfo", i)
			n := Number(Nth(11, Call("GetSavedInstanceInfo", i)))
			if mode == "boss" {
				b.Get("row").Invoke(name, Nth(10, Call("GetSavedInstanceInfo", i)))
				j := 1.0
				for j <= n {
					state := L("alive")
					if Nth(3, Call("GetSavedInstanceEncounterInfo", i, j)).Has() {
						state = L("killed")
					}
					b.Get("row").Invoke(Call("GetSavedInstanceEncounterInfo", i, j), state)
					j++
				}
			} else {
				reset := Number(Nth(3, Call("GetSavedInstanceInfo", i)))
				b.Get("row").Invoke(Cat(name, "  ", Nth(10, Call("GetSavedInstanceInfo", i))), Format("%d/%d   %dh %dm", Nth(12, Call("GetSavedInstanceInfo", i)), n, Call("math.floor", reset/3600), Call("math.fmod", Call("math.floor", reset/60), 60)))
			}
		}
		i++
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Signal", func(metric string) {
		if World.Get("RequestRaidInfo").Has() {
			Call("RequestRaidInfo")
		}
	})
}

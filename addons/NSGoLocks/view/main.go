package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func render(b V, mode string) {
	if mode == "reset" {
		calendar(b)
		return
	}
	if !World.Get("GetNumSavedInstances").Has() {
		return
	}
	i := 1.0
	saved := Number(Call("GetNumSavedInstances"))
	for i <= saved {
		name, _, remaining, _, locked, _, _, isRaid, _, difficulty, bosses, kills := Results12(Call("GetSavedInstanceInfo", i))
		raid := isRaid.Has()
		filter := Number(b.Get("choice"))
		reset := Number(remaining)
		total := Number(bosses)
		down := Number(kills)
		if locked.Has() && (filter == 1 || filter == 2 && down < total || filter == 3 && reset <= 86400) && World.Get("NSGoWoW").Get("matches").Invoke(name, b.Get("query")).Has() && (mode == "boss" || mode == "remaining" && down < total || (raid && mode == "raid") || (!raid && mode == "dungeon")) {
			n := total
			if mode == "boss" || mode == "remaining" {
				b.Get("row").Invoke(name, difficulty)
				j := 1.0
				for j <= n {
					state := L("alive")
					boss, _, killed := Results3(Call("GetSavedInstanceEncounterInfo", i, j))
					if killed.Has() {
						state = L("killed")
					}
					if mode == "boss" || !killed.Has() {
						b.Get("row").Invoke(boss, state)
					}
					j++
				}
			} else {
				b.Get("row").Invoke(Cat(name, "  ", difficulty), Format("%d/%d   %dh %dm", down, n, Call("math.floor", reset/3600), Call("math.fmod", Call("math.floor", reset/60), 60)))
			}
		}
		i++
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Tick", 30)
	Private.Set("Render", render)
	Private.Set("Signal", func(metric string) {
		if World.Get("RequestRaidInfo").Has() {
			Call("RequestRaidInfo")
		}
	})
}

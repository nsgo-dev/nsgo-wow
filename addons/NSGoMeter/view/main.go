package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func render(b V, mode string) {
	meter := World.Get("C_DamageMeter")
	if !meter.Has() || !meter.Get("GetCombatSessionFromType").Has() || !Call("C_DamageMeter.IsDamageMeterAvailable").Has() {
		return
	}
	types := World.Get("Enum").Get("DamageMeterType")
	session := World.Get("Enum").Get("DamageMeterSessionType").Get("Current")
	metric := types.Get("DamageDone")
	if mode == "heal" {
		metric = types.Get("HealingDone")
	} else if mode == "interrupt" {
		metric = types.Get("Interrupts")
	} else if mode == "overall" {
		session = World.Get("Enum").Get("DamageMeterSessionType").Get("Overall")
	}
	data := Call("C_DamageMeter.GetCombatSessionFromType", session, metric)
	// Preserve the order returned by the game. Amounts go directly to widgets.
	sources := data.Get("combatSources")
	i := 1
	for sources.Get(i).Has() {
		src := sources.Get(i)
		b.Get("number").Invoke(src.Get("name"), src.Get("totalAmount"), data.Get("maxAmount"))
		i++
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Tick", 1)
}

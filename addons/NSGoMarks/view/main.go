package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func render(b V, mode string) {
	if mode == "pull" {
		i := 5
		for i <= 20 {
			b.Get("row").Invoke(L("start"), Cat(i, " s"), i)
			i = i + 5
		}
		b.Get("row").Invoke(L("stop"), "×", 0)
		return
	}
	if !Call("UnitExists", mode).Has() {
		b.Get("row").Invoke(L("missing"), "—")
		return
	}
	current := Call("GetRaidTargetIndex", mode)
	i := 1
	for i <= 8 {
		label := World.Get(Cat("RAID_TARGET_", i))
		if !label.Has() {
			label = Wrap(i)
		}
		value := Wrap(i)
		if World.Get("NSGoWoW").Get("safe").Invoke(current).Has() && current == value {
			value = Wrap(L("marked"))
		}
		b.Get("row").Invoke(Cat("|TInterface\\TargetingFrame\\UI-RaidTargetingIcon_", i, ":18|t  ", label), value, i)
		i++
	}
	b.Get("row").Invoke(L("clear"), "×", 0)
}
func pick(key V, mode string) {
	if Call("IsInRaid").Has() && !Call("UnitIsGroupLeader", "player").Has() && !Call("UnitIsGroupAssistant", "player").Has() {
		Call("print", L("permission"))
		return
	}
	if mode == "pull" {
		if World.Get("C_PartyInfo").Has() && World.Get("C_PartyInfo").Get("DoCountdown").Has() {
			Call("C_PartyInfo.DoCountdown", key)
		}
	} else if Call("UnitExists", mode).Has() && World.Get("SetRaidTarget").Has() {
		Call("SetRaidTarget", mode, key)
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

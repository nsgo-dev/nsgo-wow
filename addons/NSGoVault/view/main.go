package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func title(kind V) string {
	var types V
	if World.Get("Enum").Has() {
		types = World.Get("Enum").Get("WeeklyRewardChestThresholdType")
	}
	if types.Has() {
		if kind == types.Get("Raid") {
			return L("raid")
		}
		if kind == types.Get("Activities") {
			return L("dungeon")
		}
		if kind == types.Get("World") {
			return L("world")
		}
	}
	return Cat("#", kind)
}
func render(b V, mode string) {
	api := World.Get("C_WeeklyRewards")
	if !api.Has() || !api.Get("GetActivities").Has() {
		return
	}
	if api.Get("HasAvailableRewards").Has() && Call("C_WeeklyRewards.HasAvailableRewards").Has() {
		b.Get("row").Invoke(L("claim"), L("available"))
	}
	rows := Call("C_WeeklyRewards.GetActivities")
	if !rows.Has() {
		return
	}
	next := Table()
	i := 1
	unlocked := 0
	for rows.Get(i).Has() {
		a := rows.Get(i)
		k := a.Get("type")
		if Number(a.Get("progress")) >= Number(a.Get("threshold")) {
			unlocked++
		} else if !next.Get(k).Has() || Number(a.Get("threshold")) < Number(next.Get(k).Get("threshold")) {
			next.Set(k, a)
		}
		i++
	}
	if i > 1 {
		b.Get("row").Invoke(L("summary"), Cat(unlocked, " / ", i-1))
	}
	i = 1
	for rows.Get(i).Has() {
		a := rows.Get(i)
		k := a.Get("type")
		left := Number(a.Get("threshold")) - Number(a.Get("progress"))
		if mode == "all" || mode == "next" && a == next.Get(k) || mode == "earned" && left <= 0 || mode == "left" && left > 0 {
			label := Cat(title(k), "  ·  ", a.Get("index"))
			value := Cat(a.Get("progress"), " / ", a.Get("threshold"))
			if left > 0 {
				value = Cat(value, "  ", Format(L("more"), left))
			} else {
				value = Cat("✓  ", value)
			}
			b.Get("row").Invoke(label, value, a.Get("id"))
		}
		i++
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", func(id V) {
		if World.Get("C_WeeklyRewards").Get("GetExampleRewardItemHyperlinks").Has() {
			item, better := Results2(Call("C_WeeklyRewards.GetExampleRewardItemHyperlinks", id))
			if item.Has() {
				Call("print", item)
				if better.Has() && better != item {
					Call("print", better)
				}
				return
			}
		}
		Call("print", L("preview"))
	})
}

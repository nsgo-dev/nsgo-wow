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
		if kind == types.Get("RankedPvP") {
			return L("pvp")
		}
		if kind == types.Get("World") {
			return L("world")
		}
	}
	return Cat("#", kind)
}

// Use the three rows visible in the game. Some clients return
// extra thresholds which do not represent a selectable reward.
func tiers(data V) V {
	rows := Table()
	if !World.Get("Enum").Has() {
		return data
	}
	types := World.Get("Enum").Get("WeeklyRewardChestThresholdType")
	if !types.Has() {
		return data
	}
	third := types.Get("RankedPvP")
	i := 1
	for data.Get(i).Has() {
		if data.Get(i).Get("type") == types.Get("World") {
			third = types.Get("World")
		}
		i++
	}
	group := 1
	for group <= 3 {
		kind := types.Get("Raid")
		if group == 2 {
			kind = types.Get("Activities")
		} else if group == 3 {
			kind = third
		}
		slot := 1
		for kind.Has() && slot <= 3 {
			j := 1
			used := false
			for !used && data.Get(j).Has() {
				row := data.Get(j)
				if row.Get("type") == kind && row.Get("index") == Wrap(slot) && row.Get("threshold").Has() && Number(row.Get("threshold")) > 0 && row.Get("progress").Has() {
					Call("table.insert", rows, row)
					used = true
				}
				j++
			}
			slot++
		}
		group++
	}
	return rows
}
func render(b V, mode string) {
	b.Set("vaultSummary", nil)
	api := World.Get("C_WeeklyRewards")
	if !api.Has() || !api.Get("GetActivities").Has() {
		return
	}
	claim := api.Get("HasAvailableRewards").Has() && Call("C_WeeklyRewards.HasAvailableRewards").Has()
	if claim && mode != "all" {
		b.Get("row").Invoke(L("claim"), L("available"))
	}
	rows := Call("C_WeeklyRewards.GetActivities")
	if !rows.Has() {
		return
	}
	rows = tiers(rows)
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
		if mode == "all" {
			summary := Cat(L("summary"), "  ", unlocked, " / ", i-1)
			if claim {
				summary = Cat(summary, "    ·    ", L("claim"), "  ", L("available"))
			}
			b.Set("vaultSummary", summary)
		} else {
			b.Get("row").Invoke(L("summary"), Cat(unlocked, " / ", i-1))
		}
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
				value = Cat(L("earnedLabel"), "  ", value)
			}
			if mode == "all" {
				value = Cat(a.Get("progress"), " / ", a.Get("threshold"))
			}
			b.Get("row").Invoke(label, value, a.Get("id"))
			if mode == "all" {
				note := L("earnedLabel")
				if left > 0 {
					note = Format(L("more"), left)
				}
				b.Get("subtitle").Invoke(note)
			}
			b.Get("progress").Invoke(a.Get("progress"), a.Get("threshold"))
		}
		i++
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Release", func(b V) { b.Set("vaultSummary", nil) })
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

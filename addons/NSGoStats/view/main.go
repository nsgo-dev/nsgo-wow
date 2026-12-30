package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func percent(b V, key string, value V) {
	if suite.Get("safe").Invoke(value).Has() && value.Has() {
		b.Get("row").Invoke(key, Format("%.2f%%", value))
	} else {
		b.Get("row").Invoke(key, "—")
	}
}
func render(b V, mode string) {
	if !World.Get("GetInventoryItemLink").Has() {
		return
	}
	row := b.Get("row")
	if mode == "stats" {
		percent(b, L("crit"), Call("GetCritChance"))
		percent(b, L("haste"), Call("GetHaste"))
		percent(b, L("mastery"), Call("GetMasteryEffect"))
		row.Invoke(L("armor"), Nth(2, Call("UnitArmor", "player")))
		j := 1
		for j <= 4 {
			row.Invoke(World.Get(Cat("SPELL_STAT", j, "_NAME")), Nth(2, Call("UnitStat", "player", j)))
			j++
		}
		return
	}
	if mode == "level" {
		row.Invoke(L("avg"), Format("%.1f", Nth(2, Call("GetAverageItemLevel"))))
	}
	average := 0.0
	if mode == "weak" {
		average = Number(Nth(2, Call("GetAverageItemLevel")))
	}
	lowest := 0.0
	i := 1
	for i <= 18 {
		link := Call("GetInventoryItemLink", "player", i)
		if i != 4 && link.Has() {
			if mode == "level" || mode == "weak" {
				level := Call("C_Item.GetDetailedItemLevelInfo", link)
				if level.Has() {
					if lowest == 0 || Number(level) < lowest {
						lowest = Number(level)
					}
					if mode == "level" || Number(level) < average {
						row.Invoke(link, level, link)
						if World.Get("GetInventoryItemTexture").Has() {
							b.Get("icon").Invoke(Call("GetInventoryItemTexture", "player", i))
						}
						if mode == "weak" {
							b.Get("progress").Invoke(level, average)
						}
					}
				}
			} else {
				value, max := Results2(Call("GetInventoryItemDurability", i))
				if value.Has() {

					if max.Has() && Number(max) > 0 {
						row.Invoke(link, Format("%d / %d  ·  %d%%", value, max, Call("math.floor", Number(value)*100/Number(max))), link)
						b.Get("progress").Invoke(value, max)
						if World.Get("GetInventoryItemTexture").Has() {
							b.Get("icon").Invoke(Call("GetInventoryItemTexture", "player", i))
						}
					}
				}
			}
		}
		i++
	}
	if mode == "weak" && lowest > 0 {
		row.Invoke(L("lowest"), lowest)
	}
}
func pick(link V, mode string) {
	Call("SetItemRef", Call("string.match", link, "|H(.-)|h"), link, "LeftButton")
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

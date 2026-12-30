package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func add(b, rows, link V, mode string) {
	if !link.Has() || !suite.Get("matches").Invoke(link, b.Get("query")).Has() {
		return
	}
	info := Call("C_Item.GetItemUpgradeInfo", link)
	if !info.Has() || Number(info.Get("maxLevel")) <= 0 {
		return
	}
	level := Call("C_Item.GetDetailedItemLevelInfo", link)
	if !level.Has() {
		return
	}
	gain := Number(info.Get("maxItemLevel")) - Number(level)
	left := Number(info.Get("maxLevel")) - Number(info.Get("currentLevel"))
	if mode == "capped" && left > 0 || mode == "gain" && gain <= 0 {
		return
	}
	row := Table()
	row.Set("link", link)
	row.Set("gain", gain)
	row.Set("progress", info.Get("currentLevel"))
	row.Set("max", info.Get("maxLevel"))
	val := Cat(info.Get("currentLevel"), "/", info.Get("maxLevel"))
	if info.Get("trackString").Has() {
		val = Cat(info.Get("trackString"), " ", val)
	}
	if b.Get("choice") == Wrap(2) {
		val = Cat(level, " → ", info.Get("maxItemLevel"), "  +", gain)
	} else if b.Get("choice") == Wrap(3) {
		val = Text(left)
	} else if mode == "gain" {
		val = Cat("+", gain, "  ·  ", val)
	}
	row.Set("value", val)
	Call("table.insert", rows, row)
}
func render(b V, mode string) {
	if mode == "records" {
		bestLevels(b)
		return
	}
	api := World.Get("C_Item")
	if !api.Has() || !api.Get("GetItemUpgradeInfo").Has() {
		return
	}
	rows := Table()
	if mode != "bags" && World.Get("GetInventoryItemLink").Has() {
		slot := 1
		for slot <= 17 {
			if slot != 4 {
				add(b, rows, Call("GetInventoryItemLink", "player", slot), mode)
			}
			slot++
		}
	}
	if mode != "worn" && World.Get("C_Container").Get("GetContainerItemInfo").Has() {
		bag := 0
		for bag <= 4 {
			slot := 1.0
			n := Number(Call("C_Container.GetContainerNumSlots", bag))
			for slot <= n {
				item := Call("C_Container.GetContainerItemInfo", bag, slot)
				if item.Has() && item.Get("hyperlink").Has() {
					add(b, rows, item.Get("hyperlink"), mode)
				}
				slot++
			}
			bag++
		}
	}
	if mode == "gain" {
		Call("table.sort", rows, func(a, b V) bool { return Number(a.Get("gain")) > Number(b.Get("gain")) })
	}
	i := 1
	for rows.Get(i).Has() {
		row := rows.Get(i)
		b.Get("row").Invoke(row.Get("link"), row.Get("value"), row.Get("link"))
		b.Get("progress").Invoke(row.Get("progress"), row.Get("max"))
		if api.Get("GetItemIconByID").Has() {
			b.Get("icon").Invoke(Call("C_Item.GetItemIconByID", row.Get("link")))
		}
		i++
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Pick", func(link V) {
		Call("print", link)
		api := World.Get("C_ItemUpgrade")
		if api.Has() && api.Get("GetHighWatermarkForItem").Has() {
			char, account := Results2(Call("C_ItemUpgrade.GetHighWatermarkForItem", link))
			if char.Has() && account.Has() {
				Call("print", Format(L("best"), char, account))
			}
		}
	})
}

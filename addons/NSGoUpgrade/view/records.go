package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// A high watermark may exceed an item's track. It never guarantees
// an upgrade, so show the two records separately from track ceilings.
func bestLevels(b V) {
	labels := Table()
	labels.Set(1, L("char"))
	labels.Set(2, L("warband"))
	labels.Set(3, L("below"))
	b.Set("filterLabels", labels)
	b.Set("emptyHint", L("noRecords"))
	item := World.Get("C_Item")
	api := World.Get("C_ItemUpgrade")
	if !World.Get("GetInventoryItemLink").Has() || !item.Has() || !item.Get("GetDetailedItemLevelInfo").Has() || !api.Has() || !api.Get("GetHighWatermarkForItem").Has() {
		return
	}
	choice := Number(b.Get("choice"))
	b.Set("filterHint", L("recordNote"))
	rows := Table()
	safe := suite.Get("safe")
	slot := 1
	for slot <= 17 {
		link := Call("GetInventoryItemLink", "player", slot)
		if slot != 4 && safe.Invoke(link).Has() && link.Has() && suite.Get("matches").Invoke(link, b.Get("query")).Has() {
			level := Call("C_Item.GetDetailedItemLevelInfo", link)
			char, account := Results2(Call("C_ItemUpgrade.GetHighWatermarkForItem", link))
			if safe.Invoke(level).Has() && level.Has() && safe.Invoke(char).Has() && safe.Invoke(account).Has() {
				mark := char
				if choice != 1 {
					mark = account
				}
				detail := Cat(level, " · ", L("unrecorded"))
				delta := 0.0
				if mark.Has() && Number(mark) > 0 {
					detail = Format(L("versus"), level, mark)
					delta = Number(mark) - Number(level)
				}
				if choice != 3 || delta > 0 {
					row := Table()
					row.Set("link", link)
					row.Set("slot", slot)
					row.Set("detail", detail)
					row.Set("delta", delta)
					Call("table.insert", rows, row)
				}
			}
		}
		slot++
	}
	if choice == 3 {
		Call("table.sort", rows, func(a, b V) bool { return Number(a.Get("delta")) > Number(b.Get("delta")) })
	}
	i := 1
	for rows.Get(i).Has() {
		row := rows.Get(i)
		b.Get("row").Invoke(row.Get("link"), row.Get("detail"), row.Get("link"))
		if World.Get("GetInventoryItemTexture").Has() {
			b.Get("icon").Invoke(Call("GetInventoryItemTexture", "player", row.Get("slot")))
		}
		i++
	}
}

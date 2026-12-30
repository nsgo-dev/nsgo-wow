package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

var pending = ""
var until = 0.0

func merchant() bool {
	return World.Get("MerchantFrame").Has() && World.Get("MerchantFrame").Do("IsShown").Has()
}
func render(b V, mode string) {
	if mode == "damaged" {
		pending = ""
		damaged := false
		slot := 1
		for slot <= 18 {
			wear, max := Results2(Call("GetInventoryItemDurability", slot))
			if wear.Has() {

				if max.Has() && Number(max) > Number(wear) {
					damaged = true
					title := Wrap(Format(L("item"), slot))
					if World.Get("GetInventoryItemLink").Has() {
						link := Call("GetInventoryItemLink", "player", slot)
						if link.Has() {
							title = link
						}
					}
					b.Get("row").Invoke(title, Format("%d / %d  ·  %d%%", wear, max, Call("math.floor", Number(wear)*100/Number(max))))
					b.Get("progress").Invoke(wear, max)
					if World.Get("GetInventoryItemTexture").Has() {
						b.Get("icon").Invoke(Call("GetInventoryItemTexture", "player", slot))
					}
				}
			}
			slot++
		}
		if !damaged {
			b.Get("row").Invoke(L("allGood"), "")
		}
		return
	}
	if mode == "review" || mode == "value" {
		pending = ""
		if !World.Get("C_Container").Get("GetContainerItemInfo").Has() {
			return
		}
		bag := 0
		total := 0.0
		rows := Table()
		for bag <= 5 {
			j := 1.0
			slots := Number(Call("C_Container.GetContainerNumSlots", bag))
			for j <= slots {
				item := Call("C_Container.GetContainerItemInfo", bag, j)
				if item.Has() && item.Get("quality").Has() && Number(item.Get("quality")) == 0 && !item.Get("hasNoValue").Has() {
					source := item.Get("hyperlink")
					if !source.Has() {
						source = item.Get("itemID")
					}
					price := Nth(11, Call("C_Item.GetItemInfo", source))
					if price.Has() {
						value := Number(price) * Number(item.Get("stackCount"))
						total = total + value
						row := Table()
						row.Set("value", value)
						row.Set("icon", item.Get("iconFileID"))
						row.Set("name", Cat(item.Get("stackCount"), " × ", item.Get("itemName")))
						Call("table.insert", rows, row)
					}
				}
				j++
			}
			bag++
		}
		if mode == "value" {
			Call("table.sort", rows, func(a, b V) bool { return Number(a.Get("value")) > Number(b.Get("value")) })
		}
		i := 1
		for rows.Get(i).Has() {
			row := rows.Get(i)
			b.Get("row").Invoke(row.Get("name"), suite.Get("coin").Invoke(row.Get("value")))
			b.Get("icon").Invoke(row.Get("icon"))
			b.Get("progress").Invoke(row.Get("value"), total)
			i++
		}
		b.Get("row").Invoke(L("stack"), i-1)
		b.Get("row").Invoke(L("total"), suite.Get("coin").Invoke(total))
		return
	}
	if !merchant() {
		pending = ""
		return
	}
	expired := pending != "" && Number(Call("GetTime")) > until
	if expired {
		pending = ""
	}
	if Call("CanMerchantRepair").Has() {
		cost := Call("GetRepairAllCost")
		if cost.Has() && Number(cost) > 0 {
			key := Cat("repair", cost)
			title := L("repair")
			if key == pending {
				title = L("repairAgain")
			}
			b.Get("row").Invoke(title, suite.Get("coin").Invoke(cost), key)
		} else if cost.Has() && Number(cost) == 0 {
			b.Get("row").Invoke(L("allGood"), "")
		}
	}
	if World.Get("C_MerchantFrame").Has() && Call("C_MerchantFrame.IsSellAllJunkEnabled").Has() {
		count := Call("C_MerchantFrame.GetNumJunkItems")
		if Number(count) > 0 {
			key := Cat("sell", count)
			title := L("sell")
			if key == pending {
				title = L("sellAgain")
			}
			b.Get("row").Invoke(title, count, key)
		}
	}
	if b.Get("n") == Wrap(0) && b.Get("find") == Wrap("") && !expired {
		b.Get("row").Invoke(L("idle"), "")
	}
	if expired {
		b.Get("row").Invoke(L("expired"), "")
	}
}
func pick(key V, mode string) {
	if !merchant() || mode != "service" {
		pending = ""
		return
	}
	now := Number(Call("GetTime"))
	if pending != Text(key) || now > until {
		pending = Text(key)
		until = now + 5
		if World.Get("C_Timer").Has() && World.Get("C_Timer").Get("After").Has() {
			Call("C_Timer.After", 5.1, func() {
				if pending != "" && Number(Call("GetTime")) > until {
					suite.Get("update").Invoke(Name)
				}
			})
		}
		return
	}
	pending = ""
	if Call("CanMerchantRepair").Has() && Text(key) == Cat("repair", Call("GetRepairAllCost")) {
		Call("RepairAllItems", false)
		if World.Get("C_Timer").Has() && World.Get("C_Timer").Get("After").Has() {
			Call("C_Timer.After", 0.6, func() { suite.Get("update").Invoke(Name) })
		}
	} else if World.Get("C_MerchantFrame").Has() && Call("C_MerchantFrame.IsSellAllJunkEnabled").Has() && Text(key) == Cat("sell", Call("C_MerchantFrame.GetNumJunkItems")) {
		Call("C_MerchantFrame.SellAllJunkItems")
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
	Private.Set("Confirm", func() { pending = "" })
}

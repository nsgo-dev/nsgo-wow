package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

var pending = ""
var until = 0.0

func merchant() bool {
	return World.Get("MerchantFrame").Has() && World.Get("MerchantFrame").Do("IsShown").Has()
}
func render(b V, mode string) {
	if mode == "review" {
		pending = ""
		if !World.Get("C_Container").Get("GetContainerItemInfo").Has() {
			return
		}
		bag := 0
		total := 0.0
		for bag <= 5 {
			j := 1.0
			slots := Number(Call("C_Container.GetContainerNumSlots", bag))
			for j <= slots {
				item := Call("C_Container.GetContainerItemInfo", bag, j)
				if item.Has() && item.Get("quality").Has() && Number(item.Get("quality")) == 0 && !item.Get("hasNoValue").Has() {
					price := Nth(11, Call("C_Item.GetItemInfo", item.Get("itemID")))
					if price.Has() {
						value := Number(price) * Number(item.Get("stackCount"))
						total = total + value
						b.Get("row").Invoke(item.Get("itemName"), suite.Get("coin").Invoke(value))
					}
				}
				j++
			}
			bag++
		}
		b.Get("row").Invoke(L("total"), suite.Get("coin").Invoke(total))
		return
	}
	if !merchant() {
		pending = ""
		return
	}
	if Number(Call("GetTime")) > until {
		pending = ""
	}
	if Call("CanMerchantRepair").Has() {
		cost := Call("GetRepairAllCost")
		if cost.Has() && Number(cost) > 0 {
			key := Cat("repair", cost)
			title := L("repair")
			if key == pending {
				title = L("confirm")
			}
			b.Get("row").Invoke(title, suite.Get("coin").Invoke(cost), key)
		}
	}
	if World.Get("C_MerchantFrame").Has() && Call("C_MerchantFrame.IsSellAllJunkEnabled").Has() {
		count := Call("C_MerchantFrame.GetNumJunkItems")
		if Number(count) > 0 {
			key := Cat("sell", count)
			title := L("sell")
			if key == pending {
				title = L("confirm")
			}
			b.Get("row").Invoke(title, count, key)
		}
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
		return
	}
	pending = ""
	if Call("CanMerchantRepair").Has() && Text(key) == Cat("repair", Call("GetRepairAllCost")) {
		Call("RepairAllItems", false)
	} else if World.Get("C_MerchantFrame").Has() && Call("C_MerchantFrame.IsSellAllJunkEnabled").Has() && Text(key) == Cat("sell", Call("C_MerchantFrame.GetNumJunkItems")) {
		Call("C_MerchantFrame.SellAllJunkItems")
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
	Private.Set("Cancel", func() { pending = "" })
}

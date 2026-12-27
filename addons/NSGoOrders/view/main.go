package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("C_CraftingOrders").Has() || !World.Get("C_CraftingOrders").Get("GetCrafterOrders").Has() {
		return
	}
	list := Call("C_CraftingOrders.GetCrafterOrders")
	if !list.Has() {
		return
	}
	choice := Number(b.Get("choice"))
	total := 0.0
	ready := 0
	rows := Table()
	i := 1
	for list.Get(i).Has() {
		o := list.Get(i)
		if mode == "tips" || mode == "expires" || mode == "npc" && o.Get("npcCustomerCreatureID").Has() || mode == "ready" && o.Get("isFulfillable").Has() {
			name := o.Get("outputItemHyperlink")
			if !name.Has() && o.Get("itemID").Has() && World.Get("C_Item").Has() {
				name = Call("C_Item.GetItemNameByID", o.Get("itemID"))
			}
			if !name.Has() && o.Get("spellID").Has() {
				name = Call("C_Spell.GetSpellName", o.Get("spellID"))
			}
			if !name.Has() {
				name = Wrap(Cat("#", Text(o.Get("itemID"))))
			}
			tip := 0.0
			if o.Get("tipAmount").Has() {
				tip = Number(o.Get("tipAmount"))
			}
			remaining := -1.0
			if o.Get("expirationTime").Has() {
				remaining = Number(o.Get("expirationTime")) - Number(Call("GetServerTime"))
			}
			if (choice == 1 || choice == 2 && tip > 0 || choice == 3 && remaining >= 0 && remaining <= 3600) && suite.Get("matches").Invoke(name, b.Get("query")).Has() {
				item := Table()
				item.Set("tip", tip)
				item.Set("name", name)
				item.Set("left", remaining)
				if o.Get("isFulfillable").Has() {
					ready++
				}
				total = total + tip
				Call("table.insert", rows, item)
			}
		}
		i++
	}
	Call("table.sort", rows, func(x, y V) bool {
		if mode == "expires" {
			return Number(x.Get("left")) < Number(y.Get("left"))
		}
		return Number(x.Get("tip")) > Number(y.Get("tip"))
	})
	i = 1
	for rows.Get(i).Has() {
		item := rows.Get(i)
		if mode == "expires" {
			remaining := Number(item.Get("left"))
			t := "—"
			if remaining >= 0 {
				t = Text(suite.Get("time").Invoke(remaining))
			}
			b.Get("row").Invoke(item.Get("name"), t)
		} else {
			b.Get("row").Invoke(item.Get("name"), suite.Get("coin").Invoke(item.Get("tip")))
		}
		i++
	}
	if i > 1 {
		b.Get("row").Invoke(L("craft"), Format("%d / %d", ready, i-1))
		b.Get("row").Invoke(L("total"), suite.Get("coin").Invoke(total))
	}
}
func main() { Private.Set("Filter", true); Private.Set("Render", render) }

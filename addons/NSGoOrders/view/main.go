package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("C_CraftingOrders").Has() {
		return
	}
	list := Call("C_CraftingOrders.GetCrafterOrders")
	i := 1
	for list.Get(i).Has() {
		o := list.Get(i)
		if mode == "tips" || mode == "expires" || mode == "npc" && o.Get("npcCustomerCreatureID").Has() || mode == "ready" && o.Get("isFulfillable").Has() {
			name := Call("C_Item.GetItemNameByID", o.Get("itemID"))
			if !name.Has() {
				name = Wrap(Cat("#", o.Get("itemID")))
			}
			if mode == "expires" {
				b.Get("row").Invoke(name, suite.Get("time").Invoke(Call("math.max", 0, Number(o.Get("expirationTime"))-Number(Call("GetServerTime")))))
			} else {
				b.Get("row").Invoke(name, suite.Get("coin").Invoke(o.Get("tipAmount")))
			}
		}
		i++
	}
}
func main() {
	Private.Set("Render", render)
}

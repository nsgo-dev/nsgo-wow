package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if mode == "catalog" {
		b.Get("controls").Invoke(L("orderPage"), L("mats"), L("trackedRecipes"), nil)
		if b.Get("materialPage") == Wrap(2) {
			supplies(b)
		} else if b.Get("materialPage") == Wrap(3) {
			trackedRecipes(b)
		} else {
			catalog(b)
		}
		return
	}
	if !World.Get("C_CraftingOrders").Has() || !World.Get("C_CraftingOrders").Get("GetCrafterOrders").Has() {
		return
	}
	list := Call("C_CraftingOrders.GetCrafterOrders")
	if !list.Has() {
		return
	}
	floor := 0.0
	price := L("gross")
	craft := L("allCraft")
	if b.Get("netOnly").Has() {
		price = L("net")
	}
	if b.Get("recraft").Has() {
		craft = L("recraft")
	}
	if b.Get("minTip").Has() {
		floor = Number(b.Get("minTip"))
	}
	b.Get("controls").Invoke(Format(L("floor"), floor), price, craft, L("details"))
	choice := Number(b.Get("choice"))
	total := 0.0
	ready := 0
	rows := Table()
	i := 1
	for list.Get(i).Has() {
		o := list.Get(i)
		if mode == "tips" || mode == "expires" || mode == "npc" && o.Get("npcCustomerCreatureID").Has() || mode == "ready" && o.Get("isFulfillable").Has() {
			name := orderName(o)
			tip := 0.0
			if o.Get("tipAmount").Has() {
				tip = Number(o.Get("tipAmount"))
			}
			if b.Get("netOnly").Has() && o.Get("consortiumCut").Has() {
				tip = Number(Call("math.max", 0, tip-Number(o.Get("consortiumCut"))))
			}
			remaining := -1.0
			if o.Get("expirationTime").Has() && Number(o.Get("expirationTime")) > 0 {
				remaining = Number(o.Get("expirationTime")) - Number(Call("GetServerTime"))
			}
			if (!o.Get("expirationTime").Has() || Number(o.Get("expirationTime")) <= 0 || remaining > 0) && tip >= floor*10000 && (!b.Get("recraft").Has() || o.Get("isRecraft").Has()) && (choice == 1 || choice == 2 && tip > 0 || choice == 3 && remaining >= 0 && remaining <= 3600) && suite.Get("matches").Invoke(name, b.Get("query")).Has() {
				item := Table()
				item.Set("tip", tip)
				item.Set("order", o)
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
			if Number(x.Get("left")) < 0 {
				return false
			}
			if Number(y.Get("left")) < 0 {
				return true
			}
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
			b.Get("row").Invoke(item.Get("name"), t, item.Get("order"))
		} else {
			b.Get("row").Invoke(item.Get("name"), suite.Get("coin").Invoke(item.Get("tip")), item.Get("order"))
		}
		order := item.Get("order")
		if order.Get("orderID").Has() && order.Get("orderID") == b.Get("focusedOrder") {
			orderBreakdown(b, order)
		}
		i++
	}
	if i > 1 {
		b.Get("row").Invoke(L("craft"), Format("%d / %d", ready, i-1))
		b.Get("row").Invoke(L("total"), suite.Get("coin").Invoke(total))
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Tick", 5)
	Private.Set("Switch", func(b V, mode string) {
		b.Set("focusedOrder", nil)
		b.Set("materialPage", nil)
		if (mode == "catalog") != (b.Get("mode") == Wrap("catalog")) {
			b.Set("choice", 1)
		}
	})
	Private.Set("Pick", func(o V, mode string, b V) {
		if mode == "catalog" && b.Get("materialPage") == Wrap(2) && o.Get("name").Has() && World.Get("SetItemRef").Has() {
			link := Call("string.match", o.Get("name"), "|H(.-)|h")
			if link.Has() {
				Call("SetItemRef", link, o.Get("name"), "LeftButton")
			}
			return
		}
		if mode == "catalog" || o.Get("orderID") == b.Get("focusedOrder") {
			b.Set("focusedOrder", nil)
		} else {
			b.Set("focusedOrder", o.Get("orderID"))
		}
	})
	Private.Set("Render", render)
	Private.Set("Detail", inspectOrder)
	Private.Set("Operate", filterOrder)
	Private.Set("Release", resetView)
}
func inspectOrder(b, row, tip V) {
	o := row.Get("token")
	if !o.Has() {
		return
	}
	if o.Get("minQuality").Has() {
		tip.Do("AddLine", Format(L("quality"), o.Get("minQuality")), 1, 0.85, 0.55, true)
	}
	if o.Get("consortiumCut").Has() && o.Get("tipAmount").Has() {
		fee := Number(o.Get("consortiumCut"))
		tip.Do("AddLine", Cat(L("fee"), " ", suite.Get("coin").Invoke(fee), " · ", L("net"), " ", suite.Get("coin").Invoke(Call("math.max", 0, Number(o.Get("tipAmount"))-fee))), 0.6, 0.92, 0.8, true)
	}
	i := 1
	list := o.Get("reagents")
	for list.Has() && list.Get(i).Has() {
		r := list.Get(i).Get("reagentInfo")
		if r.Has() && r.Get("itemID").Has() && r.Get("quantity").Has() {
			name := r.Get("itemID")
			if World.Get("C_Item").Has() && World.Get("C_Item").Get("GetItemNameByID").Has() {
				title := Call("C_Item.GetItemNameByID", name)
				if title.Has() {
					name = title
				}
			}
			tip.Do("AddLine", Cat(L("provided"), " ", name, " ×", r.Get("quantity")), 0.8, 0.89, 1, true)
		}
		i++
	}
	i = 1
	rewards := o.Get("npcOrderRewards")
	for rewards.Has() && rewards.Get(i).Has() {
		r := rewards.Get(i)
		name := r.Get("itemLink")
		if !name.Has() {
			name = r.Get("currencyType")
		}
		if name.Has() && r.Get("count").Has() {
			tip.Do("AddLine", Cat(L("reward"), " ", name, " ×", r.Get("count")), 1, 0.9, 0.6, true)
		}
		i++
	}
}
func resetView(b V) {
	b.Set("materialPage", nil)
	b.Set("focusedOrder", nil)
	b.Set("minTip", nil)
	b.Set("netOnly", nil)
	b.Set("recraft", nil)
}
func filterOrder(b V, k int) {
	b.Set("page", 0)
	if b.Get("mode") == Wrap("catalog") {
		b.Set("materialPage", k)
		b.Set("choice", 1)
		b.Get("edit").Do("SetText", "")
		return
	}
	if k == 1 {
		if !b.Get("minTip").Has() {
			b.Set("minTip", 10)
		} else if b.Get("minTip") == Wrap(10) {
			b.Set("minTip", 100)
		} else if b.Get("minTip") == Wrap(100) {
			b.Set("minTip", 1000)
		} else {
			b.Set("minTip", nil)
		}
	}
	if k == 2 {
		b.Set("netOnly", !b.Get("netOnly").Has())
	}
	if k == 3 {
		b.Set("recraft", !b.Get("recraft").Has())
	}
}

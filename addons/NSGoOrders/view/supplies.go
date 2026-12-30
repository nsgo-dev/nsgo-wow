package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func materialFilters(b V, a, c, d, hint string) {
	labels := Table()
	labels.Set(1, a)
	labels.Set(2, c)
	labels.Set(3, d)
	b.Set("filterLabels", labels)
	b.Set("filterHint", hint)
}
func supplies(b V) {
	materialFilters(b, L("anyMat"), L("multiple"), L("unbound"), L("sumNote"))
	b.Set("emptyHint", L("noMat"))
	bagAPI := World.Get("C_Container")
	itemAPI := World.Get("C_Item")
	if !bagAPI.Has() || !bagAPI.Get("GetContainerNumSlots").Has() || !bagAPI.Get("GetContainerItemInfo").Has() || !itemAPI.Has() || !itemAPI.Get("GetItemInfo").Has() {
		return
	}
	byID := Table()
	rows := Table()
	bag := 0
	for bag <= 5 {
		slot := 1.0
		total := Number(Call("C_Container.GetContainerNumSlots", bag))
		for slot <= total {
			item := Call("C_Container.GetContainerItemInfo", bag, slot)
			if item.Has() && item.Get("itemID").Has() && item.Get("stackCount").Has() && (b.Get("choice") != Wrap(3) || !item.Get("isBound").Has()) {
				id := item.Get("itemID")
				if Nth(17, Call("C_Item.GetItemInfo", id)).Has() {
					row := byID.Get(id)
					if !row.Has() {
						row = Table()
						row.Set("itemID", id)
						row.Set("qty", 0)
						row.Set("name", item.Get("hyperlink"))
						row.Set("icon", item.Get("iconFileID"))
						byID.Set(id, row)
						Call("table.insert", rows, row)
					}
					row.Set("qty", Number(row.Get("qty"))+Number(item.Get("stackCount")))
				}
			}
			slot++
		}
		bag++
	}
	Call("table.sort", rows, func(a, c V) bool { return Number(a.Get("qty")) > Number(c.Get("qty")) })
	i := 1
	for rows.Get(i).Has() {
		r := rows.Get(i)
		name := r.Get("name")
		if !name.Has() {
			name = orderName(r)
		}
		if (b.Get("choice") != Wrap(2) || Number(r.Get("qty")) > 1) && suite.Get("matches").Invoke(name, b.Get("query")).Has() {
			b.Get("row").Invoke(name, Cat("× ", r.Get("qty")), r)
			b.Get("icon").Invoke(r.Get("icon"))
		}
		i++
	}
}

// Alternative quality ranks can fill one reagent slot. Availability is per
// slot, without assuming a target quality, bank access, or a specific order.
func requiredSlot(b, slot V, times float64) {
	req := slot.Get("quantityRequired")
	if !slot.Get("required").Has() || !req.Has() || Number(req) <= 0 || slot.Get("hiddenInCraftingForm").Has() {
		return
	}
	items := slot.Get("reagents")
	need := Number(req) * times
	have := 0.0
	name := L("unknownMat")
	var icon V
	known := true
	i := 1
	for items.Has() && items.Get(i).Has() {
		r := items.Get(i)
		id := r.Get("itemID")
		if id.Has() && World.Get("C_Item").Has() && World.Get("C_Item").Get("GetItemCount").Has() {
			if i == 1 {
				name = Text(orderName(r))
				if World.Get("C_Item").Get("GetItemIconByID").Has() {
					icon = Call("C_Item.GetItemIconByID", id)
				}
			}
			n := Call("C_Item.GetItemCount", id, false)
			if n.Has() {
				have = have + Number(n)
			} else {
				known = false
			}
		} else if r.Get("currencyID").Has() && World.Get("C_CurrencyInfo").Has() && World.Get("C_CurrencyInfo").Get("GetCurrencyInfo").Has() {
			cash := Call("C_CurrencyInfo.GetCurrencyInfo", r.Get("currencyID"))
			if cash.Has() && cash.Get("quantity").Has() {
				name = Text(cash.Get("name"))
				have = have + Number(cash.Get("quantity"))
				icon = cash.Get("iconFileID")
			} else {
				known = false
			}
		} else {
			known = false
		}
		i++
	}
	if i > 2 {
		name = Cat(name, " +", i-2)
	}
	status := Cat("— / ", need)
	if known && i > 1 {
		status = Cat(have, " / ", need)
		if need > have {
			status = Cat(status, "  |cffffad72", Format(L("short"), need-have), "|r")
		}
	}
	b.Get("row").Invoke(name, status)
	if icon.Has() {
		b.Get("icon").Invoke(icon)
	}
}
func trackedRecipes(b V) {
	materialFilters(b, L("once"), L("five"), L("ten"), L("bySlot"))
	b.Set("emptyHint", L("trackNote"))
	api := World.Get("C_TradeSkillUI")
	if !api.Has() || !api.Get("GetRecipesTracked").Has() || !api.Get("GetRecipeSchematic").Has() {
		return
	}
	times := 1.0
	if b.Get("choice") == Wrap(2) {
		times = 5
	}
	if b.Get("choice") == Wrap(3) {
		times = 10
	}
	ids := Call("C_TradeSkillUI.GetRecipesTracked", false)
	i := 1
	for ids.Has() && ids.Get(i).Has() {
		ok, recipe := Results2(Call("pcall", api.Get("GetRecipeSchematic"), ids.Get(i), false))
		if ok.Has() && recipe.Has() && recipe.Get("name").Has() {
			if suite.Get("matches").Invoke(recipe.Get("name"), b.Get("query")).Has() {
				b.Get("row").Invoke(recipe.Get("name"), Format(L("batch"), times))
				if recipe.Get("icon").Has() {
					b.Get("icon").Invoke(recipe.Get("icon"))
				}
				slots := recipe.Get("reagentSlotSchematics")
				j := 1
				for slots.Has() && slots.Get(j).Has() {
					requiredSlot(b, slots.Get(j), times)
					j++
				}
			}
		} else {
			b.Set("emptyHint", L("reopen"))
		}
		i++
	}
}

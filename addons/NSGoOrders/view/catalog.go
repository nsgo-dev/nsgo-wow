package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func catalog(b V) {
	api := World.Get("C_CraftingOrders")
	labels := Table()
	labels.Set(1, L("personal"))
	labels.Set(2, L("listing"))
	labels.Set(3, L("claimed"))
	b.Set("filterLabels", labels)
	b.Set("filterHint", L("syncNote"))
	b.Set("emptyHint", L("notLoaded"))
	if !api.Has() {
		return
	}
	choice := b.Get("choice")
	if choice == Wrap(1) && api.Get("GetPersonalOrdersInfo").Has() {
		infos := Call("C_CraftingOrders.GetPersonalOrdersInfo")
		i := 1
		for infos.Has() && infos.Get(i).Has() {
			row := infos.Get(i)
			if row.Get("professionName").Has() && suite.Get("matches").Invoke(row.Get("professionName"), b.Get("query")).Has() {
				b.Get("row").Invoke(row.Get("professionName"), Format(L("count"), row.Get("numPersonalOrders")))
				if row.Get("profession").Has() && api.Get("GetOrderClaimInfo").Has() {
					claim := Call("C_CraftingOrders.GetOrderClaimInfo", row.Get("profession"))
					if claim.Has() && claim.Get("claimsRemaining").Has() {
						b.Get("row").Invoke(L("charges"), claim.Get("claimsRemaining"))
						if claim.Get("secondsToRecharge").Has() && Number(claim.Get("secondsToRecharge")) > 0 {
							b.Get("row").Invoke(L("refill"), suite.Get("time").Invoke(claim.Get("secondsToRecharge")))
						}
					}
				}
			}
			i++
		}
	}
	if choice == Wrap(2) && api.Get("GetCrafterBuckets").Has() {
		rows := Call("C_CraftingOrders.GetCrafterBuckets")
		i := 1
		for rows.Has() && rows.Get(i).Has() {
			r := rows.Get(i)
			name := orderName(r)
			if suite.Get("matches").Invoke(name, b.Get("query")).Has() {
				b.Get("row").Invoke(name, Format(L("count"), r.Get("numAvailable")))
				b.Get("row").Invoke(L("avg"), suite.Get("coin").Invoke(r.Get("tipAmountAvg")))
				b.Get("row").Invoke(L("top"), suite.Get("coin").Invoke(r.Get("tipAmountMax")))
			}
			i++
		}
	}
	if choice == Wrap(3) && api.Get("GetClaimedOrder").Has() {
		b.Set("emptyHint", L("unclaimed"))
		o := Call("C_CraftingOrders.GetClaimedOrder")
		if o.Has() {
			name := orderName(o)
			if suite.Get("matches").Invoke(name, b.Get("query")).Has() {
				b.Get("row").Invoke(name, suite.Get("coin").Invoke(o.Get("tipAmount")), o)
				if o.Get("claimEndTime").Has() && Number(o.Get("claimEndTime")) > 0 {
					b.Get("row").Invoke(L("reserve"), suite.Get("time").Invoke(Call("math.max", 0, Number(o.Get("claimEndTime"))-Number(Call("GetServerTime")))))
				}
				orderBreakdown(b, o)
			}
		}
	}
}
func orderName(o V) V {
	name := o.Get("outputItemHyperlink")
	item := World.Get("C_Item")
	if !name.Has() && o.Get("itemID").Has() && item.Has() && item.Get("GetItemNameByID").Has() {
		name = Call("C_Item.GetItemNameByID", o.Get("itemID"))
	}
	spell := World.Get("C_Spell")
	if !name.Has() && o.Get("spellID").Has() && spell.Has() && spell.Get("GetSpellName").Has() {
		name = Call("C_Spell.GetSpellName", o.Get("spellID"))
	}
	if !name.Has() {
		return Wrap(Cat("#", o.Get("itemID")))
	}
	return name
}
func orderBreakdown(b, o V) {
	if o.Get("minQuality").Has() && Number(o.Get("minQuality")) > 0 {
		b.Get("row").Invoke(L("minimum"), o.Get("minQuality"))
	}
	if o.Get("tipAmount").Has() && o.Get("consortiumCut").Has() {
		b.Get("row").Invoke(L("fee"), suite.Get("coin").Invoke(o.Get("consortiumCut")))
		net := Call("math.max", 0, Number(o.Get("tipAmount"))-Number(o.Get("consortiumCut")))
		b.Get("row").Invoke(L("net"), suite.Get("coin").Invoke(net))
	}
	i := 1
	list := o.Get("reagents")
	for list.Has() && list.Get(i).Has() {
		r := list.Get(i).Get("reagentInfo")
		if r.Has() && r.Get("itemID").Has() && r.Get("quantity").Has() {
			b.Get("row").Invoke(orderName(r), Cat(L("provided"), " ×", r.Get("quantity")))
			if World.Get("C_Item").Has() && World.Get("C_Item").Get("GetItemIconByID").Has() {
				b.Get("icon").Invoke(Call("C_Item.GetItemIconByID", r.Get("itemID")))
			}
		}
		i++
	}
	i = 1
	rewards := o.Get("npcOrderRewards")
	for rewards.Has() && rewards.Get(i).Has() {
		reward := rewards.Get(i)
		label := reward.Get("itemLink")
		if !label.Has() && reward.Get("currencyType").Has() {
			label = reward.Get("currencyType")
			if World.Get("C_CurrencyInfo").Has() && World.Get("C_CurrencyInfo").Get("GetCurrencyInfo").Has() {
				coin := Call("C_CurrencyInfo.GetCurrencyInfo", label)
				if coin.Has() {
					label = coin.Get("name")
				}
			}
		}
		if label.Has() && reward.Get("count").Has() {
			b.Get("row").Invoke(label, Cat(L("reward"), " ×", reward.Get("count")))
		}
		i++
	}
}

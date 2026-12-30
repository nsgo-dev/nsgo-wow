package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Session-local checklist only. It never picks up, places or accepts items.
func openTrade() bool {
	f := World.Get("TradeFrame")
	return f.Has() && f.Do("IsShown").Has()
}
func tradeItem(bag, slot V) V {
	c := World.Get("C_Container")
	if !c.Has() || !c.Get("GetContainerItemInfo").Has() {
		return Wrap(nil)
	}
	item := Call("C_Container.GetContainerItemInfo", bag, slot)
	if !item.Has() || item.Get("isBound").Has() || item.Get("isLocked").Has() || !item.Get("hyperlink").Has() || !item.Get("stackCount").Has() {
		return Wrap(nil)
	}
	entry := Table()
	entry.Set("bag", bag)
	entry.Set("slot", slot)
	entry.Set("name", item.Get("hyperlink"))
	entry.Set("qty", item.Get("stackCount"))
	entry.Set("icon", item.Get("iconFileID"))
	return entry
}
func matchesEntry(a, b V) bool {
	return a.Has() && b.Has() && a.Get("name") == b.Get("name") && a.Get("qty") == b.Get("qty")
}
func entryIndex(list, item V) int {
	j := 1
	for list.Has() && list.Get(j).Has() {
		row := list.Get(j)
		if row.Get("slot") == item.Get("slot") && row.Get("bag") == item.Get("bag") {
			return j
		}
		j++
	}
	return 0
}
func planPick(item V, mode string, b V) {
	if mode != "plan" || !item.Has() {
		return
	}
	list := b.Get("offerList")
	if !list.Has() {
		return
	}
	index := entryIndex(list, item)
	if index > 0 {
		Call("table.remove", list, index)
		return
	}
	if list.Get(6).Has() || !matchesEntry(item, tradeItem(item.Get("bag"), item.Get("slot"))) {
		return
	}
	Call("table.insert", list, item)
}
func renderPlan(b V) {
	list := b.Get("offerList")
	if !list.Has() {
		list = Table()
		b.Set("offerList", list)
	}
	n := 0
	for list.Get(n + 1).Has() {
		n++
	}
	note := L("prepare")
	if n == 6 {
		note = L("full")
	}
	if b.Get("onlyPlan").Has() {
		note = L("drop")
	}
	b.Get("footer").Invoke(L("bags"), Format(L("chosen"), n), L("clearPlan"), note)
	b.Set("emptyHint", L("noPlan"))
	if b.Get("onlyPlan").Has() {
		i := 1
		for list.Get(i).Has() {
			e := list.Get(i)
			status := Format(L("where"), e.Get("bag"), e.Get("slot"), e.Get("qty"))
			if !matchesEntry(e, tradeItem(e.Get("bag"), e.Get("slot"))) {
				status = L("moved")
			}
			b.Get("row").Invoke(e.Get("name"), status, e)
			b.Get("icon").Invoke(e.Get("icon"))
			i++
		}
		return
	}
	api := World.Get("C_Container")
	if !api.Has() || !api.Get("GetContainerNumSlots").Has() {
		return
	}
	bag := 0
	for bag <= 5 {
		j := 1.0
		size := Number(Call("C_Container.GetContainerNumSlots", bag))
		for j <= size {
			item := tradeItem(Wrap(bag), Wrap(j))
			if item.Has() {
				status := Format(L("where"), bag, j, item.Get("qty"))
				index := entryIndex(list, item)
				if index > 0 {
					status = Cat("|cff86efb4+ |r", status)
					if !matchesEntry(list.Get(index), item) {
						status = L("moved")
					}
				}
				b.Get("row").Invoke(item.Get("name"), status, item)
				b.Get("icon").Invoke(item.Get("icon"))
			}
			j++
		}
		bag++
	}
}
func checkOffer(list V) string {
	used := Table()
	count := 0
	i := 1
	for i <= 6 {
		link := Call("GetTradePlayerItemLink", i)
		if link.Has() {
			qty := Nth(3, Call("GetTradePlayerItemInfo", i))
			index := 0
			j := 1
			for list.Get(j).Has() && index == 0 {
				item := list.Get(j)
				if !used.Get(j).Has() && link == item.Get("name") && qty == item.Get("qty") {
					index = j
				}
				j++
			}
			if index == 0 {
				return L("different")
			}
			used.Set(index, true)
			count++
		}
		i++
	}
	if list.Get(count + 1).Has() {
		return L("different")
	}
	return L("matched")
}
func accepted(flag V) string {
	if flag == Wrap(1) {
		return L("accepted")
	}
	if flag == Wrap(0) {
		return L("waiting")
	}
	return "—"
}
func serviceItem(mine bool) string {
	var link V
	var enchant V
	if mine {
		link = Call("GetTradePlayerItemLink", 7)
		if link.Has() {
			enchant = Nth(5, Call("GetTradePlayerItemInfo", 7))
		}
	} else {
		link = Call("GetTradeTargetItemLink", 7)
		if link.Has() {
			enchant = Nth(6, Call("GetTradeTargetItemInfo", 7))
		}
	}
	if !link.Has() {
		return "—"
	}
	if enchant.Has() && Text(enchant) != "" {
		return Cat(link, " · ", enchant)
	}
	return Text(link)
}

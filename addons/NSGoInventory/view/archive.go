package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// A snapshot replaces only the set of tabs that was visible at capture.
// Copy plain item fields so neither Blizzard objects nor frame state persist.
func recordBank(b V) {
	if Call("InCombatLockdown").Has() || !World.Get("Enum").Has() || !World.Get("Enum").Get("BankType").Has() {
		return
	}
	types := World.Get("Enum").Get("BankType")
	data := Table()
	tabs := Table()
	data.Set("tabs", tabs)
	if !recordTabs(tabs, types.Get("Character")) || !recordTabs(tabs, types.Get("Account")) || !tabs.Get(1).Has() {
		Call("print", L("stale"))
		return
	}
	indexTabs(tabs)
	data.Set("time", Call("date", "%m-%d %H:%M"))
	suite.Get("db").Invoke(Name).Set("snapshot", data)
	b.Set("archive", true)
}
func recordTabs(tabs, kind V) bool {
	api := World.Get("C_Bank")
	if !api.Has() || !kind.Has() || !api.Get("CanViewBank").Has() || !api.Get("FetchPurchasedBankTabIDs").Has() || !Call("C_Bank.CanViewBank", kind).Has() {
		return true
	}
	ids := Call("C_Bank.FetchPurchasedBankTabIDs", kind)
	if !ids.Has() {
		return false
	}
	i := 1
	for ids.Get(i).Has() {
		bag := ids.Get(i)
		tab := Table()
		tab.Set("id", bag)
		tab.Set("account", kind == World.Get("Enum").Get("BankType").Get("Account"))
		size := Number(Call("C_Container.GetContainerNumSlots", bag))
		if size < 1 {
			return false
		}
		tab.Set("size", size)
		j := 1.0
		for j <= size {
			item := Call("C_Container.GetContainerItemInfo", bag, j)
			if item.Has() {
				if !suite.Get("safe").Invoke(item.Get("itemName")).Has() || !item.Get("itemID").Has() || !item.Get("stackCount").Has() || item.Get("isLocked").Has() {
					return false
				}
				v := Table()
				v.Set("itemName", item.Get("itemName"))
				v.Set("itemID", item.Get("itemID"))
				v.Set("quality", item.Get("quality"))
				v.Set("hyperlink", item.Get("hyperlink"))
				v.Set("stackCount", item.Get("stackCount"))
				v.Set("iconFileID", item.Get("iconFileID"))
				tab.Set(j, v)
			}
			j++
		}
		Call("table.insert", tabs, tab)
		i++
	}
	return true
}
func archive(b V, mode string) string {
	data := suite.Get("db").Invoke(Name).Get("snapshot")
	if !data.Has() || !data.Get("tabs").Has() {
		return L("missing")
	}
	i := 1
	for data.Get("tabs").Get(i).Has() {
		tab := data.Get("tabs").Get(i)
		scan(b, mode, Number(tab.Get("id")), tab)
		i++
	}
	return Format(L("saved"), data.Get("time"))
}

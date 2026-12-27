package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func itemType(link V) string {
	kind := Text(Nth(4, Call("C_Item.GetItemInfoInstant", link)))
	if kind == "INVTYPE_ROBE" {
		return "INVTYPE_CHEST"
	}
	return kind
}
func matchesSlot(b V, kind string) bool {
	choice := Number(b.Get("choice"))
	if choice == 2 {
		return kind == "INVTYPE_FINGER" || kind == "INVTYPE_TRINKET"
	}
	if choice == 3 {
		return Call("string.find", kind, "WEAPON", 1, true).Has() || Call("string.find", kind, "RANGED", 1, true).Has() || kind == "INVTYPE_SHIELD" || kind == "INVTYPE_HOLDABLE"
	}
	return true
}
func render(b V, mode string) {
	if Call("InCombatLockdown").Has() {
		b.Get("row").Invoke(L("blocked"), "")
		return
	}
	if !World.Get("GetInventoryItemLink").Has() || !World.Get("C_Container").Get("GetContainerItemInfo").Has() {
		return
	}
	levels := Table()
	i := 1
	for i <= 18 {
		link := Call("GetInventoryItemLink", "player", i)
		if link.Has() {
			kind := itemType(link)
			level := Call("C_Item.GetDetailedItemLevelInfo", link)
			if level.Has() && (!levels.Get(kind).Has() || Number(level) < Number(levels.Get(kind))) {
				levels.Set(kind, level)
			}
		}
		i++
	}
	bag := 0
	for bag <= 4 {
		slots := Number(Call("C_Container.GetContainerNumSlots", bag))
		j := 1.0
		for j <= slots {
			item := Call("C_Container.GetContainerItemInfo", bag, j)
			if item.Has() && item.Get("hyperlink").Has() && Call("C_Item.IsEquippableItem", item.Get("itemID")).Has() {
				link := item.Get("hyperlink")
				kind := itemType(link)
				equipped := levels.Get(kind)
				if equipped.Has() && matchesSlot(b, kind) && World.Get("NSGoWoW").Get("matches").Invoke(link, b.Get("query")).Has() {
					level := Call("C_Item.GetDetailedItemLevelInfo", link)
					if level.Has() {
						diff := Number(level) - Number(equipped)
						if mode == "all" || mode == "higher" && diff > 0 || mode == "lower" && diff < 0 || mode == "equal" && diff == 0 {
							b.Get("row").Invoke(link, Format("%d → %d  (%+d)", equipped, level, diff), link)
							b.Get("icon").Invoke(item.Get("iconFileID"))
						}
					}
				}
			}
			j++
		}
		bag++
	}
}
func pick(link V, mode string) {
	Call("SetItemRef", Call("string.match", link, "|H(.-)|h"), link, "LeftButton")
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

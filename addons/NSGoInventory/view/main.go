package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("C_Container").Get("GetContainerItemInfo").Has() {
		return
	}
	q := b.Get("query")
	bag := 0
	for bag <= 5 {
		slot := 1.0
		slots := Number(Call("C_Container.GetContainerNumSlots", bag))
		for slot <= slots {
			item := Call("C_Container.GetContainerItemInfo", bag, slot)
			if item.Has() && suite.Get("safe").Invoke(item.Get("itemName")).Has() {
				name := item.Get("itemName")
				if !name.Has() {
					name = item.Get("itemID")
				}
				match := mode == "all" || (mode == "junk" && Number(item.Get("quality")) == 0) || (mode == "reagent" && bag == 5)
				if mode == "gear" {
					match = Call("C_Item.IsEquippableItem", item.Get("itemID")).Has()
				}
				if match && suite.Get("matches").Invoke(name, q).Has() {
					b.Get("row").Invoke(name, Format("×%d    %d-%d", item.Get("stackCount"), bag, slot), item.Get("hyperlink"))
				}
			}
			slot++
		}
		bag++
	}
}
func pick(link V, mode string) {
	Call("SetItemRef", Call("string.match", link, "|H(.-)|h"), link, "LeftButton")
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

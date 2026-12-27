package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("AuctionHouseFrame").Has() || !World.Get("AuctionHouseFrame").Do("IsShown").Has() {
		return
	}
	i := 1.0
	for i <= Number(Call("C_AuctionHouse.GetNumOwnedAuctions")) {
		a := Call("C_AuctionHouse.GetOwnedAuctionInfo", i)
		if a.Has() {
			price := 0.0
			if a.Get("buyoutAmount").Has() {
				price = Number(a.Get("buyoutAmount"))
			}
			if mode == "unit" && Number(a.Get("quantity")) > 0 {
				price = Number(Call("math.floor", price/Number(a.Get("quantity"))))
			}
			if mode == "bids" {
				price = 0
				if a.Get("bidAmount").Has() {
					price = Number(a.Get("bidAmount"))
				}
			}
			name := a.Get("itemLink")
			if !name.Has() {
				name = Call("C_Item.GetItemNameByID", a.Get("itemKey").Get("itemID"))
			}
			if !name.Has() {
				name = a.Get("itemKey").Get("itemID")
			}
			if mode == "expires" {
				if a.Get("timeLeftSeconds").Has() {
					b.Get("row").Invoke(name, suite.Get("time").Invoke(a.Get("timeLeftSeconds")))
				}
			} else if mode != "bids" || price > 0 {
				b.Get("row").Invoke(Cat(a.Get("quantity"), " × ", name), suite.Get("coin").Invoke(price))
			}
		}
		i++
	}
}
func main() {
	Private.Set("Render", render)
}

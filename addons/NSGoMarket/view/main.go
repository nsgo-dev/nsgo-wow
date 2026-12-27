package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("AuctionHouseFrame").Has() || !World.Get("AuctionHouseFrame").Do("IsShown").Has() || !World.Get("C_AuctionHouse").Has() {
		return
	}
	rows := Table()
	i := 1.0
	choice := Number(b.Get("choice"))
	total := 0.0
	countOwned := Number(Call("C_AuctionHouse.GetNumOwnedAuctions"))
	for i <= countOwned {
		a := Call("C_AuctionHouse.GetOwnedAuctionInfo", i)
		if a.Has() && a.Get("quantity").Has() && Number(a.Get("quantity")) > 0 {
			count := Number(a.Get("quantity"))
			seconds := a.Get("timeLeftSeconds")
			name := a.Get("itemLink")
			if !name.Has() && a.Get("itemKey").Has() {
				id := a.Get("itemKey").Get("itemID")
				name = Call("C_Item.GetItemNameByID", id)
				if !name.Has() {
					name = id
				}
			}
			amount := a.Get("buyoutAmount")
			if mode == "bids" {
				amount = a.Get("bidAmount")
			}
			if name.Has() && (choice == 1 || choice == 2 && seconds.Has() && Number(seconds) <= 7200 || choice == 3 && count > 1) && (mode != "bids" || amount.Has() && Number(amount) > 0) && (mode != "expires" || seconds.Has()) && suite.Get("matches").Invoke(name, b.Get("query")).Has() {
				item := Table()
				item.Set("name", Cat(count, " × ", name))
				price := 0.0
				if amount.Has() {
					price = Number(amount)
					total = total + price
				}
				if mode == "unit" {
					price = Number(Call("math.floor", price/count))
				}
				item.Set("price", price)
				item.Set("seconds", seconds)
				Call("table.insert", rows, item)
			}
		}
		i++
	}
	Call("table.sort", rows, func(a, b V) bool {
		if mode == "expires" {
			return Number(a.Get("seconds")) < Number(b.Get("seconds"))
		}
		if mode == "unit" {
			return Number(a.Get("price")) < Number(b.Get("price"))
		}
		return Number(a.Get("price")) > Number(b.Get("price"))
	})
	i = 1
	for rows.Get(i).Has() {
		a := rows.Get(i)
		value := Wrap(L("unsold"))
		if mode == "expires" {
			value = suite.Get("time").Invoke(a.Get("seconds"))
		} else if Number(a.Get("price")) > 0 {
			value = suite.Get("coin").Invoke(a.Get("price"))
		}
		b.Get("row").Invoke(a.Get("name"), value)
		i++
	}
	if mode != "expires" && total > 0 {
		title := L("total")
		if mode == "bids" {
			title = L("bidTotal")
		}
		b.Get("row").Invoke(title, suite.Get("coin").Invoke(total))
	}
}
func main() { Private.Set("Filter", true); Private.Set("Render", render) }

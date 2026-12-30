package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	live := World.Get("AuctionHouseFrame").Has() && World.Get("AuctionHouseFrame").Do("IsShown").Has() && World.Get("C_AuctionHouse").Has()
	db := suite.Get("db").Invoke(Name)
	if mode == "browse" {
		browse(b, db, live)
		return
	}
	var data V
	age := 0.0
	if live {
		b.Set("emptyHint", L("loadOwned"))
		api := World.Get("C_AuctionHouse")
		if api.Get("HasFullOwnedAuctionResults").Has() && !Call("C_AuctionHouse.HasFullOwnedAuctionResults").Has() {
			return
		}
		data = listings()
		if !data.Has() {
			return
		}
		if !data.Get(1).Has() {
			b.Set("emptyHint", L("noOwned"))
			return
		}
		b.Set("emptyHint", L("noMatch"))
		if data.Get(1).Has() && !suite.Get("auditing").Has() && !Call("InCombatLockdown").Has() {
			db.Set("snapshot", data)
		}
	} else {
		data = db.Get("snapshot")
		if !data.Has() {
			return
		}
		age = Number(Call("math.max", 0, Number(Call("GetServerTime"))-Number(data.Get("now"))))
		b.Get("row").Invoke(Format(L("snapshot"), data.Get("date")), L("estimate"))
	}
	if live && data.Get(1).Has() {
		if b.Get("cancelMode").Has() {
			b.Get("controls").Invoke(L("exitCancel"), L("browse"), nil, L("cancelHint"))
		} else {
			b.Get("controls").Invoke(L("cancelMode"), L("browse"), nil, L("cancelInfo"))
		}
	}
	rows := Table()
	i := 1.0
	choice := Number(b.Get("choice"))
	total := 0.0
	for data.Get(i).Has() {
		a := data.Get(i)
		if a.Has() && a.Get("quantity").Has() && Number(a.Get("quantity")) > 0 {
			count := Number(a.Get("quantity"))
			seconds := a.Get("timeLeftSeconds")
			if seconds.Has() {
				seconds = Wrap(Number(seconds) - age)
			}
			name := a.Get("itemLink")
			if !name.Has() && a.Get("itemID").Has() {
				id := a.Get("itemID")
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
				if live && b.Get("cancelMode").Has() && a.Get("auctionID").Has() {
					item.Set("owned", a)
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
			if !live && Number(a.Get("seconds")) <= 0 {
				value = Wrap(L("past"))
			} else {
				value = suite.Get("time").Invoke(a.Get("seconds"))
			}
		} else if Number(a.Get("price")) > 0 {
			value = suite.Get("coin").Invoke(a.Get("price"))
		}
		b.Get("row").Invoke(a.Get("name"), value, a.Get("owned"))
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
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Pick", pick)
	Private.Set("Operate", marketOp)
	Private.Set("Release", func(b V) { clearRetry(b); marketReset(b); b.Set("offerKey", nil) })
	Private.Set("Event", func(b V, event string) {
		clearRetry(b)
		b.Set("cancelMode", nil)
		if event == "AUCTION_HOUSE_CLOSED" || event == "AUCTION_HOUSE_SHOW" {
			b.Set("offerKey", nil)
		}
	})
	Private.Set("Switch", func(b V, mode string) {
		clearRetry(b)
		marketReset(b)
		if mode == "browse" || b.Get("mode") == Wrap("browse") {
			b.Set("choice", 1)
		}
	})
}

// Omit seller, bidder and account data. Empty or partial query responses
// must not erase the last complete nonempty snapshot.
func listings() V {
	data := Table()
	data.Set("now", Call("GetServerTime"))
	data.Set("date", Call("date", "%m-%d %H:%M"))
	n := Number(Call("C_AuctionHouse.GetNumOwnedAuctions"))
	i := 1.0
	for i <= n {
		a := Call("C_AuctionHouse.GetOwnedAuctionInfo", i)
		if !a.Has() || !a.Get("quantity").Has() {
			return Wrap(nil)
		}
		v := Table()
		v.Set("quantity", a.Get("quantity"))
		v.Set("auctionID", a.Get("auctionID"))
		v.Set("timeLeftSeconds", a.Get("timeLeftSeconds"))
		v.Set("itemLink", a.Get("itemLink"))
		if a.Get("itemKey").Has() {
			v.Set("itemID", a.Get("itemKey").Get("itemID"))
		}
		v.Set("buyoutAmount", a.Get("buyoutAmount"))
		v.Set("bidAmount", a.Get("bidAmount"))
		data.Set(i, v)
		i++
	}
	return data
}

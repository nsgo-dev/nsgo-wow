package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func rememberPrice(item, quote V) {
	if !item.Get("history").Has() {
		item.Set("history", Table())
	}
	h := item.Get("history")
	prev := h.Get(1)
	if prev.Has() && prev.Get("price") == quote.Get("price") && prev.Get("count") == quote.Get("count") {
		return
	}
	r := Table()
	r.Set("price", quote.Get("price"))
	r.Set("count", quote.Get("count"))
	r.Set("date", Call("date", "%m-%d %H:%M"))
	Call("table.insert", h, 1, r)
	h.Set(31, nil)
}
func shopLabels(b V, a, c, d string) {
	labels := Table()
	labels.Set(1, a)
	labels.Set(2, c)
	labels.Set(3, d)
	b.Set("filterLabels", labels)
}

// Price known commodity tiers only after the matching native detail
// screen was requested. A browse minimum alone cannot price a large order.
func tierCost(b, offer V, qty float64) float64 {
	api := World.Get("C_AuctionHouse")
	id := offer.Get("id")
	if b.Get("offerKey") != offer.Get("key") || !api.Has() || !api.Get("GetNumCommoditySearchResults").Has() || !api.Get("GetCommoditySearchResultInfo").Has() {
		return 0
	}
	count := Number(Call("C_AuctionHouse.GetNumCommoditySearchResults", id))
	if count < 1 || count > 3000 {
		return 0
	}
	prices := Table()
	i := 1.0
	for i <= count {
		t := Call("C_AuctionHouse.GetCommoditySearchResultInfo", id, i)
		if !t.Has() || t.Get("itemID") != id || !t.Get("quantity").Has() || !t.Get("unitPrice").Has() || Number(t.Get("unitPrice")) <= 0 {
			return 0
		}
		Call("table.insert", prices, t)
		i++
	}
	Call("table.sort", prices, func(a, c V) bool { return Number(a.Get("unitPrice")) < Number(c.Get("unitPrice")) })
	if prices.Get(1).Get("unitPrice") != offer.Get("price") {
		return 0
	}
	i = 1
	cost := 0.0
	for i <= count && qty > 0 {
		t := prices.Get(i)
		available := Number(t.Get("quantity"))
		if t.Get("numOwnerItems").Has() {
			available = available - Number(t.Get("numOwnerItems"))
		}
		if available > 0 {
			take := Number(Call("math.min", qty, available))
			cost = cost + take*Number(t.Get("unitPrice"))
			qty = qty - take
		}
		i++
	}
	if qty > 0 {
		return -1
	}
	return cost
}
func shopRows(b, db, quotes V) bool {
	page := b.Get("marketPage")
	if page == Wrap("trail") {
		r := b.Get("marketFocus")
		b.Get("controls").Invoke(L("toCart"), L("toLists"), L("buyPage"), r.Get("name"))
		shopLabels(b, L("recent"), L("drops"), L("rise"))
		b.Set("filterHint", L("localLog"))
		b.Set("emptyHint", L("noHistory"))
		h := r.Get("history")
		i := 1
		for h.Has() && h.Get(i).Has() {
			snap := h.Get(i)
			p := Number(snap.Get("price"))
			baseline := Number(r.Get("price"))
			if b.Get("choice") == Wrap(1) || b.Get("choice") == Wrap(2) && p < baseline || b.Get("choice") == Wrap(3) && p > baseline {
				b.Get("row").Invoke(Cat(snap.Get("date"), "   ×", snap.Get("count")), suite.Get("coin").Invoke(p))
			}
			i++
		}
		return true
	}
	if page == Wrap("cart") {
		shopLabels(b, L("plus"), L("minus"), L("inspect"))
		b.Set("emptyHint", L("watchFirst"))
		list := db.Get("prices")
		units := 0.0
		cost := 0.0
		missing := 0
		i := 1
		for list.Has() && list.Get(i).Has() {
			item := list.Get(i)
			if match(item, b.Get("query")) {
				k := item.Get("key")
				offer := quotes.Get(k)
				token := Table()
				token.Set("cart", item)
				value := L("unseen")
				qty := 1.0
				if item.Get("want").Has() {
					qty = Number(item.Get("want"))
				}
				units = units + qty
				if offer.Has() {
					subtotal := Number(offer.Get("price")) * qty
					tiers := tierCost(b, offer, qty)
					if tiers > 0 {
						subtotal = tiers
					}
					value = Text(suite.Get("coin").Invoke(subtotal))
					if tiers > 0 {
						value = Cat("◆ ", value)
					}
					if tiers < 0 || Number(offer.Get("count")) < qty {
						missing++
						value = L("limited")
					} else {
						cost = cost + subtotal
					}
				}
				token.Set("body", Cat(L("base"), " ", suite.Get("coin").Invoke(item.Get("price")), "\n", L("estimateHint")))
				if !offer.Has() {
					missing++
				}
				b.Get("row").Invoke(Cat(item.Get("name"), " ×", qty), value, token)
				if item.Get("icon").Has() {
					b.Get("icon").Invoke(item.Get("icon"))
				}
			}
			i++
		}
		b.Set("filterHint", Format(L("cartInfo"), units, missing))
		b.Get("controls").Invoke(L("toLists"), L("buyPage"), L("toWatch"), Cat(L("budget"), " ", suite.Get("coin").Invoke(cost), " · ", L("estimateHint")))
		return true
	}
	label := L("buyPage")
	if page == Wrap("buy") {
		label = L("toLists")
	}
	note := L("shopHint")
	if b.Get("choice") == Wrap(3) {
		note = L("watchNote")
	}
	if page == Wrap("buy") {
		note = L("openOffer")
	}
	if b.Get("marketMsg").Has() {
		note = Text(b.Get("marketMsg"))
	}
	b.Get("controls").Invoke(L("toCart"), label, L("searchNow"), note)
	return false
}
func marketReset(b V) {
	b.Set("marketPage", nil)
	b.Set("marketMsg", nil)
	b.Set("marketFocus", nil)
	b.Set("cancelMode", nil)
}
func marketOp(b V, k int) {
	page := b.Get("marketPage")
	if b.Get("mode") != Wrap("browse") {
		if k == 1 {
			b.Set("cancelMode", !b.Get("cancelMode").Has())
		}
		if k == 2 {
			suite.Get("registry").Get(Name).Get("execute").Invoke("browse")
		}
		return
	}
	if k == 3 && (!page.Has() || page == Wrap("buy")) {
		f := World.Get("AuctionHouseFrame")
		b.Set("marketMsg", L("enter"))
		if Text(b.Get("query")) != "" && f.Has() && f.Do("IsShown").Has() && f.Get("SetSearchText").Has() && f.Get("SearchBar").Has() && f.Get("SearchBar").Get("StartSearch").Has() && f.Do("SetSearchText", b.Get("query")).Has() {
			f.Get("SearchBar").Do("StartSearch")
			b.Set("marketMsg", nil)
		}
		return
	}
	b.Set("page", 0)
	b.Set("choice", 1)
	marketReset(b)
	if k == 1 && page != Wrap("cart") {
		b.Set("marketPage", "cart")
	}
	if k == 2 && page != Wrap("buy") && page != Wrap("trail") || k == 3 && page == Wrap("trail") {
		b.Set("marketPage", "buy")
	}
	if k == 3 && page == Wrap("cart") {
		b.Set("choice", 3)
	}
}
func cartClick(b, token V) {
	item := token.Get("cart")
	choice := b.Get("choice")
	if choice == Wrap(3) {
		b.Set("marketFocus", item)
		b.Set("marketPage", "trail")
		b.Set("choice", 1)
		b.Set("page", 0)
		return
	}
	qty := 1.0
	if item.Get("want").Has() {
		qty = Number(item.Get("want"))
	}
	step := 1.0
	if World.Get("IsShiftKeyDown").Has() && Call("IsShiftKeyDown").Has() {
		step = 10
	}
	if choice == Wrap(1) && qty < 9999 {
		qty = Number(Call("math.min", 9999, qty+step))
	}
	if choice == Wrap(2) && qty > 1 {
		qty = Number(Call("math.max", 1, qty-step))
	}
	item.Set("want", qty)
}
func viewOffer(b, r V) {
	f := World.Get("AuctionHouseFrame")
	api := World.Get("C_AuctionHouse")
	b.Set("marketMsg", L("refreshQuote"))
	if !f.Has() || !f.Do("IsShown").Has() || !api.Has() || !api.Get("GetBrowseResults").Has() || !f.Get("SelectBrowseResult").Has() {
		return
	}
	list := Call("C_AuctionHouse.GetBrowseResults")
	i := 1
	for list.Has() && list.Get(i).Has() {
		fresh := quote(list.Get(i))
		if fresh.Has() && fresh.Get("key") == r.Get("key") && fresh.Get("price") == r.Get("price") && !fresh.Get("waiting").Has() {
			b.Set("offerKey", nil)
			if fresh.Get("commodity").Has() {
				b.Set("offerKey", fresh.Get("key"))
			}
			f.Do("SelectBrowseResult", list.Get(i))
			b.Set("marketMsg", L("nativeBuy"))
			return
		}
		i++
	}
}
func requestCancel(b, token V) {
	f := World.Get("AuctionHouseFrame")
	api := World.Get("C_AuctionHouse")
	if !b.Get("cancelMode").Has() || !f.Has() || !f.Do("IsShown").Has() || !api.Has() || !api.Get("CanCancelAuction").Has() || !World.Get("StaticPopup_Show").Has() {
		return
	}
	id := token.Get("auctionID")
	if !id.Has() || Number(id) < 1 || !Call("C_AuctionHouse.CanCancelAuction", id).Has() {
		return
	}
	i := 1.0
	for i <= Number(Call("C_AuctionHouse.GetNumOwnedAuctions")) {
		a := Call("C_AuctionHouse.GetOwnedAuctionInfo", i)
		if a.Has() && a.Get("auctionID") == id && a.Get("quantity") == token.Get("quantity") && a.Get("buyoutAmount") == token.Get("buyoutAmount") && a.Get("bidAmount") == token.Get("bidAmount") {
			data := Table()
			data.Set("auctionID", id)
			b.Set("cancelMode", nil)
			Call("StaticPopup_Show", "CANCEL_AUCTION", nil, nil, data)
			return
		}
		i++
	}
}

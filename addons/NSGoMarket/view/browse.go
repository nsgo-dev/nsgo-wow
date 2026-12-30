package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Normal rendering only reads existing results. Search and purchase
// detail navigation require explicit clicks in the shopping controls.
func quote(row V) V {
	key := row.Get("itemKey")
	if !key.Has() || !key.Get("itemID").Has() || !row.Get("minPrice").Has() || Number(row.Get("minPrice")) <= 0 || !row.Get("totalQuantity").Has() {
		return Wrap(nil)
	}
	id := key.Get("itemID")
	sig := Cat(id, "/", Text(key.Get("itemLevel")), "/", Text(key.Get("itemSuffix")), "/", Text(key.Get("battlePetSpeciesID")))
	data := Table()
	data.Set("key", sig)
	data.Set("id", id)
	data.Set("name", Cat("#", id))
	data.Set("waiting", true)
	data.Set("price", row.Get("minPrice"))
	data.Set("count", row.Get("totalQuantity"))
	if World.Get("C_AuctionHouse").Get("GetItemKeyInfo").Has() {
		info := Call("C_AuctionHouse.GetItemKeyInfo", key)
		if info.Has() {
			if info.Get("itemName").Has() && info.Get("itemName") != Wrap("") {
				data.Set("commodity", info.Get("isCommodity"))
				data.Set("waiting", nil)
				data.Set("name", info.Get("itemName"))
			}
			data.Set("icon", info.Get("iconFileID"))
		}
	}
	return data
}
func tracked(list, key V) int {
	i := 1
	for list.Has() && list.Get(i).Has() {
		if list.Get(i).Get("key") == key {
			return i
		}
		i++
	}
	return 0
}
func match(item, q V) bool {
	return suite.Get("matches").Invoke(item.Get("name"), q).Has() || Text(item.Get("id")) == Text(q)
}
func browse(b, db V, live bool) {
	options := Table()
	options.Set(1, L("low"))
	options.Set(2, L("supply"))
	options.Set(3, L("watch"))
	b.Set("filterLabels", options)
	order := Number(b.Get("choice"))
	var results V
	if live && World.Get("C_AuctionHouse").Get("GetBrowseResults").Has() {
		results = Call("C_AuctionHouse.GetBrowseResults")
		b.Set("emptyHint", L("searchFirst"))
	}
	list := db.Get("prices")
	rows := Table()
	quotes := Table()
	q := b.Get("query")
	waiting := false
	i := 1
	for results.Has() && results.Get(i).Has() {
		item := quote(results.Get(i))
		if item.Has() {
			if item.Get("waiting").Has() {
				waiting = true
			}
			quotes.Set(item.Get("key"), item)
			if order != 3 && match(item, q) {
				Call("table.insert", rows, item)
			}
		}
		i++
	}
	if waiting {
		retryNames(b)
	} else {
		clearRetry(b)
	}
	i = 1
	for list.Has() && list.Get(i).Has() {
		saved := list.Get(i)
		fresh := quotes.Get(saved.Get("key"))
		if fresh.Has() && !suite.Get("auditing").Has() {
			rememberPrice(saved, fresh)
		}
		i++
	}
	if shopRows(b, db, quotes) {
		return
	}
	if order == 3 && b.Get("marketPage") == Wrap("buy") {
		b.Set("marketPage", nil)
		b.Set("marketMsg", nil)
		shopRows(b, db, quotes)
	}
	if order == 3 {
		b.Set("emptyHint", L("watchFirst"))
		b.Set("filterHint", L("removeHint"))
		i = 1
		for list.Has() && list.Get(i).Has() {
			saved := list.Get(i)
			if match(saved, q) {
				fresh := quotes.Get(saved.Get("key"))
				value := L("unseen")
				token := Table()
				token.Set("remove", saved.Get("key"))
				details := Cat(L("base"), " ", suite.Get("coin").Invoke(saved.Get("price")), " · ", saved.Get("date"))
				if fresh.Has() {
					if !fresh.Get("waiting").Has() && saved.Get("waiting").Has() {
						saved.Set("name", fresh.Get("name"))
						saved.Set("icon", fresh.Get("icon"))
						saved.Set("waiting", nil)
					}
					delta := Number(fresh.Get("price")) - Number(saved.Get("price"))
					sign := "+"
					if delta < 0 {
						sign = "-"
					}
					value = Cat(sign, suite.Get("coin").Invoke(Call("math.abs", delta)))
					details = Cat(details, "\n", L("now"), " ", suite.Get("coin").Invoke(fresh.Get("price")), " · ", Format(L("stock"), fresh.Get("count")))
				}
				token.Set("body", Cat(details, "\n", L("removeHint")))
				b.Get("row").Invoke(saved.Get("name"), value, token)
				if saved.Get("icon").Has() {
					b.Get("icon").Invoke(saved.Get("icon"))
				}
			}
			i++
		}
		return
	}
	Call("table.sort", rows, func(a, c V) bool {
		if order == 2 && a.Get("count") != c.Get("count") {
			return Number(a.Get("count")) > Number(c.Get("count"))
		}
		if a.Get("price") != c.Get("price") {
			return Number(a.Get("price")) < Number(c.Get("price"))
		}
		return Text(a.Get("key")) < Text(c.Get("key"))
	})
	i = 1
	for rows.Get(i).Has() {
		r := rows.Get(i)
		title := Text(r.Get("name"))
		if tracked(list, r.Get("key")) > 0 {
			title = Cat("* ", title)
		}
		hint := L("saveHint")
		if b.Get("marketPage") == Wrap("buy") {
			hint = L("openOffer")
		}
		r.Set("body", Cat("#", r.Get("id"), " · ", Format(L("stock"), r.Get("count")), "\n", hint))
		b.Get("row").Invoke(title, suite.Get("coin").Invoke(r.Get("price")), r)
		if r.Get("icon").Has() {
			b.Get("icon").Invoke(r.Get("icon"))
		}
		i++
	}
	if i > 1 {
		if b.Get("marketPage") == Wrap("buy") {
			b.Set("filterHint", Format(L("buyCount"), i-1))
		} else {
			b.Set("filterHint", Format(L("listed"), i-1))
		}
	}
}
func pick(r V, mode string, b V) {
	if Call("InCombatLockdown").Has() {
		return
	}
	if mode != "browse" {
		requestCancel(b, r)
		return
	}
	if r.Get("cart").Has() {
		cartClick(b, r)
		return
	}
	if b.Get("marketPage") == Wrap("buy") && r.Get("key").Has() {
		viewOffer(b, r)
		return
	}
	if mode != "browse" || Call("InCombatLockdown").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	if !db.Get("prices").Has() {
		db.Set("prices", Table())
	}
	list := db.Get("prices")
	if r.Get("remove").Has() {
		index := tracked(list, r.Get("remove"))
		if index > 0 {
			Call("table.remove", list, index)
		}
		return
	}
	if !r.Get("key").Has() {
		return
	}
	index := tracked(list, r.Get("key"))
	row := Table()
	if index > 0 {
		row = list.Get(index)
		Call("table.remove", list, index)
	}
	rememberPrice(row, r)
	row.Set("key", r.Get("key"))
	row.Set("name", r.Get("name"))
	row.Set("waiting", r.Get("waiting"))
	row.Set("id", r.Get("id"))
	row.Set("icon", r.Get("icon"))
	row.Set("price", r.Get("price"))
	row.Set("date", Call("date", "%m-%d %H:%M"))
	Call("table.insert", list, 1, row)
}

// Item keys can arrive several frames before their localized names.
// Re-read the local cache as one batch, never once per item event.
func clearRetry(b V) {
	b.Set("quoteTimer", nil)
	b.Set("quoteAttempts", nil)
}
func retryNames(b V) {
	if b.Get("quoteTimer").Has() || !World.Get("C_Timer").Has() || !World.Get("C_Timer").Get("After").Has() || suite.Get("auditing").Has() {
		return
	}
	n := 1.0
	if b.Get("quoteAttempts").Has() {
		n = Number(b.Get("quoteAttempts")) + 1
	}
	if n > 4 {
		return
	}
	b.Set("quoteAttempts", n)
	marker := Table()
	b.Set("quoteTimer", marker)
	Call("C_Timer.After", 0.35*n*n, func() {
		if b.Get("quoteTimer") != marker {
			return
		}
		b.Set("quoteTimer", nil)
		if b.Get("owner") == Wrap(Name) && b.Get("mode") == Wrap("browse") && b.Do("IsShown").Has() && !Call("InCombatLockdown").Has() {
			suite.Get("update").Invoke(Name)
		}
	})
}

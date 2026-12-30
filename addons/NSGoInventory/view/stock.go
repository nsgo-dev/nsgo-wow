package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Index only a user-requested capture. Account bank tabs are keyed once,
// independently of which character happened to see them.
func stockOwner() string {
	if !World.Get("GetRealmName").Has() {
		return ""
	}
	name := Call("UnitName", "player")
	if !suite.Get("safe").Invoke(name).Has() || !name.Has() {
		return ""
	}
	return Cat(name, "-", Call("GetRealmName"))
}
func source(key, label, kind string) V {
	t := Table()
	t.Set("key", key)
	t.Set("owner", label)
	t.Set("kind", kind)
	t.Set("date", Call("date", "%m-%d %H:%M"))
	t.Set("rows", Table())
	t.Set("index", Table())
	return t
}
func storeSource(src V) {
	db := suite.Get("db").Invoke("NSGoRuntime")
	if !db.Get("stocks").Has() {
		db.Set("stocks", Table())
	}
	list := db.Get("stocks")
	src.Set("index", nil)
	i := 1
	for list.Get(i).Has() {
		if list.Get(i).Get("key") == src.Get("key") {
			Call("table.remove", list, i)
			break
		}
		i++
	}
	Call("table.insert", list, 1, src)
	list.Set(161, nil)
	suite.Set("stockRevision", Table())
}
func countStack(src, id, name, link, qty, quality, icon V, reagent bool) bool {
	safe := suite.Get("safe")
	if !safe.Invoke(id).Has() || !safe.Invoke(qty).Has() || !safe.Invoke(link).Has() || !safe.Invoke(name).Has() || !safe.Invoke(quality).Has() || !safe.Invoke(icon).Has() || !id.Has() || !qty.Has() || Number(qty) < 1 {
		return false
	}
	r := src.Get("index").Get(id)
	if !r.Has() {
		r = Table()
		r.Set("id", id)
		if !name.Has() && World.Get("C_Item").Has() && World.Get("C_Item").Get("GetItemNameByID").Has() {
			name = Call("C_Item.GetItemNameByID", id)
		}
		if !name.Has() {
			name = id
		}
		r.Set("name", name)
		r.Set("link", link)
		r.Set("quality", quality)
		r.Set("icon", icon)
		r.Set("count", 0)
		Call("table.insert", src.Get("rows"), r)
		src.Get("index").Set(id, r)
	}
	if reagent {
		r.Set("material", true)
	}
	r.Set("count", Number(r.Get("count"))+Number(qty))
	return true
}
func readStock(src V, bag float64) bool {
	size := Number(Call("C_Container.GetContainerNumSlots", bag))
	if size < 1 && bag == 0 {
		return false
	}
	i := 1.0
	for i <= size {
		item := Call("C_Container.GetContainerItemInfo", bag, i)
		if item.Has() {
			if item.Get("isLocked").Has() || !countStack(src, item.Get("itemID"), item.Get("itemName"), item.Get("hyperlink"), item.Get("stackCount"), item.Get("quality"), item.Get("iconFileID"), bag == 5) {
				return false
			}
		}
		i++
	}
	return true
}
func captureBags() bool {
	owner := stockOwner()
	if owner == "" || !World.Get("C_Container").Has() || !World.Get("C_Container").Get("GetContainerNumSlots").Has() || !World.Get("C_Container").Get("GetContainerItemInfo").Has() {
		return false
	}
	src := source(Cat("bags/", owner), owner, "bag")
	bag := 0.0
	for bag <= 5 {
		if !readStock(src, bag) {
			return false
		}
		bag++
	}
	storeSource(src)
	return true
}
func indexTabs(tabs V) {
	owner := stockOwner()
	if owner == "" {
		return
	}
	char := source(Cat("bank/", owner), owner, "bank")
	account := source("account", L("warband"), "shared")
	i := 1
	for tabs.Get(i).Has() {
		tab := tabs.Get(i)
		dest := char
		if tab.Get("account").Has() {
			dest = account
		}
		dest.Set("seen", true)
		j := 1.0
		for j <= Number(tab.Get("size")) {
			v := tab.Get(j)
			if v.Has() && !countStack(dest, v.Get("itemID"), v.Get("itemName"), v.Get("hyperlink"), v.Get("stackCount"), v.Get("quality"), v.Get("iconFileID"), false) {
				return
			}
			j++
		}
		i++
	}
	if char.Get("seen").Has() {
		storeSource(char)
	}
	if account.Get("seen").Has() {
		storeSource(account)
	}
}
func captureGuild() bool {
	frame := World.Get("GuildBankFrame")
	if !World.Get("GetRealmName").Has() || !frame.Has() || !frame.Do("IsShown").Has() || !World.Get("GetGuildBankItemInfo").Has() || !World.Get("GetGuildBankItemLink").Has() || !World.Get("GetCurrentGuildBankTab").Has() || !World.Get("GetGuildBankTabInfo").Has() || !World.Get("GetGuildInfo").Has() {
		return false
	}
	tab := Call("GetCurrentGuildBankTab")
	guild := Call("GetGuildInfo", "player")
	if !tab.Has() || Number(tab) < 1 || !guild.Has() || !suite.Get("safe").Invoke(guild).Has() || !Nth(3, Call("GetGuildBankTabInfo", tab)).Has() {
		return false
	}
	src := source(Cat("guild/", Call("GetRealmName"), "/", guild, "/", tab), Cat(guild, " #", tab), "guild")
	i := 1
	for i <= 98 {
		icon, count, locked := Results3(Call("GetGuildBankItemInfo", tab, i))
		if locked.Has() {
			return false
		}
		if icon.Has() {
			link := Call("GetGuildBankItemLink", tab, i)
			if !suite.Get("safe").Invoke(link).Has() || !link.Has() {
				return false
			}
			id := Call("string.match", link, "item:(%d+)")
			if !id.Has() || !countStack(src, Wrap(Number(id)), Wrap(nil), link, count, Wrap(nil), icon, false) {
				return false
			}
		}
		i++
	}
	// An empty, not-yet-populated tab must not erase a previous capture.
	if !src.Get("rows").Get(1).Has() {
		return false
	}
	storeSource(src)
	return true
}
func stockMatch(r V, mode string) bool {
	if mode == "all" {
		return true
	}
	if mode == "junk" {
		return r.Get("quality") == Wrap(0)
	}
	if mode == "gear" {
		return World.Get("C_Item").Has() && World.Get("C_Item").Get("IsEquippableItem").Has() && Call("C_Item.IsEquippableItem", r.Get("id")).Has()
	}
	return r.Get("material").Has() || World.Get("C_Item").Has() && World.Get("C_Item").Get("GetItemInfo").Has() && Nth(17, Call("C_Item.GetItemInfo", r.Get("id"))).Has()
}
func stockView(b V, mode string) {
	b.Set("limit", 9)
	db := suite.Get("db").Invoke("NSGoRuntime")
	list := db.Get("stocks")
	i := 1
	total := 0.0
	q := b.Get("query")
	for list.Has() && list.Get(i).Has() {
		src := list.Get(i)
		label := Text(src.Get("owner"))
		if src.Get("kind") == Wrap("bank") {
			label = Cat(L("bank"), " ", label)
		}
		if src.Get("kind") == Wrap("bag") {
			label = Cat(L("bags"), " ", label)
		}
		if src.Get("kind") == Wrap("guild") {
			label = Cat(L("guild"), " ", label)
		}
		j := 1
		for src.Get("rows").Get(j).Has() {
			r := src.Get("rows").Get(j)
			if stockMatch(r, mode) && (suite.Get("matches").Invoke(r.Get("name"), q).Has() || suite.Get("matches").Invoke(label, q).Has() || Text(r.Get("id")) == Text(q)) {
				total = total + Number(r.Get("count"))
				b.Get("row").Invoke(Cat(r.Get("name"), " ×", r.Get("count")), src.Get("date"), r.Get("link"))
				b.Get("subtitle").Invoke(label)
				b.Get("icon").Invoke(r.Get("icon"))
			}
			j++
		}
		i++
	}
	b.Set("emptyHint", L("captureFirst"))
	label := L("forget")
	if b.Get("forgetUntil").Has() && Number(Call("GetTime")) <= Number(b.Get("forgetUntil")) {
		label = L("eraseAgain")
	}
	b.Get("footer").Invoke(L("back"), L("refreshBags"), label, Format(L("sources"), i-1, total))
}
func stockButtons(b V) {
	if b.Get("stockMode").Has() {
		return
	}
	info := b.Get("stockMsg")
	if !info.Has() {
		info = Wrap(L("stockHint"))
		if !b.Get("bank").Has() && World.Get("AuctionHouseFrame").Has() && World.Get("AuctionHouseFrame").Do("IsShown").Has() {
			info = Wrap(L("offerHint"))
		}
	}
	b.Get("controls").Invoke(L("stock"), L("refreshBags"), L("recordGuild"), info)
}
func stockAction(b V, k int) {
	b.Set("sortUntil", nil)
	b.Set("stockMsg", nil)
	b.Set("page", 0)
	if k == 1 {
		b.Set("stockMode", true)
		return
	}
	ok := false
	if k == 2 {
		ok = captureBags()
	} else {
		ok = captureGuild()
	}
	if ok {
		b.Set("stockMode", true)
	} else {
		b.Set("stockMsg", L("notReady"))
	}
}
func manageStock(b V, i int) {
	b.Set("page", 0)
	if i == 1 {
		b.Set("stockMode", nil)
		b.Set("forgetUntil", nil)
		return
	}
	if i == 2 {
		b.Set("forgetUntil", nil)
		if !captureBags() {
			Call("print", L("notReady"))
		}
		return
	}
	if i == 3 {
		now := Number(Call("GetTime"))
		if b.Get("forgetUntil").Has() && now <= Number(b.Get("forgetUntil")) {
			suite.Get("db").Invoke("NSGoRuntime").Set("stocks", nil)
			b.Set("forgetUntil", nil)
		} else {
			b.Set("forgetUntil", now+5)
		}
	}
}

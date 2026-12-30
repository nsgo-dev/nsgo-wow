package tests

import (
	lua "github.com/yuin/gopher-lua"
	"strings"
	"testing"
)

func TestAuditPreservesState(t *testing.T) {
	c, s := moduleClient(t)
	c.cmd("Chat", "font")
	c.cmd("Hub", "audit")
	audit := c.GetField(c.GetGlobal("NSGoRuntimeDB"), "lastAudit")
	rows := c.GetField(audit, "rows")
	for _, id := range s.IDs {
		for _, mode := range s.Addons[id].Modes {
			got, ok := c.GetField(rows, id+"."+mode).(lua.LNumber)
			skip := mode == "on" || mode == "off" || id == "NSGoChat"
			if !ok || skip && got != -2 || !skip && got < 0 {
				t.Errorf("%s %s = %v (%v)", id, mode, got, c.messages)
			}
		}
	}
	if c.board("Chat").RawGetString("mode").String() != "font" || c.starts != c.cancels {
		t.Fatal("changed active board or leaked ticker")
	}
	c.combat = true
	c.cmd("Hub", "audit")
	if c.GetField(c.GetGlobal("NSGoRuntimeDB"), "lastAudit") != audit {
		t.Fatal("audit ran in combat")
	}
}

func TestInventoryMoveAndSort(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	api := c.GetGlobal("C_Container")
	item := c.fields(s("itemID"), n(123), s("itemName"), s("Gem"), s("stackCount"), n(3), s("hyperlink"), s("gemlink"))
	c.SetField(api, "GetContainerItemInfo", c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) == 0 && l.CheckInt(2) == 1 {
			l.Push(item)
			return 1
		}
		return 0
	}))
	cursor := false
	c.SetGlobal("GetCursorInfo", c.fn(func(l *lua.LState) int {
		if cursor {
			l.Push(s("item"))
			return 1
		}
		return 0
	}))
	moves := []int{}
	sorted := 0
	c.SetField(api, "PickupContainerItem", c.fn(func(l *lua.LState) int { moves = append(moves, l.CheckInt(2)); cursor = !cursor; return 0 }))
	c.SetField(api, "SortBags", c.fn(func(*lua.LState) int { sorted++; return 0 }))
	c.cmd("Inventory", "")
	grid := c.board("Inventory")
	c.checkCount("Inventory", 1)
	if c.GetField(grid.RawGetString("next"), "shown") == lua.LTrue {
		t.Fatal("empty slots caused pagination")
	}
	toggle := c.GetField(grid.RawGetString("extras"), "slots")
	c.click(toggle)
	c.checkCount("Inventory", 120)
	c.click(toggle)
	c.checkCount("Inventory", 1)
	c.cmd("Inventory", "grid")
	b := c.board("Inventory")
	tiles := b.RawGetString("bagTiles").(*lua.LTable)
	if b.RawGetString("freeSlots") != n(119) || tiles.Len() != 45 {
		t.Fatal("grid or free count")
	}
	start := func() { c.call(c.GetField(tiles.RawGetInt(1), "OnDragStart"), tiles.RawGetInt(1)) }
	c.combat = true
	start()
	c.combat = false
	item.RawSetString("isLocked", lua.LTrue)
	start()
	item.RawSetString("isLocked", lua.LFalse)
	item.RawSetString("itemID", n(456))
	start()
	if len(moves) > 0 {
		t.Fatal("moved in combat, locked or stale")
	}
	item.RawSetString("itemID", n(123))
	start()
	c.call(c.GetField(tiles.RawGetInt(2), "OnReceiveDrag"), tiles.RawGetInt(2))
	if len(moves) != 2 || moves[0] != 1 || moves[1] != 2 {
		t.Fatal(moves)
	}
	c.extra("Inventory", 3)
	c.SetGlobal("GetTime", c.result(n(106)))
	c.extra("Inventory", 3)
	if sorted > 0 {
		t.Fatal("expired confirmation")
	}
	c.extra("Inventory", 3)
	if sorted != 1 {
		t.Fatal("sort confirmation")
	}
	c.extra("Inventory", 3)
	c.click(b.RawGetString("next"))
	c.extra("Inventory", 3)
	if sorted != 1 {
		t.Fatal("page change did not cancel")
	}
	c.cmd("Inventory", "hide")
	start()
	if len(moves) != 2 || b.RawGetString("sortUntil") != lua.LNil {
		t.Fatal("stale slot after close")
	}
}

func TestSlotSelectionAndSearch(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("C_ActionBar", c.fields(s("HasAction"), c.fn(func(l *lua.LState) int { l.Push(lua.LBool(l.CheckInt(1) <= 2)); return 1 }), s("GetActionTexture"), c.result(n(12))))
	c.SetGlobal("GetActionInfo", c.result(s("spell"), n(56641)))
	c.cmd("Slots", "layout grid")
	b := c.board("Slots")
	grid := b.RawGetString("slotGrid").(*lua.LTable)
	if grid.Len() != 120 {
		t.Fatal(grid.Len())
	}
	c.click(grid.RawGetInt(1))
	if b.RawGetString("slotSelect") != s("spell 56641") || !strings.Contains(c.GetField(b.RawGetString("note"), "text").String(), "治疗") {
		t.Fatal("selection")
	}
	c.editText(b.RawGetString("edit"), "治疗")
	c.checkCount("Slots", 2)
	c.extra("Slots", 3)
	c.checkCount("Slots", 2)
	c.checkText("Slots", 1, "right", "治疗 ×2")
	c.cmd("Slots", "hide")
	if grid.RawGetString("shown") != lua.LFalse {
		t.Fatal("grid left visible")
	}
}

func TestFloatingControls(t *testing.T) {
	c, _ := moduleClient(t)
	registry := c.GetField(c.GetGlobal("NSGoWoW"), "registry")
	widget := func(id string) *lua.LTable {
		return c.GetField(c.GetField(registry, "NSGo"+id), "widget").(*lua.LTable)
	}
	for _, id := range []string{"Gear", "Bags"} {
		c.cmd(id, "widget")
		c.click(widget(id).RawGetInt(1))
		c.cmd(id, "widget")
		if widget(id).RawGetString("shown") != lua.LFalse {
			t.Fatal(id)
		}
	}
	if c.board("Stats").RawGetString("mode").String() != "wear" || c.board("Inventory").RawGetString("gridMode") != lua.LTrue {
		t.Fatal("shortcut destination")
	}
	c.cmd("Coords", "player")
	c.extra("Coords", 3)
	first := widget("Coords")
	c.cmd("Coords", "hide")
	c.click(first.RawGetInt(1))
	c.extra("Coords", 3)
	c.cmd("Coords", "hide")
	if first.RawGetString("shown") != lua.LFalse || c.starts != c.cancels {
		t.Fatal("coords ticker leak")
	}
	var command string
	c.SetGlobal("ChatFrameUtil", c.fields(lua.LString("OpenChat"), c.fn(func(l *lua.LState) int { command = l.CheckString(1); return 0 })))
	c.cmd("Chat", "")
	c.extra("Chat", 1)
	bar := widget("Chat")
	c.click(bar.RawGetInt(3))
	if command != "/g " {
		t.Fatal("channel", command)
	}
	c.extra("Chat", 1)
	if bar.RawGetString("shown") != lua.LFalse {
		t.Fatal("bar remains active")
	}
}

func TestRetailVectors(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	api := c.GetGlobal("C_Map")
	for _, pos := range []*lua.LTable{c.fields(s("GetXY"), c.result(n(.5), n(.7))), c.fields(s("x"), n(.5), s("y"), n(.7))} {
		c.SetField(api, "GetPlayerMapPosition", c.result(pos))
		c.cmd("Coords", "player")
		c.checkText("Coords", 1, "right", "50.00, 70.00")
		c.cmd("Map", "save")
		if c.GetField(c.GetGlobal("NSGoMapDB"), "x") != n(.5) {
			t.Fatal("map")
		}
		c.cmd("Pins", "save")
		c.click(c.row("Pins", 1))
		c.cmd("Pins", "zone")
		c.checkText("Pins", 1, "right", "50.0, 70.0")
		c.SetGlobal("C_VignetteInfo", c.fields(s("GetVignettes"), c.result(c.list(s("mob"))), s("GetVignetteInfo"), c.result(c.fields(s("name"), s("Rare"))), s("GetVignettePosition"), c.result(pos)))
		c.cmd("Rare", "closest")
		c.checkText("Rare", 1, "right", "50.0, 70.0")
	}
	c.SetField(api, "GetPlayerMapPosition", c.result(c.fields(s("x"), n(1.4))))
	c.cmd("Coords", "player")
	c.checkCount("Coords", 0)
}

func TestAutomaticSceneOwnership(t *testing.T) {
	c, _ := moduleClient(t)
	open := func(id string) bool {
		windows := c.GetField(c.GetGlobal("NSGoWoW"), "windows")
		return windows != lua.LNil && c.GetField(windows, "NSGo"+id) != lua.LNil
	}
	for _, tc := range [][3]string{{"Vendor", "MERCHANT_SHOW", "MERCHANT_CLOSED"}, {"Mail", "MAIL_SHOW", "MAIL_CLOSED"}, {"Trade", "TRADE_SHOW", "TRADE_CLOSED"}, {"Dialogue", "GOSSIP_SHOW", "GOSSIP_CLOSED"}, {"Keys", "CHALLENGE_MODE_START", "CHALLENGE_MODE_COMPLETED"}, {"Market", "AUCTION_HOUSE_SHOW", "AUCTION_HOUSE_CLOSED"}, {"Inventory", "BANKFRAME_OPENED", "BANKFRAME_CLOSED"}} {
		id, start, end := tc[0], tc[1], tc[2]
		c.event(start)
		if open(id) {
			t.Fatal("default changed", id)
		}
		c.SetGlobal("NSGo"+id+"DB", c.fields(lua.LString("autoOpen"), lua.LTrue))
		c.combat = true
		c.event(start)
		if open(id) {
			t.Fatal("scene during combat", id)
		}
		c.combat = false
		c.event(start)
		if !open(id) || c.board(id).RawGetString("automatic") != lua.LTrue {
			t.Fatal("no automatic scene", id)
		}
		if id == "Inventory" && c.board(id).RawGetString("bank") != lua.LTrue {
			t.Fatal("bank")
		}
		c.event(end)
		if open(id) {
			t.Fatal("automatic window leaked", id)
		}
		c.event(start)
		c.cmd(id, "")
		c.event(end)
		if !open(id) {
			t.Fatal("manual window lost", id)
		}
		c.cmd(id, "hide")
	}
}

func TestCompactEveryTool(t *testing.T) {
	c, s := moduleClient(t)
	for _, id := range s.IDs {
		if len(s.Addons[id].Modes) == 0 {
			continue
		}
		name := strings.TrimPrefix(id, "NSGo")
		c.cmd(name, "")
		b := c.board(name)
		button := b.RawGetString("compact")
		rowCount := b.RawGetString("n")
		c.click(button)
		if b.RawGetString("collapsed") == lua.LNil || c.GetField(b.RawGetString("reload"), "shown") == lua.LTrue || b.RawGetString("n") != rowCount {
			t.Fatal("failed to compact", id)
		}
		c.click(button)
		if b.RawGetString("collapsed") != lua.LNil || b.RawGetString("n") != rowCount {
			t.Fatal("failed to restore", id)
		}
		c.click(button)
		c.cmd(name, "hide")
		if b.RawGetString("collapsed") != lua.LNil {
			t.Fatal("hidden controls leaked", id)
		}
	}
	if c.starts != c.cancels {
		t.Fatal("ticker leak")
	}
}

func TestClickSpellFromBar(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	spells := c.GetGlobal("C_Spell")
	c.SetField(spells, "IsSpellInRange", c.result(lua.LTrue))
	c.SetField(spells, "GetSpellCooldown", c.result(c.fields(s("isEnabled"), lua.LTrue, s("duration"), n(20), s("startTime"), n(94))))
	c.SetGlobal("GetActionInfo", c.result(s("spell"), n(56641)))
	c.cmd("Range", "")
	c.checkCount("Range", 1)
	c.click(c.row("Range", 1))
	if c.GetField(c.GetGlobal("NSGoRangeDB"), "spell") != n(56641) {
		t.Fatal("range")
	}
	c.extra("Range", 1)
	c.checkCount("Range", 1)
	c.cmd("Cooldowns", "watch")
	c.checkCount("Cooldowns", 1)
	c.click(c.row("Cooldowns", 1))
	c.checkText("Cooldowns", 1, "right", "00:14")
	if c.GetField(c.row("Cooldowns", 1).RawGetString("bar"), "value") != n(14) {
		t.Fatal("cooldown bar")
	}
}

func TestCurrencyIDRequiresFreshConfirmation(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	a := c.fields(s("name"), s("Honor"), s("currencyID"), n(1792), s("quantity"), n(600), s("maxQuantity"), n(15000))
	writes := 0
	c.SetGlobal("C_CurrencyInfo", c.fields(s("GetCurrencyListSize"), c.result(n(0)), s("GetCurrencyInfo"), c.result(a), s("SetCurrencyBackpackByID"), c.fn(func(l *lua.LState) int {
		writes++
		if l.CheckInt(1) != 1792 || !l.CheckBool(2) {
			t.Fatal("incorrect currency")
		}
		a.RawSetString("isShowInBackpack", lua.LTrue)
		return 0
	})))
	c.cmd("Currency", "common")
	c.checkCount("Currency", 1)
	c.checkText("Currency", 1, "left", "Honor")
	c.cmd("Currency", "1792")
	c.checkText("Currency", 1, "right", "600 / 15000")
	c.click(c.row("Currency", 1))
	c.event("CURRENCY_DISPLAY_UPDATE")
	c.click(c.row("Currency", 1))
	c.SetGlobal("GetTime", c.result(n(106)))
	c.click(c.row("Currency", 1))
	if writes != 0 {
		t.Fatal("stale confirmation")
	}
	c.click(c.row("Currency", 1))
	if writes != 1 {
		t.Fatal(writes)
	}
	c.checkText("Currency", 1, "left", "* Honor")
}

func TestWindowStack(t *testing.T) {
	c, _ := moduleClient(t)
	c.cmd("Bridge", "catalog")
	c.cmd("Auras", "buffs")
	bridge, aura := c.board("Bridge"), c.board("Auras")
	level := func(b *lua.LTable) int { return int(b.RawGetString("stackLevel").(lua.LNumber)) }
	if level(aura) < level(bridge)+5 {
		t.Fatal("background below previous controls")
	}
	c.call(bridge.RawGetString("OnMouseDown"), bridge)
	if level(bridge) < level(aura)+5 {
		t.Fatal("failed to raise background")
	}
	c.cmd("Auras", "debuffs")
	if level(aura) < level(bridge)+5 {
		t.Fatal("failed to raise via command")
	}
	c.cmd("Bridge", "hide")
	c.cmd("Stats", "wear")
	if level(c.board("Stats")) != 16 || level(aura) != 8 {
		t.Fatal("reused board retained stack entry")
	}
}

func TestQuickBarUserOnly(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("C_ActionBar", c.fields(s("HasAction"), c.result(lua.LTrue), s("GetActionTexture"), c.result(n(25))))
	c.cmd("Slots", "bar")
	c.checkCount("Slots", 10)
	c.click(c.row("Slots", 2))
	db := c.GetGlobal("NSGoSlotsDB")
	bar := c.GetField(c.GetField(c.GetField(c.GetGlobal("NSGoWoW"), "registry"), "NSGoSlots"), "widget")
	key := c.GetField(bar, "keys").(*lua.LTable).RawGetInt(12)
	if c.GetField(key, "action") != n(24) || c.GetField(key, "*type1") != s("action") {
		t.Fatal("wrong secure action")
	}
	c.extra("Slots", 3)
	if c.GetField(db, "barStyle") != n(3) {
		t.Fatal("grid layout")
	}
	c.combat = true
	c.event("ACTIONBAR_SLOT_CHANGED")
	c.click(c.row("Slots", 1))
	if c.GetField(key, "action") != n(24) {
		t.Fatal("remapped in combat")
	}
	c.combat = false
	c.cmd("Slots", "bar")
	c.click(c.row("Slots", 2))
	if c.GetField(db, "restore") != lua.LNil || c.GetField(bar, "shown") != lua.LFalse {
		t.Fatal("not disabled")
	}
}

func TestCastEventHistory(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	c.cmd("Cast", "history")
	b := c.board("Cast")
	fire := func(unit, kind string) {
		c.call(b.RawGetString("OnEvent"), b, s("UNIT_SPELLCAST_"+kind), s(unit), s("guid"), lua.LNumber(56641))
	}
	fire("target", "INTERRUPTED")
	fire("player", "CHANNEL_START")
	fire("party1", "SUCCEEDED")
	c.cmd("Cast", "history")
	c.checkCount("Cast", 2)
	c.checkText("Cast", 2, "right", "target  Interrupted")
	c.extra("Cast", 3)
	c.checkCount("Cast", 1)
	for i := 0; i < 52; i++ {
		fire("player", "SUCCEEDED")
	}
	if b.RawGetString("castLog").(*lua.LTable).Len() != 50 {
		t.Fatal("history cap")
	}
	c.cmd("Cast", "hide")
	if b.RawGetString("castLog") != lua.LNil {
		t.Fatal("stale casts")
	}
}

func TestBrutosaurServices(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	shown := c.fields(s("IsShown"), c.result(lua.LTrue))
	c.SetGlobal("AuctionHouseFrame", shown)
	c.SetGlobal("GetServerTime", c.result(n(100)))
	c.SetGlobal("GetCoinTextureString", c.fn(func(l *lua.LState) int { l.Push(l.Get(1)); return 1 }))
	c.SetGlobal("C_AuctionHouse", c.fields(s("GetNumOwnedAuctions"), c.result(n(0)), s("HasFullOwnedAuctionResults"), c.result(lua.LFalse)))
	api := c.GetGlobal("C_AuctionHouse")
	c.cmd("Market", "owned")
	b := c.board("Market")
	hint := func(want string) {
		got := c.GetField(b.RawGetString("empty"), "text").String()
		if !strings.Contains(got, want) {
			t.Fatalf("hint %q, want %q", got, want)
		}
	}
	hint("Waiting")
	c.SetField(api, "HasFullOwnedAuctionResults", c.result(lua.LTrue))
	c.event("OWNED_AUCTIONS_UPDATED")
	hint("No auctions listed")
	c.checkCount("Market", 0)
	c.SetField(api, "GetBrowseResults", c.result(c.NewTable()))
	c.cmd("Market", "browse")
	hint("Run a search")
	item := func(level, price, quantity int) *lua.LTable {
		return c.fields(s("itemKey"), c.fields(s("itemID"), n(1), s("itemLevel"), n(level)), s("minPrice"), n(price), s("totalQuantity"), n(quantity))
	}
	quotes := c.list(item(30, 500, 17), item(25, 300, 3))
	c.SetField(api, "GetBrowseResults", c.result(quotes))
	c.SetField(api, "GetItemKeyInfo", c.result(c.fields(s("itemName"), s("Ore"), s("iconFileID"), n(33))))
	c.event("AUCTION_HOUSE_BROWSE_RESULTS_UPDATED")
	c.checkCount("Market", 2)
	c.checkText("Market", 1, "right", "300")
	c.extra("Market", 2)
	c.checkText("Market", 1, "right", "500")
	c.click(c.row("Market", 1))
	c.checkText("Market", 1, "left", "* Ore")
	c.checkText("Market", 1, "quantity", "17")
	c.checkText("Market", 2, "left", "Ore")
	c.checkText("Market", 2, "quantity", "3")
	quotes.RawSetInt(1, item(30, 470, 4))
	c.event("AUCTION_HOUSE_BROWSE_RESULTS_ADDED")
	c.extra("Market", 3)
	c.checkCount("Market", 1)
	c.checkText("Market", 1, "right", "-30")
	if c.GetField(c.row("Market", 1).RawGetString("quantity"), "shown") == lua.LTrue {
		t.Fatal("stale stock in watchlist")
	}
	c.SetGlobal("AuctionHouseFrame", lua.LNil)
	c.event("AUCTION_HOUSE_CLOSED")
	c.checkText("Market", 1, "right", "No live quote")
	c.click(c.row("Market", 1))
	c.checkCount("Market", 0)
	c.cmd("Market", "owned")
	hint("Open the auction house")
	c.cmd("Market", "hide")
	c.SetGlobal("MailFrame", shown)
	c.SetGlobal("GetInboxNumItems", c.result(n(0)))
	c.cmd("Mail", "inbox")
	b = c.board("Mail")
	hint("Inbox is empty")
	c.SetGlobal("MailFrame", lua.LNil)
	c.event("MAIL_CLOSED")
	hint("Open your mailbox")
}

func TestMarketNameCacheAndWindowReuse(t *testing.T) {
	c, _ := moduleClient(t)
	c.SetGlobal("GetCoinTextureString", c.result(lua.LString("1s")))
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("AuctionHouseFrame", c.fields(s("IsShown"), c.result(lua.LTrue)))
	key := c.fields(s("itemKey"), c.fields(s("itemID"), n(10)), s("minPrice"), n(100), s("totalQuantity"), n(22))
	api := c.fields(s("GetBrowseResults"), c.result(c.list(key)), s("GetItemKeyInfo"), c.result(lua.LNil))
	c.SetGlobal("C_AuctionHouse", api)
	calls := 0
	var timer lua.LValue
	c.SetField(c.GetGlobal("C_Timer"), "After", c.fn(func(l *lua.LState) int { calls++; timer = l.Get(2); return 0 }))
	c.cmd("Market", "browse")
	c.checkText("Market", 1, "left", "#10")
	c.checkText("Market", 1, "quantity", "22")
	c.SetField(api, "GetItemKeyInfo", c.result(c.fields(s("itemName"), s("Cloth"))))
	c.call(timer)
	c.checkText("Market", 1, "left", "Cloth")
	c.checkText("Market", 1, "quantity", "22")
	if calls != 1 {
		t.Fatal("did not stop when ready")
	}
	c.SetField(api, "GetItemKeyInfo", c.result(lua.LNil))
	c.event("AUCTION_HOUSE_BROWSE_RESULTS_UPDATED")
	for i := 0; i < 5; i++ {
		c.call(timer)
	}
	if calls != 5 {
		t.Fatal("unbounded timer", calls)
	}
	c.event("AUCTION_HOUSE_BROWSE_RESULTS_UPDATED")
	old := timer
	c.cmd("Market", "hide")
	c.cmd("Market", "browse")
	c.call(old)
	if calls != 7 {
		t.Fatal("timer leaked to new owner", calls)
	}
}

func TestMailFrameChangesAfterEvent(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	var after lua.LValue
	c.SetField(c.GetGlobal("C_Timer"), "After", c.fn(func(l *lua.LState) int {
		if l.CheckNumber(1) != 0 {
			t.Fatal("expected next frame")
		}
		after = l.Get(2)
		return 0
	}))
	c.cmd("Mail", "inbox")
	b := c.board("Mail")
	visible := c.fields(s("IsShown"), c.result(lua.LTrue))
	c.SetGlobal("GetInboxNumItems", c.result(lua.LNumber(0)))
	c.event("MAIL_SHOW")
	c.SetGlobal("MailFrame", visible)
	c.call(after)
	if c.GetField(b.RawGetString("empty"), "text") != s("Inbox is empty.") {
		t.Fatal("stale closed hint")
	}
	for _, key := range []string{"reload", "edit", "extras", "pager", "compact", "title"} {
		if c.GetField(b.RawGetString(key), "shown") == lua.LTrue {
			t.Fatal("empty mailbox still shows", key)
		}
	}
	c.event("MAIL_CLOSED")
	c.call(after)
	c.SetField(visible, "IsVisible", c.result(lua.LFalse))
	c.call(b.RawGetString("OnUpdate"), b)
	c.SetGlobal("MailFrame", lua.LNil)
	if c.GetField(b.RawGetString("empty"), "text") != s("Open your mailbox.") {
		t.Fatal("stale empty hint")
	}
	c.event("MAIL_SHOW")
	c.cmd("Mail", "hide")
	c.cmd("Gear", "")
	c.call(after)
	if b.RawGetString("owner") != lua.LNil {
		t.Fatal("reopened manual panel")
	}
}

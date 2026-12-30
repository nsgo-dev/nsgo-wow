package tests

import (
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func (c *client) op(name string, index int) {
	p := c.board(name).RawGetString("opPanel").(*lua.LTable)
	if p.RawGetString("shown") != lua.LTrue {
		c.t.Fatal("operation hidden", name)
	}
	btn := p.RawGetInt(index)
	if c.GetField(btn, "shown") != lua.LTrue {
		c.t.Fatal("missing control", name, index)
	}
	c.click(btn)
}
func TestBatchMail(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("GetCoinTextureString", c.result(s("Coin")))
	now := 100
	c.SetGlobal("GetTime", c.fn(func(l *lua.LState) int { l.Push(n(now)); return 1 }))
	c.SetGlobal("MailFrame", c.fields(s("IsShown"), c.result(lua.LTrue)))
	c.SetGlobal("GetInboxNumItems", c.result(n(5)))
	c.SetGlobal("GetInboxItemLink", c.result(s("item:1")))
	c.SetGlobal("GetInboxItem", c.result(s("Ore"), n(1), n(2), n(1)))
	names := []string{"", "Ore", "Plain", "COD", "Sword", "Refund"}
	c.SetGlobal("GetInboxHeaderInfo", c.fn(func(l *lua.LState) int {
		i := l.CheckInt(1)
		gold, cod := 0, 0
		var items lua.LValue = lua.LNil
		if i == 5 {
			gold = 1550
		}
		if i == 1 || i == 3 || i == 4 {
			items = n(1)
		}
		if i == 3 {
			cod = 99000
		}
		for _, v := range []lua.LValue{lua.LNil, lua.LNil, s("Ally"), s(names[i]), n(gold), n(cod), n(3), items, lua.LTrue} {
			l.Push(v)
		}
		return 9
	}))
	calls := []int{}
	c.SetGlobal("AutoLootMailItem", c.fn(func(l *lua.LState) int { calls = append(calls, l.CheckInt(1)); return 0 }))
	c.cmd("Mail", "inbox")
	b := c.board("Mail")
	tick := func() { now++; c.call(b.RawGetString("OnUpdate"), b) }
	act := func(n int) { c.op("Mail", n) }
	act(2)
	c.checkText("Mail", 1, "left", "Ore")
	c.checkText("Mail", 1, "sender", "|cff94dfac[+] |rAlly")
	act(1)
	if len(calls) != 0 {
		t.Fatal("no confirm")
	}
	act(1)
	if len(calls) != 1 || calls[0] != 5 {
		t.Fatal("wrong first", calls)
	}
	tick()
	if len(calls) != 1 {
		t.Fatal("missing server confirmation")
	}
	c.event("MAIL_SUCCESS")
	tick()
	if len(calls) != 2 || calls[1] != 4 {
		t.Fatal("wrong second", calls)
	}
	c.event("MAIL_SUCCESS")
	tick()
	if len(calls) != 3 || calls[2] != 1 {
		t.Fatal("didn't skip COD and plain", calls)
	}
	c.event("MAIL_SUCCESS")
	tick()
	if b.RawGetString("mailRun") != lua.LNil {
		t.Fatal("queue not stopped")
	}
	c.click(c.row("Mail", 1))
	act(1)
	names[1] = "Different"
	act(1)
	if len(calls) != 3 {
		t.Fatal("stale selection", calls)
	}
	act(2)
	act(1)
	act(1)
	c.event("MAIL_FAILED")
	tick()
	if len(calls) != 4 || b.RawGetString("mailRun") != lua.LNil {
		t.Fatal("continued after failure")
	}
	act(2)
	act(1)
	act(1)
	act(3)
	c.event("MAIL_SUCCESS")
	tick()
	if len(calls) != 5 {
		t.Fatal("ignored stop")
	}
	c.editText(b.RawGetString("edit"), "Sword")
	act(2)
	act(1)
	act(1)
	if len(calls) != 6 || calls[5] != 4 {
		t.Fatal("wrong filtered result", calls)
	}
	c.event("MAIL_SUCCESS")
	tick()
	if len(calls) != 6 {
		t.Fatal("filter leak")
	}
	c.SetGlobal("GetInboxNumItems", c.result(n(0)))
	c.event("MAIL_INBOX_UPDATE")
	if b.RawGetString("mailMessage") == lua.LNil || b.RawGetString("emptyHint") != b.RawGetString("mailMessage") {
		t.Fatal("completion receipt disappeared")
	}
	c.cmd("Mail", "hide")
	if b.RawGetString("mailSelected") != lua.LNil || b.RawGetString("ops") != lua.LNil {
		t.Fatal("mail state leak")
	}
}

func TestMailRemainingTime(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("MailFrame", c.fields(s("IsShown"), c.result(lua.LTrue)))
	c.SetGlobal("GetInboxNumItems", c.result(n(4)))
	c.SetGlobal("GetInboxHeaderInfo", c.fn(func(l *lua.LState) int {
		days := []float64{29.99999, 0.125, 0.01, 0.0002}
		for _, v := range []lua.LValue{lua.LNil, lua.LNil, s("AH"), s("Bid"), n(0), n(0), n(days[l.CheckInt(1)-1]), lua.LNil, lua.LTrue} {
			l.Push(v)
		}
		return 9
	}))
	c.cmd("Mail", "inbox")
	for i, expect := range []string{"29d 23h", "3h 0m", "14m", "< 1m"} {
		c.checkText("Mail", i+1, "right", expect)
	}
}
func TestAccountInventory(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("GetRealmName", c.result(s("A")))
	api := c.GetGlobal("C_Container")
	c.SetField(api, "GetContainerNumSlots", c.result(n(2)))
	item := c.fields(s("itemName"), s("Ore"), s("itemID"), n(1), s("stackCount"), n(3))
	c.SetField(api, "GetContainerItemInfo", c.result(item))
	c.cmd("Inventory", "")
	c.op("Inventory", 2)
	c.checkCount("Inventory", 1)
	c.checkText("Inventory", 1, "left", "Ore ×36")
	c.SetGlobal("UnitName", c.result(s("Alt")))
	c.extra("Inventory", 2)
	c.checkCount("Inventory", 2)
	item.RawSetString("isLocked", lua.LTrue)
	c.extra("Inventory", 2)
	c.checkCount("Inventory", 2)
	c.cmd("Inventory", "stock Alt")
	c.checkCount("Inventory", 1)
	c.cmd("Inventory", "stock")
	c.extra("Inventory", 3)
	c.checkCount("Inventory", 2)
	c.extra("Inventory", 3)
	c.checkCount("Inventory", 0)
	c.cmd("Inventory", "hide")
}
func TestSlotTransfer(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	bar := c.NewTable()
	c.SetGlobal("C_ActionBar", bar)
	c.SetGlobal("C_Spell", c.fields(s("GetSpellName"), c.result(lua.LNil)))
	slots := map[int]int{1: 123, 2: 321}
	c.SetField(bar, "HasAction", c.fn(func(l *lua.LState) int { l.Push(lua.LBool(slots[l.CheckInt(1)] > 0)); return 1 }))
	c.SetGlobal("GetActionInfo", c.fn(func(l *lua.LState) int {
		i := l.CheckInt(1)
		if i == 2 {
			l.Push(s("macro"))
		} else {
			l.Push(s("spell"))
		}
		l.Push(n(slots[i]))
		return 2
	}))
	cursor := 0
	c.SetGlobal("GetCursorInfo", c.fn(func(l *lua.LState) int {
		if cursor == 0 {
			return 0
		}
		l.Push(s("spell"))
		l.Push(n(1))
		l.Push(lua.LNil)
		l.Push(n(cursor))
		return 4
	}))
	c.SetGlobal("ClearCursor", c.fn(func(l *lua.LState) int { cursor = 0; return 0 }))
	c.SetGlobal("PickupSpell", c.fn(func(l *lua.LState) int { cursor = l.CheckInt(1); return 0 }))
	c.SetGlobal("PlaceAction", c.fn(func(l *lua.LState) int { slots[l.CheckInt(1)] = cursor; return 0 }))
	c.cmd("Slots", "save")
	b := c.board("Slots")
	act := func(i int) { c.extra("Slots", i) }
	act(2)
	entry := c.GetField(b.RawGetString("opPanel"), "entry")
	if c.GetField(entry, "text") != s("NSB1;1:spell:123") {
		t.Fatal("wrong code", c.GetField(entry, "text"))
	}
	act(3)
	parse := func(code string) { c.SetField(entry, "text", s(code)); c.op("Slots", 1) }
	for _, bad := range []string{"NSB1;1:spell:12;01:spell:11", "NSB1;1:macro:1", "NSB1;121:item:12", "NSB1;1:spell:1;garbage", "NSB1;0:spell:1"} {
		parse(bad)
		if b.RawGetString("draft") != lua.LNil {
			t.Fatal("accepted", bad)
		}
	}
	parse("NSB1;1:spell:555;2:spell:666;3:spell:777")
	c.checkCount("Slots", 3)
	act(1)
	if slots[3] != 0 {
		t.Fatal("unconfirmed write")
	}
	act(1)
	if slots[1] != 123 || slots[2] != 321 || slots[3] != 777 {
		t.Fatal("fill", slots, b.RawGetString("draftMsg"))
	}
	act(2)
	slots[1] = 456
	act(2)
	if slots[1] != 456 {
		t.Fatal("missed layout change")
	}
	act(2)
	act(2)
	if slots[1] != 555 || slots[2] != 321 {
		t.Fatal("overwrite", slots)
	}
	act(3)
	c.click(c.row("Slots", 2))
	act(2)
	act(2)
	if slots[1] != 456 || slots[2] != 321 {
		t.Fatal("previous layout", slots)
	}
	act(3)
	c.SetGlobal("PickupAction", c.fn(func(l *lua.LState) int { i := l.CheckInt(1); cursor = slots[i]; slots[i] = 0; return 0 }))
	act(3)
	parse("NSB1;5:spell:555;6:spell:556")
	act(1)
	act(1)
	if slots[5] != 555 || slots[6] != 556 {
		t.Fatal("did not fill", slots)
	}
	act(3)
	slots[6] = 999
	c.click(c.row("Slots", 2))
	c.checkCount("Slots", 1)
	act(2)
	if slots[5] != 555 {
		t.Fatal("early undo")
	}
	act(2)
	if slots[5] != 0 || slots[6] != 999 || slots[1] != 456 || cursor != 0 {
		t.Fatal("unsafe undo", slots)
	}
	c.cmd("Slots", "hide")
	if b.RawGetString("draft") != lua.LNil || c.GetField(entry, "text") != s("") {
		t.Fatal("draft leaked")
	}
}
func TestMarketWorkflow(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	calls := 0
	search := 0
	f := c.fields(s("IsShown"), c.result(lua.LTrue), s("SelectBrowseResult"), c.fn(func(l *lua.LState) int { calls++; return 0 }), s("SetSearchText"), c.result(lua.LTrue), s("SearchBar"), c.fields(s("StartSearch"), c.fn(func(l *lua.LState) int { search++; return 0 })))
	c.SetGlobal("AuctionHouseFrame", f)
	c.SetGlobal("GetCoinTextureString", c.fn(func(l *lua.LState) int { l.Push(l.Get(1)); return 1 }))
	q := c.fields(s("itemKey"), c.fields(s("itemID"), n(1)), s("minPrice"), n(50), s("totalQuantity"), n(2))
	c.SetGlobal("C_AuctionHouse", c.fields(s("GetBrowseResults"), c.result(c.list(q)), s("GetItemKeyInfo"), c.result(c.fields(s("itemName"), s("Ore")))))
	c.cmd("Market", "browse")
	click := func() { c.click(c.row("Market", 1)) }
	act := func(i int) { c.op("Market", i) }
	click()
	act(1)
	click()
	c.checkText("Market", 1, "left", "Ore ×2")
	c.checkText("Market", 1, "right", "100")
	click()
	c.checkText("Market", 1, "right", "Low stock")
	c.extra("Market", 2)
	click()
	q.RawSetString("minPrice", n(40))
	c.event("AUCTION_HOUSE_BROWSE_RESULTS_UPDATED")
	c.extra("Market", 3)
	click()
	c.checkCount("Market", 2)
	c.extra("Market", 2)
	c.checkCount("Market", 1)
	act(3)
	q.RawSetString("minPrice", n(60))
	click()
	if calls != 0 {
		t.Fatal("stale price accepted")
	}
	click()
	if calls != 1 {
		t.Fatal("current price ignored")
	}
	act(3)
	if search != 0 {
		t.Fatal("unexpected empty search")
	}
	c.editText(c.board("Market").RawGetString("edit"), "Ore")
	act(3)
	if search != 1 {
		t.Fatal("missing native search")
	}
}

func TestMailBookAndLauncher(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	send := false
	f := c.fields(s("IsShown"), c.result(lua.LTrue), s("GetObjectType"), c.result(s("Frame")))
	c.SetGlobal("MailFrame", f)
	c.SetGlobal("SendMailFrame", c.fields(s("IsShown"), c.fn(func(l *lua.LState) int { l.Push(lua.LBool(send)); return 1 })))
	name := "Ally-Realm"
	field := c.fields(s("GetText"), c.fn(func(l *lua.LState) int { l.Push(s(name)); return 1 }), s("SetText"), c.fn(func(l *lua.LState) int { name = l.CheckString(2); return 0 }))
	c.SetGlobal("SendMailNameEditBox", field)
	c.SetGlobal("GetInboxNumItems", c.result(n(0)))
	c.event("MAIL_SHOW")
	reg := c.GetField(c.GetGlobal("NSGoWoW"), "registry")
	btn := c.GetField(c.GetField(reg, "NSGoMail"), "shortcut")
	c.click(btn)
	b := c.board("Mail")
	tick := func() { c.call(b.RawGetString("OnUpdate"), b) }
	c.checkCount("Mail", 0)
	send = true
	tick()
	c.op("Mail", 1)
	c.op("Mail", 1)
	c.checkCount("Mail", 1)
	click := func() { c.click(c.row("Mail", 1)) }
	name = "Don't change"
	click()
	if name != "Don't change" {
		t.Fatal("recipient overwritten")
	}
	name = ""
	click()
	if name != "Ally-Realm" {
		t.Fatal("wrong recipient", name)
	}
	c.extra("Mail", 3)
	click()
	c.checkCount("Mail", 1)
	click()
	c.checkCount("Mail", 0)
	send = false
	tick()
	if b.RawGetString("mailHasData") == lua.LTrue {
		t.Fatal("send tab not released")
	}
	c.event("MAIL_CLOSED")
	if b.RawGetString("owner") != lua.LNil {
		t.Fatal("native close did not release panel")
	}
}
func TestOfferWithoutPosting(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	api := c.GetGlobal("C_Container")
	c.SetField(api, "GetContainerNumSlots", c.result(n(1)))
	item := c.fields(s("itemID"), n(4), s("itemName"), s("Ore"), s("stackCount"), n(3), s("hyperlink"), s("Ore"))
	c.SetField(api, "GetContainerItemInfo", c.result(item))
	loc := c.fields(s("IsValid"), c.result(lua.LTrue))
	c.SetGlobal("IsAltKeyDown", c.result(lua.LTrue))
	c.SetGlobal("ItemLocation", c.fields(s("CreateFromBagAndSlot"), c.result(loc)))
	c.SetGlobal("C_AuctionHouse", c.fields(s("IsSellItemValid"), c.result(lua.LTrue)))
	calls := 0
	c.SetGlobal("AuctionHouseFrame", c.fields(s("IsShown"), c.result(lua.LTrue), s("SetPostItem"), c.fn(func(l *lua.LState) int {
		if l.Get(2) != loc {
			t.Fatal("wrong slot")
		}
		calls++
		return 0
	})))
	c.cmd("Inventory", "")
	tile := c.board("Inventory").RawGetString("bagTiles").(*lua.LTable).RawGetInt(1)
	c.click(tile)
	item.RawSetString("isLocked", lua.LTrue)
	c.click(tile)
	item.RawSetString("isLocked", lua.LFalse)
	item.RawSetString("itemID", n(8))
	c.click(tile)
	if calls != 1 {
		t.Fatal("sale prep calls", calls)
	}
}

func TestCrossCharacterSnapshots(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("GetRealmName", c.result(s("A")))
	c.SetGlobal("GetCoinTextureString", c.fn(func(l *lua.LState) int { l.Push(l.Get(1)); return 1 }))
	c.SetGlobal("GetMoney", c.result(n(200)))
	c.cmd("Ledger", "today")
	c.op("Ledger", 2)
	c.checkCount("Ledger", 2)
	c.op("Ledger", 2)
	c.checkCount("Ledger", 2)
	c.SetGlobal("UnitName", c.result(s("Alt")))
	c.SetGlobal("GetMoney", c.result(n(300)))
	c.op("Ledger", 2)
	c.checkCount("Ledger", 3)
	c.checkText("Ledger", 3, "right", "500")
	c.cmd("Ledger", "hide")
	a := c.fields(s("name"), s("Points"), s("currencyID"), n(42), s("quantity"), n(7))
	c.SetGlobal("C_CurrencyInfo", c.fields(s("GetCurrencyListSize"), c.result(n(1)), s("GetCurrencyListInfo"), c.result(a)))
	c.cmd("Currency", "all")
	c.op("Currency", 2)
	c.checkCount("Currency", 1)
	c.SetGlobal("UnitName", c.result(s("Main")))
	a.RawSetString("quantity", n(0))
	c.op("Currency", 2)
	c.checkCount("Currency", 2)
	c.extra("Currency", 2)
	c.checkCount("Currency", 1)
	c.checkText("Currency", 1, "right", "7")
	c.extra("Currency", 3)
	c.checkCount("Currency", 1)
	c.checkText("Currency", 1, "right", "0")
	c.op("Currency", 3)
	c.op("Currency", 3)
	c.checkCount("Currency", 0)
	c.cmd("Currency", "hide")
	c.cmd("Ledger", "today")
	c.op("Ledger", 1)
	c.checkCount("Ledger", 3)
}
func TestPublicChannelFilter(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	registered := map[string]lua.LValue{}
	c.SetGlobal("ChatFrameUtil", c.fields(s("AddMessageEventFilter"), c.fn(func(l *lua.LState) int { registered[l.CheckString(1)] = l.Get(2); return 0 }), s("RemoveMessageEventFilter"), c.fn(func(l *lua.LState) int { delete(registered, l.CheckString(1)); return 0 })))
	c.cmd("Chat", "windows")
	c.op("Chat", 1)
	entry := c.GetField(c.board("Chat").RawGetString("opPanel"), "entry")
	c.SetField(entry, "text", s("Ads, W.T ，广告"))
	c.op("Chat", 1)
	if len(registered) != 3 || registered["CHAT_MSG_WHISPER"] != nil {
		t.Fatal("wrong channels", registered)
	}
	test := func(msg string, want bool) {
		err := c.CallByParam(lua.P{Fn: registered["CHAT_MSG_CHANNEL"], NRet: 1, Protect: true}, lua.LNil, s("CHAT_MSG_CHANNEL"), s(msg))
		if err != nil || c.Get(-1) != lua.LBool(want) {
			t.Fatal(msg, err, c.Get(-1))
		}
		c.Pop(1)
	}
	test("some ADS", true)
	test("广告", true)
	test("WAT", false)
	test("W.T", true)
	c.SetGlobal("issecretvalue", c.fn(func(l *lua.LState) int { l.Push(lua.LBool(l.Get(1) == s("ADS"))); return 1 }))
	test("ADS", false)
	c.op("Chat", 2)
	if len(registered) != 0 {
		t.Fatal("filter not disabled")
	}
}
func TestGatherRoute(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	m := c.GetGlobal("C_Map")
	p := c.fields(s("x"), n(.31), s("y"), n(.24))
	c.SetField(m, "GetBestMapForUnit", c.result(n(9)))
	c.SetField(m, "GetPlayerMapPosition", c.result(p))
	c.cmd("Pins", "save")
	c.op("Pins", 1)
	cast := func(u string, id int) {
		for _, f := range c.frames {
			if f.RawGetString("UNIT_SPELLCAST_SUCCEEDED") == lua.LTrue {
				c.call(f.RawGetString("OnEvent"), f, s("UNIT_SPELLCAST_SUCCEEDED"), s(u), s("cast"), n(id))
			}
		}
	}
	cast("player", 2366)
	cast("player", 2366)
	cast("target", 2575)
	cast("player", 2575)
	c.cmd("Pins", "zone")
	c.checkCount("Pins", 2)
	c.op("Pins", 2)
	c.checkCount("Pins", 1)
	c.op("Pins", 1)
	p.RawSetString("x", n(.22))
	cast("player", 2366)
	c.cmd("Pins", "zone")
	c.checkCount("Pins", 2)
}

func TestPullReminders(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	fight := func(event string, difficulty int) {
		for _, f := range c.frames {
			if f.RawGetString(event) == lua.LTrue {
				c.call(f.RawGetString("OnEvent"), f, s(event), n(20), s("Lord"), n(difficulty), n(5), n(1))
			}
		}
	}
	fight("ENCOUNTER_START", 7)
	fight("ENCOUNTER_END", 7)
	c.cmd("Encounter", "attempts")
	c.click(c.row("Encounter", 1))
	b := c.board("Encounter")
	field := c.GetField(b.RawGetString("opPanel"), "entry")
	c.SetField(field, "text", s("15 one;8 two"))
	c.op("Encounter", 1)
	if b.RawGetString("noteError") != lua.LTrue {
		t.Fatal("invalid plan accepted")
	}
	c.SetField(field, "text", s("5 one;8 two"))
	c.op("Encounter", 1)
	c.cmd("Encounter", "hide")
	var timers []lua.LValue
	c.SetField(c.GetGlobal("C_Timer"), "After", c.fn(func(l *lua.LState) int { timers = append(timers, l.Get(2)); return 0 }))
	messages := 0
	c.SetGlobal("UIErrorsFrame", c.fields(s("AddMessage"), c.fn(func(l *lua.LState) int { messages++; return 0 })))
	fight("ENCOUNTER_START", 4)
	fight("ENCOUNTER_END", 4)
	if len(timers) != 0 {
		t.Fatal("different difficulty")
	}
	fight("ENCOUNTER_START", 7)
	if len(timers) != 2 {
		t.Fatal("missing reminders", len(timers))
	}
	c.call(timers[0])
	fight("ENCOUNTER_END", 7)
	c.call(timers[1])
	if messages != 1 {
		t.Fatal("stale reminder", messages)
	}
}
func TestNameplateTargetStyle(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	on := true
	text := ""
	label := c.NewTable()
	for _, k := range []string{"SetPoint", "ClearAllPoints", "SetTextColor", "Show", "Hide", "GetFont"} {
		c.SetField(label, k, c.result())
	}
	c.SetField(label, "SetFormattedText", c.fn(func(l *lua.LState) int { text = l.Get(2).String(); return 0 }))
	plate := c.fields(s("IsForbidden"), c.result(lua.LFalse), s("CreateFontString"), c.result(label))
	c.SetGlobal("C_NamePlate", c.fields(s("GetNamePlateForUnit"), c.result(plate), s("GetNamePlates"), c.result(c.list(plate))))
	c.SetGlobal("CurveConstants", c.fields(s("ScaleTo100"), n(1)))
	c.SetGlobal("UnitHealthPercent", c.result(n(51)))
	c.SetGlobal("UnitExists", c.fn(func(l *lua.LState) int { l.Push(lua.LBool(l.Get(1) == s("nameplate1"))); return 1 }))
	c.SetGlobal("UnitIsUnit", c.fn(func(l *lua.LState) int { l.Push(lua.LBool(on)); return 1 }))
	c.cmd("Plates", "on")
	c.cmd("Plates", "style")
	c.click(c.row("Plates", 4))
	if text != ">  %.0f%%  <" {
		t.Fatal(text)
	}
	on = false
	c.event("PLAYER_TARGET_CHANGED")
	if text != "%.0f%%" {
		t.Fatal("old target still highlighted")
	}
}

func TestMarketTierPricing(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	f := c.fields(s("IsShown"), c.result(lua.LTrue), s("SelectBrowseResult"), c.result())
	c.SetGlobal("AuctionHouseFrame", f)
	c.SetGlobal("GetCoinTextureString", c.fn(func(l *lua.LState) int { l.Push(l.Get(1)); return 1 }))
	q := c.fields(s("itemKey"), c.fields(s("itemID"), n(1)), s("minPrice"), n(50), s("totalQuantity"), n(6))
	tier := func(price, qty int) *lua.LTable {
		return c.fields(s("itemID"), n(1), s("quantity"), n(qty), s("unitPrice"), n(price))
	}
	tiers := c.list(tier(80, 4), tier(50, 2))
	c.SetGlobal("C_AuctionHouse", c.fields(s("GetBrowseResults"), c.result(c.list(q)), s("GetItemKeyInfo"), c.result(c.fields(s("itemName"), s("Ore"), s("isCommodity"), lua.LTrue)), s("GetNumCommoditySearchResults"), c.result(n(2)), s("GetCommoditySearchResultInfo"), c.fn(func(l *lua.LState) int { l.Push(tiers.RawGetInt(l.CheckInt(2))); return 1 })))
	c.cmd("Market", "browse")
	click := func() { c.click(c.row("Market", 1)) }
	click()
	c.op("Market", 2)
	click()
	c.op("Market", 1)
	click()
	click()
	c.checkText("Market", 1, "right", "◆ 180")
	c.SetField(tiers.RawGetInt(2), "numOwnerItems", n(1))
	c.event("COMMODITY_SEARCH_RESULTS_UPDATED")
	c.checkText("Market", 1, "right", "◆ 210")
	c.SetField(tiers.RawGetInt(1), "quantity", n(1))
	c.event("COMMODITY_SEARCH_RESULTS_UPDATED")
	c.checkText("Market", 1, "right", "Low stock")
}
func TestPetModelLifecycle(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	calls := 0
	c.SetGlobal("C_PetJournal", c.fields(s("GetOwnedPetIDs"), c.result(c.list(s("test-id"))), s("GetPetInfoTableByPetID"), c.result(c.fields(s("name"), s("Cat"), s("speciesID"), n(8), s("petLevel"), n(2), s("displayID"), n(111))), s("SummonPetByGUID"), c.fn(func(l *lua.LState) int {
		if l.CheckString(1) != "test-id" {
			t.Fatal("wrong pet")
		}
		calls++
		return 0
	}), s("PetIsSummonable"), c.result(lua.LTrue)))
	c.cmd("Pets", "all")
	c.click(c.row("Pets", 1))
	p := c.board("Pets").RawGetString("gallery")
	if c.GetField(p, "shown") != lua.LTrue || calls != 0 {
		t.Fatal("preview")
	}
	btn := c.GetField(p, "action")
	c.combat = true
	c.click(btn)
	if calls != 0 {
		t.Fatal("combat")
	}
	c.combat = false
	c.click(btn)
	if calls != 1 {
		t.Fatal("manual")
	}
	c.cmd("Pets", "hide")
	c.click(btn)
	if calls != 1 || c.GetField(p, "key") != lua.LNil {
		t.Fatal("recycled gallery")
	}
}
func TestFinderAndOrders(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("C_LFGList", c.fields(s("GetSearchResults"), c.result(n(2), c.list(n(1), n(2))), s("GetSearchResultInfo"), c.fn(func(l *lua.LState) int {
		l.Push(c.fields(s("searchResultID"), l.Get(1), s("numMembers"), n(1), s("name"), s("Run "+l.Get(1).String())))
		return 1
	}), s("GetSearchResultPlayerInfo"), c.fn(func(l *lua.LState) int {
		role := s("HEALER")
		if l.CheckInt(1) == 1 {
			role = s("TANK")
		}
		l.Push(c.fields(s("assignedRole"), role))
		return 1
	})))
	c.cmd("Finder", "all")
	c.op("Finder", 1)
	c.checkCount("Finder", 1)
	c.checkText("Finder", 1, "left", "Run 2")
	c.op("Finder", 2)
	c.checkText("Finder", 1, "left", "Run 1")
	c.op("Finder", 3)
	c.checkCount("Finder", 2)
	c.SetGlobal("GetCoinTextureString", c.fn(func(l *lua.LState) int { l.Push(l.Get(1)); return 1 }))
	row := c.fields(s("outputItemHyperlink"), s("Item"), s("isRecraft"), lua.LTrue, s("tipAmount"), n(150000), s("consortiumCut"), n(10000))
	c.SetGlobal("C_CraftingOrders", c.fields(s("GetCrafterOrders"), c.result(c.list(row))))
	c.cmd("Orders", "tips")
	c.op("Orders", 2)
	c.op("Orders", 3)
	c.checkText("Orders", 1, "right", "140000")
	c.op("Orders", 1)
	c.checkCount("Orders", 3)
	c.op("Orders", 1)
	c.checkCount("Orders", 0)
	c.cmd("Orders", "hide")
	c.SetGlobal("Enum", c.fields(s("GarrisonFollowerType"), c.fields(s("FollowerType_6_0_Boat"), n(1))))
	mission := c.fields(s("name"), s("Boat"), s("rewards"), c.list(c.fields(s("itemID"), n(1))))
	c.SetGlobal("C_Garrison", c.fields(s("GetInProgressMissions"), c.result(), s("GetAvailableMissions"), c.result(), s("GetCompleteMissions"), c.result(c.list(mission))))
	c.cmd("Missions", "summary")
	c.click(c.row("Missions", 2))
	c.checkCount("Missions", 1)
	c.op("Missions", 3)
	c.checkCount("Missions", 0)
	c.op("Missions", 2)
	c.checkCount("Missions", 1)
}

func TestCancelUsesNativeReviewAndFreshID(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("AuctionHouseFrame", c.fields(s("IsShown"), c.result(lua.LTrue)))
	c.SetGlobal("GetServerTime", c.result(n(100)))
	c.SetGlobal("GetCoinTextureString", c.result(s("1s")))
	lot := c.fields(s("itemLink"), s("Ore"), s("quantity"), n(2), s("auctionID"), n(147), s("buyoutAmount"), n(50))
	popups := 0
	c.SetGlobal("C_AuctionHouse", c.fields(s("GetNumOwnedAuctions"), c.result(n(1)), s("GetOwnedAuctionInfo"), c.result(lot), s("CanCancelAuction"), c.result(lua.LTrue), s("CancelAuction"), c.fn(func(*lua.LState) int { t.Fatal("direct cancellation"); return 0 })))
	c.SetGlobal("StaticPopup_Show", c.fn(func(l *lua.LState) int {
		if l.Get(1) != s("CANCEL_AUCTION") || l.CheckTable(4).RawGetString("auctionID") != n(147) {
			t.Fatal("wrong dialog")
		}
		popups++
		return 0
	}))
	c.cmd("Market", "owned")
	click := func() { c.click(c.row("Market", 1)) }
	click()
	if popups != 0 {
		t.Fatal("not armed")
	}
	c.op("Market", 1)
	lot.RawSetString("quantity", n(1))
	click()
	if popups != 0 {
		t.Fatal("accepted stale order")
	}
	click()
	if popups != 1 {
		t.Fatal("missing dialog")
	}
	click()
	if popups != 1 {
		t.Fatal("cancel mode retained")
	}
}
func TestGuildCapturePermissions(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("GetRealmName", c.result(s("Local")))
	c.SetGlobal("GuildBankFrame", c.fields(s("IsShown"), c.result(lua.LTrue)))
	c.SetGlobal("GetCurrentGuildBankTab", c.result(n(3)))
	c.SetGlobal("GetGuildInfo", c.result(s("Friends")))
	c.SetGlobal("GetGuildBankTabInfo", c.result(s("Stock"), n(1), lua.LFalse))
	reads := 0
	c.SetGlobal("GetGuildBankItemInfo", c.fn(func(l *lua.LState) int {
		reads++
		if l.CheckInt(2) != 1 {
			return 0
		}
		l.Push(n(9))
		l.Push(n(8))
		l.Push(lua.LFalse)
		return 3
	}))
	c.SetGlobal("GetGuildBankItemLink", c.result(s("|Hitem:80|h[Herb]|h")))
	c.cmd("Inventory", "")
	c.op("Inventory", 3)
	if reads != 0 {
		t.Fatal("ignored guild permission")
	}
	c.SetGlobal("GetGuildBankTabInfo", c.result(s("Stock"), n(1), lua.LTrue))
	c.op("Inventory", 3)
	if reads != 98 {
		t.Fatal("wrong number of guild slots", reads)
	}
	c.checkCount("Inventory", 1)
	c.cmd("Inventory", "stock Friends")
	c.checkCount("Inventory", 1)
	c.extra("Inventory", 1)
	c.SetGlobal("GetGuildBankItemInfo", c.result(lua.LNil))
	c.op("Inventory", 3)
	c.cmd("Inventory", "stock Friends")
	c.checkCount("Inventory", 1)
}

func TestRandomDungeonRewards(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("GetNumRandomDungeons", c.result(n(3)))
	c.SetGlobal("GetLFGRandomDungeonInfo", c.fn(func(l *lua.LState) int {
		i := l.CheckInt(1)
		l.Push(n(i))
		l.Push(s([]string{"Dragon", "Time", "Hidden"}[i-1]))
		return 2
	}))
	c.SetGlobal("IsLFGDungeonJoinable", c.fn(func(l *lua.LState) int {
		i := l.CheckInt(1)
		l.Push(lua.LBool(i == 1))
		l.Push(lua.LBool(i < 3))
		l.Push(lua.LBool(i == 3))
		return 3
	}))
	c.SetGlobal("GetCoinTextureString", c.result(s("39g")))
	c.SetGlobal("GetLFGDungeonRewards", c.fn(func(l *lua.LState) int {
		for _, v := range []lua.LValue{lua.LFalse, n(390000), n(0), n(23900), n(0), n(1)} {
			l.Push(v)
		}
		return 6
	}))
	c.SetGlobal("GetLFGDungeonRewardInfo", c.fn(func(l *lua.LState) int { l.Push(s("Cache")); l.Push(n(123)); l.Push(n(1)); return 3 }))
	c.cmd("Finder", "random")
	c.checkCount("Finder", 1)
	c.click(c.row("Finder", 1))
	c.checkText("Finder", 3, "right", "23900")
	c.checkText("Finder", 4, "left", "Cache")
	c.click(c.row("Finder", 1))
	c.extra("Finder", 3)
	c.checkCount("Finder", 2)
	c.checkText("Finder", 2, "right", "Party locked")
	c.extra("Finder", 2)
	c.checkCount("Finder", 1)
}

func TestResetCalendarAndGearRecords(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("C_DateAndTime", c.fields(s("GetSecondsUntilDailyReset"), c.result(n(3660)), s("GetSecondsUntilWeeklyReset"), c.result(n(172800))))
	c.SetGlobal("GetNumSavedWorldBosses", c.result(n(1)))
	c.SetGlobal("GetSavedWorldBossInfo", c.fn(func(l *lua.LState) int { l.Push(s("Boss")); l.Push(n(3)); l.Push(n(180000)); return 3 }))
	c.cmd("Locks", "reset")
	c.checkCount("Locks", 3)
	c.checkText("Locks", 1, "right", "1h 1m")
	c.extra("Locks", 2)
	c.checkCount("Locks", 1)
	c.extra("Locks", 3)
	c.checkText("Locks", 1, "left", "Boss")
	c.SetGlobal("GetInventoryItemLink", c.fn(func(l *lua.LState) int {
		i := l.CheckInt(2)
		if i > 2 {
			return 0
		}
		l.Push(n(i))
		return 1
	}))
	c.SetGlobal("C_Item", c.fields(s("GetDetailedItemLevelInfo"), c.result(n(32))))
	c.SetGlobal("C_ItemUpgrade", c.fields(s("GetHighWatermarkForItem"), c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) == 2 {
			return 0
		}
		l.Push(n(40))
		l.Push(n(50))
		return 2
	})))
	c.cmd("Upgrade", "records")
	c.checkText("Upgrade", 1, "right", "Now 32 · Best 40")
	c.checkText("Upgrade", 2, "right", "32 · No record")
	c.extra("Upgrade", 3)
	c.checkText("Upgrade", 1, "right", "Now 32 · Best 50")
	c.checkCount("Upgrade", 1)
}

func TestMerchantServerRefresh(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("MerchantFrame", c.fields(s("IsShown"), c.result(lua.LTrue)))
	c.SetGlobal("CanMerchantRepair", c.result(lua.LTrue))
	c.SetGlobal("GetRepairAllCost", c.result(n(5329), lua.LTrue))
	c.SetGlobal("GetCoinTextureString", c.result(s("53s 29c")))
	c.cmd("Vendor", "service")
	c.checkText("Vendor", 1, "right", "53s 29c")
	c.SetGlobal("GetRepairAllCost", c.result(n(0), lua.LTrue))
	c.event("UPDATE_INVENTORY_DURABILITY")
	c.checkText("Vendor", 1, "left", "No damaged gear")
	if c.row("Vendor", 1).RawGetString("token") != lua.LNil {
		t.Fatal("repair action still present")
	}
	c.SetGlobal("GetRepairAllCost", c.result(n(420), lua.LTrue))
	c.event("MERCHANT_UPDATE")
	c.checkText("Vendor", 1, "left", "Repair with own gold")
}

func TestOfferChecklistAndEnchant(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	stack := c.fields(s("hyperlink"), s("Potion"), s("stackCount"), n(3))
	bound := c.fields(s("hyperlink"), s("Bound"), s("stackCount"), n(1), s("isBound"), lua.LTrue)
	c.SetGlobal("C_Container", c.fields(s("GetContainerNumFreeSlots"), c.result(n(0), n(0)), s("GetContainerNumSlots"), c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) == 0 {
			l.Push(n(2))
		} else {
			l.Push(n(0))
		}
		return 1
	}), s("GetContainerItemInfo"), c.fn(func(l *lua.LState) int {
		if l.CheckInt(2) == 1 {
			l.Push(stack)
		} else {
			l.Push(bound)
		}
		return 1
	})))
	c.cmd("Trade", "plan")
	c.checkCount("Trade", 1)
	c.click(c.row("Trade", 1))
	c.extra("Trade", 2)
	c.checkText("Trade", 1, "right", "Bag 0:1 ×3")
	stack.RawSetString("stackCount", n(2))
	c.event("BAG_UPDATE_DELAYED")
	c.checkText("Trade", 1, "right", "Recheck stack")
	c.SetGlobal("TradeFrame", c.fields(s("IsShown"), c.result(lua.LTrue)))
	c.SetGlobal("GetCoinTextureString", c.result(s("0")))
	c.SetGlobal("GetPlayerTradeMoney", c.result(n(0)))
	c.SetGlobal("GetTargetTradeMoney", c.result(n(0)))
	c.SetGlobal("GetTradePlayerItemLink", c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) != 1 {
			return 0
		}
		l.Push(s("Potion"))
		return 1
	}))
	c.SetGlobal("GetTradePlayerItemInfo", c.result(s("Potion"), n(1), n(3)))
	c.SetGlobal("GetTradeTargetItemLink", c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) != 7 {
			return 0
		}
		l.Push(s("Ring"))
		return 1
	}))
	c.SetGlobal("GetTradeTargetItemInfo", c.result(s("Ring"), n(1), n(1), n(2), lua.LTrue, s("Old")))
	c.cmd("Trade", "review")
	c.checkText("Trade", 7, "right", "Stacks match")
	b := c.board("Trade")
	c.call(b.RawGetString("OnEvent"), b, s("TRADE_ACCEPT_UPDATE"), n(1), n(0))
	c.checkText("Trade", 1, "left", "Giving · Accepted")
	c.extra("Trade", 1)
	c.SetGlobal("GetTradeTargetItemInfo", c.result(s("Ring"), n(1), n(1), n(2), lua.LTrue, s("New")))
	c.event("TRADE_TARGET_ITEM_CHANGED")
	c.checkText("Trade", 1, "left", "Giving")
	c.extra("Trade", 2)
	c.checkCount("Trade", 3)
	c.checkText("Trade", 2, "left", "Ring · Old")
	c.checkText("Trade", 3, "left", "Ring · New")
	c.extra("Trade", 3)
	c.SetGlobal("GetTradePlayerItemInfo", c.result(s("Potion"), n(1), n(2)))
	c.event("TRADE_PLAYER_ITEM_CHANGED")
	c.checkText("Trade", 7, "right", "Check items")
	c.cmd("Trade", "hide")
	if b.RawGetString("offerList") != lua.LNil {
		t.Fatal("retained checklist")
	}
}
func TestQuestTurninsAndNPCRewards(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	a := c.fields(s("GetNumQuestLogEntries"), c.result(n(2)), s("GetInfo"), c.fn(func(l *lua.LState) int { l.Push(c.fields(s("questID"), l.Get(1), s("title"), s("Hunt"))); return 1 }), s("IsComplete"), c.fn(func(l *lua.LState) int { l.Push(lua.LBool(l.CheckInt(1) == 1)); return 1 }), s("GetNextWaypointText"), c.result(s("Ranger")), s("GetQuestWatchType"), c.result(lua.LNil))
	c.SetGlobal("C_QuestLog", a)
	selected := 0
	c.SetGlobal("WorldMapFrame", c.fields(s("IsShown"), c.result(lua.LTrue)))
	c.SetGlobal("QuestMapFrame_OpenToQuestDetails", c.fn(func(l *lua.LState) int { selected = l.CheckInt(1); return 0 }))
	c.cmd("Dialogue", "return")
	c.checkCount("Dialogue", 1)
	c.checkText("Dialogue", 1, "right", "Ranger")
	c.click(c.row("Dialogue", 1))
	if selected != 1 {
		t.Fatal("wrong quest")
	}
	if c.GetField(c.GetField(c.GetGlobal("NSGoWoW"), "windows"), "NSGoDialogue") != lua.LNil {
		t.Fatal("blocked quest details")
	}
	c.cmd("Dialogue", "return")
	c.extra("Dialogue", 2)
	c.checkCount("Dialogue", 0)
	c.SetGlobal("QuestFrame", c.fields(s("IsShown"), c.result(lua.LTrue)))
	c.SetGlobal("GetTitleText", c.result(s("Reward")))
	c.SetGlobal("GetRewardXP", c.result(n(1200)))
	c.SetGlobal("GetNumQuestChoices", c.result(n(1)))
	c.SetGlobal("GetQuestItemInfo", c.result(s("Sword"), n(2), n(1)))
	c.cmd("Dialogue", "offers")
	c.checkText("Dialogue", 2, "right", "1200")
	c.checkText("Dialogue", 3, "right", "Choice ×1")
}
func TestOrdersExpiryAndDetails(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("GetServerTime", c.result(n(200)))
	c.SetGlobal("GetCoinTextureString", c.fn(func(l *lua.LState) int { l.Push(l.Get(1)); return 1 }))
	order := func(name string, id, expire int) *lua.LTable {
		return c.fields(s("outputItemHyperlink"), s(name), s("orderID"), n(id), s("tipAmount"), n(150), s("consortiumCut"), n(50), s("expirationTime"), n(expire))
	}
	row := order("Shield", 10, 260)
	row.RawSetString("npcOrderRewards", c.list(c.fields(s("count"), n(3), s("itemLink"), s("Cache"))))
	api := c.fields(s("GetCrafterOrders"), c.result(c.list(order("Gone", 9, 199), order("Unknown", 8, 0), row)), s("GetPersonalOrdersInfo"), c.result(c.list(c.fields(s("professionName"), s("Smith"), s("numPersonalOrders"), n(2)))))
	c.SetGlobal("C_CraftingOrders", api)
	c.cmd("Orders", "expires")
	c.checkText("Orders", 1, "left", "Shield")
	c.checkText("Orders", 2, "left", "Unknown")
	c.checkCount("Orders", 4)
	c.click(c.row("Orders", 1))
	c.checkText("Orders", 3, "right", "100")
	c.checkText("Orders", 4, "left", "Cache")
	c.cmd("Orders", "catalog")
	c.checkText("Orders", 1, "right", "2 orders")
	c.SetField(api, "GetClaimedOrder", c.result(row))
	c.extra("Orders", 3)
	c.checkText("Orders", 1, "left", "Shield")
}
func TestDefensiveMeterTargets(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("Enum", c.fields(s("DamageMeterSessionType"), c.fields(s("Current"), n(1)), s("DamageMeterType"), c.fields(s("DamageTaken"), n(7), s("AvoidableDamageTaken"), n(8), s("Dispels"), n(6))))
	src := c.fields(s("name"), s("Hunter"), s("sourceGUID"), s("p"), s("totalAmount"), n(141))
	target := c.fields(s("unitName"), s("Target"), s("amount"), n(141))
	spell := c.fields(s("spellID"), n(2061), s("totalAmount"), n(141), s("combatSpellDetails"), target)
	metric := 0
	c.SetGlobal("C_DamageMeter", c.fields(s("IsDamageMeterAvailable"), c.result(lua.LTrue), s("GetCombatSessionFromType"), c.fn(func(l *lua.LState) int {
		metric = l.CheckInt(2)
		l.Push(c.fields(s("combatSources"), c.list(src)))
		return 1
	}), s("GetCombatSessionSourceFromType"), c.result(c.fields(s("combatSpells"), c.list(spell)))))
	c.cmd("Meter", "defense")
	if metric != 7 {
		t.Fatal(metric)
	}
	c.op("Meter", 2)
	if metric != 8 {
		t.Fatal(metric)
	}
	c.click(c.row("Meter", 1))
	c.click(c.row("Meter", 1))
	c.checkText("Meter", 1, "left", "Target")
	c.extra("Meter", 2)
	c.checkText("Meter", 1, "left", "治疗")
	c.op("Meter", 3)
	if metric != 6 {
		t.Fatal(metric)
	}
	meter := c.GetGlobal("C_DamageMeter")
	c.SetField(meter, "GetAvailableCombatSessions", c.result(c.list()))
	c.extra("Meter", 1)
	if c.board("Meter").RawGetString("emptyHint") != s("No recorded fights this session.") {
		t.Fatal("history view")
	}
	c.SetField(meter, "GetAvailableCombatSessions", c.result(c.list(c.fields(s("sessionID"), n(14), s("name"), s("Latest")), c.fields(s("sessionID"), n(5), s("name"), s("Older")))))
	c.extra("Meter", 3)
	if c.board("Meter").RawGetString("session") != n(14) {
		t.Fatal("wrong session")
	}
	c.cmd("Meter", "hide")
	if c.starts != c.cancels {
		t.Fatal("ticker leak")
	}
}
func TestRecruitmentStatusAndApplicants(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	state := "applied"
	info := c.fields(s("name"), s("Run"))
	api := c.fields(s("GetApplications"), c.result(c.list(n(1))), s("GetApplicationInfo"), c.fn(func(l *lua.LState) int { l.Push(n(1)); l.Push(s(state)); l.Push(lua.LNil); l.Push(n(75)); return 4 }), s("GetSearchResultInfo"), c.result(info), s("GetActiveEntryInfo"), c.result(info), s("GetApplicants"), c.result(c.list(n(123))), s("GetApplicantInfo"), c.result(c.fields(s("applicationStatus"), s("invited"), s("numMembers"), n(2))), s("GetApplicantMemberInfo"), c.result(s("Tom"), s("MAGE"), s("Mage"), n(80), n(201.5), n(0), lua.LFalse, lua.LFalse, lua.LTrue, s("DAMAGER"), lua.LNil, n(1250)))
	c.SetGlobal("C_LFGList", api)
	c.cmd("Finder", "random")
	c.op("Finder", 2)
	c.checkText("Finder", 1, "right", "Applied  01:15")
	c.extra("Finder", 3)
	c.checkCount("Finder", 0)
	state = "invited"
	c.event("LFG_LIST_APPLICATION_STATUS_UPDATED")
	c.checkText("Finder", 1, "right", "Invited  01:15")
	c.op("Finder", 3)
	c.checkCount("Finder", 3)
	c.checkText("Finder", 1, "left", "#1  Party of 2")
	c.checkText("Finder", 2, "left", "D Tom · Mage")
	c.checkText("Finder", 3, "right", "i201 · 1250 pts")
	c.SetField(api, "GetActiveEntryInfo", c.result(lua.LNil))
	c.event("LFG_LIST_ACTIVE_ENTRY_UPDATE")
	c.checkCount("Finder", 0)
	c.cmd("Finder", "hide")
}
func TestPhaseChangesAndPractice(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	var timers []lua.LValue
	c.SetField(c.GetGlobal("C_Timer"), "After", c.fn(func(l *lua.LState) int { timers = append(timers, l.Get(2)); return 0 }))
	msg := ""
	c.SetGlobal("UIErrorsFrame", c.fields(s("AddMessage"), c.fn(func(l *lua.LState) int { msg = l.CheckString(2); return 0 })))
	c.cmd("Encounter", "attempts")
	c.op("Encounter", 1)
	b := c.board("Encounter")
	field := c.GetField(b.RawGetString("opPanel"), "entry")
	c.SetField(field, "text", s("2 run;P3 3 hide"))
	c.op("Encounter", 1)
	if b.RawGetString("noteError") != lua.LTrue {
		t.Fatal("skipped phase")
	}
	c.SetField(field, "text", s("8 move;P2 4 heal"))
	c.op("Encounter", 1)
	if len(timers) != 1 {
		t.Fatal("expected only pull", len(timers))
	}
	var strip *lua.LTable
	for _, f := range c.frames {
		if f.RawGetString("advance") != lua.LNil {
			strip = f
		}
	}
	if strip == nil {
		t.Fatal("no phase strip")
	}
	c.click(strip.RawGetString("advance"))
	if len(timers) != 2 {
		t.Fatal("missing phase 2")
	}
	c.call(timers[0])
	if msg != "" {
		t.Fatal("old phase still scheduled")
	}
	c.call(timers[1])
	if msg != "Rehearse · P2  00:04  heal" {
		t.Fatal(msg)
	}
	if c.GetField(c.GetGlobal("NSGoEncounterDB"), "count") != lua.LNil {
		t.Fatal("practice polluted history")
	}
	c.event("ENCOUNTER_START")
	if strip.RawGetString("shown") == lua.LTrue {
		t.Fatal("stale strip")
	}
}
func TestOrderReagentPlanning(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	bag := c.GetGlobal("C_Container")
	c.SetField(bag, "GetContainerNumSlots", c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) == 0 {
			l.Push(n(2))
		} else {
			l.Push(n(0))
		}
		return 1
	}))
	c.SetField(bag, "GetContainerItemInfo", c.fn(func(l *lua.LState) int {
		l.Push(c.fields(s("itemID"), n(9), s("stackCount"), l.Get(2), s("hyperlink"), s("Herb"), s("isBound"), lua.LBool(l.CheckInt(2) == 1)))
		return 1
	}))
	c.SetGlobal("C_Item", c.fields(s("GetItemInfo"), c.fn(func(l *lua.LState) int {
		for i := 0; i < 16; i++ {
			l.Push(lua.LNil)
		}
		l.Push(lua.LTrue)
		return 17
	}), s("GetItemNameByID"), c.result(s("Herb")), s("GetItemCount"), c.result(n(3))))
	slot := c.fields(s("quantityRequired"), n(2), s("required"), lua.LTrue, s("reagents"), c.list(c.fields(s("itemID"), n(9)), c.fields(s("itemID"), n(10))))
	c.SetGlobal("C_TradeSkillUI", c.fields(s("GetRecipesTracked"), c.result(c.list(n(11))), s("GetRecipeSchematic"), c.result(c.fields(s("name"), s("Potion"), s("reagentSlotSchematics"), c.list(slot)))))
	c.cmd("Orders", "catalog")
	c.op("Orders", 2)
	c.checkCount("Orders", 1)
	c.checkText("Orders", 1, "right", "× 3")
	c.extra("Orders", 3)
	c.checkText("Orders", 1, "right", "× 2")
	c.op("Orders", 3)
	c.checkText("Orders", 2, "right", "6 / 2")
	c.extra("Orders", 2)
	c.checkText("Orders", 2, "right", "6 / 10  |cffffad72-4|r")
	c.cmd("Orders", "hide")
	if c.GetField(c.GetField(c.GetGlobal("NSGoWoW"), "windows"), "NSGoOrders") != lua.LNil {
		t.Fatal("leaked materials")
	}
}
func TestQuestPreviewAfterCustomDialogueClosed(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("GetTitleText", c.result(s("Inn")))
	c.SetGlobal("GetRewardXP", c.result(n(3750)))
	c.SetGlobal("GetQuestID", c.result(n(7)))
	c.SetGlobal("GetNumQuestRewards", c.result(n(1)))
	c.SetGlobal("GetQuestItemInfo", c.result(lua.LNil, n(2), n(1)))
	c.event("QUEST_DETAIL")
	c.SetGlobal("GetQuestItemInfo", c.result(s("Wine"), n(2), n(1)))
	c.event("QUEST_ITEM_UPDATE")
	c.event("QUEST_FINISHED")
	c.SetGlobal("GetTitleText", c.result(s("Later")))
	c.event("QUEST_ITEM_UPDATE")
	c.cmd("Dialogue", "offers")
	c.checkText("Dialogue", 1, "left", "Inn")
	c.checkText("Dialogue", 2, "right", "3750")
	c.checkText("Dialogue", 3, "left", "Wine")
	c.extra("Dialogue", 2)
	c.checkText("Dialogue", 1, "left", "Wine")
	c.cmd("Dialogue", "hide")
	c.event("QUEST_DETAIL")
	c.event("QUEST_FINISHED")
	c.cmd("Dialogue", "offers")
	c.checkText("Dialogue", 1, "left", "Later")
	c.op("Dialogue", 3)
	c.checkText("Dialogue", 1, "left", "Inn")
	c.op("Dialogue", 2)
	c.checkText("Dialogue", 1, "left", "Later")
}
func TestPinCapacityAndUndo(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("C_Map", c.fields(s("GetBestMapForUnit"), c.result(n(2)), s("GetMapInfo"), c.result(c.fields(s("name"), s("City")))))
	c.cmd("Pins", "25 40 Inn")
	c.cmd("Pins", "25 40 Inn")
	c.checkCount("Pins", 1)
	c.cmd("Pins", "10 15 Road")
	c.cmd("Pins", "remove")
	c.click(c.row("Pins", 1))
	c.checkCount("Pins", 1)
	c.op("Pins", 1)
	c.checkCount("Pins", 2)
	c.checkText("Pins", 1, "right", "25.0, 40.0")
	db := c.GetGlobal("NSGoPinsDB").(*lua.LTable)
	first := db.RawGetInt(1)
	for i := 3; i <= 200; i++ {
		db.RawSetInt(i, db.RawGetInt(2))
	}
	c.cmd("Pins", "12 28 New")
	c.checkCount("Pins", 200)
	if db.RawGetInt(1) != first || db.RawGetInt(201) != lua.LNil {
		t.Fatal("replaced existing pin")
	}
	c.cmd("Pins", "hide")
}
func TestVariantSellPrice(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	var hook lua.LValue
	c.SetGlobal("TooltipDataProcessor", c.fields(s("AddTooltipPostCall"), c.fn(func(l *lua.LState) int { hook = l.Get(2); return 0 })))
	c.SetGlobal("Enum", c.fields(s("TooltipDataType"), c.fields(s("Item"), n(0))))
	c.SetGlobal("GetCoinTextureString", c.fn(func(l *lua.LState) int { l.Push(l.Get(1)); return 1 }))
	link := s("item:224742::::::::29::::::")
	calls := 0
	c.SetGlobal("C_Item", c.fields(s("GetItemInfo"), c.fn(func(l *lua.LState) int {
		if l.Get(1) != link {
			t.Fatal("lost variant data", l.Get(1))
		}
		for j := 0; j < 10; j++ {
			l.Push(lua.LNil)
		}
		l.Push(n(1067))
		calls++
		return 11
	}), s("GetDetailedItemLevelInfo"), c.result(n(19)), s("GetItemCount"), c.result(n(1))))
	c.cmd("Tooltip", "on")
	c.cmd("Tooltip", "details")
	c.click(c.row("Tooltip", 4))
	var price string
	frame := c.fields(s("GetItem"), c.result(s("Gun"), link), s("AddDoubleLine"), c.fn(func(l *lua.LState) int {
		if l.Get(2) == s("Vendor price") {
			price = l.Get(3).String()
		}
		return 0
	}))
	c.call(hook, frame, c.fields(s("id"), n(224742)))
	if price != "1067" || calls != 1 {
		t.Fatal("price missing", price, calls)
	}
	c.cmd("Tooltip", "off")
	c.call(hook, frame, c.fields(s("id"), n(224742)))
	if calls != 1 {
		t.Fatal("price after disable")
	}
	bag := c.GetGlobal("C_Container")
	c.SetField(bag, "GetContainerNumSlots", c.fn(func(l *lua.LState) int {
		if l.Get(1) == n(0) {
			l.Push(n(1))
		} else {
			l.Push(n(0))
		}
		return 1
	}))
	c.SetField(bag, "GetContainerItemInfo", c.result(c.fields(s("quality"), n(0), s("itemID"), n(224742), s("hyperlink"), link, s("itemName"), s("Grey"), s("stackCount"), n(1))))
	c.cmd("Vendor", "review")
	c.checkText("Vendor", 1, "right", price)
}

func TestToolbarRecoveryAndOrdering(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	for _, mode := range []string{"heal", "damage"} {
		c.cmd("Bridge", "catalog /nsmeter "+mode)
		c.checkCount("Bridge", 1)
		c.extra("Bridge", 2)
		c.click(c.row("Bridge", 1))
	}
	list := c.GetGlobal("NSGoBridgeDB").(*lua.LTable)
	list.Append(c.fields(s("id"), s("NSGoMissing"), s("mode"), s("lost")))
	list.Append(c.fields(s("id"), s("NSGoMeter"), s("mode"), s("obsolete")))
	c.cmd("Bridge", "pinned")
	c.checkCount("Bridge", 4)
	c.checkText("Bridge", 3, "right", "Unavailable")
	c.checkText("Bridge", 4, "right", "Unavailable")
	c.extra("Bridge", 3)
	c.click(c.row("Bridge", 2))
	dock := c.GetField(c.GetGlobal("NSGoWoW"), "quickDock").(*lua.LTable)
	if c.GetField(dock.RawGetInt(1), "mode") != s("damage") || dock.RawGetInt(3) != lua.LNil {
		t.Fatal("dock order or obsolete action")
	}
	c.extra("Bridge", 2)
	c.click(c.row("Bridge", 3))
	c.click(c.row("Bridge", 3))
	c.checkCount("Bridge", 2)
	if list.Len() != 2 || c.GetField(list.RawGetInt(1), "mode") != s("damage") {
		t.Fatal("saved order")
	}
}

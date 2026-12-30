package tests

import (
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func (c *client) checkCount(name string, count int) {
	c.t.Helper()
	if n := c.board(name).RawGetString("n"); n != lua.LNumber(count) {
		c.t.Fatalf("%s got %v rows, want %d", name, n, count)
	}
}

func TestDeferredMenuLocales(t *testing.T) {
	s := builder(t)
	files, err := s.Files([]string{"NSGoWorld"})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ locale, mode, filter string }{{"zhCN", "追踪列表", "切换追踪"}, {"zhTW", "追蹤清單", "切換追蹤"}, {"enUS", "Watched", "Track / untrack"}} {
		t.Run(tc.locale, func(t *testing.T) {
			c := &client{LState: lua.NewState(), files: files, t: t}
			defer c.Close()
			c.mock()
			c.SetGlobal("GetLocale", c.result(lua.LString(tc.locale)))
			c.load("NSGoRuntime")
			c.load("NSGoWorld")
			meta := c.GetField(c.GetField(c.GetGlobal("NSGoWoW"), "registry"), "NSGoWorld")
			menu := c.GetField(meta, "messages")
			if c.GetField(menu, "watched").String() != tc.mode || c.GetField(menu, "option2") != lua.LNil {
				t.Fatal("initial menu", tc.locale, c.GetField(menu, "watched"))
			}
			c.cmd("World", "watched")
			labels := c.GetField(meta, "messages")
			if labels == menu || labels != c.board("World").RawGetString("labels") || c.GetField(labels, "option2").String() != tc.filter {
				t.Fatal("deferred labels", tc.locale, c.GetField(labels, "option2"))
			}
		})
	}
}
func TestPanelFiltersAndReuse(t *testing.T) {
	c, s := moduleClient(t)
	filters, searches := 0, 0
	for _, id := range s.IDs {
		if len(s.Addons[id].Modes) == 0 {
			continue
		}
		name := strings.TrimPrefix(id, "NSGo")
		c.cmd(name, "")
		b := c.board(name)
		if b.RawGetString("choice") != lua.LNil {
			filters++
			for _, i := range []int{2, 3, 1} {
				c.extra(name, i)
				if b.RawGetString("choice") != lua.LNumber(i) {
					t.Fatal("filter", name, i)
				}
			}
		}
		if b.RawGetString("filter") == lua.LTrue {
			searches++
			edit := b.RawGetString("edit")
			c.SetField(edit, "text", lua.LString("[lit]"))
			c.call(c.GetField(edit, "OnTextChanged"), edit)
			if b.RawGetString("query").String() != "[lit]" || c.GetField(b.RawGetString("searchHint"), "shown") != lua.LFalse {
				t.Fatal("search", name)
			}
		}
		c.cmd(name, "hide")
		for _, k := range []string{"choice", "filter", "action"} {
			if b.RawGetString(k) != lua.LNil {
				t.Fatal("leaked", name, k)
			}
		}
	}
	if filters != 20 || searches != 19 {
		t.Fatal(filters, searches)
	}
}

func TestQuestAndWorldActions(t *testing.T) {
	c, _ := moduleClient(t)
	tracked := 0
	api := c.fields(
		lua.LString("GetNumWorldQuestWatches"), c.fn(func(l *lua.LState) int { l.Push(lua.LNumber(tracked)); return 1 }),
		lua.LString("GetQuestIDForWorldQuestWatchIndex"), c.fn(func(l *lua.LState) int {
			if l.CheckInt(1) != 1 {
				t.Fatal("watch index")
			}
			l.Push(lua.LNumber(2))
			return 1
		}),
		lua.LString("GetQuestWatchType"), c.result(lua.LNil))
	for _, action := range []string{"Add", "Remove"} {
		c.SetField(api, action+"WorldQuestWatch", c.fn(func(l *lua.LState) int {
			if l.CheckInt(1) != 2 {
				t.Fatal("wrong quest")
			}
			if action == "Add" {
				tracked++
			} else {
				tracked--
			}
			return 0
		}))
	}
	c.SetGlobal("C_QuestLog", api)
	quests := c.NewTable()
	for i := 1; i <= 2; i++ {
		quests.Append(c.fields(lua.LString("questID"), lua.LNumber(i), lua.LString("title"), lua.LString("Scout"), lua.LString("isComplete"), lua.LBool(i == 2), lua.LString("repeatable"), lua.LBool(i == 2)))
	}
	c.SetGlobal("C_TaskQuest", c.fields(lua.LString("GetQuestsOnMap"), c.result(quests),
		lua.LString("GetQuestInfoByQuestID"), c.fn(func(l *lua.LState) int { l.Push(lua.LString("Quest " + l.Get(1).String())); return 1 }),
		lua.LString("GetQuestTimeLeftMinutes"), c.fn(func(l *lua.LState) int { l.Push(lua.LNumber(150 - 70*l.CheckInt(1))); return 1 })))
	c.cmd("World", "regions")
	c.click(c.row("World", 1))
	c.checkCount("World", 3)
	c.click(c.row("World", 1))
	if c.board("World").RawGetString("worldMap") != lua.LNil {
		t.Fatal("returned to wrong map")
	}
	c.cmd("World", "zone")
	c.extra("World", 3)
	c.checkText("World", 1, "left", "Quest 2")
	c.cmd("World", "soon")
	c.checkCount("World", 1)
	c.extra("World", 2)
	c.combat = true
	c.click(c.row("World", 1))
	if tracked != 0 {
		t.Fatal("tracked in combat")
	}
	c.combat = false
	c.click(c.row("World", 1))
	c.cmd("World", "watched")
	c.checkCount("World", 1)
	c.checkText("World", 1, "right", "Untrack")
	c.click(c.row("World", 1))
	c.checkCount("World", 0)
	if tracked != 0 {
		t.Fatal("watch count", tracked)
	}

	c.SetGlobal("C_GossipInfo", c.fields(lua.LString("GetActiveQuests"), c.result(quests)))
	c.cmd("Dialogue", "turnin")
	c.checkCount("Dialogue", 1)
	c.cmd("Dialogue", "active")
	c.extra("Dialogue", 3)
	c.checkCount("Dialogue", 1)
	c.SetField(api, "GetNumQuestLogEntries", c.result(lua.LNumber(2)))
	c.SetField(api, "GetInfo", c.fn(func(l *lua.LState) int { l.Push(quests.RawGetInt(l.CheckInt(1))); return 1 }))
	c.SetField(api, "IsComplete", c.fn(func(l *lua.LState) int { l.Push(lua.LBool(l.CheckInt(1) == 2)); return 1 }))
	objective := c.fields(lua.LString("text"), lua.LString("Find camp"))
	c.SetField(api, "GetQuestObjectives", c.result(c.fields(lua.LNumber(1), objective)))
	c.cmd("Quests", "all scout")
	c.extra("Quests", 2)
	c.checkCount("Quests", 1)
	c.extra("Quests", 3)
	c.checkCount("Quests", 4)
	c.checkText("Quests", 2, "left", "  · Find camp")
}

func TestGroupAndCombatFilters(t *testing.T) {
	c, _ := moduleClient(t)
	ids := c.NewTable()
	for i := 1; i <= 3; i++ {
		ids.Append(lua.LNumber(i))
	}
	c.SetGlobal("C_LFGList", c.fields(lua.LString("GetSearchResults"), c.result(lua.LNumber(3), ids),
		lua.LString("GetSearchResultInfo"), c.fn(func(l *lua.LState) int {
			i := l.CheckInt(1)
			l.Push(c.fields(lua.LString("name"), lua.LString("Run "+l.Get(1).String()), lua.LString("leaderOverallDungeonScore"), lua.LNumber(500+(i-1)*1000)))
			return 1
		})))
	c.cmd("Finder", "score Run")
	c.checkText("Finder", 1, "right", "2500")
	c.extra("Finder", 2)
	c.checkCount("Finder", 2)
	c.extra("Finder", 3)
	c.checkCount("Finder", 1)
	c.cmd("Finder", "score run 1")
	c.checkCount("Finder", 0)
	c.extra("Finder", 1)
	c.checkCount("Finder", 1)

	calls := 0
	c.SetGlobal("UnitCastingInfo", c.fn(func(l *lua.LState) int {
		calls++
		l.Push(lua.LString("Fire"))
		l.Push(lua.LNil)
		l.Push(lua.LNumber(1))
		l.Push(lua.LNil)
		l.Push(lua.LNumber(101500))
		l.Push(lua.LNil)
		l.Push(lua.LNil)
		l.Push(lua.LFalse)
		return 8
	}))
	c.cmd("Cast", "party")
	c.checkCount("Cast", 5)
	if calls != 5 {
		t.Fatal("expected one read per unit", calls)
	}
	c.checkText("Cast", 1, "right", "player  Kick 1.5")
	c.extra("Cast", 3)
	c.checkCount("Cast", 0)
	c.SetGlobal("UnitCastingInfo", c.result(lua.LNil))
	c.SetGlobal("UnitChannelInfo", c.result(lua.LString("Drain"), lua.LNil, lua.LNil, lua.LNil, lua.LNumber(102000), lua.LNil, lua.LTrue))
	c.cmd("Cast", "party")
	c.checkText("Cast", 1, "right", "player  Locked 2.0")
	c.SetField(c.GetGlobal("C_Spell"), "IsSpellInRange", c.fn(func(l *lua.LState) int {
		switch l.Get(2).String() {
		case "party1":
			l.Push(lua.LTrue)
		case "party2":
			l.Push(lua.LFalse)
		default:
			l.Push(lua.LNil)
		}
		return 1
	}))
	c.cmd("Range", "outside 2061")
	c.checkCount("Range", 3)
	c.checkText("Range", 3, "right", "1 / 1 / 2")
	c.cmd("Range", "outside 0")
	c.checkCount("Range", 1)
	c.SetGlobal("GetReadyCheckStatus", c.result(lua.LString("waiting")))
	c.event("READY_CHECK")
	c.event("READY_CHECK_FINISHED")
	c.SetGlobal("GetReadyCheckStatus", c.result(lua.LNil))
	c.cmd("Ready", "missing")
	if !strings.Contains(c.messages[len(c.messages)-1], "Player") {
		t.Fatal("lost ready snapshot")
	}
}

func TestSettingsAndLayout(t *testing.T) {
	c, _ := moduleClient(t)
	c.cmd("Gear", "next")
	c.cmd("Bags", "next")
	if c.GetField(c.GetGlobal("NSGoGearDB"), "threshold") != lua.LNumber(30) || c.GetField(c.GetGlobal("NSGoBagsDB"), "threshold") != lua.LNumber(10) {
		t.Fatal("limits")
	}
	c.durability = 29
	c.slots = 1
	before := len(c.messages)
	for i := 0; i < 2; i++ {
		c.event("UPDATE_INVENTORY_DURABILITY")
		c.event("BAG_UPDATE_DELAYED")
	}
	if len(c.messages) != before+2 {
		t.Fatal(c.messages)
	}
	c.cmd("Gear", "off")
	c.cmd("Bags", "off")
	before = len(c.messages)
	c.event("UPDATE_INVENTORY_DURABILITY")
	c.event("BAG_UPDATE_DELAYED")
	if len(c.messages) != before {
		t.Fatal("off ignored")
	}
	c.cmd("Pulse", "compact")
	c.cmd("Pulse", "stats")
	c.cmd("Pulse", "off")
	if c.starts != c.cancels || !strings.Contains(c.messages[len(c.messages)-1], "100 FPS") {
		t.Fatal("pulse sampling", c.messages)
	}
	c.cmd("Plates", "style")
	c.click(c.row("Plates", 2))
	c.click(c.row("Plates", 3))
	c.checkText("Plates", 2, "right", "13")
	c.checkText("Plates", 3, "right", "Below")
	c.cmd("Tooltip", "details")
	c.click(c.row("Tooltip", 4))
	if c.GetField(c.GetGlobal("NSGoTooltipDB"), "price") != lua.LTrue {
		t.Fatal("tooltip toggle")
	}
	c.cmd("Hub", "dark")
	panel := "NSGoHubDarkPanel"
	c.filterHub(panel, "Score    NSFind")
	c.child(panel, "id", "NSGoFinder")
	c.click(c.GetField(c.GetGlobal(panel), "profiles"))
	c.deskTab(4)
	c.deskButton("columns")
	db := c.GetGlobal("NSGoCellDB")
	if c.GetField(db, "columns") != lua.LNumber(4) {
		t.Fatal("editor failed")
	}
	methods := c.GetField(c.GetMetatable(c.GetGlobal("UIParent")), "__index")
	ys := make(map[int]int)
	c.SetField(methods, "SetPoint", c.fn(func(l *lua.LState) int {
		if l.Get(2).String() == "TOPLEFT" && l.Get(4).String() == "TOPLEFT" && c.GetField(l.Get(1), "hp") != lua.LNil && c.GetField(l.Get(1), "token") == lua.LNil {
			ys[l.CheckInt(6)]++
		}
		return 0
	}))
	c.cmd("Cell", "40")
	if len(ys) != 10 {
		t.Fatal("expected 2 rows of 5 players", ys)
	}
	clear(ys)
	c.cmd("Cell", "columns")
	if len(ys) != 20 {
		t.Fatal("expected 4 rows of 5 players", ys)
	}
	c.combat = true
	c.cmd("Cell", "columns")
	c.combat = false
	if c.GetField(db, "columns") != lua.LNumber(2) {
		t.Fatal("combat layout mutation")
	}
	c.cmd("Cell", "reset")
	if c.GetField(db, "columns") != lua.LNil {
		t.Fatal("layout reset")
	}
}

func TestDailyTotals(t *testing.T) {
	c, _ := moduleClient(t)
	s := func(v string) lua.LString { return lua.LString(v) }
	n := func(v int) lua.LNumber { return lua.LNumber(v) }
	shown := c.fields(s("IsShown"), c.result(lua.LTrue))
	c.SetGlobal("GetCoinTextureString", c.fn(func(l *lua.LState) int { l.Push(l.Get(1)); return 1 }))
	c.SetGlobal("GetServerTime", c.result(n(100)))
	orders := c.NewTable()
	orders.Append(c.fields(s("outputItemHyperlink"), s("A"), s("tipAmount"), n(0), s("expirationTime"), n(150)))
	orders.Append(c.fields(s("outputItemHyperlink"), s("B"), s("tipAmount"), n(750), s("expirationTime"), n(4000), s("isFulfillable"), lua.LTrue))
	c.SetGlobal("C_CraftingOrders", c.fields(s("GetCrafterOrders"), c.result(orders)))
	c.cmd("Orders", "tips")
	c.checkText("Orders", 1, "left", "B")
	c.checkText("Orders", 3, "right", "1 / 2")
	c.checkText("Orders", 4, "right", "750")
	c.extra("Orders", 3)
	c.checkText("Orders", 1, "left", "A")
	c.checkText("Orders", 2, "right", "0 / 1")
	c.SetGlobal("AuctionHouseFrame", shown)
	auctions := c.NewTable()
	auctions.Append(c.fields(s("quantity"), n(1), s("buyoutAmount"), n(90), s("timeLeftSeconds"), n(7201), s("itemLink"), s("A")))
	auctions.Append(c.fields(s("quantity"), n(3), s("buyoutAmount"), n(150), s("timeLeftSeconds"), n(7200), s("itemLink"), s("B")))
	c.SetGlobal("C_AuctionHouse", c.fields(s("GetNumOwnedAuctions"), c.result(n(2)), s("GetOwnedAuctionInfo"), c.fn(func(l *lua.LState) int { l.Push(auctions.RawGetInt(l.CheckInt(1))); return 1 })))
	c.cmd("Market", "unit")
	c.checkText("Market", 1, "right", "50")
	c.checkText("Market", 3, "right", "240")
	c.extra("Market", 2)
	c.checkText("Market", 2, "right", "150")
	c.SetGlobal("AuctionHouseFrame", lua.LNil)
	c.SetGlobal("C_AuctionHouse", lua.LNil)
	c.SetGlobal("GetServerTime", c.result(n(7300)))
	c.cmd("Market", "expires")
	c.checkText("Market", 2, "right", "Time elapsed")
	c.checkText("Market", 3, "right", "00:01")
	c.SetGlobal("GetServerTime", c.result(n(100)))

	c.SetGlobal("TradeFrame", shown)
	c.SetGlobal("GetPlayerTradeMoney", c.result(n(100)))
	c.SetGlobal("GetTargetTradeMoney", c.result(n(25)))
	c.SetGlobal("GetTradePlayerItemLink", c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) != 1 {
			return 0
		}
		l.Push(s("Item"))
		return 1
	}))
	c.SetGlobal("GetTradePlayerItemInfo", c.result(s("Item"), n(1), n(3)))
	c.SetGlobal("GetTradeTargetItemLink", c.result(lua.LNil))
	c.cmd("Trade", "review")
	c.checkText("Trade", 2, "right", "1 / 3")
	c.checkText("Trade", 5, "right", "-75")
	c.extra("Trade", 1)
	c.SetGlobal("GetTradePlayerItemInfo", c.result(s("Item"), n(1), n(2)))
	c.SetGlobal("GetTargetTradeMoney", c.result(n(20)))
	c.event("TRADE_MONEY_CHANGED")
	c.extra("Trade", 2)
	c.checkCount("Trade", 6)
	c.checkText("Trade", 2, "left", "Item × 3")
	c.checkText("Trade", 3, "left", "Item × 2")
	c.checkText("Trade", 5, "left", "25")
	c.checkText("Trade", 6, "left", "20")
	c.event("TRADE_CLOSED")
	if c.board("Trade").RawGetString("tradeBase") != lua.LNil {
		t.Fatal("trade snapshot leaked")
	}
	c.SetGlobal("MailFrame", shown)
	c.SetGlobal("GetInboxNumItems", c.result(n(1)))
	calls := 0
	c.SetGlobal("GetInboxHeaderInfo", c.fn(func(l *lua.LState) int {
		calls++
		for _, v := range []lua.LValue{lua.LNil, lua.LNil, s("Trader"), s("Invoice"), n(0), n(500), n(1), n(2), lua.LFalse} {
			l.Push(v)
		}
		return 9
	}))
	c.cmd("Mail", "cod Trader")
	if calls != 1 {
		t.Fatal("expected one read per message", calls)
	}
	c.checkCount("Mail", 3)
	c.checkText("Mail", 1, "right", "COD  500")
	c.checkText("Mail", 3, "right", "2")
	mail := c.board("Mail")
	if c.GetField(c.row("Mail", 1).RawGetString("sender"), "text") != s("Trader") {
		t.Fatal("missing sender")
	}
	for i := 1; i <= 4; i++ {
		if mail.RawGetString("mailCounts").(*lua.LTable).RawGetInt(i) != n(1) {
			t.Fatal("mail folders", i)
		}
	}
	c.extra("Mail", 2)
	c.checkCount("Mail", 0)
	c.SetGlobal("C_CurrencyInfo", c.fields(s("GetCurrencyListSize"), c.result(n(1)), s("GetCurrencyListInfo"), c.result(c.fields(s("name"), s("Tokens"), s("quantity"), n(10), s("maxQuantity"), n(100), s("useTotalEarnedForMaxQty"), lua.LTrue, s("totalEarned"), n(100)))))
	c.cmd("Currency", "near")
	c.extra("Currency", 3)
	c.checkText("Currency", 1, "right", "100 / 100")
	c.durability = 75
	c.cmd("Vendor", "damaged")
	c.checkText("Vendor", 1, "right", "75 / 100  ·  75%")
}

func TestCollectionsAndSnapshots(t *testing.T) {
	c, _ := moduleClient(t)
	s := func(v string) lua.LString { return lua.LString(v) }
	n := func(v int) lua.LNumber { return lua.LNumber(v) }
	c.SetGlobal("C_PetJournal", c.fields(s("GetOwnedPetIDs"), c.result(c.fields(n(1), n(1), n(2), n(2))), s("GetPetInfoTableByPetID"), c.result(c.fields(s("name"), s("Cat"), s("speciesID"), n(8), s("petLevel"), n(2), s("canBattle"), lua.LTrue))))
	c.cmd("Pets", "train cat")
	c.extra("Pets", 2)
	c.checkCount("Pets", 2)
	c.extra("Pets", 3)
	c.checkCount("Pets", 0)
	c.SetGlobal("Enum", c.fields(s("GarrisonFollowerType"), c.fields(s("FollowerType_6_0_Boat"), n(1))))
	c.SetGlobal("C_Garrison", c.fields(s("GetInProgressMissions"), c.fn(func(l *lua.LState) int { l.CheckTable(1).Append(c.NewTable()); return 0 }), s("GetAvailableMissions"), c.result(), s("GetCompleteMissions"), c.result(c.fields(n(1), c.NewTable(), n(2), c.NewTable()))))
	c.cmd("Missions", "summary")
	c.checkText("Missions", 2, "right", "1 / 2 / 0")
	c.SetGlobal("C_ActionBar", c.fields(s("HasAction"), c.result(lua.LTrue)))
	c.SetGlobal("GetActionInfo", c.result(s("spell"), n(123)))
	c.cmd("Slots", "save")
	c.click(c.row("Slots", 1))
	c.SetField(c.GetGlobal("C_ActionBar"), "HasAction", c.fn(func(l *lua.LState) int { l.Push(lua.LBool(l.CheckInt(1) > 1)); return 1 }))
	c.cmd("Slots", "gaps")
	c.checkText("Slots", 1, "right", "Missing action")
	c.checkText("Slots", 3, "right", "118")
	c.cmd("Slots", "layout")
	b := c.board("Slots")
	c.call(b.RawGetString("OnMouseWheel"), b, n(-1))
	c.checkText("Slots", 1, "left", "Bar 1 · 10")
	c.call(b.RawGetString("OnMouseWheel"), b, n(1))
	c.checkText("Slots", 1, "left", "Bar 1 · 1")

	c.SetGlobal("GetNumSavedInstances", c.result(n(1)))
	c.SetGlobal("GetSavedInstanceInfo", c.result(s("Raid"), n(1), n(86400), n(1), lua.LTrue, lua.LFalse, n(1), lua.LTrue, n(20), s("Heroic"), n(2), n(1)))
	c.SetGlobal("GetSavedInstanceEncounterInfo", c.fn(func(l *lua.LState) int {
		l.Push(l.Get(2))
		l.Push(n(0))
		l.Push(lua.LBool(l.CheckInt(2) == 1))
		return 3
	}))
	c.cmd("Locks", "remaining")
	c.extra("Locks", 3)
	c.checkCount("Locks", 2)
	c.checkText("Locks", 2, "left", "2")
	c.SetGlobal("GetRaidTargetIndex", c.result(n(4)))
	c.SetGlobal("SetRaidTarget", c.fn(func(l *lua.LState) int { t.Fatal("protected call from ordinary code"); return 0 }))
	c.cmd("Marks", "focus")
	var mark *lua.LTable
	for _, button := range c.frames {
		if button.RawGetString("parent") == c.row("Marks", 3) && button.RawGetString("type1") == s("raidtarget") {
			mark = button
		}
	}
	if mark == nil || mark.RawGetString("unit") != s("focus") || mark.RawGetString("action") != s("set") || mark.RawGetString("marker") != n(3) {
		t.Fatal("missing secure focus action")
	}
	c.call(mark.RawGetString("PreClick"), mark, s("LeftButton"), lua.LFalse)
	if c.board("Marks").RawGetString("lastRequest") != n(3) {
		t.Fatal("no click feedback")
	}
	c.cmd("Marks", "pull")
	if c.board("Marks").RawGetString("lastRequest") != lua.LNil {
		t.Fatal("stale feedback")
	}
	if mark.RawGetString("macrotext1") != s("/countdown 15") || mark.RawGetString("unit") != lua.LNil {
		t.Fatal("stale marker action")
	}
	c.cmd("Marks", "player")
	c.combat = true
	board := c.board("Marks")
	c.call(board.RawGetString("OnEvent"), board, s("RAID_TARGET_UPDATE"))
	c.combat = false
	c.call(board.RawGetString("OnEvent"), board, s("PLAYER_REGEN_ENABLED"))
	if mark.RawGetString("unit") != s("player") || mark.RawGetString("macrotext1") != lua.LNil {
		t.Fatal("stale countdown")
	}
	c.cmd("Marks", "hide")
	if mark.RawGetString("type1") != lua.LNil || mark.RawGetString("shown") == lua.LTrue {
		t.Fatal("leaked secure action")
	}
	c.SetGlobal("C_UnitAuras", c.fields(s("GetAuraDataByIndex"), c.fn(func(l *lua.LState) int {
		if l.CheckInt(2) > 2 {
			return 0
		}
		if l.CheckString(1) != "focus" {
			t.Fatal("wrong aura unit")
		}
		l.Push(c.fields(s("name"), s("Stun"), s("applications"), n(2), s("expirationTime"), n(100+10*l.CheckInt(2)), s("icon"), n(88)))
		return 1
	})))
	c.cmd("Auras", "focus Stun")
	c.extra("Auras", 3)
	c.checkCount("Auras", 1)
	c.checkText("Auras", 1, "right", "×2   00:10")
	c.cmd("Auras", "hide")
	c.cmd("Plates", "status")
	if c.GetField(c.row("Plates", 1).RawGetString("icon"), "shown") != lua.LFalse {
		t.Fatal("pooled icon leaked")
	}
}

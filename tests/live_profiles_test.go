package tests

import (
	lua "github.com/yuin/gopher-lua"
	"testing"
)

func TestFilteredListingsAndRoster(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	group := c.fields(s("searchResultID"), n(8), s("name"), s("Run"), s("leaderName"), s("Mina"), s("activityIDs"), c.list(n(99)), s("numMembers"), n(1), s("requiredItemLevel"), n(200), s("requiredDungeonScore"), n(1500))
	counts := c.fields(s("TANK"), n(1), s("HEALER"), n(0), s("DAMAGER"), n(0), s("TANK_REMAINING"), n(1), s("HEALER_REMAINING"), n(0))
	api := c.fields(s("GetFilteredSearchResults"), c.result(n(2), c.list(n(8))), s("GetSearchResults"), c.result(n(2), c.list(n(8), n(9))), s("GetSearchResultInfo"), c.result(group), s("GetSearchResultMemberCounts"), c.result(counts), s("GetActivityInfoTable"), c.result(c.fields(s("fullName"), s("Citadel"), s("maxNumPlayers"), n(20))), s("GetSearchResultPlayerInfo"), c.result(c.fields(s("name"), s("Mina"), s("assignedRole"), s("TANK"), s("className"), s("Warrior"), s("specName"), s("Protection"), s("isLeader"), lua.LTrue)), s("GetSearchResultEncounterInfo"), c.result(c.list(s("First boss"))))
	c.SetGlobal("C_LFGList", api)
	c.cmd("Finder", "all citadel")
	c.checkCount("Finder", 1)
	c.op("Finder", 1)
	c.checkCount("Finder", 1)
	c.click(c.row("Finder", 1))
	c.checkCount("Finder", 5)
	c.checkText("Finder", 3, "right", "200 / 1500")
	c.checkText("Finder", 4, "left", "First boss")
	c.checkText("Finder", 5, "sender", "Warrior  ·  Protection")
	c.op("Finder", 1)
	c.checkCount("Finder", 1)
	c.op("Finder", 2)
	c.checkCount("Finder", 0)
	c.op("Finder", 2)
	c.cmd("Finder", "all Mina")
	c.click(c.row("Finder", 1))
	group.RawSetString("isDelisted", lua.LTrue)
	c.event("LFG_LIST_SEARCH_RESULT_UPDATED")
	c.checkCount("Finder", 0)
	if c.board("Finder").RawGetString("groupID") != lua.LNil {
		t.Fatal("stale roster")
	}
}

func TestSnapshotTooltipRefresh(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	var hook lua.LValue
	c.SetGlobal("TooltipDataProcessor", c.fields(s("AddTooltipPostCall"), c.fn(func(l *lua.LState) int { hook = l.Get(2); return 0 })))
	c.SetGlobal("Enum", c.fields(s("TooltipDataType"), c.fields(s("Item"), n(0))))
	c.SetGlobal("C_Item", c.fields(s("GetItemCount"), c.result(n(42))))
	c.SetGlobal("GetRealmName", c.result(s("Realm")))
	api := c.GetGlobal("C_Container")
	c.SetField(api, "GetContainerNumSlots", c.result(n(1)))
	item := c.fields(s("itemName"), s("Ore"), s("itemID"), n(7), s("stackCount"), n(2))
	c.SetField(api, "GetContainerItemInfo", c.result(item))
	c.cmd("Tooltip", "on")
	c.cmd("Tooltip", "details")
	c.click(c.row("Tooltip", 6))
	c.cmd("Tooltip", "hide")
	c.cmd("Inventory", "stock")
	var total string
	tip := c.fields(s("GetItem"), c.result(lua.LNil), s("AddDoubleLine"), c.fn(func(l *lua.LState) int {
		if l.Get(2) == s("Stock snapshots") {
			total = l.Get(3).String()
		}
		return 0
	}))
	check := func(expect string) {
		t.Helper()
		total = ""
		c.call(hook, tip, c.fields(s("id"), n(7)))
		if total != expect {
			t.Fatal(total, expect)
		}
	}
	check("")
	c.extra("Inventory", 2)
	check("12")
	item.RawSetString("stackCount", n(3))
	c.extra("Inventory", 2)
	check("18")
	c.SetGlobal("UnitName", c.result(s("Alt")))
	c.extra("Inventory", 2)
	check("36")
	c.extra("Inventory", 3)
	c.extra("Inventory", 3)
	check("")
}

func TestGoldOnlyAndAttachmentIdentity(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("MailFrame", c.fields(s("IsShown"), c.result(lua.LTrue)))
	c.SetGlobal("GetCoinTextureString", c.fn(func(l *lua.LState) int { l.Push(s(l.Get(1).String())); return 1 }))
	c.SetGlobal("GetInboxNumItems", c.result(n(1)))
	c.SetGlobal("GetInboxHeaderInfo", c.result(lua.LNil, lua.LNil, s("Ally"), s("Mixed"), n(56789), n(0), n(2), n(1), lua.LTrue))
	c.SetGlobal("AutoLootMailItem", c.fn(func(l *lua.LState) int { t.Fatal("unexpected loot"); return 0 }))
	count := 0
	c.SetGlobal("TakeInboxMoney", c.fn(func(l *lua.LState) int { count++; return 0 }))
	c.SetGlobal("GetInboxItem", c.result(s("Ore"), n(88), n(1), n(4)))
	c.SetGlobal("GetInboxItemLink", c.result(lua.LNil))
	c.cmd("Mail", "inbox")
	c.extra("Mail", 2)
	claim := func() { c.op("Mail", 2); c.op("Mail", 1); c.op("Mail", 1) }
	claim()
	if count != 0 {
		t.Fatal("unresolved attachments")
	}
	c.SetGlobal("GetInboxItemLink", c.result(s("item:88")))
	c.event("MAIL_INBOX_UPDATE")
	c.op("Mail", 2)
	c.op("Mail", 1)
	c.SetGlobal("GetInboxItem", c.result(s("Ore"), n(88), n(1), n(5)))
	c.op("Mail", 1)
	if count != 0 {
		t.Fatal("quantity changed before final click")
	}
	c.event("MAIL_INBOX_UPDATE")
	claim()
	if count != 1 {
		t.Fatal("no gold collected", count)
	}
	c.event("MAIL_FAILED")
	c.SetGlobal("TakeInboxMoney", lua.LNil)
	claim()
	if count != 1 {
		t.Fatal("gold API unavailable")
	}
}
func TestFinderNativeHandoff(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	panel := c.fields(s("results"), c.list(n(9), n(8)), s("IsVisible"), c.result(lua.LTrue), s("SignUpButton"), c.fields(s("IsEnabled"), c.result(lua.LTrue)))
	c.SetGlobal("LFGListFrame", c.fields(s("SearchPanel"), panel))
	c.SetGlobal("LFGListSearchPanelUtil_CanSelectResult", c.result(lua.LTrue))
	c.SetGlobal("LFGListSearchPanel_SelectResult", c.fn(func(l *lua.LState) int { panel.RawSetString("selectedResult", l.Get(2)); return 0 }))
	calls := 0
	c.SetGlobal("LFGListSearchPanel_SignUp", c.fn(func(l *lua.LState) int { calls++; return 0 }))
	c.SetGlobal("C_LFGList", c.fields(s("GetFilteredSearchResults"), c.result(n(2), c.list(n(8), n(9))), s("GetSearchResultInfo"), c.fn(func(l *lua.LState) int {
		l.Push(c.fields(s("searchResultID"), l.Get(1), s("name"), s("Group "+l.Get(1).String())))
		return 1
	})))
	c.cmd("Finder", "all")
	c.checkText("Finder", 1, "left", "Group 9")
	c.click(c.row("Finder", 1))
	panel.RawSetString("results", c.list(n(8)))
	c.op("Finder", 2)
	if calls != 0 {
		t.Fatal("stale group")
	}
	panel.RawSetString("results", c.list(n(8), n(9)))
	c.op("Finder", 2)
	if calls != 1 || panel.RawGetString("selectedResult") != n(9) {
		t.Fatal("selection lost", calls)
	}
}

func TestVaultVisibleRows(t *testing.T) {
	c, _ := moduleClient(t)
	type n = lua.LNumber
	type s = lua.LString
	c.SetGlobal("Enum", c.fields(s("WeeklyRewardChestThresholdType"), c.fields(s("Raid"), n(1), s("Activities"), n(2), s("RankedPvP"), n(3), s("World"), n(4))))
	rows := c.NewTable()
	for _, group := range []int{4, 1, 2, 3, 5} {
		for slot := 3; slot >= 1; slot-- {
			rows.Append(c.fields(s("type"), n(group), s("index"), n(slot), s("progress"), n(1), s("threshold"), n(slot), s("id"), n(10*group+slot)))
		}
	}
	c.SetGlobal("C_WeeklyRewards", c.fields(s("GetActivities"), c.result(rows)))
	c.cmd("Vault", "all")
	c.checkCount("Vault", 9)
	if c.GetField(c.row("Vault", 1), "token") != n(11) || c.GetField(c.row("Vault", 9), "token") != n(43) {
		t.Fatal("wrong reward categories or order")
	}
	c.checkText("Vault", 2, "sender", "1 more")
	c.cmd("Vault", "next")
	c.checkCount("Vault", 4)
	if c.board("Vault").RawGetString("vaultSummary") != lua.LNil {
		t.Fatal("grid survived mode switch")
	}
}

func TestOpenLetterRestoresAnchor(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetGlobal("MailFrame", c.fields(s("IsShown"), c.result(lua.LTrue)))
	c.SetGlobal("GetInboxNumItems", c.result(n(0)))
	f := c.fields(s("IsShown"), c.result(lua.LTrue), s("GetLeft"), c.result(n(300)), s("GetRight"), c.result(n(640)))
	c.SetGlobal("OpenMailFrame", f)
	c.cmd("Mail", "inbox")
	b := c.board("Mail")
	c.SetField(b, "GetLeft", c.result(n(360)))
	c.SetField(b, "GetTop", c.result(n(720)))
	var x int
	c.SetField(b, "SetPoint", c.fn(func(l *lua.LState) int { x = l.CheckInt(5); return 0 }))
	tick := func() { c.call(b.RawGetString("OnUpdate"), b) }
	tick()
	if x != 648 {
		t.Fatal("covered the letter", x)
	}
	c.SetField(f, "IsShown", c.result(lua.LFalse))
	tick()
	if x != 360 || b.RawGetString("letterAnchor") != lua.LNil {
		t.Fatal("position lost", x)
	}
	c.cmd("Mail", "hide")
}

func TestChatMarkerDraftAndColors(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	var active lua.LValue = lua.LNil
	var draft string
	color := "2"
	c.SetGlobal("C_CVar", c.fields(s("GetCVar"), c.fn(func(l *lua.LState) int {
		if l.CheckString(1) != "chatClassColorOverride" {
			t.Fatal("unexpected CVar")
		}
		l.Push(s(color))
		return 1
	}), s("SetCVar"), c.fn(func(l *lua.LState) int {
		color = l.CheckString(2)
		return 0
	})))
	c.SetGlobal("ChatFrameUtil", c.fields(s("GetActiveWindow"), c.fn(func(l *lua.LState) int { l.Push(active); return 1 }), s("OpenChat"), c.fn(func(l *lua.LState) int { draft = l.CheckString(1); return 0 })))
	c.cmd("Chat", "windows")
	c.extra("Chat", 1)
	registry := c.GetField(c.GetGlobal("NSGoWoW"), "registry")
	bar := c.GetField(c.GetField(registry, "NSGoChat"), "widget").(*lua.LTable)
	c.click(bar.RawGetInt(7))
	c.click(bar.RawGetInt(9))
	if draft != "{rt1}" {
		t.Fatal(draft)
	}
	active = c.fields(s("Insert"), c.fn(func(l *lua.LState) int { draft += l.CheckString(2); return 0 }))
	c.click(bar.RawGetInt(16))
	c.SetGlobal("CHAT_FOCUS_OVERRIDE", lua.LTrue)
	c.click(bar.RawGetInt(10))
	if draft != "{rt1}{rt8}" {
		t.Fatal(draft)
	}
	c.SetGlobal("CHAT_FOCUS_OVERRIDE", lua.LNil)
	c.click(bar.RawGetInt(7))
	c.click(bar.RawGetInt(8))
	if color != "0" {
		t.Fatal(color)
	}
	c.extra("Chat", 1)
	c.extra("Chat", 1)
	c.click(bar.RawGetInt(8))
	if color != "2" {
		t.Fatal(color)
	}
	c.click(bar.RawGetInt(8))
	color = "1"
	c.click(bar.RawGetInt(8))
	c.click(bar.RawGetInt(8))
	if color != "1" {
		t.Fatal("overrode external change", color)
	}
}

func TestJoinedChannelDraft(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	channel := "Trade"
	var command string
	c.SetGlobal("GetChannelName", c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) == 3 {
			l.Push(lua.LNumber(3))
			l.Push(s(channel))
			return 2
		}
		l.Push(lua.LNumber(0))
		return 1
	}))
	c.SetGlobal("ChatFrameUtil", c.fields(s("OpenChat"), c.fn(func(l *lua.LState) int { command = l.CheckString(1); return 0 })))
	c.cmd("Chat", "windows")
	last := int(c.board("Chat").RawGetString("n").(lua.LNumber))
	c.checkText("Chat", last, "left", "3. Trade")
	channel = "General"
	c.click(c.row("Chat", last))
	if command != "" {
		t.Fatal("channel number reused")
	}
	c.event("CHANNEL_UI_UPDATE")
	c.checkText("Chat", last, "left", "3. General")
	c.click(c.row("Chat", last))
	if command != "/3 " {
		t.Fatal(command)
	}
}

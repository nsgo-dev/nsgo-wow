package tests

import (
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func (c *client) list(values ...lua.LValue) *lua.LTable {
	t := c.NewTable()
	for _, v := range values {
		t.Append(v)
	}
	return t
}

func TestBridgeCommands(t *testing.T) {
	c, b := moduleClient(t)
	api := c.GetGlobal("C_AddOns")
	c.SetField(api, "DoesAddOnExist", c.fn(func(l *lua.LState) int { l.Push(lua.LBool(l.Get(1).String() == "Plater")); return 1 }))
	c.SetField(api, "IsAddOnLoaded", c.result(lua.LTrue, lua.LTrue))
	c.SetField(api, "GetAddOnMetadata", c.result(lua.LString("1.2.3")))
	c.cmd("Bridge", "catalog")
	c.checkCount("Bridge", len(b.Addons["NSGoBridge"].Links))
	c.cmd("Bridge", "installed")
	c.checkCount("Bridge", 1)
	c.checkText("Bridge", 1, "left", "Plater")
	c.click(c.row("Bridge", 1))
	if !strings.Contains(c.messages[len(c.messages)-1], "1.2.3") || !strings.Contains(c.messages[len(c.messages)-1], "1.0 KiB") {
		t.Fatal(c.messages)
	}
	c.cmd("Bridge", "overlap")
	c.checkText("Bridge", 1, "right", "/nsplates")
	c.extra("Bridge", 2)
	calls := 0
	c.SetField(c.GetGlobal("SlashCmdList"), "PLATER", c.fn(func(l *lua.LState) int {
		if l.GetTop() != 1 || l.CheckString(1) != "" {
			t.Fatal("forwarded input")
		}
		calls++
		return 0
	}))
	c.SetGlobal("SLASH_PLATER1", lua.LString("/other"))
	c.click(c.row("Bridge", 1))
	c.SetGlobal("SLASH_PLATER1", lua.LString("/plater"))
	c.combat = true
	c.click(c.row("Bridge", 1))
	c.combat = false
	if calls != 0 {
		t.Fatal("unsafe addon launch")
	}
	c.click(c.row("Bridge", 1))
	if calls != 1 {
		t.Fatal("verified command not invoked")
	}
	c.SetField(api, "IsAddOnLoaded", c.result(lua.LTrue, lua.LFalse))
	c.click(c.row("Bridge", 1))
	if calls != 1 {
		t.Fatal("loading command invoked")
	}
	c.cmd("Bridge", "catalog PLATER")
	c.extra("Bridge", 3)
	c.click(c.row("Bridge", 1))
	if c.board("Plates").RawGetString("mode").String() != "status" {
		t.Fatal("related launch")
	}
	for _, layout := range []string{"classic", "dark"} {
		c.cmd("Hub", layout)
		panel := "NSGoHubPanel"
		if layout == "dark" {
			panel = "NSGoHubDarkPanel"
		}
		c.filterHub(panel, "DBM")
		c.child(panel, "id", "NSGoBridge")
		c.child(panel, "id", "NSGoEncounter")
		c.click(c.GetField(c.GetGlobal(panel), "hub_bridge"))
		c.checkCount("Bridge", 1)
		c.checkText("Bridge", 1, "left", "DBM-Core")
	}
}

func TestBridgeCatalogDispatch(t *testing.T) {
	c, b := moduleClient(t)
	api := c.GetGlobal("C_AddOns")
	c.SetField(api, "DoesAddOnExist", c.result(lua.LTrue))
	c.SetField(api, "IsAddOnLoaded", c.result(lua.LTrue, lua.LTrue))
	count := 0
	for _, link := range b.Addons["NSGoBridge"].Links {
		if link.Key == "" {
			continue
		}
		count++
		called := false
		c.SetGlobal("SLASH_"+link.Key+"1", lua.LString("/"+strings.ToUpper(link.Command)))
		c.SetField(c.GetGlobal("SlashCmdList"), link.Key, c.fn(func(l *lua.LState) int { called = true; return 0 }))
		c.cmd("Bridge", "installed "+link.Addon)
		c.extra("Bridge", 2)
		c.checkText("Bridge", 1, "left", link.Addon)
		c.checkText("Bridge", 1, "right", "/"+link.Command)
		c.click(c.row("Bridge", 1))
		if !called {
			t.Fatal("no dispatch", link.Addon)
		}
	}
	if count != 19 {
		t.Fatal(count)
	}
}
func TestWeeklyVaultAndSets(t *testing.T) {
	c, _ := moduleClient(t)
	s := func(v string) lua.LString { return lua.LString(v) }
	n := func(v int) lua.LNumber { return lua.LNumber(v) }
	rows := c.NewTable()
	for i, threshold := range []int{1, 4, 8} {
		rows.Append(c.fields(s("type"), n(7), s("index"), n(i+1), s("threshold"), n(threshold), s("progress"), n(3), s("id"), n(i+10)))
	}
	c.SetGlobal("Enum", c.fields(s("WeeklyRewardChestThresholdType"), c.fields(s("Raid"), n(7))))
	c.SetGlobal("C_WeeklyRewards", c.fields(s("GetActivities"), c.result(rows), s("GetExampleRewardItemHyperlinks"), c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) != 11 {
			t.Fatal("wrong preview tier")
		}
		l.Push(s("Reward"))
		return 1
	})))
	c.cmd("Vault", "next")
	c.checkCount("Vault", 2)
	c.checkText("Vault", 1, "right", "1 / 3")
	c.checkText("Vault", 2, "right", "3 / 4  1 more")
	c.click(c.row("Vault", 2))
	if c.messages[len(c.messages)-1] != "Reward" {
		t.Fatal("preview")
	}
	c.cmd("Vault", "earned")
	c.checkCount("Vault", 2)
	c.cmd("Vault", "left")
	c.checkCount("Vault", 3)

	used := 0
	api := c.fields(s("GetEquipmentSetIDs"), c.result(c.list(n(3))), s("GetEquipmentSetInfo"), c.result(s("Raid gear"), n(99), n(3), lua.LFalse, n(15), n(10), n(5), n(0), n(0)), s("UseEquipmentSet"), c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) != 3 {
			t.Fatal(l.Get(1))
		}
		used++
		l.Push(lua.LTrue)
		return 1
	}))
	c.SetGlobal("C_EquipmentSet", api)
	c.cmd("Sets", "equip")
	click := func() { c.click(c.row("Sets", 1)) }
	click()
	c.event("EQUIPMENT_SETS_CHANGED")
	click()
	c.SetGlobal("GetTime", c.result(n(106)))
	click()
	c.combat = true
	click()
	c.combat = false
	if used != 0 {
		t.Fatal("early swap")
	}
	click()
	if used != 1 {
		t.Fatal("missing confirmed swap")
	}
	c.SetField(api, "EquipmentSetContainsLockedItems", c.result(lua.LTrue))
	click()
	click()
	if used != 1 {
		t.Fatal("equipped locked set")
	}
}

func TestSpellWatchAndTracks(t *testing.T) {
	c, _ := moduleClient(t)
	s := func(v string) lua.LString { return lua.LString(v) }
	n := func(v int) lua.LNumber { return lua.LNumber(v) }
	spell := c.GetGlobal("C_Spell")
	cooldown := c.fields(s("isEnabled"), lua.LTrue, s("startTime"), n(90), s("duration"), n(13))
	c.SetField(spell, "GetSpellCooldown", c.result(cooldown))
	c.SetGlobal("GetActionInfo", c.result(s("spell"), n(2061)))
	c.cmd("Cooldowns", "bars")
	c.checkCount("Cooldowns", 1)
	c.click(c.row("Cooldowns", 1))
	c.cmd("Cooldowns", "add 2061")
	c.checkCount("Cooldowns", 1)
	c.checkText("Cooldowns", 1, "right", "00:03")
	c.SetGlobal("issecretvalue", c.fn(func(l *lua.LState) int { l.Push(lua.LBool(l.Get(1) == n(90))); return 1 }))
	c.cmd("Cooldowns", "watch")
	c.checkText("Cooldowns", 1, "right", "Restricted")
	c.cmd("Cooldowns", "active")
	c.checkCount("Cooldowns", 0)
	c.SetField(spell, "GetSpellCharges", c.result(c.fields(s("currentCharges"), n(1), s("maxCharges"), n(2), s("cooldownStartTime"), n(95), s("cooldownDuration"), n(9))))
	c.cmd("Cooldowns", "active")
	c.checkText("Cooldowns", 1, "right", "1/2  00:04")
	c.cmd("Cooldowns", "remove")
	c.click(c.row("Cooldowns", 1))
	c.checkCount("Cooldowns", 0)
	if c.starts != c.cancels {
		t.Fatal("timer leak")
	}
	c.SetGlobal("GetInventoryItemLink", c.fn(func(l *lua.LState) int {
		if l.CheckInt(2) > 2 {
			return 0
		}
		l.Push(l.Get(2))
		return 1
	}))
	c.SetGlobal("C_Item", c.fields(s("GetItemUpgradeInfo"), c.result(c.fields(s("currentLevel"), n(2), s("maxLevel"), n(6), s("maxItemLevel"), n(300))), s("GetDetailedItemLevelInfo"), c.fn(func(l *lua.LState) int { l.Push(n(300 - 10*l.CheckInt(1))); return 1 })))
	c.cmd("Upgrade", "gain")
	c.checkText("Upgrade", 1, "left", "2")
	c.extra("Upgrade", 2)
	c.checkText("Upgrade", 1, "right", "280 → 300  +20")
	c.extra("Upgrade", 3)
	c.checkText("Upgrade", 1, "right", "4")
}

func TestCollectionAndReputation(t *testing.T) {
	c, _ := moduleClient(t)
	s := func(v string) lua.LString { return lua.LString(v) }
	n := func(v int) lua.LNumber { return lua.LNumber(v) }
	reads := 0
	c.SetGlobal("C_MountJournal", c.fields(s("GetMountIDs"), c.result(c.list(n(1), n(2))), s("GetMountInfoByID"), c.fn(func(l *lua.LState) int {
		reads++
		id := l.CheckInt(1)
		for _, v := range []lua.LValue{s("Swift " + l.Get(1).String()), n(0), n(2), lua.LFalse, lua.LTrue, n(0), lua.LTrue, lua.LFalse, lua.LNil, lua.LFalse, lua.LBool(id == 1), n(id)} {
			l.Push(v)
		}
		return 12
	}), s("GetMountInfoExtraByID"), c.result(n(1), s("desc"), s("Source"))))
	c.cmd("Mounts", "missing")
	c.checkCount("Mounts", 1)
	c.click(c.row("Mounts", 1))
	if c.messages[len(c.messages)-1] != "Source" {
		t.Fatal("source")
	}
	c.extra("Mounts", 2)
	c.click(c.row("Mounts", 1))
	if reads != 2 {
		t.Fatal("journal not cached", reads)
	}
	c.cmd("Mounts", "list")
	c.checkText("Mounts", 1, "left", "Swift 2")
	c.click(c.row("Mounts", 1))
	c.checkCount("Mounts", 0)
	c.event("NEW_MOUNT_ADDED")
	if reads != 6 {
		t.Fatal("stale cache", reads)
	}
	tracked := 0
	c.SetGlobal("C_Reputation", c.fields(s("GetNumFactions"), c.result(n(2)), s("GetFactionDataByIndex"), c.fn(func(l *lua.LState) int {
		id := l.CheckInt(1)
		l.Push(c.fields(s("factionID"), n(id), s("name"), s("Faction "+l.Get(1).String()), s("currentReactionThreshold"), n(100), s("nextReactionThreshold"), n(400), s("currentStanding"), n(175*id), s("isAccountWide"), lua.LBool(id == 1)))
		return 1
	}), s("SetWatchedFactionByID"), c.fn(func(l *lua.LState) int { tracked = l.CheckInt(1); return 0 })))
	c.cmd("Reputation", "near")
	c.checkText("Reputation", 1, "right", "−50")
	c.click(c.row("Reputation", 1))
	if tracked != 2 {
		t.Fatal("wrong faction")
	}
	c.extra("Reputation", 3)
	c.checkCount("Reputation", 1)
}

func TestStoriesCursorAndChat(t *testing.T) {
	c, _ := moduleClient(t)
	s := func(v string) lua.LString { return lua.LString(v) }
	n := func(v int) lua.LNumber { return lua.LNumber(v) }
	chain := c.fields(s("questLineID"), n(3), s("questLineName"), s("River"), s("questName"), s("Start"), s("isCampaign"), lua.LTrue)
	c.SetGlobal("C_QuestLine", c.fields(s("GetAvailableQuestLines"), c.result(c.list(chain)), s("GetQuestLineQuests"), c.result(c.list(n(5), n(6)))))
	c.SetGlobal("C_QuestLog", c.fields(s("IsQuestFlaggedCompleted"), c.fn(func(l *lua.LState) int { l.Push(lua.LBool(l.CheckInt(1) == 5)); return 1 }), s("GetTitleForQuestID"), c.result(s("Step"))))
	c.cmd("Story", "campaign")
	c.checkText("Story", 1, "right", "1 / 2")
	c.click(c.row("Story", 1))
	c.checkCount("Story", 3)
	c.extra("Story", 3)
	c.checkCount("Story", 2)
	c.checkText("Story", 2, "left", "  2. Step")
	area := c.fields(s("IsMouseOver"), c.result(lua.LTrue), s("GetNormalizedCursorPosition"), c.result(lua.LNumber(.28), lua.LNumber(.34)))
	c.SetGlobal("WorldMapFrame", c.fields(s("IsShown"), c.result(lua.LTrue), s("GetMapID"), c.result(n(1)), s("ScrollContainer"), area))
	c.SetGlobal("IsShiftKeyDown", c.result(lua.LTrue))
	c.cmd("Coords", "cursor")
	c.checkText("Coords", 2, "right", "5.00")
	c.SetField(area, "IsMouseOver", c.result(lua.LFalse))
	c.extra("Coords", 1)
	c.cmd("Coords", "saved")
	c.checkText("Coords", 1, "right", "28.00, 34.00")
	c.cmd("Coords", "remove")
	c.click(c.row("Coords", 1))
	c.checkCount("Coords", 0)
	size := 12
	fade := true
	c.SetGlobal("ChatFrame1", c.fields(s("IsShown"), c.result(lua.LTrue), s("GetFont"), c.fn(func(l *lua.LState) int { l.Push(s("font")); l.Push(n(size)); l.Push(s("OUTLINE")); return 3 }), s("SetFont"), c.fn(func(l *lua.LState) int { size = l.CheckInt(3); return 0 }), s("SetFading"), c.fn(func(l *lua.LState) int { fade = l.ToBool(2); return 0 }), s("GetFading"), c.fn(func(l *lua.LState) int { l.Push(lua.LBool(fade)); return 1 })))
	adjust := func(mode string) { c.cmd("Chat", mode); c.click(c.row("Chat", 1)) }
	adjust("font")
	adjust("fade")
	if size != 14 || fade {
		t.Fatal(size, fade)
	}
	adjust("reset")
	if size != 12 || !fade {
		t.Fatal("restore", size, fade)
	}
}

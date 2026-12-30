package tests

import (
	lua "github.com/yuin/gopher-lua"
	"strings"
	"testing"
)

func (c *client) deskTab(index int) {
	desk := c.GetGlobal("NSGoWorkspace")
	c.click(c.GetField(desk, "tabs").(*lua.LTable).RawGetInt(index))
}
func (c *client) deskButton(key string) {
	c.t.Helper()
	c.click(c.child("NSGoWorkspace", "key", key))
}
func (c *client) extra(id string, index int) {
	c.t.Helper()
	c.click(c.GetField(c.board(id), "extras").(*lua.LTable).RawGetInt(index))
}

func TestProfilesAndEditor(t *testing.T) {
	c, _ := moduleClient(t)
	c.event("PLAYER_ENTERING_WORLD")
	setup := c.GetGlobal("NSGoHubSetup")
	c.click(c.GetField(setup, "preset"))
	c.click(c.GetField(setup, "dark"))
	root := c.GetGlobal("NSGoHubDarkPanel")
	db := c.GetGlobal("NSGoRuntimeDB")
	first := func(db lua.LValue, key string) string { return c.GetField(db, key).(*lua.LTable).RawGetInt(1).String() }
	if first(db, "favorites") != "NSGoCell" {
		t.Fatal("starter preset")
	}
	c.click(c.child("NSGoHubDarkPanel", "id", "NSGoCell"))
	c.click(c.GetField(root, "pin"))
	if first(db, "favorites") != "NSGoBags" || first(db, "recent") != "NSGoCell" {
		t.Fatal("favorite / recent")
	}
	c.click(c.GetField(root, "quick"))
	c.deskButton("NSGoBags")
	if c.GetField(c.GetField(root, "hub_heading"), "text").String() != "Bag space" {
		t.Fatal("shortcut navigation")
	}
	c.click(c.GetField(root, "profiles"))
	desk := c.GetGlobal("NSGoWorkspace")
	input := c.GetField(desk, "input")
	c.deskButton("character")
	c.deskButton("gold")
	c.deskButton("role")
	char := c.GetGlobal("NSGoHubDB")
	c.deskButton("export")
	code := c.GetField(input, "text").String()
	if !strings.HasPrefix(code, "NS1:dark:100:gold:0:NSGoCell,") || c.GetField(db, "theme") != lua.LNil {
		t.Fatal("scope", code)
	}
	for _, bad := range []string{"NS1:classic:95:teal:0:Oops", "NS1:dark:85:teal:0:NSGoBags,NSGoBags", "NS1:dark:800:teal:0:", "NS1:classic:85:violet:0:/run"} {
		c.SetField(input, "text", lua.LString(bad))
		c.deskButton("import")
		if c.GetField(char, "theme").String() != "gold" || c.GetField(char, "hubScale") != lua.LNumber(100) {
			t.Fatal("bad import mutated DB")
		}
	}
	c.SetField(input, "text", lua.LString("NS1:classic:85:violet:0:NSGoMap"))
	c.deskButton("import")
	if first(char, "favorites") != "NSGoMap" || c.GetField(char, "hubScale") != lua.LNumber(85) {
		t.Fatal("valid profile ignored")
	}
	c.deskButton("account")
	c.deskButton("export")
	if first(db, "favorites") != "NSGoBags" {
		t.Fatal("account overwritten")
	}
	c.SetGlobal("GetAddOnMemoryUsage", c.fn(func(l *lua.LState) int {
		if l.CheckString(1) == "NSGoMeter" {
			l.Push(lua.LNumber(65))
		} else {
			l.Push(lua.LNumber(1))
		}
		return 1
	}))
	c.deskTab(3)
	top := desk.(*lua.LTable).RawGetInt(1)
	title := c.GetField(c.GetField(top, "caption"), "text").String()
	if !strings.Contains(title, "NSGoMeter") || !strings.Contains(title, "On demand") {
		t.Fatal(title)
	}
	c.deskButton("next")
	c.deskTab(4)
	c.deskButton("alt2")
	c.SetField(input, "text", lua.LString("2061"))
	c.deskButton("bind")
	cell := c.GetGlobal("NSGoCellDB")
	if c.GetField(c.GetField(cell, "bindings"), "alt2") != lua.LNumber(2061) {
		t.Fatal("binding")
	}
	c.deskButton("width+")
	c.deskButton("height-")
	c.deskButton("gap+")
	if c.GetField(cell, "width") != lua.LNumber(118) || c.GetField(cell, "height") != lua.LNumber(42) || c.GetField(cell, "gap") != lua.LNumber(4) {
		t.Fatal("geometry")
	}
	seen := ""
	c.SetGlobal("C_UnitAuras", c.fields(lua.LString("GetAuraDataByIndex"), c.fn(func(l *lua.LState) int {
		seen = l.CheckString(3)
		l.Push(c.fields(lua.LString("icon"), lua.LNumber(1)))
		return 1
	})))
	c.deskButton("dispel")
	if seen != "HARMFUL|RAID_PLAYER_DISPELLABLE" {
		t.Fatal(seen)
	}
	c.deskButton("off")
	for _, f := range c.frames {
		if f.RawGetString("tracksAuras") == lua.LTrue {
			t.Fatal("aura event retained after disabling")
		}
	}
	c.combat = true
	c.event("PLAYER_REGEN_DISABLED")
	if c.GetField(desk, "shown") != lua.LFalse || c.GetField(root, "shown") != lua.LFalse {
		t.Fatal("editor visible in combat")
	}
}

func TestInventoryGridAndBank(t *testing.T) {
	c, _ := moduleClient(t)
	if c.GetGlobal("NSGoInventory_Options") != lua.LNil {
		t.Fatal("loaded before first use")
	}
	bag := c.GetGlobal("C_Container")
	c.SetField(bag, "GetContainerNumSlots", c.result(lua.LNumber(10)))
	c.SetField(bag, "GetContainerItemInfo", c.fn(func(l *lua.LState) int {
		name := "Shield"
		if l.CheckInt(1) > 5 {
			name = "Bank item"
		}
		l.Push(c.fields(lua.LString("itemName"), lua.LString(name), lua.LString("iconFileID"), lua.LNumber(82), lua.LString("hyperlink"), lua.LString("|Hitem:1|h[item]|h"), lua.LString("itemID"), lua.LNumber(1), lua.LString("stackCount"), lua.LNumber(1)))
		return 1
	}))
	c.SetGlobal("C_Item", c.fields(lua.LString("IsEquippableItem"), c.result(lua.LTrue), lua.LString("GetDetailedItemLevelInfo"), c.result(lua.LNumber(88))))
	c.cmd("Inventory", "gear")
	b := c.board("Inventory")
	if !strings.Contains(c.GetField(c.row("Inventory", 1).RawGetString("right"), "text").String(), "88") {
		t.Fatal("level missing")
	}
	c.extra("Inventory", 1)
	c.click(b.RawGetString("next"))
	tiles := b.RawGetString("bagTiles").(*lua.LTable)
	if tiles.Len() != 45 || c.GetField(tiles.RawGetInt(16), "shown") != lua.LFalse {
		t.Fatal("stale tile")
	}
	c.SetGlobal("Enum", c.fields(lua.LString("BankType"), c.fields(lua.LString("Character"), lua.LNumber(1), lua.LString("Account"), lua.LNumber(2))))
	c.SetGlobal("C_Bank", c.fields(lua.LString("CanViewBank"), c.result(lua.LTrue), lua.LString("FetchPurchasedBankTabIDs"), c.fn(func(l *lua.LState) int { l.Push(c.fields(lua.LNumber(1), lua.LNumber(6+l.CheckInt(1)))); return 1 })))
	c.extra("Inventory", 2)
	if b.RawGetString("n") != lua.LNumber(20) {
		t.Fatal("bank scan")
	}
	c.extra("Inventory", 3)
	if b.RawGetString("archive") != lua.LTrue {
		t.Fatal("not saved")
	}
	c.extra("Inventory", 3)
	edit := b.RawGetString("edit")
	c.SetField(edit, "text", lua.LString("no hit"))
	c.call(c.GetField(edit, "OnTextChanged"), edit)
	if b.RawGetString("n") != lua.LNumber(0) {
		t.Fatal("filter")
	}
	c.extra("Inventory", 3)
	c.SetField(c.GetGlobal("C_Bank"), "CanViewBank", c.result(lua.LFalse))
	c.event("BANKFRAME_CLOSED")
	if b.RawGetString("n") != lua.LNumber(0) {
		t.Fatal("stale bank")
	}
	c.SetField(bag, "GetContainerItemInfo", c.fn(func(l *lua.LState) int { t.Fatal("read live bank"); return 0 }))
	c.cmd("Inventory", "archive")
	c.checkCount("Inventory", 20)
	c.extra("Inventory", 1)
	c.checkText("Inventory", 1, "left", "Bank item")
	c.SetField(edit, "text", lua.LString(">=89"))
	c.call(c.GetField(edit, "OnTextChanged"), edit)
	c.checkCount("Inventory", 0)
	c.cmd("Inventory", "hide")
	c.cmd("Gear", "")
	c.cmd("Marks", "")
	if c.board("Marks") != b || c.GetField(b.RawGetString("extras"), "shown") != lua.LFalse || b.RawGetString("limit") != lua.LNumber(9) {
		t.Fatal("addons leaked controls across owners")
	}
}

func TestMeterHistoryAndSpells(t *testing.T) {
	c, _ := moduleClient(t)
	c.SetGlobal("Enum", c.fields(lua.LString("DamageMeterSessionType"), c.fields(lua.LString("Current"), lua.LNumber(1)), lua.LString("DamageMeterType"), c.fields(lua.LString("HealingDone"), lua.LNumber(5))))
	meter := c.fields(lua.LString("IsDamageMeterAvailable"), c.result(lua.LTrue))
	c.SetGlobal("C_DamageMeter", meter)
	source := c.fields(lua.LString("sourceGUID"), lua.LString("abc"), lua.LString("name"), lua.LString("Mira"), lua.LString("totalAmount"), lua.LNumber(700))
	session := c.fields(lua.LString("combatSources"), c.fields(lua.LNumber(1), source), lua.LString("maxAmount"), lua.LNumber(700))
	c.SetField(meter, "GetCombatSessionFromType", c.result(session))
	c.SetField(meter, "GetAvailableCombatSessions", c.result(c.fields(lua.LNumber(1), c.fields(lua.LString("name"), lua.LString("Boss 3"), lua.LString("sessionID"), lua.LNumber(17), lua.LString("durationSeconds"), lua.LNumber(95)))))
	c.SetField(meter, "GetCombatSessionFromID", c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) != 17 || l.CheckInt(2) != 5 {
			t.Fatal("wrong fight")
		}
		l.Push(session)
		return 1
	}))
	spells := 0
	c.SetField(meter, "GetCombatSessionSourceFromID", c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) != 17 || l.CheckInt(2) != 5 || l.CheckString(3) != "abc" {
			t.Fatal("wrong player")
		}
		spells++
		l.Push(c.fields(lua.LString("combatSpells"), c.fields(lua.LNumber(1), c.fields(lua.LString("spellID"), lua.LNumber(2061), lua.LString("totalAmount"), lua.LNumber(100), lua.LString("amountPerSecond"), lua.LNumber(5)))))
		return 1
	}))
	c.cmd("Meter", "heal")
	c.extra("Meter", 1)
	c.checkText("Meter", 1, "right", "01:35")
	c.click(c.row("Meter", 1))
	c.checkText("Meter", 1, "left", "Mira")
	c.click(c.row("Meter", 1))
	c.checkText("Meter", 1, "left", "治疗")
	c.combat = true
	c.click(c.board("Meter").RawGetString("reload"))
	if spells != 1 || c.board("Meter").RawGetString("n") != lua.LNumber(0) {
		t.Fatal("restricted breakdown")
	}
	c.combat = false
	c.extra("Meter", 2)
	c.checkText("Meter", 1, "left", "Mira")
	c.extra("Meter", 3)
	if c.board("Meter").RawGetString("rate") != lua.LTrue {
		t.Fatal("rate")
	}
	c.cmd("Meter", "hide")
	if c.starts != c.cancels {
		t.Fatal("leaked tick")
	}
}

func TestEncounterVoiceAndRoute(t *testing.T) {
	c, _ := moduleClient(t)
	c.SetGlobal("C_EncounterTimeline", c.NewTable())
	calls := 0
	c.SetGlobal("C_VoiceChat", c.fields(lua.LString("GetTtsVoices"), c.result(c.fields(lua.LNumber(1), c.fields(lua.LString("voiceID"), lua.LNumber(7)))), lua.LString("SpeakText"), c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) != 7 || l.CheckString(2) != "Mechanic incoming" {
			t.Fatal("wrong alert")
		}
		calls++
		return 0
	})))
	c.cmd("Encounter", "timeline")
	c.event("ENCOUNTER_TIMELINE_EVENT_HIGHLIGHT")
	if calls != 0 {
		t.Fatal("voice should be opt-in")
	}
	c.extra("Encounter", 2)
	c.cmd("Encounter", "hide")
	c.event("ENCOUNTER_TIMELINE_EVENT_HIGHLIGHT")
	c.event("ENCOUNTER_TIMELINE_EVENT_HIGHLIGHT")
	if calls != 1 {
		t.Fatal("highlight or throttle failed", calls)
	}
	c.cmd("Encounter", "timeline")
	c.extra("Encounter", 1)
	c.SetGlobal("GetTime", c.result(lua.LNumber(107)))
	c.event("ENCOUNTER_TIMELINE_EVENT_HIGHLIGHT")
	if calls != 1 {
		t.Fatal("alert after opt-out")
	}
	maps := c.GetGlobal("C_Map")
	c.SetField(maps, "CanSetUserWaypointOnMap", c.result(lua.LTrue))
	c.SetField(maps, "SetUserWaypoint", c.result())
	c.SetGlobal("C_SuperTrack", c.fields(lua.LString("SetSuperTrackedUserWaypoint"), c.result()))
	var xs []float64
	c.SetGlobal("UiMapPoint", c.fields(lua.LString("CreateFromCoordinates"), c.fn(func(l *lua.LState) int {
		xs = append(xs, float64(l.CheckNumber(2)))
		l.Push(lua.LString("marker"))
		return 1
	})))
	c.cmd("Pins", "25 40 Ore")
	c.cmd("Pins", "50 45 Herb")
	for range 3 {
		c.extra("Pins", 1)
	}
	c.extra("Pins", 2)
	if len(xs) != 3 || xs[0] != .25 || xs[1] != .5 || xs[2] != .25 {
		t.Fatal("wrong route", xs)
	}
	c.cmd("Pins", "zone Herb")
	c.checkCount("Pins", 1)
	c.extra("Pins", 1)
	c.extra("Pins", 1)
	c.cmd("Map", "save")
	c.cmd("Map", "go")
	if len(xs) != 5 || xs[3] != .5 || xs[4] != .25 {
		t.Fatal("filtered route or map", xs)
	}
	c.SetGlobal("C_VignetteInfo", c.fields(lua.LString("GetVignettes"), c.result(c.fields(lua.LNumber(1), lua.LNumber(1), lua.LNumber(2), lua.LNumber(2))), lua.LString("GetVignetteInfo"), c.fn(func(l *lua.LState) int {
		name := "VignetteKill"
		if l.CheckInt(1) == 2 {
			name = "VignetteTreasure"
		}
		l.Push(c.fields(lua.LString("name"), lua.LString(name), lua.LString("atlasName"), lua.LString(name)))
		return 1
	}), lua.LString("GetVignettePosition"), c.GetField(maps, "GetPlayerMapPosition")))
	c.cmd("Rare", "zone")
	c.extra("Rare", 1)
	c.checkText("Rare", 1, "left", "VignetteKill")
	c.extra("Rare", 2)
	c.checkText("Rare", 1, "left", "VignetteTreasure")
	c.extra("Rare", 3)
	c.SetField(c.GetGlobal("C_VignetteInfo"), "GetVignettePosition", c.fn(func(l *lua.LState) int {
		l.Push(c.fields(lua.LString("GetX"), c.result(lua.LNumber(.75/float64(l.CheckInt(1)))), lua.LString("GetY"), c.result(lua.LNumber(.30))))
		return 1
	}))
	c.cmd("Rare", "closest")
	c.checkText("Rare", 1, "left", "VignetteTreasure")
}

func TestDeferredOnce(t *testing.T) {
	c, s := moduleClient(t)
	loads := 0
	c.SetField(c.GetGlobal("C_AddOns"), "LoadAddOn", c.fn(func(l *lua.LState) int {
		loads++
		c.load(l.CheckString(1))
		l.Push(lua.LTrue)
		return 1
	}))
	for _, id := range s.IDs {
		if !s.Addons[id].Deferred {
			continue
		}
		if c.GetGlobal(id+"_Options") != lua.LNil {
			t.Fatal("premature load", id)
		}
		before := loads
		for range 2 {
			c.cmd(strings.TrimPrefix(id, "NSGo"), "")
			c.cmd(strings.TrimPrefix(id, "NSGo"), "hide")
		}
		if loads != before+1 {
			t.Fatal("repeat load", id)
		}
	}
	if loads == 0 {
		t.Fatal("no views deferred")
	}
}

func TestSkinAndUnavailableComponent(t *testing.T) {
	c, _ := moduleClient(t)
	c.cmd("Hub", "classic")
	root := c.GetGlobal("NSGoHubPanel")
	c.click(c.GetField(root, "profiles"))
	var edges []*lua.LTable
	for _, name := range []string{"ActionButton1", "PlayerFrame", "ChatFrame1", "GameTooltip"} {
		f := c.NewTable()
		c.SetMetatable(f, c.GetMetatable(c.GetGlobal("UIParent")))
		c.SetField(f, "CreateTexture", c.fn(func(l *lua.LState) int {
			e := c.NewTable()
			c.SetMetatable(e, c.GetMetatable(c.GetGlobal("UIParent")))
			edges = append(edges, e)
			l.Push(e)
			return 1
		}))
		c.SetGlobal(name, f)
	}
	c.deskButton("skin")
	c.deskButton("violet")
	if len(edges) != 4 {
		t.Fatal("missing or duplicate trim", len(edges))
	}
	c.deskButton("skin")
	for _, e := range edges {
		if e.RawGetString("shown") != lua.LFalse {
			t.Fatal("skin did not revert")
		}
	}
	c.SetField(c.GetGlobal("C_AddOns"), "LoadAddOn", c.result(lua.LFalse))
	c.cmd("Inventory", "all")
	if len(c.messages) == 0 || !strings.Contains(c.messages[len(c.messages)-1], "NSGoInventory_Options") {
		t.Fatal("missing load failure message")
	}
	if c.GetField(c.GetField(c.GetGlobal("NSGoWoW"), "windows"), "NSGoInventory") != lua.LNil {
		t.Fatal("failed load leaked a window")
	}
}

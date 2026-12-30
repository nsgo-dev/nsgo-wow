package tests

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-wow/internal/pack"
	lua "github.com/yuin/gopher-lua"
)

func moduleClient(t *testing.T) (*client, *pack.Builder) {
	t.Helper()
	s := builder(t)
	files, err := s.Files(s.IDs)
	if err != nil {
		t.Fatal(err)
	}
	c := &client{LState: lua.NewState(), t: t, files: files, durability: 100, slots: 10}
	t.Cleanup(c.Close)
	c.mock()
	c.load(pack.Runtime)
	for _, id := range s.IDs {
		c.load(id)
	}
	c.event("PLAYER_LOGIN")
	return c, s
}

func (c *client) board(id string) *lua.LTable {
	return c.GetField(c.GetField(c.GetGlobal("NSGoWoW"), "windows"), "NSGo"+id).(*lua.LTable)
}
func (c *client) click(f lua.LValue) { c.call(c.GetField(f, "OnClick"), f) }
func (c *client) row(id string, n int) *lua.LTable {
	return c.GetField(c.board(id), "rows").(*lua.LTable).RawGetInt(n).(*lua.LTable)
}

func TestModuleModes(t *testing.T) {
	c, s := moduleClient(t)
	for _, id := range s.IDs {
		a := s.Addons[id]
		if len(a.Modes) == 0 {
			continue
		}
		t.Run(id, func(t *testing.T) {
			c.t = t
			name := strings.TrimPrefix(id, "NSGo")
			for index, mode := range a.Modes {
				t.Log(mode)
				c.cmd(name, mode)
				b := c.board(name)
				btn := b.RawGetString("modes").(*lua.LTable).RawGetInt(index + 1)
				if c.GetField(c.GetField(btn, "label"), "text") != c.GetField(b.RawGetString("labels"), mode) {
					t.Fatal("missing mode caption", mode)
				}
				if b.RawGetString("mode").String() != mode || b.RawGetString("shown") != lua.LTrue {
					t.Fatal("mode not activated")
				}
			}
			b := c.board(name)
			c.cmd(name, "hide")
			if b.RawGetString("owner") != lua.LNil || b.RawGetString("render") != lua.LNil {
				t.Fatal("closed window retained a view")
			}
			b.ForEach(func(k, v lua.LValue) {
				if v == lua.LTrue && strings.Contains(k.String(), "_") {
					t.Errorf("event subscription retained %s", k)
				}
			})
			if c.starts != c.cancels || b.RawGetString("shown") != lua.LFalse {
				t.Fatal("leaked panel or ticker", c.starts, c.cancels)
			}
		})
		c.t = t
	}
	if c.GetGlobal("UISpecialFrames").(*lua.LTable).Len() != 1 {
		t.Error("closed boards should share one frame")
	}
}

func (c *client) fields(pairs ...lua.LValue) *lua.LTable {
	m := c.NewTable()
	for i := 0; i < len(pairs); i += 2 {
		m.RawSet(pairs[i], pairs[i+1])
	}
	return m
}

func (c *client) checkText(name string, n int, column, expected string) {
	c.t.Helper()
	got := c.GetField(c.row(name, n).RawGetString(column), "text")
	if got.String() != expected {
		c.t.Fatalf("%s row %d %s want %q got %q", name, n, column, expected, got)
	}
}

func TestPinsAndInventory(t *testing.T) {
	c, _ := moduleClient(t)
	m := c.GetGlobal("C_Map")
	c.SetField(m, "CanSetUserWaypointOnMap", c.result(lua.LTrue))
	c.SetGlobal("UiMapPoint", c.fields(lua.LString("CreateFromCoordinates"), c.fn(func(l *lua.LState) int {
		if l.Get(1) != lua.LNumber(1) || l.Get(2) != lua.LNumber(.45) || l.Get(3) != lua.LNumber(.32) {
			t.Fatal("bad waypoint coordinates")
		}
		l.Push(lua.LString("pin"))
		return 1
	})))
	var navigated, tracked bool
	c.SetField(m, "SetUserWaypoint", c.fn(func(l *lua.LState) int { navigated = l.Get(1).String() == "pin"; return 0 }))
	c.SetGlobal("C_SuperTrack", c.fields(lua.LString("SetSuperTrackedUserWaypoint"), c.fn(func(l *lua.LState) int { tracked = l.ToBool(1); return 0 })))
	c.cmd("Pins", "101 12 Bad")
	c.cmd("Pins", "45 32 矿点")
	c.checkText("Pins", 1, "left", "矿点")
	c.checkText("Pins", 1, "right", "45.0, 32.0")
	c.combat = true
	c.click(c.row("Pins", 1))
	if navigated || tracked {
		t.Fatal("navigated during combat")
	}
	c.combat = false
	c.click(c.row("Pins", 1))
	if !navigated || !tracked {
		t.Fatal("navigation failed")
	}
	c.cmd("Pins", "remove")
	c.click(c.row("Pins", 1))
	if c.board("Pins").RawGetString("n") != lua.LNumber(0) {
		t.Fatal("remove failed")
	}
	container := c.GetGlobal("C_Container")
	slots := 12
	c.SetField(container, "GetContainerItemInfo", c.fn(func(l *lua.LState) int {
		i := l.CheckInt(2)
		if l.CheckInt(1) != 0 || i > slots {
			return 0
		}
		l.Push(c.fields(lua.LString("itemName"), lua.LString(fmt.Sprintf("Gem [%d]", i)), lua.LString("stackCount"), lua.LNumber(3)))
		return 1
	}))
	c.cmd("Inventory", "all")
	c.click(c.board("Inventory").RawGetString("next"))
	c.checkText("Inventory", 1, "left", "Gem [10]")
	slots = 1
	c.event("BAG_UPDATE_DELAYED")
	c.checkText("Inventory", 1, "left", "Gem [1]")
	slots = 12
	c.cmd("Inventory", "gEM [2]")
	c.checkText("Inventory", 1, "left", "Gem [2]")
	if c.board("Inventory").RawGetString("n") != lua.LNumber(1) || c.board("Inventory") == c.board("Pins") {
		t.Fatal("filter or window isolation")
	}
}

func TestMerchantConfirmation(t *testing.T) {
	c, _ := moduleClient(t)
	c.SetGlobal("MerchantFrame", c.fields(lua.LString("IsShown"), c.result(lua.LTrue)))
	c.SetGlobal("CanMerchantRepair", c.result(lua.LTrue))
	c.SetGlobal("GetRepairAllCost", c.result(lua.LNumber(555), lua.LTrue))
	c.SetGlobal("C_CurrencyInfo", c.fields(lua.LString("GetCoinTextureString"), c.result(lua.LString("5s 55c"))))
	var repairs, sales int
	c.SetGlobal("RepairAllItems", c.fn(func(l *lua.LState) int {
		if l.Get(1) != lua.LFalse {
			t.Fatal("guild repair")
		}
		repairs++
		return 0
	}))
	c.SetGlobal("C_MerchantFrame", c.fields(lua.LString("GetNumJunkItems"), c.result(lua.LNumber(1)), lua.LString("IsSellAllJunkEnabled"), c.result(lua.LTrue), lua.LString("SellAllJunkItems"), c.fn(func(l *lua.LState) int { sales++; return 0 })))
	click := func(n int) { c.click(c.row("Vendor", n)) }
	c.cmd("Vendor", "service")
	click(1)
	c.cmd("Vendor", "hide")
	c.cmd("Vendor", "service")
	click(1)
	c.event("MERCHANT_CLOSED")
	click(1)
	c.SetGlobal("GetTime", c.result(lua.LNumber(106)))
	click(1)
	if repairs != 0 {
		t.Fatal("stale repair confirmation")
	}
	click(1)
	click(2)
	c.event("BAG_UPDATE_DELAYED")
	click(2)
	if repairs != 1 || sales != 0 {
		t.Fatal("premature sale or wrong repair count", repairs, sales)
	}
	click(2)
	if sales != 1 {
		t.Fatal("confirmed sale ignored")
	}
}

func TestCombatAndLedger(t *testing.T) {
	c, _ := moduleClient(t)
	c.SetGlobal("Enum", c.fields(lua.LString("DamageMeterSessionType"), c.fields(lua.LString("Current"), lua.LNumber(1), lua.LString("Overall"), lua.LNumber(2)), lua.LString("DamageMeterType"), c.fields(lua.LString("HealingDone"), lua.LNumber(5))))
	src := c.fields(lua.LString("name"), lua.LString("Healer"), lua.LString("totalAmount"), lua.LNumber(80))
	data := c.fields(lua.LString("maxAmount"), lua.LNumber(100), lua.LString("combatSources"), c.fields(lua.LNumber(1), src))
	c.SetGlobal("C_DamageMeter", c.fields(lua.LString("IsDamageMeterAvailable"), c.result(lua.LTrue), lua.LString("GetCombatSessionFromType"), c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) != 1 || l.CheckInt(2) != 5 {
			t.Fatal("incorrect session or metric")
		}
		l.Push(data)
		return 1
	})))
	c.cmd("Meter", "heal")
	c.checkText("Meter", 1, "left", "Healer")
	src.RawSetString("isLocalPlayer", lua.LTrue)
	c.GetField(data, "combatSources").(*lua.LTable).Append(c.fields(lua.LString("name"), lua.LString("Other"), lua.LString("totalAmount"), lua.LNumber(20)))
	c.cmd("Meter", "heal me")
	c.checkCount("Meter", 1)
	c.checkText("Meter", 1, "left", "Healer")
	if c.GetField(c.row("Meter", 1).RawGetString("bar"), "shown") != lua.LTrue {
		t.Fatal("missing meter bar")
	}
	c.cmd("Meter", "hide")
	c.event("ENCOUNTER_START")
	c.event("PLAYER_REGEN_DISABLED")
	c.SetGlobal("GetTime", c.result(lua.LNumber(175)))
	c.event("ENCOUNTER_END")
	c.event("PLAYER_REGEN_ENABLED")
	c.cmd("Combat", "history")
	c.checkText("Combat", 1, "right", "01:15")
	c.cmd("Encounter", "attempts")
	c.checkText("Encounter", 1, "right", "01:15")
	c.checkText("Encounter", 2, "right", "01:15")
	c.cmd("Combat", "live")
	c.checkText("Combat", 5, "right", "01:15")
	for _, money := range []int{100, 180, 180, 150} {
		c.SetGlobal("GetMoney", c.result(lua.LNumber(money)))
		c.event("PLAYER_MONEY")
	}
	db := c.GetGlobal("NSGoLedgerDB")
	if c.GetField(db, "in") != lua.LNumber(80) || c.GetField(db, "out") != lua.LNumber(30) || c.GetField(db, "n") != lua.LNumber(2) {
		t.Fatal("ledger balance or duplicate events")
	}
	c.SetGlobal("GetCoinTextureString", c.fn(func(l *lua.LState) int { l.Push(l.Get(1)); return 1 }))
	c.cmd("Ledger", "today")
	c.checkText("Ledger", 4, "right", "+50")
	c.SetGlobal("date", c.result(lua.LString("next day")))
	c.cmd("Ledger", "today")
	c.checkText("Ledger", 5, "right", "0")
	c.cmd("Ledger", "session")
	c.checkText("Ledger", 5, "right", "2")
}

func TestWhisperPrivacy(t *testing.T) {
	c, _ := moduleClient(t)
	send := func(msg string) {
		for _, f := range c.frames {
			if f.RawGetString("CHAT_MSG_WHISPER") == lua.LTrue {
				c.call(f.RawGetString("OnEvent"), f, lua.LString("CHAT_MSG_WHISPER"), lua.LString(msg), lua.LString("Ally"))
			}
		}
	}
	send("before")
	c.cmd("Whisper", "on")
	send("hello")
	c.checkText("Whisper", 2, "right", "hello")
	if c.board("Whisper").RawGetString("n") != lua.LNumber(2) {
		t.Fatal("pre-opt-in message retained")
	}
	send("again")
	c.cmd("Whisper", "senders ally")
	c.checkCount("Whisper", 2)
	c.checkText("Whisper", 2, "right", "2  ·  12:30")
	var draft string
	c.SetGlobal("ChatFrameUtil", c.fields(lua.LString("OpenChat"), c.fn(func(l *lua.LState) int { draft = l.CheckString(1); return 0 })))
	c.click(c.row("Whisper", 2))
	if draft != "/w Ally " {
		t.Fatalf("reply draft %q", draft)
	}
	c.extra("Whisper", 3)
	c.checkCount("Whisper", 1)
	c.cmd("Whisper", "off")
	send("after")
	c.cmd("Whisper", "on")
	if c.GetGlobal("NSGoWhisperDB") != lua.LNil || c.board("Whisper").RawGetString("n") != lua.LNumber(1) || c.row("Whisper", 2).RawGetString("token") != lua.LNil {
		t.Fatal("whisper retained after clear")
	}
}

func TestKeystoneAndCompare(t *testing.T) {
	c, _ := moduleClient(t)
	s := func(v string) lua.LString { return lua.LString(v) }
	n := func(v int) lua.LNumber { return lua.LNumber(v) }
	c.SetGlobal("C_MythicPlus", c.fields(s("GetRunHistory"), c.result(c.fields(n(1), c.fields(s("mapChallengeModeID"), n(10), s("level"), n(6), s("durationSec"), n(1850))))))
	c.SetGlobal("C_ChallengeMode", c.fields(
		s("IsChallengeModeActive"), c.result(lua.LTrue),
		s("GetMapUIInfo"), c.result(s("Dungeon"), n(10), n(1800)),
		s("GetActiveChallengeMapID"), c.result(n(10)),
		s("GetActiveKeystoneInfo"), c.result(n(8), c.fields(n(1), n(9))),
		s("GetAffixInfo"), c.result(s("Affix")),
		s("GetDeathCount"), c.result(n(2), n(10)),
	))
	c.SetGlobal("GetWorldElapsedTime", c.result(s("Dungeon"), n(75)))
	c.cmd("Keys", "active")
	c.checkText("Keys", 1, "right", "+8")
	c.checkText("Keys", 2, "right", "30:00")
	c.checkText("Keys", 3, "right", "01:15")
	c.checkText("Keys", 5, "right", "00:10")
	c.checkText("Keys", 6, "left", "Affix")
	c.checkText("Keys", 7, "right", "28:45")
	c.cmd("Keys", "week")
	c.checkText("Keys", 1, "right", "+6  30:50")
	runs := c.NewTable()
	for _, sec := range []int{1680, 1600, 1590} {
		runs.Append(c.fields(s("mapChallengeModeID"), n(10), s("level"), n(7), s("durationSec"), n(sec), s("completed"), lua.LBool(sec != 1590)))
	}
	c.SetField(c.GetGlobal("C_MythicPlus"), "GetRunHistory", c.result(runs))
	c.cmd("Keys", "best")
	c.checkCount("Keys", 1)
	c.checkText("Keys", 1, "right", "+7  26:40")
	c.SetField(c.GetGlobal("C_ChallengeMode"), "GetMapTable", c.result(c.list(n(10))))
	c.cmd("Keys", "key")
	c.checkText("Keys", 1, "right", "Dungeon limits · 30:00")
	c.SetGlobal("GetInventoryItemLink", c.fn(func(l *lua.LState) int {
		switch l.CheckInt(2) {
		case 11:
			l.Push(s("ring1"))
		case 12:
			l.Push(s("ring2"))
		default:
			return 0
		}
		return 1
	}))
	c.SetGlobal("C_Item", c.fields(
		s("IsEquippableItem"), c.result(lua.LTrue),
		s("GetItemInfoInstant"), c.result(n(1), s("Armor"), s("Ring"), s("INVTYPE_FINGER")),
		s("GetDetailedItemLevelInfo"), c.fn(func(l *lua.LState) int {
			l.Push(n(map[string]int{"ring1": 100, "ring2": 110, "new": 107}[l.CheckString(1)]))
			return 1
		}),
	))
	c.SetField(c.GetGlobal("C_Container"), "GetContainerItemInfo", c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) != 0 || l.CheckInt(2) != 1 {
			return 0
		}
		l.Push(c.fields(s("itemID"), n(42), s("hyperlink"), s("new"), s("stackCount"), n(1)))
		return 1
	}))
	c.cmd("Compare", "higher")
	c.checkText("Compare", 1, "right", "100 → 107  (+7)")
	c.extra("Compare", 3)
	c.checkCount("Compare", 0)
	c.extra("Compare", 2)
	c.checkCount("Compare", 1)
	c.cmd("Inventory", "gear >=107")
	c.checkCount("Inventory", 1)
	c.cmd("Inventory", "gear >=108")
	c.checkCount("Inventory", 0)
	c.SetGlobal("GetAverageItemLevel", c.result(n(110), n(105)))
	c.cmd("Stats", "weak")
	c.checkCount("Stats", 2)
	c.checkText("Stats", 1, "left", "ring1")
	c.checkText("Stats", 2, "right", "100")
	c.cmd("Compare", "lower")
	if c.board("Compare").RawGetString("n") != n(0) {
		t.Fatal("wrong comparison")
	}
}

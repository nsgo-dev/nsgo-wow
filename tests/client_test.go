package tests

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-wow/internal/pack"
	lua "github.com/yuin/gopher-lua"
)

type client struct {
	*lua.LState
	t                 *testing.T
	files             pack.Files
	frames            []*lua.LTable
	messages          []string
	cancels, starts   int
	combat            bool
	slots, durability int
}

func (c *client) fn(f lua.LGFunction) *lua.LFunction { return c.NewFunction(f) }
func (c *client) result(values ...lua.LValue) *lua.LFunction {
	return c.fn(func(l *lua.LState) int {
		for _, v := range values {
			l.Push(v)
		}
		return len(values)
	})
}
func (c *client) call(fn lua.LValue, args ...lua.LValue) {
	c.t.Helper()
	if err := c.CallByParam(lua.P{Fn: fn, Protect: true}, args...); err != nil {
		c.t.Fatal(err)
	}
}
func (c *client) load(id string) {
	ns := c.NewTable()
	for file := range strings.SplitSeq(string(c.files[id+"/"+id+".toc"]), "\n") {
		if !strings.HasSuffix(file, ".lua") {
			continue
		}
		path := id + "/" + file
		fn, err := c.Load(bytes.NewReader(c.files[path]), path)
		if err != nil {
			c.t.Fatal(err)
		}
		c.call(fn, lua.LString(id), ns)
	}
}
func (c *client) event(event string) {
	for _, f := range c.frames {
		if f.RawGetString(event) == lua.LTrue {
			c.call(f.RawGetString("OnEvent"), f, lua.LString(event))
		}
	}
	for _, f := range c.frames {
		if update := f.RawGetString("OnUpdate"); update != lua.LNil {
			c.call(update, f, lua.LNumber(1.0/60))
		}
	}
}
func (c *client) cmd(id, arg string) {
	c.t.Helper()
	fn := c.GetField(c.GetGlobal("SlashCmdList"), "NSGOWOW_NSGO"+strings.ToUpper(id))
	c.call(fn, lua.LString(arg))
}
func (c *client) mock() {
	noop := c.result()
	methods := c.NewTable()
	for _, key := range strings.Fields("SetTextInsets SetThumbTexture SetValueStep SetObeyStepOnDrag SetOrientation SetDrawLayer EnableMouseWheel SetFrameLevel SetAlpha SetTexCoord SetShadowOffset SetFontObject SetAutoFocus SetMaxLetters ClearFocus SetEnabled SetSize SetTextColor SetColorTexture SetAllPoints SetPoint SetClampedToScreen SetMovable EnableMouse RegisterForDrag SetHeight SetWidth SetFrameStrata ClearAllPoints SetStatusBarTexture SetStatusBarColor SetMinMaxValues SetScale SetFormattedText RegisterForClicks SetWordWrap SetTexture SetFont SetJustifyH") {
		methods.RawSetString(key, noop)
	}
	mt := c.NewTable()
	mt.RawSetString("__index", methods)
	object := func() *lua.LTable { f := c.NewTable(); c.SetMetatable(f, mt); return f }
	child := c.fn(func(l *lua.LState) int { l.Push(object()); return 1 })
	methods.RawSetString("UnregisterAllEvents", c.fn(func(l *lua.LState) int {
		f := l.CheckTable(1)
		f.ForEach(func(k, v lua.LValue) {
			if v == lua.LTrue && strings.ToUpper(k.String()) == k.String() {
				f.RawSet(k, lua.LNil)
			}
		})
		return 0
	}))
	methods.RawSetString("GetValue", c.fn(func(l *lua.LState) int { l.Push(l.CheckTable(1).RawGetString("value")); return 1 }))
	methods.RawSetString("SetValue", c.fn(func(l *lua.LState) int {
		f := l.CheckTable(1)
		f.RawSetString("value", l.Get(2))
		if cb := f.RawGetString("OnValueChanged"); cb != lua.LNil {
			c.call(cb, f, l.Get(2))
		}
		return 0
	}))
	methods.RawSetString("GetFrameLevel", c.result(lua.LNumber(1)))
	methods.RawSetString("SetParent", c.fn(func(l *lua.LState) int { l.CheckTable(1).RawSetString("parent", l.Get(2)); return 0 }))
	methods.RawSetString("GetParent", c.fn(func(l *lua.LState) int { l.Push(l.CheckTable(1).RawGetString("parent")); return 1 }))
	methods.RawSetString("GetText", c.fn(func(l *lua.LState) int { l.Push(l.CheckTable(1).RawGetString("text")); return 1 }))
	methods.RawSetString("SetText", c.fn(func(l *lua.LState) int { l.CheckTable(1).RawSetString("text", l.Get(2)); return 0 }))
	methods.RawSetString("CreateTexture", child)
	methods.RawSetString("CreateFontString", child)
	methods.RawSetString("GetFont", c.result(lua.LString("font")))
	methods.RawSetString("GetWidth", c.result(lua.LNumber(1440)))
	methods.RawSetString("GetHeight", c.result(lua.LNumber(900)))
	for _, key := range []string{"SetScript", "SetAttribute"} {
		methods.RawSetString(key, c.fn(func(l *lua.LState) int {
			if key == "SetAttribute" && c.combat {
				c.t.Error("combat mutation")
			}
			l.CheckTable(1).RawSet(l.Get(2), l.Get(3))
			return 0
		}))
	}
	methods.RawSetString("GetAttribute", c.fn(func(l *lua.LState) int { l.Push(l.CheckTable(1).RawGet(l.Get(2))); return 1 }))
	methods.RawSetString("UnregisterEvent", c.fn(func(l *lua.LState) int { l.CheckTable(1).RawSet(l.Get(2), lua.LNil); return 0 }))
	methods.RawSetString("RegisterEvent", c.fn(func(l *lua.LState) int { l.CheckTable(1).RawSet(l.Get(2), lua.LTrue); return 0 }))
	for _, key := range []string{"Show", "Hide", "SetShown"} {
		methods.RawSetString(key, c.fn(func(l *lua.LState) int {
			f := l.CheckTable(1)
			prev := f.RawGetString("shown")
			shown := lua.LBool(key == "Show" || key == "SetShown" && l.ToBool(2))
			f.RawSetString("shown", shown)
			if cb := f.RawGetString("OnHide"); prev == lua.LTrue && !shown && cb != lua.LNil {
				c.call(cb, f)
			}
			return 0
		}))
	}
	methods.RawSetString("IsShown", c.fn(func(l *lua.LState) int { l.Push(l.CheckTable(1).RawGetString("shown")); return 1 }))
	c.SetGlobal("GetTime", c.result(lua.LNumber(100)))
	c.SetGlobal("UISpecialFrames", c.NewTable())
	c.SetGlobal("UIParent", object())
	c.SetGlobal("SlashCmdList", c.NewTable())
	c.SetGlobal("CreateFrame", c.fn(func(l *lua.LState) int {
		f := object()
		f.RawSetString("parent", l.Get(3))
		if l.Get(2) != lua.LNil {
			l.SetGlobal(l.CheckString(2), f)
		}
		c.frames = append(c.frames, f)
		l.Push(f)
		return 1
	}))
	c.SetGlobal("geterrorhandler", c.result(c.fn(func(l *lua.LState) int { c.t.Error(l.Get(1)); return 0 })))
	c.SetGlobal("print", c.fn(func(l *lua.LState) int { c.messages = append(c.messages, l.Get(1).String()); return 0 }))
	c.SetGlobal("InCombatLockdown", c.fn(func(l *lua.LState) int { l.Push(lua.LBool(c.combat)); return 1 }))
	c.SetGlobal("RAID_CLASS_COLORS", c.NewTable())
	for _, k := range strings.Fields("IsInRaid UnitIsUnit UnitIsDeadOrGhost UnitIsGroupLeader UnitThreatSituation GetRaidTargetIndex GetReadyCheckStatus") {
		c.SetGlobal(k, c.result(lua.LNil))
	}
	for _, k := range strings.Fields("UnitExists UnitIsConnected") {
		c.SetGlobal(k, c.result(lua.LTrue))
	}
	for _, k := range strings.Fields("UnitHealth UnitHealthMax UnitPower UnitPowerMax GetFramerate") {
		c.SetGlobal(k, c.result(lua.LNumber(100)))
	}
	c.SetGlobal("GetNumGroupMembers", c.result(lua.LNumber(0)))
	c.SetGlobal("UnitClass", c.result(lua.LString("法师"), lua.LString("MAGE")))
	c.SetGlobal("UnitPowerType", c.result(lua.LNumber(0), lua.LString("MANA")))
	c.SetGlobal("UnitName", c.result(lua.LString("Player")))
	c.SetGlobal("UnitGroupRolesAssigned", c.result(lua.LString("HEALER")))
	c.SetGlobal("GetNetStats", c.result(lua.LNumber(0), lua.LNumber(0), lua.LNumber(35), lua.LNumber(50)))
	c.SetGlobal("date", c.result(lua.LString("12:30")))
	c.SetGlobal("GetInventoryItemDurability", c.fn(func(l *lua.LState) int { l.Push(lua.LNumber(c.durability)); l.Push(lua.LNumber(100)); return 2 }))
	container := c.NewTable()
	c.SetGlobal("C_Container", container)
	container.RawSetString("GetContainerNumSlots", c.result(lua.LNumber(20)))
	container.RawSetString("GetContainerNumFreeSlots", c.fn(func(l *lua.LState) int { l.Push(lua.LNumber(c.slots)); return 1 }))
	timer := c.NewTable()
	c.SetGlobal("C_Timer", timer)
	timer.RawSetString("NewTicker", c.fn(func(l *lua.LState) int {
		c.starts++
		ticker := c.NewTable()
		ticker.RawSetString("Cancel", c.fn(func(l *lua.LState) int { c.cancels++; return 0 }))
		l.Push(ticker)
		return 1
	}))
	addons := c.NewTable()
	c.SetGlobal("C_AddOns", addons)
	addons.RawSetString("LoadAddOn", c.fn(func(l *lua.LState) int { c.load(l.CheckString(1)); l.Push(lua.LTrue); return 1 }))
	spell := c.NewTable()
	spell.RawSetString("GetSpellName", c.result(lua.LString("治疗")))
	c.SetGlobal("C_Spell", spell)
	pos := c.NewTable()
	pos.RawSetString("GetX", c.result(lua.LNumber(.25)))
	pos.RawSetString("GetY", c.result(lua.LNumber(.30)))
	maps := c.NewTable()
	maps.RawSetString("GetBestMapForUnit", c.result(lua.LNumber(1)))
	maps.RawSetString("GetPlayerMapPosition", c.result(pos))
	maps.RawSetString("GetMapInfo", c.result(lua.LNil))
	c.SetGlobal("C_Map", maps)
	c.SetGlobal("GetZoneText", c.result(lua.LString("测试区")))
	c.SetGlobal("UpdateAddOnMemoryUsage", noop)
	c.SetGlobal("GetAddOnMemoryUsage", c.result(lua.LNumber(1)))
}
func TestSharedClient(t *testing.T) {
	b := builder(t)
	files, err := b.Files(b.IDs)
	if err != nil {
		t.Fatal(err)
	}
	c := &client{LState: lua.NewState(), t: t, files: files, durability: 100, slots: 10}
	defer c.Close()
	c.mock()
	c.load(pack.Runtime)
	for _, id := range b.IDs {
		c.load(id)
	}
	if len(c.frames) != 2 {
		t.Fatal("expected one dispatcher and one Cell event frame", len(c.frames))
	}
	c.event("PLAYER_LOGIN")
	if len(c.messages) != 0 || c.starts != 0 || c.GetGlobal("NSGoCell_Options") != lua.LNil || c.GetGlobal("NSGoHub_Options") != lua.LNil {
		t.Fatal("unexpected eager loading", c.messages)
	}
	c.slots = 0
	c.durability = 1
	for range 3 {
		c.event("BAG_UPDATE_DELAYED")
		c.event("UPDATE_INVENTORY_DURABILITY")
	}
	if len(c.messages) != 2 {
		t.Fatal("duplicate warnings or shared plugin globals", c.messages)
	}
	c.slots = 2
	c.event("BAG_UPDATE_DELAYED")
	c.slots = 0
	c.event("BAG_UPDATE_DELAYED")
	if len(c.messages) != 3 {
		t.Fatal(c.messages)
	}
	c.cmd("Map", " save ")
	c.cmd("Map", "show")
	if !strings.Contains(c.messages[len(c.messages)-1], "25.0, 30.0") {
		t.Fatal(c.messages)
	}
	c.cmd("Pulse", "on")
	c.cmd("Pulse", "on")
	c.cmd("Pulse", "off")
	if c.starts != 1 || c.cancels != 1 {
		t.Fatal("ticker", c.starts, c.cancels)
	}
	c.cmd("Ready", "")
	c.cmd("Gear", "")
	c.cmd("Bags", "")
	c.cmd("Cell", "bind shift1 2061")
	c.cmd("Cell", "40")
	c.cmd("Cell", "5")
	c.cmd("Cell", "live")
	c.combat = true
	c.event("PLAYER_REGEN_DISABLED")
	c.cmd("Cell", "sort")
	c.event("GROUP_ROSTER_UPDATE")
	c.combat = false
	c.event("PLAYER_REGEN_ENABLED")
	c.cmd("Hub", "")
	c.cmd("Hub", "list")
	c.cmd("Hub", "mem")
	if last := c.messages[len(c.messages)-1]; !strings.Contains(last, fmt.Sprintf("%.1f KiB", float64(len(b.IDs)+3))) {
		t.Fatal(last)
	}
}

func TestMergeAndRecover(t *testing.T) {
	b := builder(t)
	files := pack.Files{}
	// Simulate installing standalone releases in any order into one AddOns directory.
	for _, id := range []string{"NSGoHub", "NSGoBags", "NSGoGear"} {
		tree, err := b.Files([]string{id})
		if err != nil {
			t.Fatal(err)
		}
		for name, body := range tree {
			files[name] = body
		}
	}
	c := &client{LState: lua.NewState(), t: t, files: files, durability: 1}
	defer c.Close()
	c.mock()
	for _, id := range []string{pack.Runtime, "NSGoHub", "NSGoBags", "NSGoGear"} {
		c.load(id)
	}
	c.cmd("Hub", "list")
	if len(c.messages) != 2 {
		t.Fatal(c.messages)
	}
	// A failing subscriber must not swallow a later plugin's login event.
	failures := 0
	c.SetGlobal("geterrorhandler", c.result(c.fn(func(l *lua.LState) int { failures++; return 0 })))
	c.SetGlobal("C_Container", lua.LNil)
	c.event("PLAYER_LOGIN")
	if failures != 1 || len(c.messages) != 3 || !strings.Contains(c.messages[2], "durability") {
		t.Fatal(failures, c.messages)
	}
}

func TestRosterBurst(t *testing.T) {
	b := builder(t)
	files, err := b.Files([]string{"NSGoCell"})
	if err != nil {
		t.Fatal(err)
	}
	c := &client{LState: lua.NewState(), t: t, files: files}
	defer c.Close()
	c.mock()
	c.SetGlobal("IsInRaid", c.result(lua.LTrue))
	c.SetGlobal("GetNumGroupMembers", c.result(lua.LNumber(40)))
	c.SetGlobal("GetRaidRosterInfo", c.fn(func(l *lua.LState) int {
		l.Push(lua.LNil)
		l.Push(lua.LNil)
		l.Push(lua.LNumber((l.CheckInt(1)-1)/5 + 1))
		return 3
	}))
	hp, power := 0, 0
	c.SetGlobal("UnitHealth", c.fn(func(l *lua.LState) int { hp++; l.Push(lua.LNumber(42)); return 1 }))
	c.SetGlobal("UnitPower", c.fn(func(l *lua.LState) int { power++; l.Push(lua.LNumber(50)); return 1 }))
	c.load(pack.Runtime)
	c.load("NSGoCell")
	c.event("PLAYER_LOGIN")
	if hp != 40 || power != 40 {
		t.Fatal("incomplete roster", hp, power)
	}
	f := c.frames[1]
	for range 100 {
		for _, event := range []string{"UNIT_HEALTH", "UNIT_POWER_UPDATE"} {
			c.call(f.RawGetString("OnEvent"), f, lua.LString(event), lua.LString("raid40"))
		}
	}
	if hp != 40 || power != 40 {
		t.Fatal("unexpected synchronous redraw")
	}
	c.call(f.RawGetString("OnUpdate"), f)
	if hp != 41 || power != 41 || f.RawGetString("OnUpdate") != lua.LNil {
		t.Fatal("failed to coalesce", hp, power)
	}
}

func TestClientLocale(t *testing.T) {
	b := builder(t)
	files, err := b.Files(b.IDs)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ locale, override, category, help, warning string }{
		{"enUS", "", "Group", "toggle frames", "durability"},
		{"zhCN", "", "团队", "显隐", "耐久"},
		{"zhTW", "", "團隊", "顯示或隱藏", "耐久度"},
		{"deDE", "", "Group", "toggle frames", "durability"},
		{"zhCN", "enUS", "Group", "toggle frames", "durability"},
	} {
		t.Run(tc.locale+tc.override, func(t *testing.T) {
			c := &client{LState: lua.NewState(), t: t, files: files, slots: 10, durability: 1}
			defer c.Close()
			c.mock()
			c.SetGlobal("GetLocale", c.result(lua.LString(tc.locale)))
			c.load(pack.Runtime)
			db := c.NewTable()
			if tc.override != "" {
				db.RawSetString("language", lua.LString(tc.override))
			}
			c.SetGlobal("NSGoRuntimeDB", db)
			for _, id := range b.IDs {
				c.load(id)
			}
			c.event("PLAYER_LOGIN")
			if len(c.messages) != 1 || !strings.Contains(c.messages[0], tc.warning) {
				t.Fatal(c.messages)
			}
			registry := c.GetField(c.GetGlobal("NSGoWoW"), "registry")
			meta := c.GetField(registry, "NSGoCell")
			if actual := c.GetField(meta, "category").String(); actual != tc.category {
				t.Fatal(actual)
			}
			c.cmd("Cell", "help")
			if !strings.Contains(c.messages[1], tc.help) {
				t.Fatal(c.messages)
			}
			c.cmd("Cell", "40")
			c.cmd("Hub", "")
			c.cmd("Hub", "lang zhTW")
			if db.RawGetString("language").String() != "zhTW" {
				t.Fatal("override was not saved")
			}
			c.cmd("Hub", "lang auto")
			if db.RawGetString("language") != lua.LNil {
				t.Fatal("failed to restore client locale")
			}
		})
	}
}

func TestGameMenu(t *testing.T) {
	b := builder(t)
	files, err := b.Files([]string{"NSGoHub"})
	if err != nil {
		t.Fatal(err)
	}
	c := &client{LState: lua.NewState(), t: t, files: files}
	defer c.Close()
	c.mock()
	prefs := c.NewTable()
	prefs.RawSetString("layout", lua.LString("classic"))
	c.SetGlobal("NSGoRuntimeDB", prefs)
	menu := c.NewTable()
	c.SetGlobal("GameMenuFrame", menu)
	menu.RawSetString("MarkDirty", c.result())
	first := c.NewTable()
	first.RawSetString("layoutIndex", lua.LNumber(-800))
	children := c.NewTable()
	children.Append(first)
	menu.RawSetString("GetLayoutChildren", c.result(children))
	c.SetGlobal("GetLocale", c.result(lua.LString("zhCN")))
	hidden := false
	c.SetGlobal("HideUIPanel", c.fn(func(l *lua.LState) int { hidden = l.Get(1) == menu; return 0 }))
	c.load(pack.Runtime)
	c.load("NSGoHub")
	c.event("PLAYER_LOGIN")
	button := c.GetGlobal("NSGoSuiteMenuButton")
	if button == lua.LNil || c.GetField(button, "layoutIndex") != lua.LNumber(-801) || !strings.Contains(c.GetField(button, "text").String(), "NSGo 整合包") {
		t.Fatal("menu entry", button)
	}
	c.event("PLAYER_ENTERING_WORLD")
	if len(c.frames) != 2 || c.GetGlobal("NSGoHub_Options") != lua.LNil {
		t.Fatal("duplicate button or eager load")
	}
	c.combat = true
	c.call(c.GetField(button, "OnClick"), button)
	if hidden || c.GetGlobal("NSGoHub_Options") != lua.LNil {
		t.Fatal("menu action in combat")
	}
	c.combat = false
	c.call(c.GetField(button, "OnClick"), button)
	if !hidden || c.GetGlobal("NSGoHub_Options") == lua.LNil {
		t.Fatal("did not open Hub")
	}
}

func TestHubControls(t *testing.T) {
	b := builder(t)
	files, err := b.Files(b.IDs)
	if err != nil {
		t.Fatal(err)
	}
	c := &client{LState: lua.NewState(), t: t, files: files, durability: 80, slots: 4}
	defer c.Close()
	c.mock()
	c.SetGlobal("UISpecialFrames", c.NewTable())
	c.SetGlobal("AddonList", c.NewTable())
	managed := false
	c.SetGlobal("ShowUIPanel", c.fn(func(l *lua.LState) int { managed = l.Get(1) == c.GetGlobal("AddonList"); return 0 }))
	c.load(pack.Runtime)
	for _, id := range b.IDs {
		c.load(id)
	}
	c.event("PLAYER_LOGIN")
	c.cmd("Hub", "")
	find := func(field, value string) *lua.LTable {
		for _, f := range c.frames {
			if f.RawGetString("shown") == lua.LFalse {
				continue
			}
			if field == "caption" {
				if v, ok := f.RawGetString(field).(*lua.LTable); ok && v.RawGetString("text").String() == value {
					return f
				}
			} else if f.RawGetString(field).String() == value {
				return f
			}
		}
		return nil
	}
	click := func(field, value string) {
		t.Helper()
		f := find(field, value)
		if f == nil {
			t.Fatalf("missing %s %q", field, value)
		}
		c.call(f.RawGetString("OnClick"), f)
	}
	var edit *lua.LTable
	for _, f := range c.frames {
		if f.RawGetString("OnTextChanged") != lua.LNil {
			edit = f
			break
		}
	}
	if edit == nil {
		t.Fatal("missing search")
	}
	search := func(s string) {
		edit.RawSetString("text", lua.LString(s))
		c.call(edit.RawGetString("OnTextChanged"), edit)
	}
	search("/NSCELL")
	if find("id", "NSGoCell") == nil || find("id", "NSGoBags") != nil {
		t.Fatal("command filter")
	}
	search("[")
	if find("id", "NSGoCell") != nil {
		t.Fatal("literal search")
	}
	search("")
	click("section", "Group")
	if find("id", "NSGoCell") == nil || find("id", "NSGoMap") != nil {
		t.Fatal("group filter")
	}
	click("id", "NSGoCell")
	click("arg", "lock")
	if c.GetField(c.GetGlobal("NSGoCellDB"), "lock") != lua.LTrue {
		t.Fatal("lock")
	}
	c.combat = true
	click("arg", "lock")
	c.combat = false
	if c.GetField(c.GetGlobal("NSGoCellDB"), "lock") != lua.LTrue {
		t.Fatal("combat")
	}
	click("arg", "40")
	if c.GetField(c.GetGlobal("NSGoHubPanel"), "shown") != lua.LFalse || c.GetGlobal("NSGoCell_Options") == lua.LNil {
		t.Fatal("preview")
	}
	c.cmd("Cell", "live")
	c.cmd("Hub", "")
	click("section", "")
	click("id", "NSGoMap")
	click("arg", "save")
	if c.GetGlobal("NSGoMapDB") == lua.LNil {
		t.Fatal("save")
	}
	click("id", "NSGoPulse")
	click("arg", "on")
	click("arg", "off")
	if c.starts != 1 || c.cancels != 1 {
		t.Fatal("pulse")
	}
	for _, id := range []string{"NSGoBags", "NSGoGear", "NSGoReady", "memory", "home"} {
		click("id", id)
	}
	click("arg", "lang zhTW")
	if c.GetField(c.GetGlobal("NSGoRuntimeDB"), "language").String() != "zhTW" {
		t.Fatal("language")
	}
	click("section", "Combat")
	click("id", "NSGoMeter")
	click("arg", "heal")
	if c.board("Meter").RawGetString("mode").String() != "heal" || c.GetField(c.GetGlobal("NSGoHubPanel"), "shown") != lua.LFalse {
		t.Fatal("Hub launch")
	}
	c.cmd("Meter", "hide")
	c.cmd("Hub", "")
	click("section", "Daily")
	click("caption", "Next")
	if find("id", "NSGoReputation") == nil {
		t.Fatal("missing second page")
	}
	click("caption", "Next")
	if find("id", "NSGoVendor") == nil {
		t.Fatal("missing third page")
	}
	click("section", "Map")
	if find("id", "NSGoMap") == nil || find("id", "NSGoPins") == nil {
		t.Fatal("map tab")
	}
	click("caption", "What's new")
	click("arg", "@back")
	click("caption", "AddOns")
	if !managed {
		t.Fatal("native add-on manager")
	}
}

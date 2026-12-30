package tests

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func TestAtlasData(t *testing.T) {
	for _, module := range []string{"Story", "Rare"} {
		data, err := os.ReadFile("../addons/NSGo" + module + "/atlas.json")
		if err != nil {
			t.Fatal(err)
		}
		d := map[string]string{}
		if err := json.Unmarshal(data, &d); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		n := 0
		for _, key := range strings.Split(d["zones"], ",") {
			if module == "Story" {
				for _, id := range strings.Split(d["m"+key], ",") {
					index, err := strconv.Atoi(id)
					if err != nil || seen[id] || !strings.Contains(d[fmt.Sprintf("q%d", index/100)], "\n"+id+"|") {
						t.Fatal(key, id)
					}
					seen[id] = true
					n++
				}
			} else {
				for _, record := range strings.Split(strings.TrimSpace(d["m"+key]), "\n") {
					fields := strings.Split(record, "|")
					if len(fields) != 7 {
						t.Fatal(record)
					}
					for _, s := range fields[3:5] {
						v, err := strconv.ParseFloat(s, 64)
						if err != nil || v <= 0 || v >= 100 {
							t.Fatal(record)
						}
					}
					n++
				}
			}
		}
		if n < 300 || strconv.Itoa(n) != d["count"] || !strings.Contains(d["credit"], "CC BY-SA") {
			t.Fatal(module, n)
		}
	}
}
func TestAtlasBrowseAndNavigate(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	c.SetField(c.GetGlobal("C_Map"), "GetBestMapForUnit", c.result(n(37)))
	c.SetField(c.GetGlobal("C_Map"), "CanSetUserWaypointOnMap", c.result(lua.LTrue))
	var point string
	c.SetGlobal("UiMapPoint", c.fields(s("CreateFromCoordinates"), c.fn(func(l *lua.LState) int {
		point = fmt.Sprintf("%d %.2f %.2f", l.CheckInt(1), 100*l.CheckNumber(2), 100*l.CheckNumber(3))
		l.Push(lua.LString(point))
		return 1
	})))
	c.SetField(c.GetGlobal("C_Map"), "SetUserWaypoint", c.result())
	c.SetGlobal("C_SuperTrack", c.fields(s("SetSuperTrackedUserWaypoint"), c.result()))
	c.cmd("Story", "atlas 11")
	c.checkText("Story", 1, "left", "Riverpaw Gnoll Bounty")
	c.click(c.row("Story", 3))
	if point != "37 24.30 74.60" {
		t.Fatal(point)
	}
	c.extra("Story", 2)
	c.click(c.row("Story", 1))
	c.editText(c.board("Story").RawGetString("edit"), "Riverpaw Gnoll Bounty")
	c.checkCount("Story", 1)
	c.click(c.row("Story", 1))
	c.checkText("Story", 1, "left", "Riverpaw Gnoll Bounty")
	c.cmd("Story", "hide")
	c.cmd("Rare", "atlas 2395")
	c.checkCount("Rare", 15)
	c.checkText("Rare", 1, "left", "Warden of Weeds")
	c.click(c.row("Rare", 1))
	if point != "2395 51.84 74.07" {
		t.Fatal(point)
	}
	c.extra("Rare", 2)
	c.checkCount("Rare", 34)
	c.extra("Rare", 3)
	c.checkCount("Rare", 0)
	c.cmd("Rare", "hide")
}
func TestGuideAndAttempts(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	tier := 1
	c.SetGlobal("EJ_GetCurrentTier", c.fn(func(l *lua.LState) int { l.Push(n(tier)); return 1 }))
	c.SetGlobal("EJ_GetNumTiers", c.result(n(2)))
	c.SetGlobal("EJ_GetTierInfo", c.result(s("Realm")))
	c.SetGlobal("EJ_SelectTier", c.fn(func(l *lua.LState) int { tier = l.CheckInt(1); return 0 }))
	c.SetGlobal("EJ_GetInstanceByIndex", c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) > 1 {
			return 0
		}
		l.Push(n(7))
		l.Push(s("Tower"))
		return 2
	}))
	selected := 0
	c.SetGlobal("EJ_GetCurrentInstance", c.result(n(17)))
	c.SetGlobal("EJ_SelectInstance", c.fn(func(l *lua.LState) int { selected = l.CheckInt(1); return 0 }))
	c.SetGlobal("EJ_GetEncounterInfoByIndex", c.fn(func(l *lua.LState) int {
		if selected != 7 {
			return 0
		}
		if l.CheckInt(1) > 1 {
			return 0
		}
		l.Push(s("Lord"))
		l.Push(s("story"))
		l.Push(n(10))
		l.Push(n(20))
		return 4
	}))
	api := c.fields(s("GetSectionInfo"), c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) == 20 {
			l.Push(c.fields(s("title"), s("Phase"), s("firstChildSectionID"), n(21)))
		} else {
			l.Push(c.fields(s("title"), s("Bolt"), s("spellID"), n(13), s("siblingSectionID"), n(20)))
		}
		return 1
	}), s("GetSectionIconFlags"), c.fn(func(l *lua.LState) int {
		if l.CheckInt(1) == 21 {
			l.Push(c.list(n(6)))
			return 1
		}
		return 0
	}))
	c.SetGlobal("C_EncounterJournal", api)
	c.cmd("Encounter", "guide")
	c.click(c.row("Encounter", 1))
	c.click(c.row("Encounter", 1))
	c.checkCount("Encounter", 2)
	c.extra("Encounter", 2)
	c.checkCount("Encounter", 1)
	c.checkText("Encounter", 1, "left", "Bolt")
	c.click(c.row("Encounter", 1))
	c.extra("Encounter", 3)
	c.checkCount("Encounter", 1)
	if tier != 1 || selected != 17 {
		t.Fatal("journal tier leaked")
	}
	c.event("ENCOUNTER_START")
	for _, f := range c.frames {
		if f.RawGetString("ENCOUNTER_END") == lua.LTrue {
			c.call(f.RawGetString("OnEvent"), f, s("ENCOUNTER_END"), n(111), s("Lord"), n(7), n(5), n(1))
		}
	}
	c.cmd("Encounter", "attempts")
	c.checkText("Encounter", 1, "left", "Kill · Lord")
}

func TestMapPreviewAndReuse(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	methods := c.GetField(c.GetMetatable(c.GetGlobal("UIParent")), "__index")
	c.SetField(methods, "GetLeft", c.result(n(500)))
	c.SetField(methods, "GetRight", c.result(n(876)))
	api := c.GetGlobal("C_Map")
	c.SetField(api, "GetMapArtLayers", c.result(c.list(c.fields(s("layerWidth"), n(3840), s("layerHeight"), n(2560), s("tileWidth"), n(256), s("tileHeight"), n(256)))))
	textures := c.NewTable()
	for i := 1; i <= 150; i++ {
		textures.Append(n(i))
	}
	c.SetField(api, "GetMapArtLayerTextures", c.result(textures))
	c.cmd("Rare", "atlas 2395")
	b := c.board("Rare")
	m := b.RawGetString("atlasView").(*lua.LTable)
	pins := m.RawGetString("pins").(*lua.LTable)
	if pins.Len() != 9 || m.RawGetString("tiles").(*lua.LTable).Len() != 150 || m.RawGetString("map") != n(2395) {
		t.Fatal("preview tiles")
	}
	c.click(b.RawGetString("next"))
	if c.GetField(pins.RawGetInt(7), "shown") != lua.LFalse {
		t.Fatal("unfiltered pins")
	}
	c.cmd("Rare", "hide")
	c.cmd("Story", "atlas 11")
	if m.RawGetString("map") != n(37) || c.GetField(pins.RawGetInt(3), "shown") != lua.LFalse {
		t.Fatal("same-location map pins or wrong zone")
	}
	c.cmd("Story", "hide")
	if m.RawGetString("shown") != lua.LFalse || c.GetField(pins.RawGetInt(1), "ownerID") != lua.LNil {
		t.Fatal("released pin")
	}
	tasks := c.NewTable()
	for i := 1; i <= 9; i++ {
		tasks.Append(c.fields(s("questID"), n(i), s("x"), n(float64(i)*.001), s("y"), n(.01)))
	}
	c.SetGlobal("C_TaskQuest", c.fields(s("GetQuestsOnMap"), c.result(tasks), s("GetQuestInfoByQuestID"), c.result(s("Q")), s("GetQuestTimeLeftMinutes"), c.result(n(12))))
	c.SetGlobal("C_QuestLog", c.NewTable())
	c.SetField(api, "GetBestMapForUnit", c.result(n(2395)))
	c.cmd("World", "zone")
	c.checkCount("World", 9)
	for i := 1; i <= 9; i++ {
		a := pins.RawGetInt(i)
		if c.GetField(a, "x") != n(float64(i)*.001) {
			t.Fatal("moved target")
		}
		for j := 1; j < i; j++ {
			b := pins.RawGetInt(j)
			diff := func(k string) float64 { return math.Abs(float64(c.GetField(a, k).(n) - c.GetField(b, k).(n))) }
			if diff("px") < 21 && diff("py") < 21 {
				t.Fatal("overlap", i, j)
			}
		}
	}
}

func TestSaveSetRevalidates(t *testing.T) {
	c, _ := moduleClient(t)
	type s = lua.LString
	type n = lua.LNumber
	made := 0
	api := c.fields(s("GetEquipmentSetIDs"), c.result(c.list(n(4))), s("GetEquipmentSetInfo"), c.result(s("NSGo 01")), s("CreateEquipmentSet"), c.fn(func(l *lua.LState) int {
		if l.CheckInt(2) != 6016 {
			t.Fatal("missing main hand icon")
		}
		if l.CheckString(1) != "NSGo 02" {
			t.Fatal("overwriting existing set")
		}
		made++
		return 0
	}))
	c.SetGlobal("C_EquipmentSet", api)
	c.SetGlobal("GetInventoryItemLink", c.result(s("A")))
	c.SetGlobal("GetInventoryItemTexture", c.fn(func(l *lua.LState) int { l.Push(n(6000 + l.CheckInt(2))); return 1 }))
	c.cmd("Sets", "save")
	click := func() { c.click(c.row("Sets", 1)) }
	c.checkText("Sets", 1, "right", "NSGo 02")
	click()
	c.SetGlobal("GetInventoryItemLink", c.result(s("B")))
	click()
	c.SetGlobal("GetTime", c.result(n(109)))
	click()
	if made != 0 {
		t.Fatal("stale confirmation")
	}
	click()
	if made != 1 {
		t.Fatal("did not create")
	}
}

func TestTacticsCard(t *testing.T) {
	c, _ := moduleClient(t)
	c.cmd("Encounter", "plan")
	c.checkCount("Encounter", 14)
	c.extra("Encounter", 3)
	c.checkCount("Encounter", 4)
	c.click(c.row("Encounter", 2))
	c.checkText("Encounter", 1, "left", "Thormbelan")
	c.extra("Encounter", 2)
	widget := c.GetField(c.GetField(c.GetField(c.GetGlobal("NSGoWoW"), "registry"), "NSGoEncounter"), "widget")
	if c.GetField(widget, "bossID") != lua.LNumber(12) || c.GetField(widget, "shown") != lua.LTrue {
		t.Fatal("floating plan")
	}
	c.extra("Encounter", 2)
	c.extra("Encounter", 1)
	c.checkCount("Encounter", 4)
	c.cmd("Encounter", "hide")
	c.cmd("Encounter", "plan")
	c.checkCount("Encounter", 14)
	if c.GetField(widget, "shown") != lua.LFalse {
		t.Fatal("card remained visible")
	}
}

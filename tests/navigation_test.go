package tests

import (
	"fmt"
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func (c *client) editText(edit lua.LValue, text string) {
	c.SetField(edit, "text", lua.LString(text))
	c.call(c.GetField(edit, "OnTextChanged"), edit)
}

func TestSuiteCheck(t *testing.T) {
	c, builder := moduleClient(t)
	panels := 0
	for _, id := range builder.IDs {
		if len(builder.Addons[id].Modes) > 0 {
			panels++
		}
	}
	check := func(opened, skipped, failed int) {
		t.Helper()
		c.cmd("Hub", "check")
		result := c.GetField(c.GetGlobal("NSGoRuntimeDB"), "lastCheck")
		for key, want := range map[string]int{"registered": len(builder.IDs), "opened": opened, "skipped": skipped, "errors": failed} {
			if got := c.GetField(result, key); got != lua.LNumber(want) {
				t.Fatalf("%s = %v want %d, messages %v", key, got, want, c.messages)
			}
		}
	}
	check(panels, 0, 0)
	if c.starts != c.cancels {
		t.Fatal("check leaked timers")
	}
	c.cmd("Bridge", "catalog /nsmeter")
	b := c.board("Bridge")
	check(panels-1, 1, 0)
	if b != c.board("Bridge") || b.RawGetString("query").String() != "/nsmeter" {
		t.Fatal("interrupted an existing window")
	}
	c.cmd("Bridge", "hide")
	db := c.GetGlobal("NSGoRuntimeDB")
	report := c.GetField(db, "lastCheck")
	c.combat = true
	c.cmd("Hub", "check")
	if c.GetField(db, "lastCheck") != report {
		t.Fatal("ran in combat")
	}
	c.combat = false
	c.SetField(c.GetGlobal("SlashCmdList"), "NSGOWOW_NSGOSETS", lua.LNil)
	c.cmd("Hub", "check")
	failed := c.GetField(c.GetField(db, "lastCheck"), "failed").(*lua.LTable)
	if failed.Len() != 1 || failed.RawGetInt(1).String() != "NSGoSets" {
		t.Fatal("did not identify broken command")
	}
}

func TestEveryToolSearch(t *testing.T) {
	c, s := moduleClient(t)
	local := 0
	for _, id := range s.IDs {
		if len(s.Addons[id].Modes) == 0 {
			continue
		}
		name := strings.TrimPrefix(id, "NSGo")
		c.cmd(name, "")
		b := c.board(name)
		if b.RawGetString("filter") == lua.LNil {
			local++
		}
		n := b.RawGetString("n")
		c.editText(b.RawGetString("edit"), "[[test%")
		if b.RawGetString("filter") == lua.LNil && (b.RawGetString("query").String() != "" || b.RawGetString("n") != lua.LNumber(0)) {
			t.Fatalf("command or non-literal search %s", id)
		}
		c.editText(b.RawGetString("edit"), "")
		if b.RawGetString("n") != n || c.GetField(b.RawGetString("total"), "text").String() != n.String() {
			t.Fatal("count after reset", id)
		}
		c.cmd(name, "hide")
		if b.RawGetString("find") != lua.LNil || b.RawGetString("confirm") != lua.LNil {
			t.Fatal("state retained", id)
		}
	}
	if local != 22 {
		t.Fatal(local)
	}
}

func TestPagingConfirmationAndDetail(t *testing.T) {
	c, _ := moduleClient(t)
	ids := c.NewTable()
	for i := 1; i <= 20; i++ {
		ids.Append(lua.LNumber(i))
	}
	used := 0
	c.SetGlobal("C_EquipmentSet", c.fields(lua.LString("GetEquipmentSetIDs"), c.result(ids), lua.LString("GetEquipmentSetInfo"), c.fn(func(l *lua.LState) int {
		id := l.CheckInt(1)
		for _, value := range []lua.LValue{lua.LString(fmt.Sprintf("Gear [%d]", id)), lua.LNumber(id + 500), lua.LNumber(id), lua.LFalse, lua.LNumber(15), lua.LNumber(12), lua.LNumber(3), lua.LNumber(0), lua.LNumber(0)} {
			l.Push(value)
		}
		return 9
	}), lua.LString("UseEquipmentSet"), c.fn(func(l *lua.LState) int { used++; l.Push(lua.LTrue); return 1 })))
	c.cmd("Sets", "equip")
	b := c.board("Sets")
	r := c.row("Sets", 1)
	c.click(r)
	c.click(b.RawGetString("next"))
	c.call(b.RawGetString("OnMouseWheel"), b, lua.LNumber(1))
	c.click(r)
	if used != 0 {
		t.Fatal("paging must cancel confirmation")
	}
	c.event("PLAYER_REGEN_DISABLED")
	c.click(r)
	if used != 0 {
		t.Fatal("combat must cancel confirmation")
	}
	c.editText(b.RawGetString("edit"), "gEAR [13]")
	c.checkCount("Sets", 1)
	if r.RawGetString("token") != lua.LNumber(13) {
		t.Fatal("wrong row action after filtering")
	}
	var owner lua.LValue
	var label string
	c.SetGlobal("GameTooltip", c.fields(lua.LString("SetOwner"), c.fn(func(l *lua.LState) int { owner = l.Get(2); return 0 }), lua.LString("SetText"), c.fn(func(l *lua.LState) int { label = l.Get(2).String(); return 0 }), lua.LString("IsOwned"), c.fn(func(l *lua.LState) int { l.Push(lua.LBool(l.Get(2) == owner)); return 1 }), lua.LString("AddLine"), c.result(), lua.LString("Show"), c.result(), lua.LString("Hide"), c.fn(func(l *lua.LState) int { owner = nil; return 0 })))
	c.call(r.RawGetString("OnEnter"), r)
	if owner != r || label != "Gear [13]" {
		t.Fatal("detail", label)
	}
	c.cmd("Sets", "hide")
	if owner != nil {
		t.Fatal("orphan tooltip")
	}
}

func TestHubActionsBothLayouts(t *testing.T) {
	c, _ := moduleClient(t)
	for _, layout := range []string{"classic", "dark"} {
		root := "NSGoHubPanel"
		if layout == "dark" {
			root = "NSGoHubDarkPanel"
		}
		c.cmd("Hub", layout)
		open := func(id string) {
			c.editText(c.GetField(c.GetGlobal(root), "hub_search"), "NSGo"+id)
			c.click(c.child(root, "id", "NSGo"+id))
		}
		run := func(arg string) { c.click(c.child(root, "arg", arg)) }
		open("Slots")
		run("bar")
		if c.board("Slots").RawGetString("mode") != lua.LString("bar") {
			t.Fatal("fifth mode hidden", layout)
		}
		c.cmd("Slots", "hide")
		for id, limit := range map[string]int{"Bags": 5, "Gear": 20} {
			open(id)
			run("off")
			db := c.GetGlobal("NSGo" + id + "DB")
			if c.GetField(db, "threshold") != lua.LNumber(0) {
				t.Fatal("alert not disabled")
			}
			run("default")
			if c.GetField(db, "threshold") != lua.LNumber(limit) {
				t.Fatal("threshold reset", id)
			}
		}
		open("Map")
		run("save")
		mark := c.GetGlobal("NSGoMapDB")
		run("clear")
		run("undo")
		if mark == lua.LNil || c.GetGlobal("NSGoMapDB") != mark {
			t.Fatal("undo lost location")
		}
		open("Pulse")
		run("on")
		run("off")
		starts := c.starts
		run("clear")
		run("stats")
		if c.starts != starts || !strings.Contains(c.messages[len(c.messages)-1], "sampling") {
			t.Fatal("clear started disabled bar")
		}
		c.SetGlobal("GetReadyCheckStatus", c.result(lua.LString("waiting")))
		c.event("READY_CHECK")
		c.SetGlobal("GetReadyCheckStatus", c.result(lua.LNil))
		open("Ready")
		run("")
		c.event("READY_CHECK_FINISHED")
		run("@refresh")
		lines := c.GetField(c.GetGlobal(root), "hub_lines").(*lua.LTable)
		if c.GetField(c.GetField(lines.RawGetInt(2), "value"), "text").String() != "0   /   0   /   1" {
			t.Fatal("report overwrote snapshot")
		}
		c.event("GROUP_ROSTER_UPDATE")
		run("@refresh")
		if c.GetField(c.GetField(lines.RawGetInt(2), "value"), "shown") != lua.LFalse {
			t.Fatal("stale snapshot")
		}
	}
}

// Record the actual widget geometry emitted by the packaged adapters.
// Coordinates are relative to the panel's top left in both Hub layouts.
func TestLocalizedPanelGeometry(t *testing.T) {
	s := builder(t)
	files, err := s.Files(s.IDs)
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"enUS", "zhCN", "zhTW"} {
		t.Run(lang, func(t *testing.T) {
			c := &client{t: t, LState: lua.NewState(), files: files, slots: 10, durability: 100}
			defer c.Close()
			c.mock()
			type rect struct{ x, y, w, h float64 }
			boxes := map[lua.LValue]*rect{}
			methods := c.GetField(c.GetMetatable(c.GetGlobal("UIParent")), "__index")
			for _, name := range []string{"SetPoint", "SetSize", "SetWidth", "SetHeight"} {
				c.SetField(methods, name, c.fn(func(l *lua.LState) int {
					widget := l.Get(1)
					if boxes[widget] == nil {
						boxes[widget] = &rect{}
					}
					r := boxes[widget]
					switch name {
					case "SetPoint":
						if l.Get(2).String() == "TOPLEFT" && l.GetTop() >= 4 {
							r.x = float64(lua.LVAsNumber(l.Get(-2)))
							r.y = -float64(lua.LVAsNumber(l.Get(-1)))
						}
					case "SetSize":
						r.w = float64(l.CheckNumber(2))
						r.h = float64(l.CheckNumber(3))
					case "SetWidth":
						r.w = float64(l.CheckNumber(2))
					case "SetHeight":
						r.h = float64(l.CheckNumber(2))
					}
					return 0
				}))
			}
			check := func(id string, root lua.LValue, components []lua.LValue) {
				t.Helper()
				parent := boxes[root]
				for i, widget := range components {
					a := boxes[widget]
					if a == nil || a.w <= 0 || a.h <= 0 || a.x < 0 || a.y < 0 || a.x+a.w > parent.w || a.y+a.h > parent.h {
						t.Fatalf("%s widget %d outside %v at %v", id, i, parent, a)
					}
					for j, other := range components[:i] {
						b := boxes[other]
						if a.x < b.x+b.w && a.x+a.w > b.x && a.y < b.y+b.h && a.y+a.h > b.y {
							t.Fatalf("%s widgets %d and %d overlap %v %v", id, i, j, a, b)
						}
					}
				}
			}
			c.SetGlobal("GetLocale", c.result(lua.LString(lang)))
			c.load("NSGoRuntime")
			for _, id := range s.IDs {
				c.load(id)
			}
			c.event("PLAYER_LOGIN")
			refresh := map[string]string{"zhCN": "刷新", "zhTW": "重新整理", "enUS": "Refresh"}[lang]
			modes := 0
			for _, id := range s.IDs {
				name := strings.TrimPrefix(id, "NSGo")
				for _, mode := range s.Addons[id].Modes {
					c.cmd(name, mode)
					b := c.board(name)
					if label := c.GetField(c.GetField(b.RawGetString("reload"), "label"), "text").String(); !strings.HasSuffix(label, refresh) {
						t.Fatalf("%s missing refresh label: %s", id, label)
					}
					inspect := func(stage string) {
						t.Helper()
						var widgets []lua.LValue
						for _, key := range []string{"title", "total", "compact", "close", "prev", "pager", "next", "reload", "edit", "clearFind", "extras", "empty", "seal", "subhead", "columnA", "columnB", "findToggle", "opPanel", "slotGrid"} {
							node := b.RawGetString(key)
							if node != lua.LNil && c.GetField(node, "shown") == lua.LTrue {
								widgets = append(widgets, node)
							}
						}
						for _, key := range []string{"modes", "rows"} {
							b.RawGetString(key).(*lua.LTable).ForEach(func(k, v lua.LValue) {
								if c.GetField(v, "shown") == lua.LTrue {
									widgets = append(widgets, v)
								}
							})
						}
						check(id+" "+mode+" "+stage, b, widgets)
						b.RawGetString("rows").(*lua.LTable).ForEach(func(k, v lua.LValue) {
							if c.GetField(v, "shown") != lua.LTrue {
								return
							}
							children := []lua.LValue{c.GetField(v, "left"), c.GetField(v, "right")}
							for _, f := range []string{"icon", "quantity", "sender"} {
								child := c.GetField(v, f)
								if child != lua.LNil && c.GetField(child, "shown") == lua.LTrue {
									children = append(children, child)
								}
							}
							check(id+" "+mode+" "+stage+" row "+k.String(), v, children)
						})
					}
					inspect("native")
					// Exercise full-page geometry even for tools without game data.
					if mode == s.Addons[id].Modes[0] && b.RawGetString("limit") == lua.LNumber(9) {
						render := b.RawGetString("render")
						b.RawSetString("render", c.fn(func(l *lua.LState) int {
							if name == "Mail" {
								b.RawSetString("mailHasData", lua.LTrue)
								b.RawSetString("mailCounts", c.list(lua.LNumber(10), lua.LNumber(2), lua.LNumber(1), lua.LNumber(0)))
								b.RawSetString("mailSenders", c.list(lua.LString("Sender")))
							}
							for i := 1; i <= 10; i++ {
								c.call(b.RawGetString("row"), lua.LString("Entry"), lua.LString("value"), lua.LNumber(i))
								c.call(b.RawGetString("icon"), lua.LNumber(123))
							}
							return 0
						}))
						c.click(b.RawGetString("reload"))
						inspect("full")
						c.click(b.RawGetString("compact"))
						inspect("compact")
						c.click(b.RawGetString("compact"))
						c.click(b.RawGetString("next"))
						inspect("last")
						b.RawSetString("render", render)
					}
					modes++
				}
				if len(s.Addons[id].Modes) > 0 {
					c.cmd(name, "hide")
				}
			}
			t.Logf("%d modes", modes)
			for _, layout := range []string{"classic", "dark"} {
				c.cmd("Hub", layout)
				panel := "NSGoHubPanel"
				if layout == "dark" {
					panel = "NSGoHubDarkPanel"
				}
				root := c.GetGlobal(panel)
				for _, id := range s.IDs {
					key := id
					if id == "NSGoHub" {
						key = "home"
						id = "/nswow"
					}
					c.editText(c.GetField(root, "hub_search"), id)
					c.click(c.child(panel, "id", key))
					var widgets []lua.LValue
					for _, group := range []string{"hub_controls", "hub_lines"} {
						c.GetField(root, group).(*lua.LTable).ForEach(func(k, v lua.LValue) {
							if group == "hub_lines" {
								v = c.GetField(v, "bg")
							}
							if c.GetField(v, "shown") == lua.LTrue {
								widgets = append(widgets, v)
							}
						})
					}
					check(layout+" "+key, root, widgets)
				}
			}
		})
	}
}

package tests

import (
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func (c *client) filterHub(panel, query string) {
	edit := c.GetField(c.GetGlobal(panel), "hub_search")
	c.SetField(edit, "text", lua.LString(query))
	c.call(c.GetField(edit, "OnTextChanged"), edit)
}

func (c *client) hubValue(panel string, n int) string {
	line := c.GetField(c.GetGlobal(panel), "hub_lines").(*lua.LTable).RawGetInt(n)
	return c.GetField(c.GetField(line, "value"), "text").String()
}

func TestHubNoResults(t *testing.T) {
	c, _ := moduleClient(t)
	c.cmd("Hub", "classic")
	for _, p := range []string{"NSGoHubPanel", "NSGoHubDarkPanel"} {
		c.click(c.child(p, "section", "Group"))
		c.filterHub(p, "nothing [")
		if c.GetField(c.GetField(c.GetGlobal(p), "hub_heading"), "text").String() != "No matches" {
			t.Fatal("unrelated settings shown for an empty result")
		}
		c.click(c.child(p, "arg", "@reset"))
		c.child(p, "id", "home")
		c.filterHub(p, "  /NSMETER HEAL  ")
		c.child(p, "id", "NSGoMeter")
		c.filterHub(p, "Interrupts")
		c.child(p, "id", "NSGoMeter")
		c.filterHub(p, "")
		c.cmd("Hub", "dark")
	}
}

func TestHubToolState(t *testing.T) {
	c, _ := moduleClient(t)
	c.cmd("Hub", "dark")
	const dark, grid = "NSGoHubDarkPanel", "NSGoHubPanel"
	c.filterHub(dark, "/nsmeter")
	c.cmd("Meter", "heal")
	if c.hubValue(dark, 3) != "Healing" {
		t.Fatal("did not follow a slash command")
	}
	c.cmd("Hub", "classic")
	if c.hubValue(grid, 2) != "Healing" {
		t.Fatal("missing classic mode")
	}
	tabs := c.board("Meter").RawGetString("modes").(*lua.LTable)
	c.click(tabs.RawGetInt(3))
	if c.hubValue(grid, 2) != "Interrupts" {
		t.Fatal("did not follow a tool tab")
	}
	c.click(c.child(grid, "arg", "hide"))
	if c.hubValue(grid, 2) != "Closed" || c.GetField(c.GetField(c.GetGlobal(grid), "hub_controls").(*lua.LTable).RawGetInt(9), "shown") != lua.LFalse {
		t.Fatal("closed tool still shown as active")
	}
}

func TestHubCombatDismiss(t *testing.T) {
	c, _ := moduleClient(t)
	for layout, name := range map[string]string{"classic": "NSGoHubPanel", "dark": "NSGoHubDarkPanel"} {
		c.cmd("Hub", layout)
		c.combat = true
		c.event("PLAYER_REGEN_DISABLED")
		if c.GetField(c.GetGlobal(name), "shown") != lua.LFalse {
			t.Fatal("panel obscures combat", layout)
		}
		c.combat = false
		c.event("PLAYER_REGEN_ENABLED")
		if c.GetField(c.GetGlobal(name), "shown") != lua.LFalse {
			t.Fatal("unexpected reopen", layout)
		}
	}
}

func TestHubDurability(t *testing.T) {
	c, _ := moduleClient(t)
	c.cmd("Hub", "classic")
	const panel = "NSGoHubPanel"
	c.click(c.child(panel, "id", "NSGoGear"))
	c.durability = 17
	c.click(c.child(panel, "arg", "@refresh"))
	if c.hubValue(panel, 1) != "17%" {
		t.Fatal("refresh did not show the lowest durability")
	}
	c.SetGlobal("GetInventoryItemDurability", c.result(lua.LNil))
	c.click(c.child(panel, "arg", "@refresh"))
	if c.hubValue(panel, 1) != "—" {
		t.Fatal("no equipment retained stale reading")
	}
}

func TestHubSearchAfterRegistration(t *testing.T) {
	s := builder(t)
	files, err := s.Files([]string{"NSGoHub", "NSGoMeter"})
	if err != nil {
		t.Fatal(err)
	}
	c := &client{LState: lua.NewState(), t: t, files: files}
	defer c.Close()
	c.mock()
	c.SetGlobal("GetLocale", c.result(lua.LString("zhTW")))
	c.load("NSGoRuntime")
	c.load("NSGoHub")
	c.cmd("Hub", "classic")
	const panel = "NSGoHubPanel"
	c.filterHub(panel, "斷法")
	if c.GetField(c.GetField(c.GetGlobal(panel), "hub_empty"), "shown") != lua.LTrue {
		t.Fatal("unexpected match before a module registered")
	}
	c.cmd("Hub", "")
	c.load("NSGoMeter")
	c.cmd("Hub", "")
	c.child(panel, "id", "NSGoMeter")
	c.child(panel, "arg", "interrupt")
}

// The classic layout stacks fields above a two-column button grid. Verify
// placement using the actual sizes and offsets emitted for the game client.
func TestHubClassicBounds(t *testing.T) {
	c, suite := moduleClient(t)
	type span struct{ y, h float64 }
	positions := make(map[*lua.LTable]span)
	methods := c.GetField(c.GetMetatable(c.GetGlobal("UIParent")), "__index")
	for _, name := range []string{"SetSize", "SetPoint"} {
		c.SetField(methods, name, c.fn(func(l *lua.LState) int {
			f := l.CheckTable(1)
			s := positions[f]
			if name == "SetSize" {
				s.h = float64(l.ToNumber(3))
			} else if l.Get(2).String() == "TOPLEFT" {
				s.y = -float64(l.ToNumber(6))
			}
			positions[f] = s
			return 0
		}))
	}
	c.cmd("Hub", "classic")
	const panel = "NSGoHubPanel"
	root := c.GetGlobal(panel)
	lines := c.GetField(root, "hub_lines").(*lua.LTable)
	controls := c.GetField(root, "hub_controls").(*lua.LTable)
	for _, id := range suite.IDs {
		if id == "NSGoHub" {
			continue
		}
		c.filterHub(panel, id)
		c.click(c.child(panel, "id", id))
		bottom := 0.0
		for i := 1; i <= 3; i++ {
			value := c.GetField(lines.RawGetInt(i), "value").(*lua.LTable)
			if value.RawGetString("shown") == lua.LTrue {
				s := positions[value]
				bottom = max(bottom, s.y+s.h)
			}
		}
		for i := 1; i <= 12; i++ {
			b := controls.RawGetInt(i).(*lua.LTable)
			if b.RawGetString("shown") != lua.LTrue {
				continue
			}
			s := positions[b]
			if s.y < bottom || s.y+s.h > 543 || s.h == 0 {
				t.Fatalf("%s button %d spans %.0f..%.0f, safe range %.0f..543", id, i, s.y, s.y+s.h, bottom)
			}
		}
	}
}

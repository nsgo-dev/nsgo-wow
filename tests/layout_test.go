package tests

import (
	"testing"

	"github.com/nsgo-dev/nsgo-wow/internal/pack"
	lua "github.com/yuin/gopher-lua"
)

func (c *client) child(parent, key, value string) *lua.LTable {
	c.t.Helper()
	for _, b := range c.frames {
		if b.RawGetString("parent") == c.GetGlobal(parent) && b.RawGetString("shown") != lua.LFalse && b.RawGetString(key).String() == value {
			return b
		}
	}
	c.t.Fatalf("no visible %s=%q in %s", key, value, parent)
	return nil
}

func TestLayoutOnboarding(t *testing.T) {
	c, s := moduleClient(t)
	c.combat = true
	c.event("PLAYER_ENTERING_WORLD")
	if c.GetGlobal("NSGoHub_Options") != lua.LNil {
		t.Fatal("opened during combat")
	}
	c.combat = false
	c.event("PLAYER_REGEN_ENABLED")
	setup := c.GetGlobal("NSGoHubSetup")
	if c.GetField(setup, "shown") != lua.LTrue || c.GetGlobal("NSGoHubPanel") != lua.LNil || c.GetGlobal("NSGoHubDarkPanel") != lua.LNil {
		t.Fatal("expected only the initial choice")
	}
	c.combat = true
	c.event("PLAYER_REGEN_DISABLED")
	if c.GetField(setup, "shown") != lua.LFalse {
		t.Fatal("setup stayed open in combat")
	}
	c.combat = false
	c.event("PLAYER_REGEN_ENABLED")
	if c.GetField(setup, "shown") != lua.LTrue {
		t.Fatal("setup failed to resume")
	}
	c.click(c.GetField(setup, "dismiss"))
	c.event("PLAYER_ENTERING_WORLD")
	if c.GetField(setup, "shown") != lua.LFalse || c.GetGlobal("NSGoRuntimeDB") != lua.LNil {
		t.Fatal("dismissed setup repeated or saved")
	}
	c.cmd("Hub", "setup")
	c.click(c.GetField(setup, "dark"))
	db := c.GetGlobal("NSGoRuntimeDB")
	if c.GetField(db, "layout").String() != "dark" || c.GetField(setup, "shown") != lua.LFalse || c.GetGlobal("NSGoHubPanel") != lua.LNil {
		t.Fatal("unexpected layout")
	}
	// Carry saved preferences into a new client and check the cold startup path.
	files, err := s.Files([]string{"NSGoHub"})
	if err != nil {
		t.Fatal(err)
	}
	fresh := &client{LState: lua.NewState(), t: t, files: files}
	defer fresh.Close()
	fresh.mock()
	fresh.SetGlobal("NSGoRuntimeDB", fresh.fields(lua.LString("layout"), c.GetField(db, "layout"), lua.LString("language"), lua.LString("zhTW")))
	fresh.load(pack.Runtime)
	fresh.load("NSGoHub")
	fresh.event("PLAYER_LOGIN")
	fresh.event("PLAYER_ENTERING_WORLD")
	if fresh.GetGlobal("NSGoHub_Options") != lua.LNil {
		t.Fatal("preferences failed to suppress setup")
	}
	fresh.cmd("Hub", "")
	if fresh.GetField(fresh.GetGlobal("NSGoHubDarkPanel"), "shown") != lua.LTrue {
		t.Fatal("saved layout not restored")
	}
	fresh.cmd("Hub", "classic")
	if fresh.GetField(fresh.GetGlobal("NSGoRuntimeDB"), "language").String() != "zhTW" {
		t.Fatal("lost language")
	}
}

func TestLayoutParity(t *testing.T) {
	c, _ := moduleClient(t)
	c.event("PLAYER_ENTERING_WORLD")
	c.click(c.child("NSGoHubSetup", "layoutChoice", "classic"))
	const classic = "NSGoHubPanel"
	const dark = "NSGoHubDarkPanel"
	c.click(c.child(classic, "id", "NSGoCell"))
	c.click(c.child(classic, "arg", "lock"))
	c.cmd("Hub", "dark")
	c.click(c.child(dark, "arg", "power"))
	db := c.GetGlobal("NSGoCellDB")
	if c.GetField(db, "lock") != lua.LTrue || c.GetField(db, "power") != lua.LFalse || c.GetField(c.GetGlobal(classic), "shown") != lua.LFalse {
		t.Fatal("shared controls")
	}
	c.click(c.child(dark, "section", "Daily"))
	c.call(c.GetField(c.GetGlobal(dark), "OnMouseWheel"), c.GetGlobal(dark), lua.LNumber(-1))
	c.click(c.child(dark, "id", "NSGoVendor"))
	c.cmd("Hub", "classic")
	c.click(c.child(classic, "arg", "service"))
	if c.board("Vendor").RawGetString("mode").String() != "service" {
		t.Fatal("selection not preserved on page 3")
	}
	c.cmd("Vendor", "hide")
	c.cmd("Hub", "dark")
	c.click(c.child(dark, "section", "Combat"))
	c.click(c.child(dark, "id", "NSGoMeter"))
	c.click(c.child(dark, "arg", "heal"))
	if c.board("Meter").RawGetString("mode").String() != "heal" || c.GetField(c.GetGlobal(dark), "shown") != lua.LFalse {
		t.Fatal("dark mode launch")
	}
	c.cmd("Meter", "hide")
	c.cmd("Hub", "")
	c.click(c.child(dark, "section", ""))
	edit := c.GetField(c.GetGlobal(dark), "hub_search")
	c.SetField(edit, "text", lua.LString("/nsquest"))
	c.call(c.GetField(edit, "OnTextChanged"), edit)
	c.cmd("Hub", "classic")
	c.child(classic, "id", "NSGoQuests")
	if c.GetField(c.GetField(c.GetGlobal(classic), "hub_search"), "text").String() != "/nsquest" {
		t.Fatal("lost filter")
	}
	count := len(c.frames)
	for range 5 {
		c.cmd("Hub", "dark")
		c.cmd("Hub", "classic")
	}
	if len(c.frames) != count {
		t.Fatal("switch allocated new frames")
	}
}

func TestLayoutScaleAndCancel(t *testing.T) {
	c, _ := moduleClient(t)
	c.event("PLAYER_ENTERING_WORLD")
	setup := c.GetGlobal("NSGoHubSetup")
	plus := c.GetField(setup, "increase")
	for range 12 {
		c.click(plus)
	}
	if c.GetGlobal("NSGoRuntimeDB") != lua.LNil {
		t.Fatal("selection committed before choosing")
	}
	c.click(c.GetField(setup, "dark"))
	db := c.GetGlobal("NSGoRuntimeDB")
	if c.GetField(db, "hubScale") != lua.LNumber(130) {
		t.Fatal("upper bound")
	}
	panel := c.GetGlobal("NSGoHubDarkPanel")
	zoom := c.GetField(panel, "zoom")
	c.call(c.GetField(zoom, "SetValue"), zoom, lua.LNumber(85))
	if c.GetField(db, "hubScale") != lua.LNumber(130) {
		t.Fatal("scale changed mid-drag")
	}
	c.call(c.GetField(zoom, "OnMouseUp"), zoom)
	if c.GetField(db, "hubScale") != lua.LNumber(85) {
		t.Fatal("scale did not persist")
	}
	c.cmd("Hub", "setup")
	c.click(plus)
	c.click(c.GetField(setup, "dismiss"))
	if c.GetField(db, "hubScale") != lua.LNumber(85) || c.GetField(panel, "shown") != lua.LTrue {
		t.Fatal("cancel did not restore previous panel")
	}
	c.combat = true
	c.cmd("Hub", "classic")
	if c.GetField(db, "layout").String() != "dark" {
		t.Fatal("switched in combat")
	}
	c.combat = false
	c.cmd("Hub", "classic")
	if c.GetField(db, "hubScale") != lua.LNumber(85) {
		t.Fatal("scale not shared")
	}
}

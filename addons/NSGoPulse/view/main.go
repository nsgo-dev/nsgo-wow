package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var bar V
var label V
var ticker V
var db V

func update() {
	label.Do("SetText", Format("|cff64e4c5%.0f FPS|r     %d / %d ms     |cffb7cbdb%s|r", Call("GetFramerate"), Nth(3, Call("GetNetStats")), Nth(4, Call("GetNetStats")), Call("date", "%H:%M")))
}
func toggle(kind, arg string) {
	if !db.Has() {
		db = World.Get(Cat(Name, "DB"))
		if !db.Has() {
			db = Table()
			World.Set(Cat(Name, "DB"), db)
		}
	}
	if kind == "restore" && !db.Get("visible").Has() {
		return
	}
	if arg == "off" || (kind == "toggle" && arg == "" && ticker.Has()) {
		if ticker.Has() {
			ticker.Do("Cancel")
			ticker = Wrap(nil)
			bar.Do("Hide")
		}
		db.Set("visible", false)
		return
	}
	if !bar.Has() {
		bar = World.Get("NSGoWoW").Get("panel").Invoke(286, 28)
		label = bar.Do("CreateFontString", nil, "OVERLAY", "GameFontNormal")
		label.Do("SetPoint", "CENTER")
		label.Do("SetTextColor", 1, 1, 1)
		bar.Do("SetScript", "OnDragStop", func(self V) {
			self.Do("StopMovingOrSizing")
			db.Set("x", self.Do("GetLeft"))
			db.Set("y", self.Do("GetBottom"))
		})
	}
	bar.Do("ClearAllPoints")
	if arg == "reset" {
		db.Set("x", nil)
	}
	if db.Get("x").Has() {
		bar.Do("SetPoint", "BOTTOMLEFT", World.Get("UIParent"), "BOTTOMLEFT", db.Get("x"), db.Get("y"))
	} else {
		bar.Do("SetPoint", "TOP", 0, -12)
	}
	db.Set("visible", true)
	bar.Do("Show")
	update()
	if !ticker.Has() {
		ticker = Call("C_Timer.NewTicker", 2, update)
	}
}
func main() { Private.Set("Action", toggle) }

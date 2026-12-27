package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

var hooked bool

func appendInfo(tip, data V) {
	if !suite.Get("db").Invoke(Name).Get("enabled").Has() || Call("InCombatLockdown").Has() {
		return
	}
	id := data.Get("id")
	if !suite.Get("safe").Invoke(id).Has() || !id.Has() {
		return
	}
	tip.Do("AddDoubleLine", "NSGo  ID", Text(id))
	link := Nth(2, tip.Do("GetItem"))
	if suite.Get("safe").Invoke(link).Has() && link.Has() {
		level := Call("C_Item.GetDetailedItemLevelInfo", link)
		if level.Has() {
			tip.Do("AddDoubleLine", L("level"), Text(level))
		}
	}
	tip.Do("AddDoubleLine", L("owned"), Text(Call("C_Item.GetItemCount", id, true)))
}
func enable() {
	if !hooked && World.Get("TooltipDataProcessor").Has() {
		Call("TooltipDataProcessor.AddTooltipPostCall", World.Get("Enum").Get("TooltipDataType").Get("Item"), appendInfo)
		hooked = true
	}
}
func render(b V, mode string) {
	db := suite.Get("db").Invoke(Name)
	if mode == "on" {
		enable()
		db.Set("enabled", hooked)
	} else if mode == "off" {
		db.Set("enabled", false)
	}
	label := L("off")
	if db.Get("enabled").Has() {
		label = L("on")
	}
	b.Get("row").Invoke(L("summary"), label)
}
func main() {
	Private.Set("Render", render)
	Private.Set("Signal", func(task string) {
		if World.Get(Cat(Name, "DB")).Has() && World.Get(Cat(Name, "DB")).Get("enabled").Has() {
			enable()
		}
	})
}

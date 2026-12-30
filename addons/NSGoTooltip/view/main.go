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
	db := suite.Get("db").Invoke(Name)
	if !db.Get("hideOwned").Has() {
		tip.Do("AddDoubleLine", L("owned"), Text(Call("C_Item.GetItemCount", id, true)))
	}
	if db.Get("snapshots").Has() {
		showStock(tip, id)
	}
	if db.Get("bag").Has() {
		tip.Do("AddDoubleLine", L("bag"), Text(Call("C_Item.GetItemCount", id, false)))
	}
	if World.Get("C_Item").Get("GetItemInfo").Has() {
		// A base ID loses upgrade and scaling data and can quote the wrong price.
		if db.Get("price").Has() && suite.Get("safe").Invoke(link).Has() && link.Has() {
			price := Nth(11, Call("C_Item.GetItemInfo", link))
			if price.Has() && Number(price) > 0 {
				tip.Do("AddDoubleLine", L("price"), suite.Get("coin").Invoke(price))
			}
		}
		if db.Get("stack").Has() {
			stack := Nth(8, Call("C_Item.GetItemInfo", id))
			if stack.Has() {
				tip.Do("AddDoubleLine", L("stack"), Text(stack))
			}
		}
	}
}
func enable() {
	if !hooked && World.Get("TooltipDataProcessor").Has() {
		Call("TooltipDataProcessor.AddTooltipPostCall", World.Get("Enum").Get("TooltipDataType").Get("Item"), appendInfo)
		hooked = true
	}
}
func option(b, db V, key, label string, invert bool) {
	value := L("off")
	if db.Get(key).Has() != invert {
		value = L("on")
	}
	b.Get("row").Invoke(label, value, key)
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
	if mode == "details" {
		option(b, db, "hideOwned", L("owned"), true)
		option(b, db, "bag", L("bag"), false)
		option(b, db, "price", L("price"), false)
		option(b, db, "stack", L("stack"), false)
		option(b, db, "snapshots", L("snapshots"), false)
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", func(key V) { db := suite.Get("db").Invoke(Name); db.Set(key, !db.Get(key).Has()) })
	Private.Set("Signal", func(task string) {
		if World.Get(Cat(Name, "DB")).Has() && World.Get(Cat(Name, "DB")).Get("enabled").Has() {
			enable()
		}
	})
}

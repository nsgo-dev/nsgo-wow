package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func threshold() float64 {
	db := World.Get(Cat(Name, "DB"))
	if db.Has() && db.Get("threshold").Has() {
		return Number(db.Get("threshold"))
	}
	return 5
}
func slots(metric string) float64 {
	if metric == "threshold" {
		return threshold()
	}
	n := 0.0
	bag := 0
	for bag <= 4 {
		if metric == "free" {
			n = n + Number(Call("C_Container.GetContainerNumFreeSlots", bag))
		} else {
			n = n + Number(Call("C_Container.GetContainerNumSlots", bag))
		}
		bag++
	}
	return n
}

var widget V

func display(toggle bool) {
	suite := World.Get("NSGoWoW")
	db := World.Get(Cat(Name, "DB"))
	if toggle {
		db = suite.Get("db").Invoke(Name)
		db.Set("widget", !db.Get("widget").Has())
	}
	if !db.Has() || !db.Get("widget").Has() {
		if widget.Has() {
			widget.Do("Hide")
		}
		return
	}
	if !widget.Has() {
		widget = suite.Get("floating").Invoke(Name, 184, -190, -124)
		widget.Get("button").Invoke(1, 17, 162, "", func() {
			if !Call("InCombatLockdown").Has() {
				tool := suite.Get("registry").Get("NSGoInventory")
				if tool.Has() {
					tool.Get("execute").Invoke("")
				} else {
					report("report", "detail")
				}
			}
		})
	}
	n := slots("free")
	label := Format(L("compact"), n, slots("all"), Call("C_Container.GetContainerNumFreeSlots", 5))
	text := widget.Get(1).Get("label")
	text.Do("SetText", label)
	if n >= 0 && n < threshold() {
		text.Do("SetTextColor", 1, 0.42, 0.25)
	} else {
		text.Do("SetTextColor", 0.4, 0.94, 0.8)
	}
	widget.Do("Show")
}
func report(kind, arg string) {
	if kind == "refresh" || kind == "widget" {
		display(kind == "widget")
		return
	}

	if kind == "warning" {
		Call("print", Format(L("warning"), threshold()))
		return
	}
	if kind == "limit" {
		value := 5.0
		if arg == "off" {
			value = 0
		} else if arg == "next" {
			value = Number(Call("math.fmod", threshold()+5, 25))
		}
		World.Get("NSGoWoW").Get("db").Invoke(Name).Set("threshold", value)
		if value == 0 {
			Call("print", L("muted"))
		} else {
			Call("print", Format(L("threshold"), value))
		}
		return
	}
	if arg == "detail" {
		i := 0
		for i <= 5 {
			Call("print", Format(L("bag"), i, Call("C_Container.GetContainerNumFreeSlots", i), Call("C_Container.GetContainerNumSlots", i)))
			i++
		}
	}

	Call("print", Format(L("space"), slots("free"), slots("all"), Call("C_Container.GetContainerNumFreeSlots", 5), Call("C_Container.GetContainerNumSlots", 5)))
}
func main() { Private.Set("Count", slots); Private.Set("Action", report) }

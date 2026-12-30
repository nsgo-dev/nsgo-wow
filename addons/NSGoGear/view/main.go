package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func threshold() float64 {
	db := World.Get(Cat(Name, "DB"))
	if db.Has() && db.Get("threshold").Has() {
		return Number(db.Get("threshold"))
	}
	return 20
}
func minimum(metric string) float64 {
	if metric == "threshold" {
		return threshold()
	}
	low := -1.0
	slot := 1
	for slot <= 18 {
		current, max := Results2(Call("GetInventoryItemDurability", slot))
		if current.Has() {

			if max.Has() && Number(max) > 0 {
				pct := Number(Call("math.floor", Number(current)*100/Number(max)))
				if low < 0 || pct < low {
					low = pct
				}
			}
		}
		slot++
	}
	return low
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
		widget = suite.Get("floating").Invoke(Name, 184, 0, -124)
		widget.Get("button").Invoke(1, 17, 162, "", func() {
			if !Call("InCombatLockdown").Has() {
				tool := suite.Get("registry").Get("NSGoStats")
				if tool.Has() {
					tool.Get("execute").Invoke("wear")
				} else {
					report("report", "detail")
				}
			}
		})
	}
	n := minimum("")
	label := L("none")
	if n >= 0 {
		label = Format(L("compact"), n)
	}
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
		value := 20.0
		if arg == "off" {
			value = 0
		} else if arg == "next" {
			value = Number(Call("math.fmod", threshold()+10, 60))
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
		slot := 1
		for slot <= 18 {
			value, maximum := Results2(Call("GetInventoryItemDurability", slot))
			if value.Has() {

				if maximum.Has() && Number(maximum) > Number(value) {
					Call("print", Format(L("piece"), slot, value, maximum, Call("math.floor", 100*Number(value)/Number(maximum))))
				}
			}
			slot++
		}
	}

	n := minimum("")
	if n < 0 {
		Call("print", L("none"))
		return
	}
	Call("print", Format(L("minimum"), n))
}
func main() { Private.Set("Count", minimum); Private.Set("Action", report) }

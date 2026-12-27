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
func report(kind, arg string) {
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
		Call("print", Format(L("threshold"), value))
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

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func minimum(metric string) float64 {
	low := -1.0
	slot := 1
	for slot <= 18 {
		current := Call("GetInventoryItemDurability", slot)
		if current.Has() {
			max := Nth(2, Call("GetInventoryItemDurability", slot))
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
	n := minimum("")
	if n < 0 {
		Call("print", L("none"))
		return
	}
	Call("print", Format(L("minimum"), n))
}
func main() { Private.Set("Count", minimum); Private.Set("Action", report) }

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func slots(metric string) float64 {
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
func report(kind, arg string) {
	Call("print", Format("NSGo Bags  空位 %d / %d    材料包 %d / %d", slots("free"), slots("all"), Call("C_Container.GetContainerNumFreeSlots", 5), Call("C_Container.GetContainerNumSlots", 5)))
}
func main() { Private.Set("Count", slots); Private.Set("Action", report) }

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
func report(kind, arg string) {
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
		Call("print", Format(L("threshold"), value))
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

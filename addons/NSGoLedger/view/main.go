package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func record(metric string) {
	if !World.Get("GetMoney").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	cash := Number(Call("GetMoney"))
	if !db.Get("cash").Has() {
		db.Set("cash", cash)
		db.Set("in", 0)
		db.Set("out", 0)
		db.Set("n", 0)
	}
	delta := cash - Number(db.Get("cash"))
	if delta != 0 {
		side := "in"
		if delta < 0 {
			side = "out"
		}
		n := Number(db.Get("n")) + 1
		db.Set("n", n)
		entry := Table()
		entry.Set("time", Call("date", "%m/%d %H:%M"))
		entry.Set("amount", delta)
		db.Set(n, entry)
		db.Set(n-40, nil)
		db.Set(side, Number(db.Get(side))+Number(Call("math.abs", delta)))
		db.Set("cash", cash)
	}
	return
}
func render(b V, mode string) {
	if !World.Get("GetMoney").Has() {
		return
	}
	record("")
	db := suite.Get("db").Invoke(Name)
	if mode == "history" {
		n := Number(db.Get("n"))
		for n >= 1 && db.Get(n).Has() {
			e := db.Get(n)
			sign := "+"
			if Number(e.Get("amount")) < 0 {
				sign = "-"
			}
			b.Get("row").Invoke(e.Get("time"), Cat(sign, suite.Get("coin").Invoke(Call("math.abs", e.Get("amount")))))
			n--
		}
	} else {
		b.Get("row").Invoke(L("cash"), suite.Get("coin").Invoke(db.Get("cash")))
		b.Get("row").Invoke(L("income"), suite.Get("coin").Invoke(db.Get("in")))
		b.Get("row").Invoke(L("cost"), suite.Get("coin").Invoke(db.Get("out")))
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Signal", record)
}

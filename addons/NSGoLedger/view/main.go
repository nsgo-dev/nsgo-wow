package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

var sessionIncome = 0.0
var sessionCost = 0.0
var sessionCount = 0
var synced bool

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
	day := Call("date", "%Y-%m-%d")
	if db.Get("date") != day {
		db.Set("date", day)
		db.Set("dayin", 0)
		db.Set("dayout", 0)
		db.Set("dayCount", 0)
	}
	delta := cash - Number(db.Get("cash"))
	if !synced {
		db.Set("cash", cash)
		synced = true
		return
	}
	if delta != 0 {
		side := "in"
		if delta < 0 {
			side = "out"
			sessionCost = sessionCost - delta
		} else {
			sessionIncome = sessionIncome + delta
		}
		sessionCount++
		db.Set("dayCount", Number(db.Get("dayCount"))+1)
		db.Set(Cat("day", side), Number(db.Get(Cat("day", side)))+Number(Call("math.abs", delta)))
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
		income := Number(db.Get("in"))
		cost := Number(db.Get("out"))
		count := db.Get("n")
		if mode == "today" {
			income = Number(db.Get("dayin"))
			cost = Number(db.Get("dayout"))
			count = db.Get("dayCount")
		} else if mode == "session" {
			income = sessionIncome
			cost = sessionCost
			count = Wrap(sessionCount)
		}
		sign := "+"
		if income < cost {
			sign = "-"
		}
		b.Get("row").Invoke(L("income"), suite.Get("coin").Invoke(income))
		b.Get("row").Invoke(L("cost"), suite.Get("coin").Invoke(cost))
		b.Get("row").Invoke(L("net"), Cat(sign, suite.Get("coin").Invoke(Call("math.abs", income-cost))))
		b.Get("row").Invoke(L("count"), count)
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Signal", record)
}

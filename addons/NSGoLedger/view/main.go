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
	if goldArchive(b) {
		return
	}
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
	Private.Set("Operate", archive)
	Private.Set("Release", suite.Get("clearAccountView"))
	Private.Set("Switch", suite.Get("clearAccountView"))
	Private.Set("Render", render)
	Private.Set("Signal", record)
}
func goldArchive(b V) bool {
	if !suite.Get("accountControls").Invoke(b, L("alts")).Has() {
		return false
	}
	list := suite.Get("db").Invoke("NSGoRuntime").Get(Name)
	i := 1
	sum := 0.0
	for list.Has() && list.Get(i).Has() {
		r := list.Get(i)
		if suite.Get("matches").Invoke(r.Get("owner"), b.Get("find")).Has() {
			b.Get("row").Invoke(r.Get("owner"), suite.Get("coin").Invoke(r.Get("cash")))
			b.Get("subtitle").Invoke(r.Get("date"))
			sum = sum + Number(r.Get("cash"))
		}
		i++
	}
	if Number(b.Get("n")) > 0 && b.Get("find") == Wrap("") {
		b.Get("row").Invoke(L("sum"), suite.Get("coin").Invoke(sum))
	}
	return true
}
func archive(b V, k int) {
	data := Table()
	if k == 2 {
		cash := Call("GetMoney")
		if !suite.Get("safe").Invoke(cash).Has() || !cash.Has() {
			return
		}
		data.Set("cash", cash)
	}
	suite.Get("accountAction").Invoke(b, k, data)
}

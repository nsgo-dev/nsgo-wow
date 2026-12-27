package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

var start V
var hud V
var ticker V

func elapsed() float64 { return Number(Call("GetTime")) - Number(start) }
func paint() {
	if start.Has() && hud.Has() {
		hud.Do("SetText", Cat("|cffff7655", L("fighting"), "   ", suite.Get("time").Invoke(elapsed()), "|r"))
	}
}
func syncHud() {
	if !start.Has() || !suite.Get("db").Invoke(Name).Get("enabled").Has() {
		if hud.Has() {
			hud.Do("Hide")
		}
		if ticker.Has() {
			ticker.Do("Cancel")
			ticker = Wrap(nil)
		}
		return
	}
	if !hud.Has() {
		hud = World.Get("UIParent").Do("CreateFontString", nil, "OVERLAY", "GameFontNormalLarge")
		hud.Do("SetPoint", "CENTER", 0, 180)
	}
	paint()
	hud.Do("Show")
	if !ticker.Has() {
		ticker = Call("C_Timer.NewTicker", 1, paint)
	}
}
func signal(task string) {
	if task == "start" && !start.Has() {
		start = Call("GetTime")
	} else if task == "end" && start.Has() {
		db := suite.Get("db").Invoke(Name)
		record := Table()
		record.Set("time", Call("date", "%H:%M:%S"))
		record.Set("seconds", Call("math.floor", elapsed()))
		record.Set("duration", suite.Get("time").Invoke(record.Get("seconds")))
		Call("table.insert", db, 1, record)
		db.Set(21, nil)
		start = Wrap(nil)
	}
	syncHud()
}
func render(b V, mode string) {
	db := suite.Get("db").Invoke(Name)
	limit := 20
	if Number(b.Get("choice")) == 2 {
		limit = 5
	} else if Number(b.Get("choice")) == 3 {
		limit = 10
	}
	if mode == "history" {
		i := 1
		for i <= limit && db.Get(i).Has() {
			b.Get("row").Invoke(db.Get(i).Get("time"), db.Get(i).Get("duration"))
			i++
		}
		return
	}
	if (mode == "on" || mode == "off") && db.Get("enabled").Has() != (mode == "on") {
		db.Set("enabled", mode == "on")
		syncHud()
	}
	if start.Has() {
		b.Get("row").Invoke(L("fighting"), suite.Get("time").Invoke(elapsed()))
	} else {
		b.Get("row").Invoke(L("idle"), "—")
	}
	if db.Get(1).Has() {
		b.Get("row").Invoke(L("last"), db.Get(1).Get("duration"))
	}
	total := 0.0
	longest := 0.0
	i := 1
	for i <= limit && db.Get(i).Has() && db.Get(i).Get("seconds").Has() {
		duration := Number(db.Get(i).Get("seconds"))
		total = total + duration
		longest = Number(Call("math.max", longest, duration))
		i++
	}
	if i > 1 {
		b.Get("row").Invoke(L("mean"), suite.Get("time").Invoke(total/Number(i-1)))
		b.Get("row").Invoke(L("best"), suite.Get("time").Invoke(longest))
		b.Get("row").Invoke(L("sum"), suite.Get("time").Invoke(total))
	}
	if db.Get("enabled").Has() {
		b.Get("row").Invoke(L("hud"), L("on"))
	} else {
		b.Get("row").Invoke(L("hud"), L("off"))
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Tick", 1)
	Private.Set("Signal", signal)
}

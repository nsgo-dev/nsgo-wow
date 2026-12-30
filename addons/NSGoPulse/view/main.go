package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var bar V
var label V
var ticker V
var db V

var samples = 0
var low = 0.0
var peak = 0.0

func update() {
	fps := Number(Call("GetFramerate"))
	_, _, home, world := Results4(Call("GetNetStats"))
	latency := Number(world)
	if samples == 0 || fps < low {
		low = fps
	}
	peak = Number(Call("math.max", peak, latency))
	samples++
	if db.Get("compact").Has() {
		label.Do("SetText", Format("%.0f FPS   %d ms", fps, latency))
		return
	}

	label.Do("SetText", Format("|cff64e4c5%.0f FPS|r     %d / %d ms     |cffb7cbdb%s|r", fps, home, latency, Call("date", "%H:%M")))
}
func toggle(kind, arg string) {
	if !db.Has() {
		db = World.Get(Cat(Name, "DB"))
		if !db.Has() {
			db = Table()
			World.Set(Cat(Name, "DB"), db)
		}
	}
	if arg == "clear" {
		samples = 0
		low = 0
		peak = 0
		Call("print", L("cleared"))
		return
	}
	if arg == "stats" {
		if samples == 0 {
			Call("print", L("noData"))
		} else {
			Call("print", Format(L("stats"), low, peak, samples))
		}
		return
	}
	if arg == "compact" {
		db.Set("compact", !db.Get("compact").Has())
	}
	if kind == "restore" && !db.Get("visible").Has() {
		return
	}
	if arg == "off" || (kind == "toggle" && arg == "" && ticker.Has()) {
		if ticker.Has() {
			ticker.Do("Cancel")
			ticker = Wrap(nil)
			bar.Do("Hide")
		}
		db.Set("visible", false)
		return
	}
	if !bar.Has() {
		bar = World.Get("NSGoWoW").Get("panel").Invoke(286, 28)
		label = bar.Do("CreateFontString", nil, "OVERLAY", "GameFontNormal")
		label.Do("SetPoint", "CENTER")
		label.Do("SetTextColor", 1, 1, 1)
		bar.Do("SetScript", "OnDragStop", func(self V) {
			self.Do("StopMovingOrSizing")
			db.Set("x", self.Do("GetLeft"))
			db.Set("y", self.Do("GetBottom"))
		})
	}
	if db.Get("compact").Has() {
		bar.Do("SetWidth", 162)
	} else {
		bar.Do("SetWidth", 286)
	}
	bar.Do("ClearAllPoints")
	if arg == "reset" {
		db.Set("x", nil)
		db.Set("y", nil)
	}
	if db.Get("x").Has() {
		bar.Do("SetPoint", "BOTTOMLEFT", World.Get("UIParent"), "BOTTOMLEFT", db.Get("x"), db.Get("y"))
	} else {
		bar.Do("SetPoint", "TOP", 0, -12)
	}
	db.Set("visible", true)
	bar.Do("Show")
	update()
	if !ticker.Has() {
		ticker = Call("C_Timer.NewTicker", 2, update)
	}
}
func main() {
	Private.Set("Action", toggle)
	Private.Set("Count", func(key string) float64 {
		if key == "low" {
			return low
		}
		if key == "peak" {
			return peak
		}
		return Number(samples)
	})
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	b.Get("footer").Invoke(Cat(L("warning"), " · ", state("alerts")), Cat(L("voice"), " · ", state("voice")), L("test"), L("timelineHint"))
	if mode == "attempts" {
		db := suite.Get("db").Invoke(Name)
		if !db.Get("count").Has() {
			return
		}
		i := Number(db.Get("count"))
		total := 0.0
		longest := 0.0
		count := 0.0
		durations := db.Get("durations")
		for i >= 1 && db.Get(i).Has() {
			b.Get("row").Invoke(Format(L("attempt"), i), db.Get(i))
			if durations.Has() && durations.Get(i).Has() {
				seconds := Number(durations.Get(i))
				total = total + seconds
				count++
				if seconds > longest {
					longest = seconds
				}
			}
			i--
		}
		if count > 0 {
			b.Get("row").Invoke(L("average"), suite.Get("time").Invoke(total/count))
			b.Get("row").Invoke(L("longest"), suite.Get("time").Invoke(longest))
		}
		return
	}
	if mode == "boss" {
		i := 1
		for i <= 5 {
			u := Cat("boss", i)
			if Call("UnitExists", u).Has() {
				b.Get("number").Invoke(Call("UnitName", u), Call("UnitHealth", u), Call("UnitHealthMax", u))
			}
			i++
		}
		return
	}
	t := World.Get("C_EncounterTimeline")
	if !t.Has() || !t.Get("GetSortedEventList").Has() || !Call("C_EncounterTimeline.IsFeatureAvailable").Has() {
		return
	}
	ids := Call("C_EncounterTimeline.GetSortedEventList", 9)
	i := 1
	for ids.Has() && ids.Get(i).Has() {
		id := ids.Get(i)
		info := Call("C_EncounterTimeline.GetEventInfo", id)
		if info.Has() {
			b.Get("number").Invoke(info.Get("spellName"), Call("C_EncounterTimeline.GetEventTimeRemaining", id), info.Get("duration"))
		}
		i++
	}
}
func record(seconds float64) {
	db := suite.Get("db").Invoke(Name)
	n := 1.0
	if db.Get("count").Has() {
		n = Number(db.Get("count")) + 1
	}
	db.Set("count", n)
	db.Set(n, suite.Get("time").Invoke(seconds))
	db.Set(n-20, nil)
	if !db.Get("durations").Has() {
		db.Set("durations", Table())
	}
	db.Get("durations").Set(n, seconds)
	db.Get("durations").Set(n-20, nil)
}
func main() {
	Private.Set("Render", render)
	Private.Set("Tick", 0.5)
	Private.Set("ActionButton", alertButton)
	var start V
	Private.Set("Signal", func(metric string) {
		if metric == "login" {
			listen()
			return
		}
		if metric == "start" {
			start = Call("GetTime")
		} else if start.Has() {
			record(Number(Call("GetTime")) - Number(start))
			start = Wrap(nil)
		}

	})
}

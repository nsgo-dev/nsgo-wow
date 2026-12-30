package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if mode == "plan" {
		plan(b)
		return
	}
	if mode == "guide" {
		guide(b)
		return
	}
	b.Get("footer").Invoke(Cat(L("warning"), " · ", state("alerts")), Cat(L("voice"), " · ", state("voice")), L("test"), L("timelineHint"))
	if mode == "attempts" {
		reminderControls(b)
		b.Get("footer").Invoke(Cat(L("warning"), " · ", state("alerts")), Cat(L("voice"), " · ", state("voice")), L("test"), L("chooseBoss"))
		db := suite.Get("db").Invoke(Name)
		if !db.Get("count").Has() {
			b.Set("emptyHint", L("firstFight"))
			return
		}
		i := Number(db.Get("count"))
		total := 0.0
		longest := 0.0
		count := 0.0
		durations := db.Get("durations")
		for i >= 1 && db.Get(i).Has() {
			var token V
			title := Format(L("attempt"), i)
			if db.Get("fights").Has() && db.Get("fights").Get(i).Has() {
				result := db.Get("fights").Get(i)
				title = Text(result.Get("name"))
				if result.Get("result") == Wrap(1) {
					title = Cat(L("victory"), " · ", title)
				} else if result.Get("result") == Wrap(0) {
					title = Cat(L("wipe"), " · ", title)
				}
				if result.Get("difficulty").Has() && World.Get("GetDifficultyInfo").Has() {
					name := Call("GetDifficultyInfo", result.Get("difficulty"))
					if name.Has() {
						title = Cat(title, " · ", name)
					}
				}
			}
			if db.Get("fights").Has() && db.Get("fights").Get(i).Has() && db.Get("fights").Get(i).Get("key").Has() {
				token = db.Get("fights").Get(i)
				if db.Get("reminders").Has() && db.Get("reminders").Get(token.Get("key")).Has() {
					title = Cat("★ ", title)
				}
			}
			b.Get("row").Invoke(title, db.Get(i), token)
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
func record(seconds float64, name, success, difficulty, id V) {
	db := suite.Get("db").Invoke(Name)
	n := 1.0
	if db.Get("count").Has() {
		n = Number(db.Get("count")) + 1
	}
	db.Set("count", n)
	db.Set(n, suite.Get("time").Invoke(seconds))
	if !db.Get("fights").Has() {
		db.Set("fights", Table())
	}
	fights := db.Get("fights")
	fights.Set(n-20, nil)
	if suite.Get("safe").Invoke(name).Has() && name.Has() {
		event := Table()
		event.Set("name", name)
		key := planKey(id, difficulty)
		if key != "" {
			event.Set("key", key)
		}
		if suite.Get("safe").Invoke(success).Has() {
			event.Set("result", success)
		}
		if suite.Get("safe").Invoke(difficulty).Has() {
			event.Set("difficulty", difficulty)
		}
		fights.Set(n, event)
	}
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
	Private.Set("ActionButton", func(b V, i int) {
		if b.Get("mode") == Wrap("plan") {
			changePlan(b, i)
		} else if b.Get("mode") == Wrap("guide") {
			guideButton(b, i)
		} else {
			alertButton(b, i)
		}
	})
	Private.Set("Pick", func(t V, mode string, b V) {
		if mode == "attempts" {
			editPlan(b, t)
		} else {
			guidePick(t, mode, b)
		}
	})
	Private.Set("Operate", savePlan)
	Private.Set("Switch", func(b V, mode string) {
		resetGuide(b)
		b.Set("tick", nil)
		if mode == "timeline" || mode == "boss" {
			b.Set("tick", 0.5)
		}
	})
	Private.Set("Release", resetGuide)
	Private.Set("Signal", func(metric string) { listen() })
	var start V
	Private.Set("EncounterEvent", func(self, event, id, name, difficulty, size, success V) {
		if event == Wrap("ENCOUNTER_START") {
			start = Call("GetTime")
			startPlan(id, difficulty)
		} else if start.Has() {
			endPlan()
			record(Number(Call("GetTime"))-Number(start), name, success, difficulty, id)
			start = Wrap(nil)
			suite.Get("update").Invoke(Name)
		}
	})
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var pull = 0

func scheduleTip(generation int, seconds float64, msg string) {
	Call("C_Timer.After", seconds, func() {
		if generation != pull {
			return
		}
		caption := Cat("P", phase, "  ", suite.Get("time").Invoke(seconds), "  ", msg)
		if rehearsal {
			caption = Cat(L("practice"), " · ", caption)
		}
		if World.Get("UIErrorsFrame").Has() {
			World.Get("UIErrorsFrame").Do("AddMessage", caption, 1, 0.8, 0.35)
		} else {
			Call("print", caption)
		}
	})
}
func planKey(id, difficulty V) string {
	safe := suite.Get("safe")
	if !safe.Invoke(id).Has() || !safe.Invoke(difficulty).Has() || !id.Has() || !difficulty.Has() {
		return ""
	}
	return Cat(id, "/", difficulty)
}
func startPlan(id, difficulty V) {
	endPlan()
	key := planKey(id, difficulty)
	db := suite.Get("db").Invoke(Name)
	if key == "" || !db.Get("reminders").Has() || !World.Get("C_Timer").Has() || !World.Get("C_Timer").Get("After").Has() {
		return
	}
	beginPlan(db.Get("reminders").Get(key), false)
}
func closePlan(b V) {
	if b.Get("opInput").Has() && b.Get("opPanel").Has() && b.Get("opPanel").Get("entry").Has() {
		entry := b.Get("opPanel").Get("entry")
		entry.Do("ClearFocus")
		entry.Do("SetText", "")
	}
	b.Set("opInput", nil)
	b.Set("opSelect", nil)
	b.Set("schedule", nil)
	b.Set("noteError", nil)
}
func editPlan(b, rec V) {
	if !rec.Get("key").Has() {
		return
	}
	closePlan(b)
	db := suite.Get("db").Invoke(Name)
	code := ""
	if db.Get("reminders").Has() && db.Get("reminders").Get(rec.Get("key")).Has() {
		code = Text(db.Get("reminders").Get(rec.Get("key")).Get("code"))
	}
	b.Set("schedule", rec)
	b.Set("opInput", code)
	b.Set("opSelect", true)
}
func reminderControls(b V) {
	if !b.Get("schedule").Has() {
		b.Get("controls").Invoke(L("create"), nil, nil, L("trialHint"))
		return
	}
	note := L("example")
	if b.Get("noteError").Has() {
		note = L("badPlan")
	}
	if b.Get("schedule").Get("trial").Has() {
		b.Get("controls").Invoke(L("practice"), L("cancelEdit"), nil, note)
	} else {
		b.Get("controls").Invoke(L("keep"), L("cancelEdit"), L("practice"), note)
	}
}
func savePlan(b V, k int) {
	if k == 2 {
		closePlan(b)
		return
	}
	if Call("InCombatLockdown").Has() {
		return
	}
	if !b.Get("schedule").Has() {
		rec := Table()
		rec.Set("trial", true)
		b.Set("schedule", rec)
		b.Set("opSelect", true)
		b.Set("opInput", L("sample"))
		return
	}
	trial := k == 3 || b.Get("schedule").Get("trial").Has()
	if trial && activePlan.Has() && !rehearsal {
		return
	}
	raw := Text(b.Get("opPanel").Get("entry").Do("GetText"))
	if Number(Call("string.len", raw)) > 1024 || Call("string.find", raw, "[|%c]").Has() {
		b.Set("noteError", true)
		return
	}
	db := suite.Get("db").Invoke(Name)
	if !db.Get("reminders").Has() {
		db.Set("reminders", Table())
	}
	key := b.Get("schedule").Get("key")
	if raw == "" && trial {
		b.Set("noteError", true)
		return
	}
	if raw == "" {
		db.Get("reminders").Set(key, nil)
		closePlan(b)
		return
	}
	parts := suite.Get("fields").Invoke(Call("string.gsub", raw, "；", ";"), ";")
	i := 1
	notes := Table()
	notes.Set("code", raw)
	last := 0.0
	stage := 1.0
	for parts.Get(i).Has() {
		line := parts.Get(i)
		tag, body := Results2(Call("string.match", line, "^%s*[Pp](%d+)%s+(.+)$"))
		if tag.Has() {
			if Number(tag) < stage || Number(tag) > stage+1 || i == 1 && Number(tag) != 1 {
				b.Set("noteError", true)
				return
			}
			if Number(tag) > stage {
				stage = Number(tag)
				last = 0
			}
			line = body
		}
		at, message := Results2(Call("string.match", line, "^%s*(%d+)%s+(%S.*)$"))
		if i > 12 || !at.Has() || Number(at) <= last || Number(at) > 1800 || Number(Call("string.len", message)) > 100 {
			b.Set("noteError", true)
			return
		}
		entry := Table()
		last = Number(at)
		entry.Set("at", last)
		entry.Set("phase", stage)
		entry.Set("text", message)
		notes.Set(i, entry)
		i++
	}
	if i == 1 {
		b.Set("noteError", true)
		return
	}
	if trial {
		beginPlan(notes, true)
		closePlan(b)
		return
	}
	db.Get("reminders").Set(key, notes)
	closePlan(b)
}

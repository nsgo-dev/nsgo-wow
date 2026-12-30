package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func known(id V) bool {
	return suite.Get("safe").Invoke(id).Has() && id.Has() && Number(id) > 0 && Number(id) <= 2147483647 && Call("C_Spell.GetSpellName", id).Has()
}
func index(db, id V) int {
	i := 1
	for db.Get(i).Has() {
		if db.Get(i) == id {
			return i
		}
		i++
	}
	return 0
}
func track(db, id V) {
	if !known(id) {
		Call("print", L("bad"))
		return
	}
	if index(db, id) > 0 {
		return
	}
	if db.Get(24).Has() {
		Call("print", L("limit"))
		return
	}
	Call("table.insert", db, id)
}
func entry(b, id V, label string) {
	name := Call("C_Spell.GetSpellName", id)
	if !name.Has() {
		name = Wrap(Cat("#", id))
	}
	b.Get("row").Invoke(name, label, id)
	if World.Get("C_Spell").Get("GetSpellTexture").Has() {
		b.Get("icon").Invoke(Call("C_Spell.GetSpellTexture", id))
	}
}
func bars(b, db V) {
	if Call("InCombatLockdown").Has() || !World.Get("GetActionInfo").Has() {
		return
	}
	seen := Table()
	i := 1
	for i <= 120 {
		kind, id := Results2(Call("GetActionInfo", i))
		if suite.Get("safe").Invoke(kind).Has() && kind == Wrap("spell") && known(id) && !seen.Get(id).Has() {
			label := L("add")
			if index(db, id) > 0 {
				label = L("on")
			}
			entry(b, id, label)
			seen.Set(id, true)
		}
		i++
	}
}
func readable(value V) bool { return suite.Get("safe").Invoke(value).Has() && value.Has() }
func remaining(start, duration V) float64 {
	return Number(Call("math.max", 0, Call("math.ceil", Number(start)+Number(duration)-Number(Call("GetTime")))))
}
func timer(b, id V, mode string) {
	api := World.Get("C_Spell")
	if !api.Get("GetSpellCooldown").Has() {
		return
	}
	cd := Call("C_Spell.GetSpellCooldown", id)
	label := L("restricted")
	active := false
	var progress V
	var maximum V
	if readable(cd) {
		if !cd.Get("isEnabled").Has() {
			label = L("held")
		} else if readable(cd.Get("startTime")) && readable(cd.Get("duration")) {
			left := remaining(cd.Get("startTime"), cd.Get("duration"))
			label = L("ready")
			if left > 0 {
				active = true
				label = Text(suite.Get("time").Invoke(left))
				progress = Wrap(left)
				maximum = cd.Get("duration")
			}
		}
	}
	if api.Get("GetSpellCharges").Has() {
		charges := Call("C_Spell.GetSpellCharges", id)
		if readable(charges) && readable(charges.Get("currentCharges")) && readable(charges.Get("maxCharges")) {
			current := charges.Get("currentCharges")
			max := charges.Get("maxCharges")
			if Number(current) < Number(max) {
				active = true
				label = L("restricted")
				start := charges.Get("cooldownStartTime")
				duration := charges.Get("cooldownDuration")
				if readable(start) && readable(duration) {
					progress = Wrap(remaining(start, duration))
					maximum = duration
					label = Text(suite.Get("time").Invoke(progress))
				}
			}
			label = Cat(current, "/", max, "  ", label)
		}
	}
	if active || mode == "watch" {
		entry(b, id, label)
		b.Get("progress").Invoke(progress, maximum)
	}
}
func render(b V, mode string) {
	db := suite.Get("db").Invoke(Name)
	q := b.Get("query")
	if Text(q) != "" {
		b.Set("query", "")
		id := Call("string.match", q, "^add%s+(%d+)$")
		if id.Has() && !Call("InCombatLockdown").Has() {
			track(db, Wrap(Number(id)))
		} else {
			Call("print", L("bad"))
		}
	}
	if mode == "bars" || mode == "watch" && !db.Get(1).Has() {
		bars(b, db)
		return
	}
	i := 1
	for db.Get(i).Has() {
		if mode == "remove" {
			entry(b, db.Get(i), L("removeHint"))
		} else {
			timer(b, db.Get(i), mode)
		}
		i++
	}
}
func pick(id V, mode string) {
	db := suite.Get("db").Invoke(Name)
	if mode == "bars" || mode == "watch" && !db.Get(1).Has() {
		track(db, id)
	} else if mode == "remove" {
		i := index(db, id)
		if i > 0 {
			Call("table.remove", db, i)
		}
	} else {
		Call("print", Cat("NSGo  #", id))
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
	Private.Set("Switch", func(b V, mode string) {
		b.Set("tick", nil)
		if mode == "watch" || mode == "active" {
			b.Set("tick", 0.5)
		}
	})
}

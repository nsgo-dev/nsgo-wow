package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func check(b, spell V, u string, onlyFar bool) {
	if !Call("UnitExists", u).Has() {
		return
	}
	result := Call("C_Spell.IsSpellInRange", spell, u)
	status := L("unknown")
	key := "unknown"
	if suite.Get("safe").Invoke(result).Has() {
		if result.Has() {
			status = L("yes")
			key = "inside"
		} else if Text(result) == "false" {
			status = L("no")
			key = "far"
		}
	}
	b.Set(key, Number(b.Get(key))+1)
	if !onlyFar || key == "far" {
		b.Get("row").Invoke(Call("UnitName", u), status)
	}
}
func chooser(b V) {
	if !World.Get("GetActionInfo").Has() || Call("InCombatLockdown").Has() {
		return
	}
	seen := Table()
	i := 1
	for i <= 120 {
		kind, id := Results2(Call("GetActionInfo", i))
		if suite.Get("safe").Invoke(kind).Has() && kind == Wrap("spell") && suite.Get("safe").Invoke(id).Has() && id.Has() && !seen.Get(id).Has() {
			seen.Set(id, true)
			name := Call("C_Spell.GetSpellName", id)
			if name.Has() {
				b.Get("row").Invoke(name, L("selectSpell"), id)
				if World.Get("C_Spell").Get("GetSpellTexture").Has() {
					b.Get("icon").Invoke(Call("C_Spell.GetSpellTexture", id))
				}
			}
		}
		i++
	}
}
func render(b V, mode string) {
	b.Get("footer").Invoke(L("chooseSpell"), L("target"), L("group"), L("guide"))
	if !World.Get("C_Spell").Has() || !World.Get("C_Spell").Get("IsSpellInRange").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	q := b.Get("query")
	if Text(q) != "" {
		if !Call("string.match", q, "^%d+$").Has() || Number(q) < 1 || Number(q) > 2147483647 || !Call("C_Spell.GetSpellName", Number(q)).Has() {
			b.Get("row").Invoke(L("invalid"), "—")
			return
		}
		db.Set("spell", Number(q))
		b.Set("chooseSpell", nil)
		b.Set("query", "")
	}
	id := db.Get("spell")
	if !id.Has() || b.Get("chooseSpell").Has() {
		chooser(b)
		return
	}
	b.Get("row").Invoke(Call("C_Spell.GetSpellName", id), id)
	b.Set("unknown", 0)
	b.Set("inside", 0)
	b.Set("far", 0)
	if mode == "check" {
		check(b, id, "target", false)
		check(b, id, "focus", false)
	} else {
		prefix := "party"
		n := 4.0
		if mode == "raid" || mode == "outside" && Call("IsInRaid").Has() {
			prefix = "raid"
			n = Number(Call("math.min", 40, Call("GetNumGroupMembers")))
		}
		i := 1.0
		for i <= n {
			check(b, id, Cat(prefix, i), mode == "outside")
			i++
		}
	}
	b.Get("row").Invoke(L("counts"), Format("%d / %d / %d", b.Get("inside"), b.Get("far"), b.Get("unknown")))
}
func main() {
	Private.Set("Render", render)
	Private.Set("Tick", 0.5)
	Private.Set("Pick", func(id V, mode string, b V) {
		suite.Get("db").Invoke(Name).Set("spell", id)
		b.Set("chooseSpell", nil)
		b.Set("page", 0)
		b.Get("edit").Do("SetText", "")
		b.Set("find", "")
	})
	Private.Set("Release", func(b V) { b.Set("chooseSpell", nil) })
	Private.Set("Switch", func(b V, mode string) { b.Set("chooseSpell", nil) })
	Private.Set("ActionButton", func(b V, i int) {
		if i == 1 {
			b.Set("chooseSpell", !b.Get("chooseSpell").Has())
			return
		}
		mode := "check"
		if i == 3 {
			mode = "party"
			if Call("IsInRaid").Has() {
				mode = "raid"
			}
		}
		suite.Get("registry").Get(Name).Get("execute").Invoke(mode)
	})
}

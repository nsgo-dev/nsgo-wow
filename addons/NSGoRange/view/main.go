package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func check(b, spell V, u string) {
	if !Call("UnitExists", u).Has() {
		return
	}
	result := Call("C_Spell.IsSpellInRange", spell, u)
	status := L("unknown")
	if suite.Get("safe").Invoke(result).Has() {
		if result.Has() {
			status = L("yes")
		} else if Text(result) == "false" {
			status = L("no")
		}
	}
	b.Get("row").Invoke(Call("UnitName", u), status)
}
func render(b V, mode string) {
	if !World.Get("C_Spell").Has() || !World.Get("C_Spell").Get("IsSpellInRange").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	q := b.Get("query")
	if Text(q) != "" {
		b.Set("query", "")
		if Call("string.match", q, "^%d+$").Has() && Number(q) > 0 && Number(q) < 2147483648 && Call("C_Spell.GetSpellName", Number(q)).Has() {
			db.Set("spell", Number(q))
		}
	}
	id := db.Get("spell")
	if !id.Has() {
		return
	}
	b.Get("row").Invoke(Call("C_Spell.GetSpellName", id), id)
	if mode == "party" {
		i := 1
		for i <= 4 {
			check(b, id, Cat("party", i))
			i++
		}
	} else {
		check(b, id, "target")
		check(b, id, "focus")
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Tick", 0.5)
}

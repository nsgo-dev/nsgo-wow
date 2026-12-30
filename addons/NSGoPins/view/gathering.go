package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var listener V

func gathering(self, event, unit, guid, spell V) {
	safe := suite.Get("safe")
	if !safe.Invoke(unit).Has() || unit != Wrap("player") || !safe.Invoke(spell).Has() || !spell.Has() || Call("InCombatLockdown").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	if !db.Get("restore").Has() {
		return
	}
	herb := spell == Wrap(2366)
	ore := spell == Wrap(2575)
	if !ore && !herb && World.Get("C_Spell").Has() && World.Get("C_Spell").Get("GetSpellName").Has() {
		title := Call("C_Spell.GetSpellName", spell)
		if !safe.Invoke(title).Has() || !title.Has() || title == Wrap("") {
			return
		}
		herb = title == Call("C_Spell.GetSpellName", 2366)
		ore = title == Call("C_Spell.GetSpellName", 2575)
	}
	if !ore && !herb {
		return
	}
	id := Call("C_Map.GetBestMapForUnit", "player")
	if !safe.Invoke(id).Has() || !id.Has() {
		return
	}
	pos := suite.Get("position").Invoke(Call("C_Map.GetPlayerMapPosition", id, "player"))
	if !pos.Has() {
		return
	}
	x := Number(pos.Get("x"))
	y := Number(pos.Get("y"))
	label := L("ore")
	if herb {
		label = L("herb")
	}
	i := 1
	for db.Get(i).Has() {
		p := db.Get(i)
		if p.Get("id") == id && p.Get("name") == Wrap(label) {
			dx := x - Number(p.Get("x"))
			dy := y - Number(p.Get("y"))
			if dx*dx+dy*dy <= 0.000016 {
				return
			}
		}
		i++
	}
	if i <= 200 {
		save(id, x, y, label)
		suite.Get("update").Invoke(Name)
	}
}
func listen() {
	if !listener.Has() {
		listener = Call("CreateFrame", "Frame")
		listener.Do("SetScript", "OnEvent", gathering)
	}
	listener.Do("UnregisterAllEvents")
	if suite.Get("db").Invoke(Name).Get("restore").Has() {
		if listener.Get("RegisterUnitEvent").Has() {
			listener.Do("RegisterUnitEvent", "UNIT_SPELLCAST_SUCCEEDED", "player")
		} else {
			listener.Do("RegisterEvent", "UNIT_SPELLCAST_SUCCEEDED")
		}
	}
}
func gatheringButtons(b V) {
	label := L("listen")
	b.Set("gatherEnabled", nil)
	if suite.Get("db").Invoke(Name).Get("restore").Has() {
		label = L("stopListen")
		b.Set("gatherEnabled", true)
	}
	b.Get("controls").Invoke(label, L("herbs"), L("ores"), L("gatherHelp"))
}
func gatherAction(b V, k int) {
	if b.Get("mode") == Wrap("remove") && removed.Has() {
		if k == 1 {
			restorePin(b)
		}
		return
	}
	if k == 1 {
		db := suite.Get("db").Invoke(Name)
		db.Set("restore", !db.Get("restore").Has())
		listen()
		return
	}
	label := L("herb")
	if k == 3 {
		label = L("ore")
	}
	suite.Get("registry").Get(Name).Get("execute").Invoke(Cat("zone ", label))
}

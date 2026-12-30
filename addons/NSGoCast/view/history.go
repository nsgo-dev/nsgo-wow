package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Consume notifications without redrawing a 40-player list for every event.
// The normal cast timer paints at most five times per second.
func capture(b V, event string, unit, guid, id V) bool {
	safe := suite.Get("safe")
	if !safe.Invoke(unit).Has() || !safe.Invoke(id).Has() || !unit.Has() || !id.Has() || suite.Get("auditing").Has() {
		return true
	}
	if unit != Wrap("player") && unit != Wrap("target") && unit != Wrap("focus") && !Call("string.match", unit, "^boss%d+$").Has() {
		return true
	}
	if !b.Get("castLog").Has() {
		b.Set("castLog", Table())
	}
	log := b.Get("castLog")
	row := Table()
	row.Set("unit", unit)
	row.Set("id", id)
	row.Set("time", Call("date", "%H:%M:%S"))
	tag := L("success")
	if event == "UNIT_SPELLCAST_CHANNEL_START" {
		tag = L("channel")
		row.Set("channel", true)
	} else if event == "UNIT_SPELLCAST_FAILED" {
		tag = L("failed")
	} else if event == "UNIT_SPELLCAST_INTERRUPTED" {
		tag = L("stopped")
	}
	row.Set("tag", tag)
	Call("table.insert", log, 1, row)
	log.Set(51, nil)
	return true
}
func history(b V) {
	log := b.Get("castLog")
	if !log.Has() {
		b.Get("row").Invoke(L("listening"), "")
		return
	}
	i := 1
	api := World.Get("C_Spell")
	choice := Number(b.Get("choice"))
	for log.Get(i).Has() {
		row := log.Get(i)
		if choice == 1 || choice == 2 && !row.Get("channel").Has() || choice == 3 && row.Get("channel").Has() {
			id := row.Get("id")
			name := Wrap(Cat("#", id))
			if api.Has() && api.Get("GetSpellName").Has() {
				text := Call("C_Spell.GetSpellName", id)
				if suite.Get("safe").Invoke(text).Has() && text.Has() {
					name = text
				}
			}
			b.Get("row").Invoke(Cat(row.Get("time"), "  ", name), Cat(castUnit(Text(row.Get("unit"))), "  ", row.Get("tag")))
			if api.Has() && api.Get("GetSpellTexture").Has() {
				icon := Call("C_Spell.GetSpellTexture", id)
				if suite.Get("safe").Invoke(icon).Has() && icon.Has() {
					b.Get("icon").Invoke(icon)
				}
			}
		}
		i++
	}
}

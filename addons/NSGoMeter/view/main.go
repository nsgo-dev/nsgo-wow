package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func readable(v V) bool { return suite.Get("safe").Invoke(v).Has() && v.Has() }

func metricRow(b, name, src, max, token V) {
	// Never compare, sort or format secret combat amounts in addon code.
	if b.Get("rate").Has() {
		b.Get("number").Invoke(name, src.Get("amountPerSecond"), nil, token)
	} else {
		b.Get("number").Invoke(name, src.Get("totalAmount"), max, token)
	}
}
func controls(b V, note string) {
	rate := L("rate")
	if b.Get("rate").Has() {
		rate = L("total")
	}
	back := L("current")
	if b.Get("source").Has() {
		back = L("back")
	}
	if b.Get("detailSpell").Has() {
		back = L("backSpells")
		rate = L("abilities")
	}
	first := L("history")
	if b.Get("history").Has() {
		rate = L("latest")
	}
	b.Get("footer").Invoke(first, back, rate, note)
}
func render(b V, mode string) {
	controls(b, L("unavailable"))
	meter := World.Get("C_DamageMeter")
	if !meter.Has() || !meter.Get("GetCombatSessionFromType").Has() || !meter.Get("IsDamageMeterAvailable").Has() {
		return
	}
	enabled, reason := Results2(Call("C_DamageMeter.IsDamageMeterAvailable"))
	if !enabled.Has() {
		if readable(reason) && reason != Wrap("") {
			b.Set("emptyHint", reason)
		}
		return
	}
	b.Set("emptyHint", L("noFight"))
	types := World.Get("Enum").Get("DamageMeterType")
	session := World.Get("Enum").Get("DamageMeterSessionType").Get("Current")
	metric := types.Get("DamageDone")
	if mode == "defense" {
		metric = types.Get("DamageTaken")
		if b.Get("defenseChoice") == Wrap(2) {
			metric = types.Get("AvoidableDamageTaken")
		}
		if b.Get("defenseChoice") == Wrap(3) {
			metric = types.Get("Dispels")
		}
		b.Get("controls").Invoke(L("taken"), L("avoidable"), L("dispel"), nil)
	} else if mode == "heal" {
		metric = types.Get("HealingDone")
	} else if mode == "interrupt" {
		metric = types.Get("Interrupts")
	} else if mode == "overall" {
		session = World.Get("Enum").Get("DamageMeterSessionType").Get("Overall")
	}
	if !metric.Has() {
		return
	}
	id := b.Get("session")
	src := b.Get("source")
	if (src.Has() || id.Has() || b.Get("history").Has()) && Call("InCombatLockdown").Has() {
		b.Set("emptyHint", L("restricted"))
		controls(b, L("restricted"))
		return
	}
	if b.Get("history").Has() || id.Has() {
		if b.Get("history").Has() {
			b.Set("emptyHint", L("noHistory"))
		}
		if !meter.Get("GetAvailableCombatSessions").Has() {
			return
		}
		list := Call("C_DamageMeter.GetAvailableCombatSessions")
		i := 1
		found := false
		for list.Has() && list.Get(i).Has() {
			s := list.Get(i)
			if readable(s.Get("sessionID")) {
				if b.Get("history").Has() {
					duration := "—"
					if readable(s.Get("durationSeconds")) {
						duration = Text(suite.Get("time").Invoke(s.Get("durationSeconds")))
					}
					b.Get("row").Invoke(s.Get("name"), duration, s)
				} else if s.Get("sessionID") == id {
					found = true
				}
			}
			i++
		}
		if b.Get("history").Has() {
			if Number(b.Get("n")) == 0 {
				controls(b, L("emptyHistoryHint"))
				return
			}
			controls(b, L("choose"))
			return
		}
		if !found {
			b.Set("emptyHint", L("ended"))
			return
		}
	}
	var data V
	if src.Has() {
		guid := src.Get("sourceGUID")
		creature := src.Get("sourceCreatureID")
		if !suite.Get("safe").Invoke(guid).Has() || !suite.Get("safe").Invoke(creature).Has() {
			return
		}
		if id.Has() && meter.Get("GetCombatSessionSourceFromID").Has() {
			data = Call("C_DamageMeter.GetCombatSessionSourceFromID", id, metric, guid, creature)
		} else if !id.Has() && meter.Get("GetCombatSessionSourceFromType").Has() {
			data = Call("C_DamageMeter.GetCombatSessionSourceFromType", session, metric, guid, creature)
		}
		if !data.Has() {
			return
		}
		spells := data.Get("combatSpells")
		if b.Get("detailSpell").Has() {
			showTargets(b, spells)
			controls(b, L("targets"))
			return
		}
		i := 1
		for spells.Has() && spells.Get(i).Has() {
			s := spells.Get(i)
			name := Wrap("—")
			if readable(s.Get("spellID")) {
				if s.Get("spellID") == Wrap(0) {
					name = Wrap(L("attack"))
				} else {
					name = Call("C_Spell.GetSpellName", s.Get("spellID"))
				}
				if !name.Has() {
					name = s.Get("spellID")
				}
			}
			var key V
			if readable(s.Get("spellID")) && readable(s.Get("combatSpellDetails")) {
				key = s.Get("spellID")
			}
			metricRow(b, name, s, data.Get("maxAmount"), key)
			if readable(s.Get("spellID")) && s.Get("spellID") != Wrap(0) && World.Get("C_Spell").Get("GetSpellTexture").Has() {
				b.Get("icon").Invoke(Call("C_Spell.GetSpellTexture", s.Get("spellID")))
			}
			i++
		}
		controls(b, L("abilityHint"))
		return
	}
	if id.Has() {
		if !meter.Get("GetCombatSessionFromID").Has() {
			return
		}
		data = Call("C_DamageMeter.GetCombatSessionFromID", id, metric)
	} else {
		data = Call("C_DamageMeter.GetCombatSessionFromType", session, metric)
	}
	if !data.Has() {
		return
	}
	personal := Text(b.Get("query")) == "me"
	sources := data.Get("combatSources")
	i := 1
	for sources.Has() && sources.Get(i).Has() {
		s := sources.Get(i)
		var key V
		if !Call("InCombatLockdown").Has() && (readable(s.Get("sourceGUID")) || readable(s.Get("sourceCreatureID"))) {
			key = s
		}
		if !personal || readable(s.Get("isLocalPlayer")) {
			metricRow(b, s.Get("name"), s, data.Get("maxAmount"), key)
		}
		i++
	}
	if personal {
		controls(b, Cat(L("personal"), "  ·  ", L("drill")))
	} else if id.Has() {
		controls(b, Cat(L("history"), "  ·  #", id, "    ", L("drill")))
	} else {
		controls(b, L("drill"))
	}
}
func showTargets(b, spells V) {
	b.Set("emptyHint", L("noTargets"))
	i := 1
	for spells.Has() && spells.Get(i).Has() {
		s := spells.Get(i)
		if readable(s.Get("spellID")) && s.Get("spellID") == b.Get("detailSpell") && readable(s.Get("combatSpellDetails")) {
			t := s.Get("combatSpellDetails")
			if readable(t.Get("unitName")) && t.Get("unitName") != Wrap("") && readable(t.Get("amount")) {
				b.Get("number").Invoke(t.Get("unitName"), t.Get("amount"), nil, nil)
			}
		}
		i++
	}
}
func clear(b V) {
	b.Set("detailSpell", nil)
	b.Set("source", nil)
	b.Set("history", nil)
	b.Set("session", nil)
	b.Set("rate", nil)
}
func main() {
	Private.Set("Render", render)
	Private.Set("Operate", func(b V, k int) {
		if b.Get("mode") == Wrap("defense") {
			b.Set("defenseChoice", k)
			b.Set("source", nil)
			b.Set("detailSpell", nil)
			b.Set("page", 0)
		}
	})
	Private.Set("Tick", 1)
	Private.Set("Pick", func(key V, mode string, b V) {
		b.Set("page", 0)
		if b.Get("history").Has() {
			b.Set("history", nil)
			b.Set("session", key.Get("sessionID"))
		} else if b.Get("source").Has() {
			b.Set("detailSpell", key)
		} else {
			b.Set("source", key)
		}
	})
	Private.Set("Release", func(b V) { clear(b); b.Set("defenseChoice", nil) })
	Private.Set("Switch", func(b V) { clear(b); b.Set("defenseChoice", nil) })
	Private.Set("ActionButton", func(b V, i int) {
		if b.Get("history").Has() {
			if i == 3 && World.Get("C_DamageMeter").Get("GetAvailableCombatSessions").Has() {
				rows := Call("C_DamageMeter.GetAvailableCombatSessions")
				j := 1
				var latest V
				for rows.Has() && rows.Get(j).Has() {
					entry := rows.Get(j)
					if readable(entry.Get("sessionID")) && (!latest.Has() || Number(entry.Get("sessionID")) > Number(latest)) {
						latest = entry.Get("sessionID")
					}
					j++
				}
				if latest.Has() {
					clear(b)
					b.Set("session", latest)
				}
			} else if i != 3 {
				clear(b)
			}
		} else if i == 1 {
			clear(b)
			b.Set("history", true)
		} else if b.Get("detailSpell").Has() {
			b.Set("detailSpell", nil)
		} else if i == 2 {
			if b.Get("source").Has() {
				b.Set("source", nil)
			} else {
				clear(b)
			}
		} else {
			b.Set("rate", !b.Get("rate").Has())
		}
	})
}

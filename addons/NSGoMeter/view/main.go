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
	b.Get("footer").Invoke(L("history"), back, rate, note)
}
func render(b V, mode string) {
	controls(b, L("unavailable"))
	meter := World.Get("C_DamageMeter")
	if !meter.Has() || !meter.Get("GetCombatSessionFromType").Has() || !meter.Get("IsDamageMeterAvailable").Has() || !Call("C_DamageMeter.IsDamageMeterAvailable").Has() {
		return
	}
	types := World.Get("Enum").Get("DamageMeterType")
	session := World.Get("Enum").Get("DamageMeterSessionType").Get("Current")
	metric := types.Get("DamageDone")
	if mode == "heal" {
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
		controls(b, L("restricted"))
		return
	}
	if b.Get("history").Has() || id.Has() {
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
			controls(b, L("choose"))
			return
		}
		if !found {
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
		i := 1
		for spells.Has() && spells.Get(i).Has() {
			s := spells.Get(i)
			name := Wrap("—")
			if readable(s.Get("spellID")) {
				name = Call("C_Spell.GetSpellName", s.Get("spellID"))
				if !name.Has() {
					name = s.Get("spellID")
				}
			}
			metricRow(b, name, s, data.Get("maxAmount"), Wrap(nil))
			i++
		}
		controls(b, L("abilities"))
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
func clear(b V) {
	b.Set("source", nil)
	b.Set("history", nil)
	b.Set("session", nil)
	b.Set("rate", nil)
}
func main() {
	Private.Set("Render", render)
	Private.Set("Tick", 1)
	Private.Set("Pick", func(key V, mode string, b V) {
		b.Set("page", 0)
		if b.Get("history").Has() {
			b.Set("history", nil)
			b.Set("session", key.Get("sessionID"))
		} else {
			b.Set("source", key)
		}
	})
	Private.Set("Release", clear)
	Private.Set("Switch", clear)
	Private.Set("ActionButton", func(b V, i int) {
		if i == 1 {
			clear(b)
			b.Set("history", true)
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

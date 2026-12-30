package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func resetGuide(b V) {
	closePlan(b)
	b.Set("cardID", nil)
	b.Set("cardFilter", nil)
	b.Set("guideTier", nil)
	b.Set("guideRaid", nil)
	b.Set("guideBoss", nil)
	b.Set("guideInstance", nil)
	b.Set("guideFilter", nil)
}
func selected(b V) string {
	f := b.Get("guideFilter")
	if f == Wrap(1) {
		return L("priority")
	}
	if f == Wrap(2) {
		return L("tank")
	}
	if f == Wrap(3) {
		return L("healer")
	}
	if f == Wrap(4) {
		return L("damage")
	}
	if f == Wrap(5) {
		return L("interrupt")
	}
	return L("all")
}
func priorities() V {
	db := suite.Get("db").Invoke(Name)
	if !db.Get("star").Has() {
		db.Set("star", Table())
	}
	return db.Get("star")
}
func mechanic(b, id, section V) {
	flags := Table()
	if World.Get("C_EncounterJournal").Get("GetSectionIconFlags").Has() {
		list := Call("C_EncounterJournal.GetSectionIconFlags", id)
		i := 1
		for list.Has() && list.Get(i).Has() {
			flags.Set(list.Get(i), true)
			i++
		}
	}
	star := priorities().Get(id).Has()
	f := b.Get("guideFilter")
	if f == Wrap(1) && !flags.Get(4).Has() && !flags.Get(5).Has() && !flags.Get(6).Has() || f == Wrap(2) && !flags.Get(0).Has() || f == Wrap(3) && !flags.Get(2).Has() || f == Wrap(4) && !flags.Get(1).Has() || f == Wrap(5) && !flags.Get(6).Has() || f == Wrap(6) && !star {
		return
	}
	description := section.Get("description")
	tag := L("ability")
	if !section.Get("spellID").Has() || section.Get("spellID") == Wrap(0) {
		tag = L("phase")
	}
	if flags.Get(6).Has() {
		tag = L("interrupt")
	} else if flags.Get(4).Has() {
		tag = L("lethal")
	} else if flags.Get(5).Has() {
		tag = L("important")
	} else if flags.Get(7).Has() || flags.Get(8).Has() || flags.Get(9).Has() || flags.Get(10).Has() {
		tag = L("dispel")
	}
	role := ""
	if flags.Get(0).Has() {
		role = L("tank")
	} else if flags.Get(2).Has() {
		role = L("healer")
	} else if flags.Get(1).Has() {
		role = L("damage")
	}
	title := Text(section.Get("title"))
	if star {
		title = Cat("* ", title)
	}
	token := Table()
	token.Set("section", id)
	token.Set("body", description)
	b.Get("row").Invoke(title, Cat(role, "  ", tag), token)
	if section.Get("abilityIcon").Has() && section.Get("abilityIcon") != Wrap(0) {
		b.Get("icon").Invoke(section.Get("abilityIcon"))
	}
}
func readSections(b, root V) {
	// The journal is a sibling/child graph. Bound traversal even if a client
	// supplies a cycle. A section may be shared by multiple phases.
	pending := Table()
	seen := Table()
	pending.Set(1, root)
	n := 0
	for pending.Get(1).Has() && n < 512 {
		id := Call("table.remove", pending)
		if !seen.Get(id).Has() && Number(id) > 0 {
			n++
			seen.Set(id, true)
			section := Call("C_EncounterJournal.GetSectionInfo", id)
			if section.Has() {
				if section.Get("siblingSectionID").Has() {
					Call("table.insert", pending, section.Get("siblingSectionID"))
				}
				if section.Get("firstChildSectionID").Has() {
					Call("table.insert", pending, section.Get("firstChildSectionID"))
				}
				if section.Get("title").Has() {
					mechanic(b, id, section)
				}
			}
		}
	}
}
func journal(b V) {
	tier := b.Get("guideTier")
	raid := b.Get("guideRaid").Has()
	instance := b.Get("guideInstance")
	boss := b.Get("guideBoss")
	if instance.Has() && World.Get("EJ_SelectInstance").Has() {
		// Retail does not enumerate bosses until a journal instance has been selected.
		Call("EJ_SelectInstance", instance.Get("id"))
		if boss.Has() && World.Get("EJ_SelectEncounter").Has() {
			Call("EJ_SelectEncounter", boss.Get("boss"))
		}
	}
	if boss.Has() {
		b.Get("footer").Invoke(L("back"), selected(b), L("marked"), L("guideHint"))
		readSections(b, boss.Get("root"))
		if b.Get("n") == Wrap(0) {
			b.Get("note").Do("SetText", L("noEntry"))
		}
		return
	}
	if instance.Has() {
		b.Get("footer").Invoke(L("back"), L("raids"), L("instances"), instance.Get("name"))
		i := 1
		for i <= 80 {
			name, body, id, root := Results4(Call("EJ_GetEncounterInfoByIndex", i, instance.Get("id")))
			if !name.Has() {
				break
			}
			row := Table()
			row.Set("boss", id)
			row.Set("root", root)
			row.Set("body", body)
			b.Get("row").Invoke(name, L("guide"), row)
			i++
		}
		return
	}
	title := Call("EJ_GetTierInfo", tier)
	label := L("raids")
	change := L("instances")
	if !raid {
		label = L("instances")
		change = L("raids")
	}
	b.Get("footer").Invoke(L("older"), L("newer"), change, Cat(title, " · ", label))
	i := 1
	for i <= 120 {
		id, name, body := Results3(Call("EJ_GetInstanceByIndex", i, raid))
		if !id.Has() {
			break
		}
		row := Table()
		row.Set("id", id)
		row.Set("name", name)
		row.Set("body", body)
		b.Get("row").Invoke(name, label, row)
		i++
	}
}
func guide(b V) {
	b.Get("footer").Invoke(L("older"), L("newer"), L("instances"), L("guide"))
	if Call("InCombatLockdown").Has() || World.Get("EncounterJournal").Has() && World.Get("EncounterJournal").Do("IsShown").Has() {
		b.Get("note").Do("SetText", L("busy"))
		return
	}
	if !World.Get("EJ_GetNumTiers").Has() || !World.Get("EJ_GetCurrentTier").Has() || !World.Get("EJ_SelectTier").Has() || !World.Get("C_EncounterJournal").Has() {
		b.Get("note").Do("SetText", L("unavailable"))
		return
	}
	old := Call("EJ_GetCurrentTier")
	if !old.Has() || Number(old) < 1 {
		b.Get("note").Do("SetText", L("unavailable"))
		return
	}
	if !b.Get("guideTier").Has() {
		b.Set("guideTier", Call("EJ_GetNumTiers"))
		b.Set("guideRaid", true)
	}
	var previous V
	if b.Get("guideInstance").Has() && World.Get("EJ_GetCurrentInstance").Has() {
		previous = Call("EJ_GetCurrentInstance")
	}
	target := b.Get("guideTier")
	if old != target {
		Call("EJ_SelectTier", target)
	}
	ok, err := Results2(Call("pcall", journal, b))
	if old != target {
		Call("EJ_SelectTier", old)
	}
	if previous.Has() && Number(previous) > 0 && previous != b.Get("guideInstance").Get("id") && World.Get("EJ_SelectInstance").Has() {
		Call("EJ_SelectInstance", previous)
	}
	if !ok.Has() {
		Call("error", err)
	}
}
func guideButton(b V, i int) {
	if !b.Get("guideTier").Has() {
		return
	}
	if b.Get("guideBoss").Has() {
		if i == 1 {
			b.Set("guideBoss", nil)
			b.Set("guideFilter", nil)
		} else if i == 2 {
			n := 0.0
			if b.Get("guideFilter").Has() {
				n = Number(b.Get("guideFilter"))
			}
			b.Set("guideFilter", Call("math.fmod", n+1, 6))
		} else if b.Get("guideFilter") == Wrap(6) {
			b.Set("guideFilter", nil)
		} else {
			b.Set("guideFilter", 6)
		}
	} else if b.Get("guideInstance").Has() {
		b.Set("guideInstance", nil)
		if i != 1 {
			b.Set("guideRaid", i == 2)
		}
	} else if i == 3 {
		b.Set("guideRaid", !b.Get("guideRaid").Has())
	} else {
		next := Number(b.Get("guideTier")) - 1
		if i == 2 {
			next = next + 2
		}
		if next < 1 {
			next = Number(Call("EJ_GetNumTiers"))
		} else if next > Number(Call("EJ_GetNumTiers")) {
			next = 1
		}
		b.Set("guideTier", next)
	}
	clearSearch(b)
}
func clearSearch(b V) {
	b.Set("page", 0)
	b.Set("find", "")
	b.Get("edit").Do("SetText", "")
}
func guidePick(t V, mode string, b V) {
	if mode == "plan" {
		if t.Get("pin").Has() {
			toggleCard(t.Get("pin"))
		} else {
			b.Set("cardID", t.Get("cardID"))
			clearSearch(b)
		}
		return
	}
	if mode != "guide" {
		return
	}
	if t.Get("section").Has() {
		marks := priorities()
		id := t.Get("section")
		if marks.Get(id).Has() {
			marks.Set(id, nil)
		} else {
			marks.Set(id, true)
		}
		return
	}
	if t.Get("boss").Has() {
		b.Set("guideBoss", t)
	} else {
		b.Set("guideInstance", t)
	}
	clearSearch(b)
}

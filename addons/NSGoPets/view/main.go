package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func currentPet() V {
	api := World.Get("C_PetJournal")
	if api.Has() && api.Get("GetSummonedPetGUID").Has() {
		return Call("C_PetJournal.GetSummonedPetGUID")
	}
	return Wrap(nil)
}
func petLabel(id V) string {
	if !World.Get("C_PetJournal").Get("GetSummonedPetGUID").Has() {
		return L("callPet")
	}
	if id == currentPet() {
		return L("dismiss")
	}
	return L("summon")
}
func render(b V, mode string) {
	if !World.Get("C_PetJournal").Has() || !World.Get("C_PetJournal").Get("GetOwnedPetIDs").Has() {
		return
	}
	active := currentPet()
	p := b.Get("gallery")
	if p.Has() && p.Get("key").Has() && p.Get("module") == Wrap(Name) {
		p.Get("action").Get("label").Do("SetText", petLabel(p.Get("key")))
	}
	ids := Call("C_PetJournal.GetOwnedPetIDs")
	if !ids.Has() {
		return
	}
	i := 1
	counts := Table()
	rows := Table()
	for ids.Get(i).Has() {
		a := Call("C_PetJournal.GetPetInfoTableByPetID", ids.Get(i))
		if a.Has() && a.Get("speciesID").Has() {
			id := a.Get("speciesID")
			if !counts.Get(id).Has() {
				counts.Set(id, 0)
			}
			counts.Set(id, Number(counts.Get(id))+1)
			row := Table()
			row.Set("info", a)
			row.Set("guid", ids.Get(i))
			Call("table.insert", rows, row)
		}
		i++
	}
	choice := Number(b.Get("choice"))
	i = 1
	for rows.Get(i).Has() {
		info := rows.Get(i).Get("info")
		copies := Number(counts.Get(info.Get("speciesID")))
		if choice == 1 || choice == 2 && copies > 1 || choice == 3 && info.Get("isWild").Has() {
			name := info.Get("name")
			if !name.Has() {
				name = info.Get("speciesID")
			}
			level := info.Get("petLevel")
			if (mode == "all" || mode == "star" && info.Get("isFavorite").Has() || mode == "trade" && info.Get("tradable").Has() || mode == "train" && info.Get("canBattle").Has() && level.Has() && Number(level) < 25) && (suite.Get("matches").Invoke(name, b.Get("query")).Has() || Text(info.Get("speciesID")) == Text(b.Get("query")) || info.Get("customName").Has() && suite.Get("matches").Invoke(info.Get("customName"), b.Get("query")).Has()) {
				detail := Cat("#", info.Get("speciesID"))
				if level.Has() {
					detail = Cat(level, "    ", detail)
				}
				if copies > 1 {
					detail = Cat(Format(L("copies"), copies), "   ", detail)
				}
				if info.Get("customName").Has() {
					name = Wrap(Cat(info.Get("customName"), " · ", name))
				}
				if rows.Get(i).Get("guid") == active {
					detail = Cat("|cff99edab", L("summoned"), "|r  ", level)
				}
				b.Get("row").Invoke(name, detail, rows.Get(i).Get("guid"))
				b.Get("icon").Invoke(info.Get("icon"))
			}
		}
		i++
	}
}
func callPet(id V) {
	api := World.Get("C_PetJournal")
	if !Call("InCombatLockdown").Has() && api.Get("SummonPetByGUID").Has() && api.Get("PetIsSummonable").Has() && Call("C_PetJournal.PetIsSummonable", id).Has() {
		Call("C_PetJournal.SummonPetByGUID", id)
	}
}
func main() {
	Private.Set("Pick", func(id V, mode string, b V) {
		api := World.Get("C_PetJournal")
		r := Call("C_PetJournal.GetPetInfoTableByPetID", id)
		if !r.Has() {
			suite.Get("hideModel").Invoke(b)
			return
		}
		name := r.Get("name")
		if r.Get("customName").Has() {
			name = r.Get("customName")
		}
		note := Cat("#", r.Get("speciesID"))
		if r.Get("petLevel").Has() {
			note = Cat(note, " · ", L("level"), " ", r.Get("petLevel"))
		}
		if r.Get("maxXP").Has() && Number(r.Get("maxXP")) > 0 && r.Get("xp").Has() {
			note = Cat(note, " · XP ", r.Get("xp"), "/", r.Get("maxXP"))
		}
		if api.Get("GetPetStats").Has() {
			hp, max, power, speed := Results4(Call("C_PetJournal.GetPetStats", id))
			if hp.Has() && max.Has() && power.Has() && speed.Has() {
				note = Cat(note, "\n", Format(L("stats"), hp, max, power, speed))
			}
		}
		if r.Get("sourceText").Has() {
			note = Cat(note, "\n", r.Get("sourceText"))
		}
		var action V
		if api.Get("SummonPetByGUID").Has() && api.Get("PetIsSummonable").Has() && Call("C_PetJournal.PetIsSummonable", id).Has() {
			action = Wrap(callPet)
		}
		suite.Get("showModel").Invoke(b, id, r.Get("displayID"), name, note, petLabel(id), action)
	})
	Private.Set("Filter", true)
	Private.Set("Render", render)
}

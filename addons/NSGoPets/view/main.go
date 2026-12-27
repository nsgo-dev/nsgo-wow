package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("C_PetJournal").Has() || !World.Get("C_PetJournal").Get("GetOwnedPetIDs").Has() {
		return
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
			Call("table.insert", rows, a)
		}
		i++
	}
	choice := Number(b.Get("choice"))
	i = 1
	for rows.Get(i).Has() {
		info := rows.Get(i)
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
				b.Get("row").Invoke(name, detail)
				b.Get("icon").Invoke(info.Get("icon"))
			}
		}
		i++
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
}

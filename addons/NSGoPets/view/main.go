package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("C_PetJournal").Has() || !World.Get("C_PetJournal").Get("GetOwnedPetIDs").Has() {
		return
	}
	ids := Call("C_PetJournal.GetOwnedPetIDs")
	i := 1
	for ids.Get(i).Has() {
		info := Call("C_PetJournal.GetPetInfoTableByPetID", ids.Get(i))
		if info.Has() {
			name := info.Get("name")
			if !name.Has() {
				name = info.Get("speciesID")
			}
			level := info.Get("petLevel")
			if (mode == "all" || mode == "star" && info.Get("isFavorite").Has() || mode == "trade" && info.Get("tradable").Has() || mode == "train" && info.Get("canBattle").Has() && level.Has() && Number(level) < 25) && suite.Get("matches").Invoke(name, b.Get("query")).Has() {
				detail := Cat("#", info.Get("speciesID"))
				if level.Has() {
					detail = Cat(level, "    ", detail)
				}
				b.Get("row").Invoke(name, detail)
			}
		}
		i++
	}
}
func main() {
	Private.Set("Render", render)
}

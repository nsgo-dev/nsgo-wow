package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Never update or delete a set. The action only requests a fresh name.
func available() string {
	used := Table()
	ids := Call("C_EquipmentSet.GetEquipmentSetIDs")
	i := 1
	for ids.Has() && ids.Get(i).Has() {
		name := Call("C_EquipmentSet.GetEquipmentSetInfo", ids.Get(i))
		if name.Has() {
			used.Set(name, true)
		}
		i++
	}
	i = 1
	for i <= 99 {
		title := Format("NSGo %02d", i)
		if !used.Get(title).Has() {
			return title
		}
		i++
	}
	return ""
}
func signature() string {
	data := ""
	i := 1
	for i <= 19 {
		link := Call("GetInventoryItemLink", "player", i)
		data = Cat(data, "/", Text(link))
		i++
	}
	return data
}
func equippedIcon() V {
	if !World.Get("GetInventoryItemTexture").Has() {
		return Wrap(nil)
	}
	icon := Call("GetInventoryItemTexture", "player", 16)
	if icon.Has() {
		return icon
	}
	return Call("GetInventoryItemTexture", "player", 5)
}
func preview(b V) {
	title := available()
	api := World.Get("C_EquipmentSet")
	if title == "" {
		b.Get("row").Invoke(L("full"), "")
		return
	}
	if !World.Get("GetInventoryItemLink").Has() || !api.Get("CreateEquipmentSet").Has() {
		b.Get("row").Invoke(L("unsupported"), "")
		return
	}
	label := L("create")
	if pending == Wrap(title) && Number(Call("GetTime")) <= deadline {
		label = L("again")
	}
	b.Get("row").Invoke(label, title, title)
	b.Get("icon").Invoke(equippedIcon())
	i := 1
	for i <= 19 {
		link := Call("GetInventoryItemLink", "player", i)
		if link.Has() {
			b.Get("row").Invoke(link, Format(L("slot"), i))
			if World.Get("GetInventoryItemTexture").Has() {
				b.Get("icon").Invoke(Call("GetInventoryItemTexture", "player", i))
			}
		}
		i++
	}
}

var gearKey = ""

func create(name V) {
	now := Number(Call("GetTime"))
	if Text(name) != available() {
		cancel()
		return
	}
	snap := signature()
	if pending != name || now > deadline || snap != gearKey {
		pending = name
		deadline = now + 5
		gearKey = snap
		return
	}
	cancel()
	ok := Call("pcall", World.Get("C_EquipmentSet").Get("CreateEquipmentSet"), name, equippedIcon())
	if !ok.Has() {
		Call("print", L("failed"))
		return
	}
	Call("print", name, L("check"))
}

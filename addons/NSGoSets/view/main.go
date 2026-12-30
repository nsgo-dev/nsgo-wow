package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var pending V
var deadline = 0.0

func cancel() { pending = Wrap(nil); gearKey = "" }
func content(b, id V) {
	if !World.Get("C_EquipmentSet").Get("GetItemIDs").Has() {
		return
	}
	items := Call("C_EquipmentSet.GetItemIDs", id)
	i := 1
	for items.Has() && i <= 19 {
		item := items.Get(i)
		if item.Has() && Number(item) > 0 {
			name := Wrap(Cat("#", item))
			if World.Get("C_Item").Has() && World.Get("C_Item").Get("GetItemNameByID").Has() {
				title := Call("C_Item.GetItemNameByID", item)
				if title.Has() {
					name = title
				}
			}
			b.Get("row").Invoke(name, Format(L("slot"), i))
			if World.Get("C_Item").Has() && World.Get("C_Item").Get("GetItemIconByID").Has() {
				b.Get("icon").Invoke(Call("C_Item.GetItemIconByID", item))
			}
		}
		i++
	}
}
func render(b V, mode string) {
	api := World.Get("C_EquipmentSet")
	if !api.Has() || !api.Get("GetEquipmentSetIDs").Has() {
		return
	}
	if mode == "save" {
		preview(b)
		return
	}
	ids := Call("C_EquipmentSet.GetEquipmentSetIDs")
	i := 1
	for ids.Has() && ids.Get(i).Has() {
		id := ids.Get(i)
		name, icon, _, equipped, total, worn, _, lost, _ := Results9(Call("C_EquipmentSet.GetEquipmentSetInfo", id))
		if name.Has() && (mode != "missing" || Number(lost) > 0) {
			value := Cat(worn, " / ", total)
			if equipped.Has() {
				value = L("active")
			} else if Number(lost) > 0 {
				value = Format(L("lost"), lost)
			} else if mode == "equip" {
				value = L("equip")
				if pending == id && Number(Call("GetTime")) <= deadline {
					value = L("confirm")
				}
			}
			b.Get("row").Invoke(name, value, id)
			b.Get("icon").Invoke(icon)
			b.Get("progress").Invoke(worn, total)
			if mode == "items" {
				content(b, id)
			}
		}
		i++
	}
}
func pick(id V, mode string) {
	if mode == "save" {
		create(id)
		return
	}
	name, _, _, equipped, _, worn, bag, lost, _ := Results9(Call("C_EquipmentSet.GetEquipmentSetInfo", id))
	if !name.Has() {
		cancel()
		return
	}
	if mode != "equip" || equipped.Has() || Number(lost) > 0 {
		cancel()
		Call("print", name, Format(L("bagged"), worn, bag, lost))
		return
	}
	now := Number(Call("GetTime"))
	if pending != id || now > deadline {
		pending = id
		deadline = now + 5
		return
	}
	cancel()
	api := World.Get("C_EquipmentSet")
	if !api.Get("UseEquipmentSet").Has() || api.Get("EquipmentSetContainsLockedItems").Has() && Call("C_EquipmentSet.EquipmentSetContainsLockedItems", id).Has() || !Call("C_EquipmentSet.UseEquipmentSet", id).Has() {
		Call("print", L("failed"))
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
	Private.Set("Confirm", cancel)
}

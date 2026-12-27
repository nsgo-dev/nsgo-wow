package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func readSlot(i int) string {
	if !Call("C_ActionBar.HasAction", i).Has() {
		return "—"
	}
	if World.Get("GetActionInfo").Has() {
		kind, id := Results2(Call("GetActionInfo", i))
		if suite.Get("safe").Invoke(kind).Has() && suite.Get("safe").Invoke(id).Has() {
			return Cat(Text(kind), " ", Text(id))
		}
	}
	return Text(Call("C_ActionBar.GetActionTexture", i))
}
func render(b V, mode string) {
	if Call("InCombatLockdown").Has() {
		b.Get("row").Invoke(L("blocked"), "")
		return
	}
	if !World.Get("C_ActionBar").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	if mode == "save" {
		b.Get("row").Invoke(L("snapshot"), "+", 1)
		if db.Get("time").Has() {
			b.Get("row").Invoke(db.Get("time"), "120")
		}
		return
	}
	used := 0
	seen := Table()
	duplicates := 0
	i := 1
	for i <= 120 {
		now := readSlot(i)
		old := db.Get(i)
		if now != "—" {
			used++
			if seen.Get(now).Has() {
				duplicates++
			}
			seen.Set(now, true)
		}
		if mode == "layout" || mode == "gaps" && now == "—" || mode == "diff" && old.Has() && Text(old) != now {
			label := Format(L("slot"), Number(Call("math.floor", (i-1)/12))+1, (i-1)%12+1)
			if mode == "diff" {
				label = Cat(label, "   ", old, " →")
			}
			if mode == "gaps" {
				now = L("emptySlot")
				if old.Has() && Text(old) != "—" {
					now = L("missing")
				}
			}
			b.Get("row").Invoke(label, now)
		}
		i++
	}
	if mode == "layout" || mode == "gaps" {
		b.Get("row").Invoke(L("filled"), Cat(used, " / 120"))
		b.Get("row").Invoke(L("duplicate"), duplicates)
	}
}
func pick(token V, mode string) {
	if mode != "save" {
		return
	}
	db := suite.Get("db").Invoke(Name)
	i := 1
	for i <= 120 {
		db.Set(i, readSlot(i))
		i++
	}
	db.Set("time", Call("date", "%Y-%m-%d %H:%M"))
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

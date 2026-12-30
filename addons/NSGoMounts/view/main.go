package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var cache V
var suite = World.Get("NSGoWoW")

// Cache only while this window is open. Refiltering a large journal should
// not repeat all native mount lookups for every character typed.
func invalidate() { cache = Wrap(nil) }
func mounts() V {
	if cache.Has() {
		return cache
	}
	rows := Table()
	ids := Call("C_MountJournal.GetMountIDs")
	i := 1
	for ids.Has() && ids.Get(i).Has() {
		id := ids.Get(i)
		name, _, icon, _, usable, _, favorite, _, _, hidden, owned, _ := Results12(Call("C_MountJournal.GetMountInfoByID", id))
		if name.Has() && !hidden.Has() {
			entry := Table()
			entry.Set("id", id)
			entry.Set("name", name)
			entry.Set("icon", icon)
			entry.Set("owned", owned)
			entry.Set("usable", usable)
			entry.Set("favorite", favorite)
			Call("table.insert", rows, entry)
		}
		i++
	}
	cache = rows
	return rows
}
func render(b V, mode string) {
	api := World.Get("C_MountJournal")
	if !api.Has() || !api.Get("GetMountIDs").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	rows := mounts()
	i := 1
	for rows.Get(i).Has() {
		e := rows.Get(i)
		id := e.Get("id")
		owned := e.Get("owned").Has()
		if (mode == "owned" && owned || mode == "usable" && owned && e.Get("usable").Has() || mode == "missing" && !owned || mode == "list" && db.Get(id).Has()) && (b.Get("choice") != Wrap(3) || e.Get("favorite").Has()) && (suite.Get("matches").Invoke(e.Get("name"), b.Get("query")).Has() || Text(id) == Text(b.Get("query"))) {
			label := L("missing")
			if owned {
				label = L("owned")
			}
			if b.Get("choice") == Wrap(2) {
				label = L("add")
			}
			if db.Get(id).Has() {
				label = L("saved")
			}
			b.Get("row").Invoke(e.Get("name"), label, id)
			b.Get("icon").Invoke(e.Get("icon"))
		}
		i++
	}
}
func callMount(id V) {
	if Call("InCombatLockdown").Has() || !World.Get("C_MountJournal").Get("SummonByID").Has() {
		return
	}
	_, _, _, active, usable, _, _, _, _, hidden, owned, _ := Results12(Call("C_MountJournal.GetMountInfoByID", id))
	if owned.Has() && usable.Has() && !active.Has() && !hidden.Has() {
		Call("C_MountJournal.SummonByID", id)
	} else {
		Call("print", L("unavailable"))
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Filter", true)
	Private.Set("Cancel", invalidate)

	Private.Set("Pick", func(id V, mode string, b V) {
		if b.Get("choice") == Wrap(2) {
			suite.Get("hideModel").Invoke(b)
			db := suite.Get("db").Invoke(Name)
			if db.Get(id).Has() {
				db.Set(id, nil)
			} else {
				db.Set(id, true)
			}
			return
		}
		display, desc, source := Results3(Call("C_MountJournal.GetMountInfoExtraByID", id))
		rows := mounts()
		i := 1
		for rows.Get(i).Has() {
			e := rows.Get(i)
			if e.Get("id") == id {
				note := L("source")
				if source.Has() && source != Wrap("") {
					note = Text(source)
				}
				if desc.Has() {
					note = Cat(note, "\n", desc)
				}
				var action V
				if e.Get("owned").Has() && e.Get("usable").Has() && World.Get("C_MountJournal").Get("SummonByID").Has() {
					action = Wrap(callMount)
				}
				suite.Get("showModel").Invoke(b, id, display, e.Get("name"), note, L("ride"), action)
				break
			}
			i++
		}
		if b.Get("gallery").Has() && b.Get("gallery").Get("model").Get("SetDisplayInfo").Has() {
			return
		}
		if source.Has() && Text(source) != "" {
			Call("print", source)
		} else {
			Call("print", L("source"))
		}
	})
}

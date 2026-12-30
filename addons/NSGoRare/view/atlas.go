package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var atlas = Config()

func history() V {
	db := suite.Get("db").Invoke(Name)
	if !db.Get("sightings").Has() {
		db.Set("sightings", Table())
	}
	return db.Get("sightings")
}
func observe(dest V) {
	if suite.Get("auditing").Has() {
		return
	}
	name := dest.Get("name")
	if !suite.Get("safe").Invoke(name).Has() || !name.Has() || Call("InCombatLockdown").Has() {
		return
	}
	db := history()
	i := 1
	for db.Get(i).Has() {
		e := db.Get(i)
		if e.Get("map") == dest.Get("map") && e.Get("name") == name && Number(Call("math.abs", Number(e.Get("x"))-Number(dest.Get("x")))) < 0.01 && Number(Call("math.abs", Number(e.Get("y"))-Number(dest.Get("y")))) < 0.01 {
			e.Set("time", Call("date", "%m-%d %H:%M"))
			return
		}
		i++
	}
	entry := Table()
	entry.Set("map", dest.Get("map"))
	entry.Set("name", name)
	entry.Set("x", dest.Get("x"))
	entry.Set("y", dest.Get("y"))
	entry.Set("time", Call("date", "%m-%d %H:%M"))
	Call("table.insert", db, 1, entry)
	db.Set(81, nil)
}
func zoneRows(b, key V) {
	zone := suite.Get("mapName").Invoke(key)
	data := atlas.Get(Cat("m", key))
	if !data.Has() {
		return
	}
	iter, iterState := Results2(Call("string.gmatch", data, "[^\n]+"))
	line := iter.Invoke(iterState)
	for line.Has() {
		parts := suite.Get("fields").Invoke(line, "|")
		title := parts.Get(3)
		done := false
		if World.Get("GetAchievementCriteriaInfo").Has() && !Call("InCombatLockdown").Has() {
			name, _, complete, _, _, _, _, _, _, cid, _, _ := Results12(Call("GetAchievementCriteriaInfo", Number(parts.Get(1)), Number(parts.Get(2))))
			if name.Has() && Text(name) != "" && cid.Has() && Number(cid) == Number(parts.Get(7)) {
				title = name
				done = complete.Has()
			}
		}
		if !done || !b.Get("undone").Has() {
			dest := Table()
			dest.Set("map", Number(key))
			dest.Set("x", Number(parts.Get(4))/100)
			dest.Set("y", Number(parts.Get(5))/100)
			text := Text(title)
			if parts.Get(6) == Wrap("T") {
				text = Cat(L("treasure"), " · ", title)
			}
			if done {
				text = Cat("* ", text)
			}
			if !b.Get("rareMap").Has() {
				text = Cat(text, " · ", zone)
			}
			b.Get("row").Invoke(text, Format("%.1f, %.1f", Number(parts.Get(4)), Number(parts.Get(5))), dest)
			if b.Get("rareMap").Has() {
				b.Get("pin").Invoke(dest.Get("map"), dest.Get("x"), dest.Get("y"), title)
			}
		}
		line = iter.Invoke(iterState)
	}
}
func offline(b V) {
	mapID := b.Get("rareMap")
	if b.Get("sightings").Has() {
		b.Get("footer").Invoke(L("current"), L("maps"), L("back"), L("observed"))
		db := history()
		if !db.Get(1).Has() {
			b.Get("note").Do("SetText", L("noHistory"))
		}
		i := 1
		for db.Get(i).Has() {
			e := db.Get(i)
			b.Get("row").Invoke(Cat(e.Get("name"), " · ", suite.Get("mapName").Invoke(e.Get("map"))), e.Get("time"), e)
			i++
		}
		return
	}
	if mapID.Has() {
		action := L("pending")
		if b.Get("undone").Has() {
			action = L("all")
		}
		b.Get("footer").Invoke(action, L("maps"), L("seen"), Format(L("offlineZone"), suite.Get("mapName").Invoke(mapID)))
		if !atlas.Get(Cat("m", mapID)).Has() {
			b.Get("note").Do("SetText", L("noArea"))
		}
		zoneRows(b, mapID)
		return
	}
	b.Get("footer").Invoke(L("current"), L("maps"), L("seen"), L("offline"))
	iter, iterState := Results2(Call("string.gmatch", atlas.Get("zones"), "%d+"))
	k := iter.Invoke(iterState)
	for k.Has() {
		if b.Get("find") != Wrap("") {
			zoneRows(b, k)
		} else {
			entry := Table()
			entry.Set("zone", k)
			count := Nth(2, Call("string.gsub", atlas.Get(Cat("m", k)), "\n", ""))
			b.Get("row").Invoke(suite.Get("mapName").Invoke(k), Format(L("countAtlas"), count), entry)
		}
		k = iter.Invoke(iterState)
	}
}
func reset(b V) {
	b.Set("rareMap", nil)
	b.Set("sightings", nil)
	b.Set("undone", nil)
	b.Set("markerFilter", nil)
}
func atlasAction(b V, i int) {
	if i == 1 && b.Get("rareMap").Has() && !b.Get("sightings").Has() {
		b.Set("undone", !b.Get("undone").Has())
		return
	}
	if i == 3 {
		b.Set("sightings", !b.Get("sightings").Has())
	} else {
		reset(b)
		if i == 1 {
			b.Set("rareMap", Call("C_Map.GetBestMapForUnit", "player"))
		}
	}
	b.Set("find", "")
	b.Get("edit").Do("SetText", "")
}

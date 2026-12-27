package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func save(id V, x, y float64, name string) {
	if !id.Has() || x < 0 || x > 1 || y < 0 || y > 1 {
		return
	}
	db := suite.Get("db").Invoke(Name)
	n := 1
	for db.Get(n).Has() {
		n++
	}
	if n > 200 {
		Call("table.remove", db, 1)
		n = 200
	}
	pin := Table()
	pin.Set("id", id)
	pin.Set("x", x)
	pin.Set("y", y)
	pin.Set("name", name)
	db.Set(n, pin)
}
func current(label string) {
	id := Call("C_Map.GetBestMapForUnit", "player")
	if !id.Has() {
		return
	}
	pos := Call("C_Map.GetPlayerMapPosition", id, "player")
	if !pos.Has() {
		return
	}
	x := pos.Do("GetX")
	y := pos.Do("GetY")
	if suite.Get("safe").Invoke(x).Has() && suite.Get("safe").Invoke(y).Has() {
		save(id, Number(x), Number(y), label)
	}
}
func matchesPin(b, p V) bool {
	return suite.Get("matches").Invoke(p.Get("name"), b.Get("query")).Has()
}
func render(b V, mode string) {
	id := Call("C_Map.GetBestMapForUnit", "player")
	note := L("hint")
	if b.Get("routeNote").Has() && b.Get("zone") == id {
		note = Text(b.Get("routeNote"))
	}

	if mode == "save" {
		b.Get("footer").Invoke(L("route"), L("reset"), L("clearRoute"), note)
		b.Get("row").Invoke(L("here"), "+", Call("GetZoneText"))
		b.Get("row").Invoke(L("herb"), "+", L("herb"))
		b.Get("row").Invoke(L("ore"), "+", L("ore"))
		b.Get("row").Invoke(L("rare"), "+", L("rare"))
		b.Get("row").Invoke(L("treasure"), "+", L("treasure"))
		return
	}
	q := b.Get("query")
	if Text(q) != "" && id.Has() {
		pattern := "^(%d+%.?%d*)%s+(%d+%.?%d*)%s*(.*)$"
		x := Call("string.match", q, pattern)
		y := Nth(2, Call("string.match", q, pattern))
		label := Nth(3, Call("string.match", q, pattern))
		if x.Has() && y.Has() && Number(x) <= 100 && Number(y) <= 100 {
			name := Text(label)
			if name == "" {
				name = Text(Call("GetZoneText"))
			}
			name = Text(Call("string.gsub", name, "|", ""))
			save(id, Number(x)/100, Number(y)/100, name)
		}
		if x.Has() && y.Has() {
			b.Set("query", "")
		}
	}
	if Text(b.Get("query")) != "" && !b.Get("routeNote").Has() {
		note = Cat(L("filterLabel"), " · ", Call("string.gsub", b.Get("query"), "|", "||"))
	}
	b.Get("footer").Invoke(L("route"), L("reset"), L("clearRoute"), note)
	db := suite.Get("db").Invoke(Name)
	i := 1
	for db.Get(i).Has() {
		p := db.Get(i)
		if (mode != "zone" || p.Get("id") == id) && matchesPin(b, p) {
			label := Text(p.Get("name"))
			if mode != "zone" {
				mapInfo := Call("C_Map.GetMapInfo", p.Get("id"))
				if mapInfo.Has() {
					label = Cat(mapInfo.Get("name"), " · ", label)
				}
			}
			b.Get("row").Invoke(label, Format("%.1f, %.1f", 100*Number(p.Get("x")), 100*Number(p.Get("y"))), p)
		}
		i++
	}
}
func pick(key V, mode string) {
	if mode == "save" {
		current(Text(key))
		return
	}
	if mode == "remove" {
		db := suite.Get("db").Invoke(Name)
		i := 1
		for db.Get(i).Has() {
			if db.Get(i) == key {
				Call("table.remove", db, i)
				return
			}
			i++
		}
	} else {
		suite.Get("waypoint").Invoke(key.Get("id"), key.Get("x"), key.Get("y"))
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
	Private.Set("Release", endRoute)
	Private.Set("Switch", endRoute)
	Private.Set("ActionButton", route)
}

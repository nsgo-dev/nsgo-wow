package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

var removed V
var removedAt = 0

func save(id V, x, y float64, name string) string {
	if !id.Has() || x < 0 || x > 1 || y < 0 || y > 1 {
		return L("badSpot")
	}
	db := suite.Get("db").Invoke(Name)
	n := 1
	for db.Get(n).Has() {
		old := db.Get(n)
		if old.Get("id") == id && old.Get("name") == Wrap(name) && Number(old.Get("x")) == x && Number(old.Get("y")) == y {
			return Format(L("duplicate"), 100*x, 100*y)
		}
		n++
	}
	if n > 200 {
		return L("full")
	}
	pin := Table()
	pin.Set("id", id)
	pin.Set("x", x)
	pin.Set("y", y)
	pin.Set("name", name)
	db.Set(n, pin)
	return Format(L("saved"), 100*x, 100*y, n)
}
func current(label string) string {
	id := Call("C_Map.GetBestMapForUnit", "player")
	if id.Has() {
		pos := suite.Get("position").Invoke(Call("C_Map.GetPlayerMapPosition", id, "player"))
		if pos.Has() {
			x := pos.Get("x")
			y := pos.Get("y")
			if suite.Get("safe").Invoke(x).Has() && suite.Get("safe").Invoke(y).Has() && x.Has() && y.Has() {
				return save(id, Number(x), Number(y), label)
			}
		}
	}
	return L("badSpot")
}
func restorePin(b V) {
	if !removed.Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	n := 1
	for db.Get(n).Has() {
		item := db.Get(n)
		if item.Get("id") == removed.Get("id") && item.Get("name") == removed.Get("name") && item.Get("x") == removed.Get("x") && item.Get("y") == removed.Get("y") {
			removed = Wrap(nil)
			b.Set("pinFeedback", L("already"))
			return
		}
		n++
	}
	if n > 200 {
		b.Set("pinFeedback", L("full"))
		return
	}
	Call("table.insert", db, Call("math.min", n, removedAt), removed)
	removed = Wrap(nil)
	b.Set("pinFeedback", L("restored"))
}
func matchesPin(b, p V) bool {
	return suite.Get("matches").Invoke(p.Get("name"), b.Get("query")).Has()
}
func render(b V, mode string) {
	id := Call("C_Map.GetBestMapForUnit", "player")
	if mode == "remove" && removed.Has() {
		b.Get("controls").Invoke(L("undo"), nil, nil, Format(L("undoNote"), removed.Get("name"), 100*Number(removed.Get("x")), 100*Number(removed.Get("y"))))
	} else {
		gatheringButtons(b)
	}

	note := L("hint")
	if b.Get("routeNote").Has() && b.Get("zone") == id {
		note = Text(b.Get("routeNote"))
	}

	if b.Get("pinFeedback").Has() {
		note = Text(b.Get("pinFeedback"))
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
			note = save(id, Number(x)/100, Number(y)/100, name)
			b.Set("pinFeedback", note)
		} else if x.Has() && y.Has() {
			note = L("badSpot")
			b.Set("pinFeedback", note)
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
				if mapInfo.Has() && mapInfo.Get("name") != p.Get("name") {
					label = Cat(mapInfo.Get("name"), " · ", label)
				}
			}
			b.Get("row").Invoke(label, Format("%.1f, %.1f", 100*Number(p.Get("x")), 100*Number(p.Get("y"))), p)
			if mode == "zone" {
				b.Get("pin").Invoke(p.Get("id"), p.Get("x"), p.Get("y"), label)
			}
		}
		i++
	}
}
func pick(key V, mode string, b V) {
	if mode == "save" {
		endRoute(b)
		b.Set("pinFeedback", current(Text(key)))
		return
	}
	if mode == "remove" {
		db := suite.Get("db").Invoke(Name)
		i := 1
		for db.Get(i).Has() {
			if db.Get(i) == key {
				removed = key
				removedAt = i
				Call("table.remove", db, i)
				endRoute(b)
				b.Set("pinFeedback", L("deleted"))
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
	Private.Set("Restore", listen)
	Private.Set("Operate", gatherAction)
	Private.Set("Pick", pick)
	Private.Set("Release", endRoute)
	Private.Set("Switch", endRoute)
	Private.Set("ActionButton", route)
}

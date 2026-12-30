package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func endRoute(b V) {
	b.Set("pinFeedback", nil)
	b.Set("routeNote", nil)
	b.Set("zone", nil)
	b.Set("last", nil)
}

// Do not clear a user waypoint owned by the player or another addon.
func route(b V, action int) {
	b.Set("pinFeedback", nil)
	id := Call("C_Map.GetBestMapForUnit", "player")
	if action != 1 || id != b.Get("zone") {
		endRoute(b)
	}
	if action == 3 || !id.Has() {
		return
	}
	b.Set("zone", id)
	db := suite.Get("db").Invoke(Name)
	i := 1
	total := 0
	next := 1
	for db.Get(i).Has() {
		point := db.Get(i)
		if point.Get("id") == id && matchesPin(b, point) {
			total++
			if b.Get("last") == point {
				next = total + 1
			}
		}
		i++
	}
	i = 1
	n := 0
	for db.Get(i).Has() {
		p := db.Get(i)
		if p.Get("id") == id && matchesPin(b, p) {
			n++
			if n == next {
				if suite.Get("waypoint").Invoke(id, p.Get("x"), p.Get("y")).Has() {
					b.Set("last", p)
					b.Set("routeNote", Format("%d / %d    %s    %.1f, %.1f", n, total, p.Get("name"), 100*Number(p.Get("x")), 100*Number(p.Get("y"))))
				} else {
					b.Set("routeNote", L("blocked"))
				}
				return
			}
		}
		i++
	}
	if n == 0 {
		b.Set("routeNote", L("empty"))
	} else {
		b.Set("routeNote", L("finish"))
	}
}

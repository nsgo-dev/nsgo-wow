package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func point(id, x, y V) V {
	safe := suite.Get("safe")
	if !safe.Invoke(id).Has() || !safe.Invoke(x).Has() || !safe.Invoke(y).Has() || !id.Has() || !x.Has() || !y.Has() || Number(x) < 0 || Number(x) > 1 || Number(y) < 0 || Number(y) > 1 {
		return Wrap(nil)
	}
	p := Table()
	p.Set("map", id)
	p.Set("x", x)
	p.Set("y", y)
	return p
}
func player(id V) V {
	if !id.Has() {
		return Wrap(nil)
	}
	pos := Call("C_Map.GetPlayerMapPosition", id, "player")
	if !pos.Has() {
		return Wrap(nil)
	}
	return point(id, pos.Do("GetX"), pos.Do("GetY"))
}
func cursor() V {
	m := World.Get("WorldMapFrame")
	if !m.Has() || !m.Do("IsShown").Has() || !m.Get("GetMapID").Has() {
		return Wrap(nil)
	}
	area := m.Get("ScrollContainer")
	if !area.Has() || !area.Get("GetNormalizedCursorPosition").Has() || !area.Do("IsMouseOver").Has() {
		return Wrap(nil)
	}
	x, y := Results2(area.Do("GetNormalizedCursorPosition"))
	return point(m.Do("GetMapID"), x, y)
}
func show(b, p V) {
	info := Call("C_Map.GetMapInfo", p.Get("map"))
	title := Wrap(Cat("#", p.Get("map")))
	if info.Has() {
		title = info.Get("name")
	}
	b.Get("row").Invoke(title, Format("%.2f, %.2f", Number(p.Get("x"))*100, Number(p.Get("y"))*100), p)
}
func render(b V, mode string) {
	note := L("hint")
	b.Set("coordPoint", nil)
	if mode == "saved" || mode == "remove" {
		db := suite.Get("db").Invoke(Name)
		i := 1
		for db.Get(i).Has() {
			show(b, db.Get(i))
			i++
		}
		return
	}
	p := b.Get("frozen")
	if mode == "player" {
		p = player(Call("C_Map.GetBestMapForUnit", "player"))
		note = L("here")
	} else if !p.Has() {
		p = cursor()
		if p.Has() && Call("IsShiftKeyDown").Has() {
			b.Set("frozen", p)
		}
	}
	if b.Get("frozen").Has() {
		note = L("locked")
	}
	if p.Has() {
		show(b, p)
		b.Set("coordPoint", p)
		if mode == "cursor" {
			origin := player(p.Get("map"))
			if origin.Has() {
				dx := Number(origin.Get("x")) - Number(p.Get("x"))
				dy := Number(origin.Get("y")) - Number(p.Get("y"))
				b.Get("row").Invoke(L("distance"), Format("%.2f", 100*Number(Call("math.sqrt", dx*dx+dy*dy))))
			}
		}
	}
	b.Get("footer").Invoke(L("save"), L("go"), L("resume"), note)
}
func navigate(p V) {
	if !suite.Get("waypoint").Invoke(p.Get("map"), p.Get("x"), p.Get("y")).Has() {
		Call("print", L("unavailable"))
	}
}
func clear(b V) {
	b.Set("coordPoint", nil)
	b.Set("frozen", nil)
}
func main() {
	Private.Set("Render", render)
	Private.Set("Release", clear)
	Private.Set("Switch", func(b V, mode string) {
		clear(b)
		b.Set("tick", nil)
		b.Get("extras").Do("Hide")
		b.Do("SetHeight", 340)
		if mode == "cursor" || mode == "player" {
			b.Get("extras").Do("Show")
			b.Do("SetHeight", 404)
			b.Set("tick", 0.2)
		}
	})
	Private.Set("ActionButton", func(b V, i int) {
		p := b.Get("coordPoint")
		if i == 3 {
			clear(b)
		} else if p.Has() && i == 1 {
			db := suite.Get("db").Invoke(Name)
			Call("table.insert", db, 1, p)
			db.Set(21, nil)
			Call("print", L("saveOK"), Format("%.2f, %.2f", 100*Number(p.Get("x")), 100*Number(p.Get("y"))))
		} else if p.Has() {
			navigate(p)
		}
	})
	Private.Set("Pick", func(p V, mode string) {
		if mode != "remove" {
			navigate(p)
			return
		}
		db := suite.Get("db").Invoke(Name)
		i := 1
		for db.Get(i).Has() {
			if db.Get(i) == p {
				Call("table.remove", db, i)
				return
			}
			i++
		}
	})
}

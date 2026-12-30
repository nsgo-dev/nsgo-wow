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
	pos := World.Get("NSGoWoW").Get("position").Invoke(Call("C_Map.GetPlayerMapPosition", id, "player"))
	if !pos.Has() {
		return Wrap(nil)
	}
	return point(id, pos.Get("x"), pos.Get("y"))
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
	last := L("resume")
	if mode == "player" {
		last = L("showBar")
		if suite.Get("db").Invoke(Name).Get("restore").Has() {
			last = L("hideBar")
		}
	}
	b.Get("footer").Invoke(L("save"), L("go"), last, note)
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

var widget V
var ticker V

func tick() {
	label := widget.Get(1).Get("label")
	p := player(Call("C_Map.GetBestMapForUnit", "player"))
	if !p.Has() {
		label.Do("SetText", "— , —")
		return
	}
	label.Do("SetText", Format("%.2f  ·  %.2f", Number(p.Get("x"))*100, Number(p.Get("y"))*100))
}
func restore() {
	if !suite.Get("db").Invoke(Name).Get("restore").Has() {
		if ticker.Has() {
			ticker.Do("Cancel")
			ticker = Wrap(nil)
		}
		if widget.Has() {
			widget.Do("Hide")
		}
		return
	}
	if !widget.Has() {
		widget = suite.Get("floating").Invoke(Name, 184, 190, -124)
		widget.Get("button").Invoke(1, 17, 162, "", func() {
			if !Call("InCombatLockdown").Has() {
				suite.Get("registry").Get(Name).Get("execute").Invoke("player")
			}
		})
	}
	widget.Do("Show")
	tick()
	if !ticker.Has() {
		ticker = Call("C_Timer.NewTicker", 0.25, tick)
	}
}
func main() {
	Private.Set("Restore", restore)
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
		if i == 3 && b.Get("mode") == Wrap("player") {
			db := suite.Get("db").Invoke(Name)
			db.Set("restore", !db.Get("restore").Has())
			restore()
		} else if i == 3 {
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

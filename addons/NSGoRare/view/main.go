package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if mode == "atlas" {
		offline(b)
		return
	}
	filter := Text(b.Get("markerFilter"))
	caption := L("reset")
	if filter == "treasure" {
		caption = L("treasure")
	} else if filter == "rare" {
		caption = L("rare")
	}
	b.Get("footer").Invoke(L("rare"), L("treasure"), L("reset"), Cat(caption, " · ", L("navigate")))
	if !World.Get("C_VignetteInfo").Has() {
		return
	}
	id := Call("C_Map.GetBestMapForUnit", "player")
	if !id.Has() {
		return
	}
	var origin V
	if mode == "closest" && World.Get("C_Map").Get("GetPlayerMapPosition").Has() {
		origin = World.Get("NSGoWoW").Get("position").Invoke(Call("C_Map.GetPlayerMapPosition", id, "player"))
	}
	px := 0.0
	py := 0.0
	if mode == "closest" {
		if !origin.Has() {
			return
		}
		x := origin.Get("x")
		y := origin.Get("y")
		if !suite.Get("safe").Invoke(x).Has() || !suite.Get("safe").Invoke(y).Has() || !x.Has() || !y.Has() {
			return
		}
		px = Number(x)
		py = Number(y)
	}
	rows := Table()
	ids := Call("C_VignetteInfo.GetVignettes")
	i := 1
	for ids.Get(i).Has() {
		guid := ids.Get(i)
		info := Call("C_VignetteInfo.GetVignetteInfo", guid)
		match := true
		if info.Has() && (filter == "rare" || filter == "treasure") {
			match = false
			atlas := info.Get("atlasName")
			if suite.Get("safe").Invoke(atlas).Has() && atlas.Has() {
				name := Call("string.lower", atlas)
				match = Call("string.find", name, filter, 1, true).Has()
				if filter == "rare" && Call("string.find", name, "kill", 1, true).Has() {
					match = true
				}
			}
			if filter == "treasure" && World.Get("Enum").Has() && World.Get("Enum").Get("VignetteType").Has() && suite.Get("safe").Invoke(info.Get("type")).Has() && info.Get("type").Has() && info.Get("type") == World.Get("Enum").Get("VignetteType").Get("Treasure") {
				match = true
			}
		}
		if info.Has() && match && suite.Get("safe").Invoke(info.Get("onMinimap")).Has() && suite.Get("safe").Invoke(info.Get("isDead")).Has() && (mode == "closest" || mode == "zone" || (mode == "near" && info.Get("onMinimap").Has()) || (mode == "alive" && !info.Get("isDead").Has())) {
			p := suite.Get("position").Invoke(Call("C_VignetteInfo.GetVignettePosition", guid, id))
			if p.Has() {
				x := p.Get("x")
				y := p.Get("y")
				if suite.Get("safe").Invoke(x).Has() && suite.Get("safe").Invoke(y).Has() {
					dest := Table()
					dest.Set("map", id)
					dest.Set("x", x)
					dest.Set("y", y)
					dest.Set("name", info.Get("name"))
					if mode == "closest" {
						dx := Number(x) - px
						dy := Number(y) - py
						dest.Set("dist", dx*dx+dy*dy)
					}
					observe(dest)
					Call("table.insert", rows, dest)
				}
			}
		}
		i++
	}
	if mode == "closest" {
		Call("table.sort", rows, func(a, b V) bool { return Number(a.Get("dist")) < Number(b.Get("dist")) })
	}
	i = 1
	for rows.Get(i).Has() {
		dest := rows.Get(i)
		b.Get("row").Invoke(dest.Get("name"), Format("%.1f, %.1f", Number(dest.Get("x"))*100, Number(dest.Get("y"))*100), dest)
		b.Get("pin").Invoke(dest.Get("map"), dest.Get("x"), dest.Get("y"), dest.Get("name"))
		i++
	}
}
func pick(dest V, mode string, b V) {
	if dest.Get("zone").Has() {
		b.Set("rareMap", dest.Get("zone"))
		b.Set("page", 0)
		return
	}
	if !suite.Get("waypoint").Invoke(dest.Get("map"), dest.Get("x"), dest.Get("y")).Has() {
		Call("print", L("blocked"))
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
	Private.Set("Release", reset)
	Private.Set("Switch", func(b V, mode string) {
		reset(b)
		if mode == "atlas" && b.Get("query") != Wrap("") {
			q := b.Get("query")
			b.Set("query", "")
			if atlas.Get(Cat("m", q)).Has() {
				b.Set("rareMap", q)
			} else {
				b.Set("find", q)
				b.Get("edit").Do("SetText", q)
			}
		}
	})
	Private.Set("ActionButton", func(b V, i int) {
		if b.Get("mode") == Wrap("atlas") {
			atlasAction(b, i)
			return
		}
		if i == 1 {
			b.Set("markerFilter", "rare")
		} else if i == 2 {
			b.Set("markerFilter", "treasure")
		} else {
			b.Set("markerFilter", nil)
		}
	})
}

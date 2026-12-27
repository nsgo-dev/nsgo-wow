package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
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
		if info.Has() && match && suite.Get("safe").Invoke(info.Get("onMinimap")).Has() && suite.Get("safe").Invoke(info.Get("isDead")).Has() && (mode == "zone" || (mode == "near" && info.Get("onMinimap").Has()) || (mode == "alive" && !info.Get("isDead").Has())) {
			p := Call("C_VignetteInfo.GetVignettePosition", guid, id)
			if p.Has() {
				x := p.Do("GetX")
				y := p.Do("GetY")
				if suite.Get("safe").Invoke(x).Has() && suite.Get("safe").Invoke(y).Has() {
					dest := Table()
					dest.Set("map", id)
					dest.Set("x", x)
					dest.Set("y", y)
					b.Get("row").Invoke(info.Get("name"), Format("%.1f, %.1f", Number(x)*100, Number(y)*100), dest)
				}
			}
		}
		i++
	}
}
func pick(dest V, mode string) {
	suite.Get("waypoint").Invoke(dest.Get("map"), dest.Get("x"), dest.Get("y"))
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
	Private.Set("Release", func(b V) { b.Set("markerFilter", nil) })
	Private.Set("ActionButton", func(b V, i int) {
		if i == 1 {
			b.Set("markerFilter", "rare")
		} else if i == 2 {
			b.Set("markerFilter", "treasure")
		} else {
			b.Set("markerFilter", nil)
		}
	})
}

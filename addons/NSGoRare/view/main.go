package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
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
		if info.Has() && suite.Get("safe").Invoke(info.Get("isDead")).Has() && (mode == "zone" || (mode == "near" && info.Get("onMinimap").Has()) || (mode == "alive" && !info.Get("isDead").Has())) {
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
}

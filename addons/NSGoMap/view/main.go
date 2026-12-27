package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func location(kind, arg string) {
	key := Cat(Name, "DB")
	if arg == "clear" {
		World.Set(key, nil)
		Call("print", L("cleared"))
		return
	}
	if arg == "show" {
		if World.Get(key).Has() {
			Call("print", Cat(L("last"), World.Get(key)))
		} else {
			Call("print", L("usage"))
		}
		return
	}
	id := Call("C_Map.GetBestMapForUnit", "player")
	if id.Has() {
		pos := Call("C_Map.GetPlayerMapPosition", id, "player")
		if pos.Has() {
			x := pos.Do("GetX")
			y := pos.Do("GetY")
			if !World.Get("issecretvalue").Has() || (!Call("issecretvalue", x).Has() && !Call("issecretvalue", y).Has()) {
				spot := Format("%s  %.1f, %.1f  (#%d)", Call("GetZoneText"), 100*Number(x), 100*Number(y), id)
				if arg == "save" {
					World.Set(key, spot)
					spot = Cat(L("saved"), spot)
				}
				Call("print", Cat("NSGo Map  ", spot))
				return
			}
		}
	}
	Call("print", L("unavailable"))
}
func main() { Private.Set("Action", location) }

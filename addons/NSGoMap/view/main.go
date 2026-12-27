package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func location(kind, arg string) {
	key := Cat(Name, "DB")
	if arg == "clear" {
		World.Set(key, nil)
		Call("print", "NSGo Map  已清除标记")
		return
	}
	if arg == "show" {
		if World.Get(key).Has() {
			Call("print", Cat("NSGo Map  上次标记  ", World.Get(key)))
		} else {
			Call("print", "用 /nsmap save 保存当前位置")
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
					spot = Cat("已标记  ", spot)
				}
				Call("print", Cat("NSGo Map  ", spot))
				return
			}
		}
	}
	Call("print", "NSGo Map  当前区域无法读取坐标")
}
func main() { Private.Set("Action", location) }

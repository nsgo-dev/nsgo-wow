package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var previous V
var changed bool

func remember(key string) {
	previous = World.Get(key)
	changed = true
}
func location(kind, arg string) {
	key := Cat(Name, "DB")
	if arg == "undo" {
		if changed {
			World.Set(key, previous)
			previous = Wrap(nil)
			changed = false
			Call("print", L("undo"))
		} else {
			Call("print", L("unchanged"))
		}
		return
	}
	if arg == "clear" {
		if World.Get(key).Has() {
			remember(key)
		}
		World.Set(key, nil)
		Call("print", L("cleared"))
		return
	}
	if arg == "go" {
		mark := World.Get(key)
		if Call("type", mark) == Wrap("table") && World.Get("NSGoWoW").Get("waypoint").Invoke(mark.Get("id"), mark.Get("x"), mark.Get("y")).Has() {
			Call("print", L("nav"))
		} else {
			Call("print", L("blocked"))
		}
		return
	}
	if arg == "show" {
		if World.Get(key).Has() {
			mark := World.Get(key)
			if Call("type", mark) == Wrap("table") {
				mark = mark.Get("text")
			}
			Call("print", Cat(L("last"), mark))
		} else {
			Call("print", L("usage"))
		}
		return
	}
	id := Call("C_Map.GetBestMapForUnit", "player")
	if World.Get("NSGoWoW").Get("safe").Invoke(id).Has() && id.Has() {
		pos := World.Get("NSGoWoW").Get("position").Invoke(Call("C_Map.GetPlayerMapPosition", id, "player"))
		if pos.Has() {
			x := pos.Get("x")
			y := pos.Get("y")
			if World.Get("NSGoWoW").Get("safe").Invoke(x).Has() && World.Get("NSGoWoW").Get("safe").Invoke(y).Has() && x.Has() && y.Has() {
				spot := Format("%s  %.1f, %.1f  (#%d)", Call("GetZoneText"), 100*Number(x), 100*Number(y), id)
				if arg == "save" {
					mark := Table()
					mark.Set("text", spot)
					mark.Set("id", id)
					mark.Set("x", x)
					mark.Set("y", y)
					remember(key)
					World.Set(key, mark)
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

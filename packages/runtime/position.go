package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Retail vectors expose GetXY and/or x,y fields. Normalize only readable,
// in-bounds coordinates before calculating distances or saving waypoints.
func mapPosition(pos V) V {
	if !safe(pos) || !pos.Has() {
		return Wrap(nil)
	}
	x := pos.Get("x")
	y := pos.Get("y")
	if pos.Get("GetXY").Has() {
		a, b := Results2(pos.Do("GetXY"))
		x = a
		y = b
	} else if pos.Get("GetX").Has() && pos.Get("GetY").Has() {
		x = pos.Do("GetX")
		y = pos.Do("GetY")
	}
	if !safe(x) || !safe(y) || !x.Has() || !y.Has() || Number(x) < 0 || Number(x) > 1 || Number(y) < 0 || Number(y) > 1 {
		return Wrap(nil)
	}
	result := Table()
	result.Set("x", x)
	result.Set("y", y)
	return result
}

// A plain delimiter, including empty fields and trailing separators.
func fields(value, sep string) V {
	result := Table()
	pos := 1.0
	i := 1
	for i > 0 {
		end := Call("string.find", value, sep, pos, true)
		if !end.Has() {
			result.Set(i, Call("string.sub", value, pos))
			break
		}
		result.Set(i, Call("string.sub", value, pos, Number(end)-1))
		i++
		pos = Number(end) + 1
	}
	return result
}
func mapName(id V) string {
	if Number(id) > 0 && World.Get("C_Map").Get("GetMapInfo").Has() {
		info := Call("C_Map.GetMapInfo", Number(id))
		if info.Has() && info.Get("name").Has() {
			return Text(info.Get("name"))
		}
	}
	return Cat("#", id)
}

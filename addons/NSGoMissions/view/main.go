package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func list(b V, mode string, id V, era string) {
	if !id.Has() {
		return
	}
	if mode == "summary" {
		a := Table()
		r := Table()
		Call("C_Garrison.GetInProgressMissions", a, id)
		Call("C_Garrison.GetAvailableMissions", r, id)
		c := Call("C_Garrison.GetCompleteMissions", id)
		if !c.Has() {
			c = Table()
		}
		active := 0
		ready := 0
		offers := 0
		for a.Get(active + 1).Has() {
			active++
		}
		for c.Get(ready + 1).Has() {
			ready++
		}
		for r.Get(offers + 1).Has() {
			offers++
		}
		b.Get("row").Invoke(era, Format("%d / %d / %d", active, ready, offers))
		return
	}
	rows := Table()
	if mode == "active" {
		Call("C_Garrison.GetInProgressMissions", rows, id)
	} else if mode == "offers" {
		Call("C_Garrison.GetAvailableMissions", rows, id)
	} else {
		rows = Call("C_Garrison.GetCompleteMissions", id)
	}
	if !rows.Has() {
		return
	}
	i := 1
	for rows.Get(i).Has() {
		m := rows.Get(i)
		value := m.Get("duration")
		if mode == "active" {
			value = m.Get("timeLeft")
		} else if mode == "ready" {
			value = Wrap(L("ready"))
		}
		b.Get("row").Invoke(Cat(era, "   ", m.Get("name")), value)
		i++
	}
}
func render(b V, mode string) {
	if !World.Get("C_Garrison").Has() || !World.Get("C_Garrison").Get("GetInProgressMissions").Has() || !World.Get("Enum").Has() {
		return
	}
	ids := World.Get("Enum").Get("GarrisonFollowerType")
	if !ids.Has() {
		return
	}
	if mode == "summary" {
		b.Get("row").Invoke(L("summaryHint"), "")
	}
	list(b, mode, ids.Get("FollowerType_6_0_GarrisonFollower"), "6.0")
	list(b, mode, ids.Get("FollowerType_6_0_Boat"), "6.2")
	list(b, mode, ids.Get("FollowerType_7_0_GarrisonFollower"), "7.0")
	list(b, mode, ids.Get("FollowerType_8_0_GarrisonFollower"), "8.0")
	list(b, mode, ids.Get("FollowerType_9_0_GarrisonFollower"), "9.0")
}
func main() {
	Private.Set("Render", render)
}

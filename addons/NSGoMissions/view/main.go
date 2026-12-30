package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func rewardTip(b, row, tip V) {
	if b.Get("mode") == Wrap("summary") {
		return
	}
	m := row.Get("token")
	if !m.Has() {
		return
	}
	if m.Get("numFollowers").Has() {
		tip.Do("AddLine", Format(L("team"), m.Get("numFollowers")), 1, 0.85, 0.5, true)
	}
	rewards := m.Get("rewards")
	j := 1
	for rewards.Has() && rewards.Get(j).Has() {
		r := rewards.Get(j)
		qty := 1.0
		if r.Get("quantity").Has() {
			qty = Number(r.Get("quantity"))
		}
		name := r.Get("title")
		if !name.Has() {
			name = r.Get("itemID")
		}
		if !name.Has() {
			name = r.Get("currencyID")
		}
		if name.Has() {
			label := Cat(name, " ×", qty)
			if r.Get("currencyID") == Wrap(0) {
				label = Text(suite.Get("coin").Invoke(qty))
			}
			tip.Do("AddLine", label, 0.71, 0.9, 1, true)
		}
		j++
	}
}
func list(b V, mode string, id V, era string) {
	if !id.Has() || mode != "summary" && b.Get("era").Has() && b.Get("era") != Wrap(era) {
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
		target := Table()
		target.Set("era", era)
		target.Set("mode", "offers")
		if ready > 0 {
			target.Set("mode", "ready")
		} else if active > 0 {
			target.Set("mode", "active")
		}
		b.Get("row").Invoke(era, Format("%d / %d / %d", active, ready, offers), target)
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
		j := 1
		rewards := m.Get("rewards")
		match := !b.Get("loot").Has()
		for rewards.Has() && rewards.Get(j).Has() {
			r := rewards.Get(j)
			if b.Get("loot") == Wrap(2) && r.Get("itemID").Has() || b.Get("loot") == Wrap(3) && r.Get("currencyID").Has() {
				match = true
			}
			j++
		}
		if match && m.Get("name").Has() {
			b.Get("row").Invoke(Cat(era, "   ", m.Get("name")), value, m)
		}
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

	} else {
		note := L("lootHint")
		if b.Get("era").Has() {
			note = Cat(b.Get("era"), " · ", note)
		}
		b.Get("controls").Invoke(L("reset"), L("items"), L("money"), note)
	}
	list(b, mode, ids.Get("FollowerType_6_0_GarrisonFollower"), "6.0")
	list(b, mode, ids.Get("FollowerType_6_0_Boat"), "6.2")
	list(b, mode, ids.Get("FollowerType_7_0_GarrisonFollower"), "7.0")
	list(b, mode, ids.Get("FollowerType_8_0_GarrisonFollower"), "8.0")
	list(b, mode, ids.Get("FollowerType_9_0_GarrisonFollower"), "9.0")
	if mode == "summary" {
		b.Get("row").Invoke(L("drill"), "")
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Detail", rewardTip)
	Private.Set("Operate", func(b V, k int) {
		b.Set("page", 0)
		if k == 1 {
			b.Set("era", nil)
			b.Set("loot", nil)
		} else {
			b.Set("loot", k)
		}
	})
	Private.Set("Release", func(b V) { b.Set("era", nil); b.Set("loot", nil) })
	Private.Set("Pick", func(token V, mode string, b V) {
		if mode == "summary" {
			b.Set("era", token.Get("era"))
			b.Set("loot", nil)
			suite.Get("registry").Get(Name).Get("execute").Invoke(token.Get("mode"))
		}
	})
}

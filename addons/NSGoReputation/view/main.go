package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func add(b, rows, f V, mode string) {
	id := f.Get("factionID")
	if !id.Has() || Number(id) <= 0 || f.Get("isHeader").Has() && !f.Get("isHeaderWithRep").Has() || mode == "tracked" && !f.Get("isWatched").Has() || b.Get("choice") == Wrap(3) && !f.Get("isAccountWide").Has() {
		return
	}
	name := Text(f.Get("name"))
	if !suite.Get("matches").Invoke(name, b.Get("query")).Has() {
		return
	}
	base := Number(f.Get("currentReactionThreshold"))
	progress := Number(f.Get("currentStanding")) - base
	total := Number(f.Get("nextReactionThreshold")) - base
	var renown V
	if World.Get("C_MajorFactions").Has() && World.Get("C_Reputation").Get("IsMajorFaction").Has() && Call("C_Reputation.IsMajorFaction", id).Has() {
		renown = Call("C_MajorFactions.GetMajorFactionData", id)
	}
	if renown.Has() {
		name = Cat(name, "  ·  ", Format(L("rank"), renown.Get("renownLevel")))
		progress = Number(renown.Get("renownReputationEarned"))
		total = Number(renown.Get("renownLevelThreshold"))
	} else if mode == "renown" {
		return
	}
	if mode == "near" && total <= progress {
		return
	}
	val := L("cap")
	if total > 0 && total > progress {
		val = Cat(progress, " / ", total)
		if mode == "near" || b.Get("choice") == Wrap(2) {
			val = Cat(L("minus"), total-progress)
		}
	}
	row := Table()
	row.Set("name", name)
	row.Set("id", id)
	row.Set("left", total-progress)
	row.Set("value", val)
	row.Set("progress", progress)
	row.Set("total", total)
	Call("table.insert", rows, row)
}
func render(b V, mode string) {
	api := World.Get("C_Reputation")
	if !api.Has() || !api.Get("GetNumFactions").Has() {
		return
	}
	n := Number(Call("C_Reputation.GetNumFactions"))
	rows := Table()
	i := 1.0
	for i <= n {
		f := Call("C_Reputation.GetFactionDataByIndex", i)
		if f.Has() {
			add(b, rows, f, mode)
		}
		i++
	}
	if mode == "near" {
		Call("table.sort", rows, func(a, b V) bool { return Number(a.Get("left")) < Number(b.Get("left")) })
	}
	i = 1
	for rows.Get(i).Has() {
		e := rows.Get(i)
		b.Get("row").Invoke(e.Get("name"), e.Get("value"), e.Get("id"))
		b.Get("progress").Invoke(e.Get("progress"), e.Get("total"))
		i++
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Pick", func(id V) {
		if World.Get("C_Reputation").Get("SetWatchedFactionByID").Has() {
			Call("C_Reputation.SetWatchedFactionByID", id)
		}
	})
}

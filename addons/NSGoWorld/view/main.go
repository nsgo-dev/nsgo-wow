package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func watched() V {
	ids := Table()
	api := World.Get("C_QuestLog")
	if api.Has() && api.Get("GetNumWorldQuestWatches").Has() && api.Get("GetQuestIDForWorldQuestWatchIndex").Has() {
		n := Number(Call("C_QuestLog.GetNumWorldQuestWatches"))
		i := 1.0
		for i <= n {
			id := Call("C_QuestLog.GetQuestIDForWorldQuestWatchIndex", i)
			if id.Has() {
				ids.Set(id, true)
			}
			i++
		}
	}
	return ids
}
func render(b V, mode string) {
	if !World.Get("C_TaskQuest").Has() {
		return
	}
	id := Call("C_Map.GetBestMapForUnit", "player")
	if !id.Has() {
		return
	}
	tasks := Call("C_TaskQuest.GetQuestsOnMap", id)
	if !tasks.Has() {
		return
	}
	choice := Number(b.Get("choice"))
	ids := Table()
	if choice == 2 || mode == "watched" {
		ids = watched()
	}
	rows := Table()
	i := 1
	for tasks.Get(i).Has() {
		info := tasks.Get(i)
		q := info.Get("questID")
		api := World.Get("C_QuestLog")
		if q.Has() && (!api.Has() || !api.Get("IsWorldQuest").Has() || Call("C_QuestLog.IsWorldQuest", q).Has()) {
			remaining := Call("C_TaskQuest.GetQuestTimeLeftMinutes", q)
			if mode == "zone" || (mode == "soon" && remaining.Has() && Number(remaining) <= 60) || (mode == "watched" && ids.Get(q).Has()) {
				name := Call("C_TaskQuest.GetQuestInfoByQuestID", q)
				if !name.Has() {
					name = Wrap(Cat("#", q))
				}
				if suite.Get("matches").Invoke(name, b.Get("query")).Has() {
					t := "—"
					if remaining.Has() {
						t = Format("%dh %dm", Call("math.floor", Number(remaining)/60), Call("math.fmod", remaining, 60))
					}
					dest := Table()
					dest.Set("map", id)
					dest.Set("x", info.Get("x"))
					dest.Set("y", info.Get("y"))
					dest.Set("name", name)
					dest.Set("value", t)
					dest.Set("time", 99999999)
					if remaining.Has() {
						dest.Set("time", remaining)
					}
					if choice == 2 {
						dest.Set("watch", q)
						dest.Set("value", L("watchLabel"))
						if ids.Get(q).Has() {
							dest.Set("value", L("unwatchLabel"))
						}
					}
					Call("table.insert", rows, dest)
				}
			}
		}
		i++
	}
	if choice == 3 {
		Call("table.sort", rows, func(a, b V) bool { return Number(a.Get("time")) < Number(b.Get("time")) })
	}
	i = 1
	for rows.Get(i).Has() {
		row := rows.Get(i)
		b.Get("row").Invoke(row.Get("name"), row.Get("value"), row)
		i++
	}
}
func pick(dest V, mode string) {
	q := dest.Get("watch")
	if q.Has() {
		api := World.Get("C_QuestLog")
		if api.Has() && api.Get("AddWorldQuestWatch").Has() && api.Get("RemoveWorldQuestWatch").Has() {
			if watched().Get(q).Has() {
				Call("C_QuestLog.RemoveWorldQuestWatch", q)
			} else {
				Call("C_QuestLog.AddWorldQuestWatch", q)
			}
		}
		return
	}
	suite.Get("waypoint").Invoke(dest.Get("map"), dest.Get("x"), dest.Get("y"))
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

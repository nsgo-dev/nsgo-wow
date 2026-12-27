package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("C_QuestLog").Has() {
		return
	}
	i := 1.0
	for i <= Number(Call("C_QuestLog.GetNumQuestLogEntries")) {
		info := Call("C_QuestLog.GetInfo", i)
		if info.Has() && !info.Get("isHeader").Has() && !info.Get("isHidden").Has() && !info.Get("isTask").Has() {
			id := info.Get("questID")
			watched := Call("C_QuestLog.GetQuestWatchType", id).Has()
			done := Call("C_QuestLog.IsComplete", id).Has()
			if mode == "route" {
				mapID := Call("C_QuestLog.GetNextWaypoint", id)
				if mapID.Has() {
					mapInfo := Call("C_Map.GetMapInfo", mapID)
					if mapInfo.Has() {
						b.Get("row").Invoke(info.Get("title"), mapInfo.Get("name"), id)
					}
				}
			} else if mode == "all" || (mode == "watch" && watched) || (mode == "done" && done) {
				status := L("track")
				if watched {
					status = L("stop")
				}
				if done {
					status = L("doneLabel")
				}
				objectives := Call("C_QuestLog.GetQuestObjectives", id)
				n := 1
				complete := 0
				if objectives.Has() {
					for objectives.Get(n).Has() {
						if objectives.Get(n).Get("finished").Has() {
							complete++
						}
						n++
					}
				}
				if n > 1 && !done {
					status = Cat(complete, "/", n-1, "  ", status)
				}
				b.Get("row").Invoke(info.Get("title"), status, id)
			}
		}
		i++
	}
}
func pick(id V, mode string) {
	if mode == "route" {
		suite.Get("waypoint").Invoke(Call("C_QuestLog.GetNextWaypoint", id), Nth(2, Call("C_QuestLog.GetNextWaypoint", id)), Nth(3, Call("C_QuestLog.GetNextWaypoint", id)))
	} else if Call("C_QuestLog.GetQuestWatchType", id).Has() {
		Call("C_QuestLog.RemoveQuestWatch", id)
	} else {
		Call("C_QuestLog.AddQuestWatch", id)
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("C_QuestLog").Has() {
		return
	}
	choice := Number(b.Get("choice"))
	i := 1.0
	entries := Number(Call("C_QuestLog.GetNumQuestLogEntries"))
	for i <= entries {
		info := Call("C_QuestLog.GetInfo", i)
		if info.Has() && !info.Get("isHeader").Has() && !info.Get("isHidden").Has() && !info.Get("isTask").Has() {
			id := info.Get("questID")
			watched := Call("C_QuestLog.GetQuestWatchType", id).Has()
			done := Call("C_QuestLog.IsComplete", id).Has()
			if (choice != 2 || !done) && suite.Get("matches").Invoke(info.Get("title"), b.Get("query")).Has() {
				if mode == "route" {
					mapID, x, y := Results3(Call("C_QuestLog.GetNextWaypoint", id))
					if mapID.Has() {
						mapInfo := Call("C_Map.GetMapInfo", mapID)
						if mapInfo.Has() {
							b.Get("row").Invoke(info.Get("title"), mapInfo.Get("name"), id)
							b.Get("pin").Invoke(mapID, x, y, info.Get("title"))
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
					if n > 1 {
						b.Get("progress").Invoke(complete, n-1)
					}
					if choice == 3 && objectives.Has() {
						j := 1
						for j < n {
							step := objectives.Get(j)
							progress := L("incomplete")
							if step.Get("finished").Has() {
								progress = L("finished")
							}
							if step.Get("text").Has() {
								b.Get("row").Invoke(Cat("  · ", step.Get("text")), progress)
							}
							j++
						}
					}
				}
			}
		}
		i++
	}
}
func pick(id V, mode string) {
	if mode == "route" {
		mapID, x, y := Results3(Call("C_QuestLog.GetNextWaypoint", id))
		suite.Get("waypoint").Invoke(mapID, x, y)
	} else if Call("C_QuestLog.GetQuestWatchType", id).Has() {
		Call("C_QuestLog.RemoveQuestWatch", id)
	} else {
		Call("C_QuestLog.AddQuestWatch", id)
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

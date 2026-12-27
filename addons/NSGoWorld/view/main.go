package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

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
	i := 1
	for tasks.Get(i).Has() {
		info := tasks.Get(i)
		q := info.Get("questID")
		if q.Has() {
			remaining := Call("C_TaskQuest.GetQuestTimeLeftMinutes", q)
			if mode == "zone" || (mode == "soon" && remaining.Has() && Number(remaining) <= 60) || (mode == "watched" && Call("C_QuestLog.GetQuestWatchType", q).Has()) {
				name := Call("C_TaskQuest.GetQuestInfoByQuestID", q)
				if !name.Has() {
					name = Wrap(Cat("#", q))
				}
				t := "—"
				if remaining.Has() {
					t = Format("%dh %dm", Call("math.floor", Number(remaining)/60), Call("math.fmod", remaining, 60))
				}
				dest := Table()
				dest.Set("map", id)
				dest.Set("x", info.Get("x"))
				dest.Set("y", info.Get("y"))
				b.Get("row").Invoke(name, t, dest)
			}
		}
		i++
	}
}
func pick(dest V, mode string) {
	suite.Get("waypoint").Invoke(dest.Get("map"), dest.Get("x"), dest.Get("y"))
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

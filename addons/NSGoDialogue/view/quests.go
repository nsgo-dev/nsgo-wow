package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func questOpen() bool {
	f := World.Get("QuestFrame")
	return f.Has() && f.Do("IsShown").Has()
}

// Show only completed entries in the character's quest log. Waypoints
// can refer to a step, so never claim to know an NPC from coordinates.
func destinations(b V) {
	labels := Table()
	labels.Set(1, L("allReady"))
	labels.Set(2, L("withPoint"))
	labels.Set(3, L("watched"))
	b.Set("filterLabels", labels)
	b.Set("filterHint", L("routeHint"))
	b.Set("emptyHint", L("noReady"))
	api := World.Get("C_QuestLog")
	if !api.Has() || !api.Get("GetNumQuestLogEntries").Has() || !api.Get("IsComplete").Has() {
		return
	}
	i := 1.0
	n := Number(Call("C_QuestLog.GetNumQuestLogEntries"))
	for i <= n {
		q := Call("C_QuestLog.GetInfo", i)
		if q.Has() && !q.Get("isHeader").Has() && !q.Get("isHidden").Has() && !q.Get("isTask").Has() && q.Get("questID").Has() && Call("C_QuestLog.IsComplete", q.Get("questID")).Has() {
			id := q.Get("questID")
			watched := Call("C_QuestLog.GetQuestWatchType", id).Has()
			t := Table()
			t.Set("id", id)
			status := L("done")
			if watched {
				status = L("watched")
			}
			if api.Get("GetNextWaypointText").Has() {
				text := Call("C_QuestLog.GetNextWaypointText", id)
				if text.Has() && text != Wrap("") {
					status = Text(text)
				}
			}
			if api.Get("GetNextWaypoint").Has() {
				m, x, y := Results3(Call("C_QuestLog.GetNextWaypoint", id))
				if m.Has() && x.Has() && y.Has() && Number(m) > 0 && Number(x) >= 0 && Number(x) <= 1 && Number(y) >= 0 && Number(y) <= 1 {
					t.Set("map", m)
					t.Set("x", x)
					t.Set("y", y)
					if World.Get("C_Map").Has() && World.Get("C_Map").Get("GetMapInfo").Has() {
						mapInfo := Call("C_Map.GetMapInfo", m)
						if mapInfo.Has() {
							status = Cat(mapInfo.Get("name"), " · ", status)
						}
					}
				}
			}
			check := World.Get("NSGoWoW").Get("matches")
			choice := b.Get("choice")
			if (choice == Wrap(1) || choice == Wrap(2) && t.Get("map").Has() || choice == Wrap(3) && watched) && (check.Invoke(q.Get("title"), b.Get("query")).Has() || check.Invoke(status, b.Get("query")).Has()) {
				b.Get("row").Invoke(q.Get("title"), status, t)
			}
		}
		i++
	}
}
func openQuest(t, b V) {
	if !World.Get("C_QuestLog").Has() || !Call("C_QuestLog.IsComplete", t.Get("id")).Has() {
		return
	}
	if World.Get("QuestMapFrame_OpenToQuestDetails").Has() {
		Call("QuestMapFrame_OpenToQuestDetails", t.Get("id"))
	} else if World.Get("C_QuestLog").Get("SetSelectedQuest").Has() {
		Call("C_QuestLog.SetSelectedQuest", t.Get("id"))
		if World.Get("ToggleQuestLog").Has() {
			Call("ToggleQuestLog")
		}
	}
	m := World.Get("WorldMapFrame")
	if m.Has() && m.Do("IsShown").Has() {
		b.Do("Hide")
	}
}
func questTip(b, row, tip V) {
	if b.Get("mode") != Wrap("return") || !row.Get("token").Has() {
		return
	}
	t := row.Get("token")
	tip.Do("AddLine", Cat("#", t.Get("id")), 0.85, 0.85, 0.85)
	if t.Get("map").Has() {
		tip.Do("AddLine", Format("%.1f, %.1f", Number(t.Get("x"))*100, Number(t.Get("y"))*100), 0.7, 1, 0.84)
	}
}

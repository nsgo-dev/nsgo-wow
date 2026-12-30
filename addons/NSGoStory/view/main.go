package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func chain(b, line V, mode string) {
	id := line.Get("questLineID")
	name := line.Get("questLineName")
	if line.Get("isHidden").Has() || mode == "campaign" && !line.Get("isCampaign").Has() || !suite.Get("matches").Invoke(Cat(name, " ", line.Get("questName")), b.Get("query")).Has() {
		return
	}
	quests := Call("C_QuestLine.GetQuestLineQuests", id)
	i := 1
	done := 0
	for quests.Has() && quests.Get(i).Has() {
		if Call("C_QuestLog.IsQuestFlaggedCompleted", quests.Get(i)).Has() {
			done++
		}
		i++
	}
	if mode == "todo" && done == i-1 && i > 1 {
		return
	}
	status := "—"
	if i > 1 {
		status = Cat(done, " / ", i-1)
	}
	if mode == "route" {
		status = Text(line.Get("questName"))
	}
	b.Get("row").Invoke(name, status, line)
	if b.Get("choice") == Wrap(1) {
		return
	}
	j := 1
	for j < i {
		q := quests.Get(j)
		complete := Call("C_QuestLog.IsQuestFlaggedCompleted", q).Has()
		if !complete || b.Get("choice") == Wrap(2) {
			title := Call("C_QuestLog.GetTitleForQuestID", q)
			if !title.Has() {
				title = Wrap(Cat("#", q))
			}
			label := L("open")
			if complete {
				label = L("complete")
			}
			b.Get("row").Invoke(Cat("  ", j, ". ", title), label)
		}
		j++
	}
}
func render(b V, mode string) {
	if mode == "atlas" {
		atlasList(b)
		return
	}
	api := World.Get("C_QuestLine")
	if !api.Has() || !api.Get("GetAvailableQuestLines").Has() {
		return
	}
	id := Call("C_Map.GetBestMapForUnit", "player")
	if !id.Has() {
		return
	}
	if b.Get("storyMap") != id {
		b.Set("storyMap", id)
		if api.Get("RequestQuestLinesForMap").Has() {
			Call("C_QuestLine.RequestQuestLinesForMap", id)
		}
	}
	lines := Call("C_QuestLine.GetAvailableQuestLines", id)
	i := 1
	for lines.Has() && lines.Get(i).Has() {
		chain(b, lines.Get(i), mode)
		i++
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Release", func(b V) { clearAtlas(b); b.Set("storyMap", nil) })
	Private.Set("Switch", func(b V, mode string) {
		clearAtlas(b)
		if mode == "atlas" {
			b.Set("choice", nil)
			b.Set("action", atlasButton)
			b.Get("searchHint").Do("SetText", L("atlasSearch"))
		} else {
			b.Set("choice", 1)
			b.Set("action", func(panel V, i int) { panel.Set("choice", i) })
			b.Get("searchHint").Do("SetText", L("caption"))
		}
	})
	Private.Set("Pick", func(line V, mode string, b V) {
		if mode == "atlas" {
			atlasPick(b, line)
			return
		}
		if mode == "route" {
			id := line.Get("startMapID")
			if !id.Has() || Number(id) <= 0 {
				id = b.Get("storyMap")
			}
			if !suite.Get("waypoint").Invoke(id, line.Get("x"), line.Get("y")).Has() {
				Call("print", L("noRoute"))
			}
			return
		}
		b.Set("page", 0)
		b.Set("choice", 2)
		b.Set("query", line.Get("questLineName"))
		b.Get("edit").Do("SetText", b.Get("query"))
	})
}

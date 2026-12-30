package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func render(b V, mode string) {
	if mode == "return" {
		destinations(b)
		return
	}
	if mode == "offers" && (talking || questOpen()) {
		renderRecord(b, collectQuest(), true)
		return
	}
	if mode == "offers" && recent.Get(1).Has() && (!World.Get("GossipFrame").Has() || !World.Get("GossipFrame").Do("IsShown").Has()) {
		renderRecord(b, recent.Get(recordIndex(b)), false)
		return
	}
	if !World.Get("C_GossipInfo").Has() {
		return
	}
	var rows V
	if mode == "active" || mode == "turnin" {
		rows = Call("C_GossipInfo.GetActiveQuests")
	} else if mode == "offers" {
		rows = Call("C_GossipInfo.GetAvailableQuests")
	} else {
		rows = Call("C_GossipInfo.GetOptions")
	}
	if !rows.Has() {
		return
	}
	choice := Number(b.Get("choice"))
	i := 1
	for rows.Get(i).Has() {
		item := rows.Get(i)
		repeatable := item.Get("repeatable").Has() || item.Get("frequency").Has() && Number(item.Get("frequency")) > 0
		title := item.Get("title")
		if mode == "options" {
			title = item.Get("name")
		}
		if World.Get("NSGoWoW").Get("matches").Invoke(title, b.Get("query")).Has() && (mode != "turnin" || item.Get("isComplete").Has()) && (mode == "options" || choice == 1 || choice == 2 && !item.Get("isTrivial").Has() || choice == 3 && repeatable) {
			if mode == "options" {
				b.Get("row").Invoke(item.Get("name"), i)
			} else if mode == "offers" {
				value := item.Get("questID")
				if repeatable {
					value = Wrap(L("repeatLabel"))
				}
				b.Get("row").Invoke(title, value)
			} else {
				id := item.Get("questID")
				value := L("watch")
				if Call("C_QuestLog.GetQuestWatchType", id).Has() {
					value = L("stop")
				}
				if item.Get("isComplete").Has() {
					value = Cat(L("done"), "  ", value)
				}
				b.Get("row").Invoke(item.Get("title"), value, id)
			}
		}
		i++
	}
}
func pick(id V, mode string, b V) {
	if mode == "return" {
		openQuest(id, b)
		return
	}
	if Call("C_QuestLog.GetQuestWatchType", id).Has() {
		Call("C_QuestLog.RemoveQuestWatch", id)
	} else {
		Call("C_QuestLog.AddQuestWatch", id)
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Observe", observe)
	Private.Set("Operate", turnRecord)
	Private.Set("Release", func(b V) { b.Set("recordIndex", nil) })
	Private.Set("Switch", func(b V, mode string) {
		b.Set("recordIndex", nil)
		if b.Get("mode") != Wrap(mode) {
			b.Set("choice", 1)
		}
	})
	Private.Set("Detail", questTip)
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func render(b V, mode string) {
	if !World.Get("C_GossipInfo").Has() {
		return
	}
	var rows V
	if mode == "active" {
		rows = Call("C_GossipInfo.GetActiveQuests")
	} else if mode == "offers" {
		rows = Call("C_GossipInfo.GetAvailableQuests")
	} else {
		rows = Call("C_GossipInfo.GetOptions")
	}
	i := 1
	for rows.Get(i).Has() {
		item := rows.Get(i)
		if mode == "options" {
			b.Get("row").Invoke(item.Get("name"), i)
		} else if mode == "offers" {
			b.Get("row").Invoke(item.Get("title"), item.Get("questID"))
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
		i++
	}
}
func pick(id V, mode string) {
	if Call("C_QuestLog.GetQuestWatchType", id).Has() {
		Call("C_QuestLog.RemoveQuestWatch", id)
	} else {
		Call("C_QuestLog.AddQuestWatch", id)
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

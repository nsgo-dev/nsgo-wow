package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.On("QUEST_DETAIL", func() { api.Action("observe", "quest"); api.Action("arrive", "") })
	api.On("QUEST_PROGRESS", func() { api.Action("observe", "quest"); api.Action("arrive", "") })
	api.On("QUEST_COMPLETE", func() { api.Action("observe", "quest"); api.Action("arrive", "") })
	api.On("QUEST_FINISHED", func() { api.Action("observeLoaded", "finish"); api.Action("depart", "") })
	api.On("QUEST_ITEM_UPDATE", func() { api.Action("observeLoaded", "update") })
	api.RefreshOn("QUEST_DETAIL")
	api.RefreshOn("QUEST_PROGRESS")
	api.RefreshOn("QUEST_COMPLETE")
	api.RefreshOn("QUEST_FINISHED")
	api.RefreshOn("QUEST_LOG_UPDATE")
	api.RefreshOn("QUEST_ITEM_UPDATE")
	api.Action("scene", "offers")
	api.On("GOSSIP_SHOW", func() { api.Action("arrive", "") })
	api.On("GOSSIP_CLOSED", func() { api.Action("depart", "") })
	api.RefreshOn("GOSSIP_SHOW")
	api.RefreshOn("GOSSIP_CLOSED")
	api.RefreshOn("QUEST_WATCH_LIST_CHANGED")
}

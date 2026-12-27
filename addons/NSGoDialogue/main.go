package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("GOSSIP_SHOW")
	api.RefreshOn("GOSSIP_CLOSED")
	api.RefreshOn("QUEST_WATCH_LIST_CHANGED")
}

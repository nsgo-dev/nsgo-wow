package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("QUESTLINE_UPDATE")
	api.RefreshOn("QUEST_LOG_UPDATE")
	api.RefreshOn("ZONE_CHANGED_NEW_AREA")
}

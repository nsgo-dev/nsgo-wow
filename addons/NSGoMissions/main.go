package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("GARRISON_MISSION_LIST_UPDATE")
	api.RefreshOn("GARRISON_MISSION_FINISHED")
}

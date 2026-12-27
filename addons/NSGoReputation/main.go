package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("UPDATE_FACTION")
	api.RefreshOn("MAJOR_FACTION_RENOWN_LEVEL_CHANGED")
}

package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("EQUIPMENT_SETS_CHANGED")
	api.RefreshOn("EQUIPMENT_SWAP_FINISHED")
	api.RefreshOn("PLAYER_EQUIPMENT_CHANGED")
}

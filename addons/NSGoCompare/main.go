package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("BAG_UPDATE_DELAYED")
	api.RefreshOn("PLAYER_EQUIPMENT_CHANGED")
	api.RefreshOn("PLAYER_REGEN_ENABLED")
}

package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("PLAYER_EQUIPMENT_CHANGED")
	api.RefreshOn("BAG_UPDATE_DELAYED")
}

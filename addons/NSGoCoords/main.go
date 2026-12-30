package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.On("PLAYER_LOGIN", func() { api.Action("restore", "") })
	api.RefreshOn("ZONE_CHANGED_NEW_AREA")
}

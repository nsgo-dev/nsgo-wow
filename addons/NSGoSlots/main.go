package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.On("PLAYER_LOGIN", func() { api.Action("restore", "") })
	api.On("PLAYER_REGEN_ENABLED", func() { api.Action("restore", "") })
	api.RefreshOn("ACTIONBAR_SLOT_CHANGED")
	api.RefreshOn("PLAYER_REGEN_ENABLED")
	api.RefreshOn("PLAYER_REGEN_DISABLED")
}

package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.Action("scene", "bank")
	api.On("BANKFRAME_OPENED", func() { api.Action("arrive", "") })
	api.On("BANKFRAME_CLOSED", func() { api.Action("depart", "") })
	api.RefreshOn("BAG_UPDATE_DELAYED")
	api.RefreshOn("BANKFRAME_OPENED")
	api.RefreshOn("BANKFRAME_CLOSED")
	api.RefreshOn("PLAYERBANKSLOTS_CHANGED")
	api.RefreshOn("PLAYER_ACCOUNT_BANK_TAB_SLOTS_CHANGED")
	api.RefreshOn("BANK_TABS_CHANGED")
	api.RefreshOn("AUCTION_HOUSE_SHOW")
	api.RefreshOn("AUCTION_HOUSE_CLOSED")
}

package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("BAG_UPDATE_DELAYED")
	api.RefreshOn("BANKFRAME_OPENED")
	api.RefreshOn("BANKFRAME_CLOSED")
	api.RefreshOn("PLAYERBANKSLOTS_CHANGED")
	api.RefreshOn("PLAYER_ACCOUNT_BANK_TAB_SLOTS_CHANGED")
	api.RefreshOn("BANK_TABS_CHANGED")
}

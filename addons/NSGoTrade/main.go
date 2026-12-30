package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("TRADE_ACCEPT_UPDATE")
	api.RefreshOn("BAG_UPDATE_DELAYED")
	api.Action("scene", "review")
	api.On("TRADE_SHOW", func() { api.Action("arrive", "") })
	api.On("TRADE_CLOSED", func() { api.Action("depart", "") })
	api.RefreshOn("TRADE_UPDATE")
	api.RefreshOn("TRADE_PLAYER_ITEM_CHANGED")
	api.RefreshOn("TRADE_TARGET_ITEM_CHANGED")
	api.RefreshOn("TRADE_MONEY_CHANGED")
	api.RefreshOn("TRADE_CLOSED")
	api.RefreshOn("TRADE_SHOW")
}

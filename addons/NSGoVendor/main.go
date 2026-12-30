package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.Action("scene", "service")
	api.On("MERCHANT_SHOW", func() { api.Action("arrive", "") })
	api.On("MERCHANT_CLOSED", func() { api.Action("depart", "") })
	api.RefreshOn("MERCHANT_SHOW")
	api.RefreshOn("MERCHANT_CLOSED")
	api.RefreshOn("BAG_UPDATE_DELAYED")
	api.RefreshOn("UPDATE_INVENTORY_DURABILITY")
	api.RefreshOn("MERCHANT_UPDATE")
	api.RefreshOn("PLAYER_MONEY")
}

package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.Action("scene", "owned")
	api.On("AUCTION_HOUSE_SHOW", func() { api.Action("arrive", "") })
	api.On("AUCTION_HOUSE_CLOSED", func() { api.Action("depart", "") })
	api.RefreshOn("OWNED_AUCTIONS_UPDATED")
	api.RefreshOn("AUCTION_HOUSE_SHOW")
	api.RefreshOn("AUCTION_HOUSE_BROWSE_RESULTS_UPDATED")
	api.RefreshOn("AUCTION_HOUSE_BROWSE_RESULTS_ADDED")
	api.RefreshOn("COMMODITY_SEARCH_RESULTS_UPDATED")
	api.RefreshOn("COMMODITY_SEARCH_RESULTS_ADDED")
	api.RefreshOn("AUCTION_HOUSE_CLOSED")
}

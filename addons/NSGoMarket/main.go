package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("OWNED_AUCTIONS_UPDATED")
	api.RefreshOn("AUCTION_HOUSE_CLOSED")
}

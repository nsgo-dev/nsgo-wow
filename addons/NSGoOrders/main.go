package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("CRAFTINGORDERS_UPDATE_ORDER_COUNT")
	api.RefreshOn("CRAFTINGORDERS_SHOW_CRAFTER")
}

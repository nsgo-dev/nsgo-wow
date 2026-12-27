package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("MERCHANT_SHOW")
	api.RefreshOn("MERCHANT_CLOSED")
	api.RefreshOn("BAG_UPDATE_DELAYED")
}

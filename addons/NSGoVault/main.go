package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("WEEKLY_REWARDS_UPDATE")
	api.RefreshOn("WEEKLY_REWARDS_ITEM_CHANGED")
}

package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("LFG_LIST_SEARCH_RESULTS_RECEIVED")
}

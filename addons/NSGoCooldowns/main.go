package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("ACTIONBAR_SLOT_CHANGED")
	api.RefreshOn("SPELLS_CHANGED")
}

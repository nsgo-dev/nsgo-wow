package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("VIGNETTES_UPDATED")
	api.RefreshOn("ZONE_CHANGED_NEW_AREA")
}

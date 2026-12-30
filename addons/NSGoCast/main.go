package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("UNIT_SPELLCAST_SUCCEEDED")
	api.RefreshOn("UNIT_SPELLCAST_INTERRUPTED")
	api.RefreshOn("UNIT_SPELLCAST_FAILED")
	api.RefreshOn("UNIT_SPELLCAST_CHANNEL_START")
}

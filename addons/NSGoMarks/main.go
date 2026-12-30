package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("PLAYER_REGEN_ENABLED")
	api.RefreshOn("GROUP_ROSTER_UPDATE")
	api.RefreshOn("PLAYER_TARGET_CHANGED")
	api.RefreshOn("PLAYER_FOCUS_CHANGED")
	api.RefreshOn("RAID_TARGET_UPDATE")
}

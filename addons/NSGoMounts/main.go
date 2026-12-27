package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("NEW_MOUNT_ADDED")
	api.RefreshOn("MOUNT_JOURNAL_USABILITY_CHANGED")
}

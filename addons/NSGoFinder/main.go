package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("LFG_UPDATE_RANDOM_INFO")
	api.RefreshOn("GROUP_ROSTER_UPDATE")
	api.RefreshOn("LFG_LIST_SEARCH_RESULTS_RECEIVED")
	api.RefreshOn("LFG_LIST_APPLICATION_STATUS_UPDATED")
	api.RefreshOn("LFG_LIST_APPLICANT_LIST_UPDATED")
	api.RefreshOn("LFG_LIST_APPLICANT_UPDATED")
	api.RefreshOn("LFG_LIST_ACTIVE_ENTRY_UPDATE")
	api.RefreshOn("LFG_LIST_SEARCH_RESULT_UPDATED")
	api.RefreshOn("LFG_LIST_UPDATE_SEARCH_RESULTS")
}

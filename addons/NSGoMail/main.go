package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.Action("scene", "inbox")
	api.On("MAIL_SHOW", func() { api.Action("arrive", "") })
	api.On("MAIL_CLOSED", func() { api.Action("depart", "") })
	api.RefreshOn("MAIL_SUCCESS")
	api.RefreshOn("MAIL_FAILED")
	api.RefreshOn("PLAYER_REGEN_DISABLED")
	api.RefreshOn("MAIL_INBOX_UPDATE")
	api.RefreshOn("MAIL_CLOSED")
	api.RefreshOn("MAIL_SHOW")
}

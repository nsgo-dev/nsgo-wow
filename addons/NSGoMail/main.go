package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.RefreshOn("MAIL_INBOX_UPDATE")
	api.RefreshOn("MAIL_CLOSED")
	api.RefreshOn("MAIL_SHOW")
}

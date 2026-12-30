package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func main() {
	api.Panel()
	api.On("CHALLENGE_MODE_RESET", func() { api.Action("depart", "") })
	api.Action("scene", "active")
	api.On("CHALLENGE_MODE_START", func() { api.Action("arrive", "") })
	api.On("CHALLENGE_MODE_COMPLETED", func() { api.Action("depart", "") })
}

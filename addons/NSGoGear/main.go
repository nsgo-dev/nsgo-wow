package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

var warned bool

func check() {
	api.Action("refresh", "")
	value := api.Count("minimum")
	if value < 0 {
		return
	}
	if value < api.Count("threshold") {
		if !warned {
			api.Action("warning", "")
			warned = true
		}
	} else {
		warned = false
	}
}
func command(arg string) {
	if arg == "widget" {
		api.Action("widget", "")
		return
	}
	if arg == "next" || arg == "off" || arg == "default" {
		api.Action("limit", arg)
		api.Action("refresh", "")
		warned = false
		return
	}
	api.Action("report", arg)
}
func main() {
	api.Slash(command)
	api.On("PLAYER_LOGIN", check)
	api.On("UPDATE_INVENTORY_DURABILITY", check)
}

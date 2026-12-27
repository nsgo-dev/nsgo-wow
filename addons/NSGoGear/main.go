package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

var warned bool

func check() {
	value := api.Count("minimum")
	if value < 0 {
		return
	}
	if value < 20 {
		if !warned {
			api.Notify("gearLow")
			warned = true
		}
	} else {
		warned = false
	}
}
func command(arg string) { api.Action("report", arg) }
func main() {
	api.Slash(command)
	api.On("PLAYER_LOGIN", check)
	api.On("UPDATE_INVENTORY_DURABILITY", check)
}

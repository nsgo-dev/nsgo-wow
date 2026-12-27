package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func command(arg string) { api.Action("open", arg) }
func main() {
	api.Slash(command)
	api.On("PLAYER_LOGIN", func() { api.Signal("record") })
	api.On("PLAYER_MONEY", func() { api.Signal("record"); api.Action("update", "") })
}

package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func command(arg string) { api.Action("open", arg) }
func main() {
	api.Slash(command)
	api.On("PLAYER_REGEN_DISABLED", func() { api.Signal("start") })
	api.On("PLAYER_REGEN_ENABLED", func() { api.Signal("end") })
}

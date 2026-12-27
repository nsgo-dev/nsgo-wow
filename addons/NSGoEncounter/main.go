package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func command(arg string) { api.Action("open", arg) }
func main() {
	api.Slash(command)
	api.On("PLAYER_LOGIN", func() { api.Signal("login") })
	api.On("ENCOUNTER_START", func() { api.Signal("start") })
	api.On("ENCOUNTER_END", func() { api.Signal("end"); api.Action("update", "") })
}

package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func command(arg string) {
	if arg != "hide" {
		api.Signal("request")
	}
	api.Action("open", arg)
}
func update() { api.Action("update", "") }
func main() {
	api.Slash(command)
	api.On("UPDATE_INSTANCE_INFO", update)
}

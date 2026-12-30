package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func command(arg string) {
	if arg == "" || arg == "save" || arg == "show" || arg == "clear" || arg == "go" || arg == "undo" {
		api.Action("location", arg)
		return
	}
	api.Print("/nsmap [save | show | go | clear | undo]")
}
func main() { api.Slash(command) }

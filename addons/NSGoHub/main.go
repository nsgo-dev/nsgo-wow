package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func command(arg string) {
	if arg == "mem" || arg == "list" {
		api.Action(arg, "")
		return
	}
	if arg == "" {
		api.Action("toggle", "")
		return
	}
	api.Print("/nswow [list | mem]")
}
func main() { api.Slash(command) }

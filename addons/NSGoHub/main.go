package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func command(arg string) {
	if arg == "lang enUS" || arg == "lang zhCN" || arg == "lang zhTW" || arg == "lang auto" {
		api.Action("language", arg)
		return
	}
	if arg == "mem" || arg == "list" {
		api.Action(arg, "")
		return
	}
	if arg == "" {
		api.Action("toggle", "")
		return
	}
	api.Print("/nswow [list | mem]    /nswow lang [auto | enUS | zhCN | zhTW]")
}
func main() { api.Slash(command) }

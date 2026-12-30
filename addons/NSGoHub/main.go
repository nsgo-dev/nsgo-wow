package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func command(arg string) {
	if arg == "lang enUS" || arg == "lang zhCN" || arg == "lang zhTW" || arg == "lang auto" {
		api.Action("language", arg)
		return
	}
	if arg == "setup" || arg == "classic" || arg == "dark" {
		api.Action(arg, "")
		return
	}
	if arg == "mem" || arg == "list" || arg == "check" || arg == "audit" {
		api.Action(arg, "")
		return
	}
	if arg == "" {
		api.Action("toggle", "")
		return
	}
	api.Print("/nswow [setup | classic | dark | list | mem | check | audit]    /nswow lang [auto | enUS | zhCN | zhTW]")
}
func attach() { api.Action("attach", "") }
func main() {
	api.Slash(command)
	api.On("PLAYER_LOGIN", attach)
	api.On("PLAYER_ENTERING_WORLD", func() { attach(); api.Action("welcome", "") })
	api.On("PLAYER_REGEN_ENABLED", func() { attach(); api.Action("resume", "") })
	api.On("PLAYER_REGEN_DISABLED", func() { api.Action("pause", "") })
}

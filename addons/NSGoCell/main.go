package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func roster() {
	if !api.Combat() {
		api.Action("roster", "")
	}
}
func command(arg string) {
	if arg == "help" || arg == "mem" {
		api.Action("info", arg)
		return
	}
	if api.Combat() {
		api.Print("战斗中暂不能调整框架")
		return
	}
	if arg == "test" || arg == "5" || arg == "20" || arg == "40" || arg == "live" {
		api.Action("preview", arg)
		return
	}
	api.Action("configure", arg)
}
func main() {
	api.Slash(command)
	api.On("PLAYER_LOGIN", roster)
	api.On("PLAYER_ENTERING_WORLD", roster)
	api.On("GROUP_ROSTER_UPDATE", roster)
	api.On("PLAYER_ROLES_ASSIGNED", roster)
	api.On("PLAYER_REGEN_ENABLED", roster)
	api.On("PLAYER_REGEN_DISABLED", func() { api.Action("preview", "live") })
}

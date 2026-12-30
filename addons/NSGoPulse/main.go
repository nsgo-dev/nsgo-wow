package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func command(arg string) {
	if arg == "" || arg == "on" || arg == "off" || arg == "reset" || arg == "stats" || arg == "compact" || arg == "clear" {
		api.Action("toggle", arg)
		return
	}
	api.Print("/nspulse [on | off | reset | stats | compact | clear]")
}
func login() { api.Action("restore", "") }
func main()  { api.Slash(command); api.On("PLAYER_LOGIN", login) }

package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

var warned bool

func check() {
	value := api.Count("free")
	if value < 0 {
		return
	}
	if value < 5 {
		if !warned {
			api.Print("|cffffb459NSGo|r  背包剩余空间不足 5 格")
			warned = true
		}
	} else {
		warned = false
	}
}
func command(arg string) { api.Action("report", arg) }
func main()              { api.Slash(command); api.On("PLAYER_LOGIN", check); api.On("BAG_UPDATE_DELAYED", check) }

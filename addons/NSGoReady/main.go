package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

var tracking bool

func begin() { tracking = true; api.Action("snapshot", "") }
func update() {
	if tracking {
		api.Action("snapshot", "")
	}
}
func finish() {
	if tracking {
		tracking = false
		api.Action("summary", "")
	}
}
func command(arg string) {
	if arg == "start" {
		if api.Combat() {
			api.Print("战斗中无法发起就位确认")
			return
		}
		api.Action("start", "")
		return
	}
	if arg == "" {
		api.Action("report", "")
		return
	}
	api.Print("/nsready 查看队伍  /nsready start 发起就位确认")
}
func main() {
	api.On("READY_CHECK", begin)
	api.On("READY_CHECK_CONFIRM", update)
	api.On("READY_CHECK_FINISHED", finish)
	api.Slash(command)
}

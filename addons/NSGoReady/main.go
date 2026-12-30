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
			api.Notify("combat")
			return
		}
		api.Action("start", "")
		return
	}
	if arg == "missing" {
		api.Action("missing", "")
		return
	}
	if arg == "" {
		api.Action("report", "")
		return
	}
	api.Notify("usage")
}
func main() {
	api.On("GROUP_ROSTER_UPDATE", func() {
		if tracking {
			update()
		} else {
			api.Action("invalidate", "")
		}
	})
	api.On("READY_CHECK", begin)
	api.On("READY_CHECK_CONFIRM", update)
	api.On("READY_CHECK_FINISHED", finish)
	api.Slash(command)
}

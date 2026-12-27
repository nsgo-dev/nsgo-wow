package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func render(b V, mode string) {
	if !World.Get("C_LFGList").Has() {
		return
	}
	ids := Nth(2, Call("C_LFGList.GetSearchResults"))
	if !ids.Has() {
		return
	}
	i := 1
	for ids.Get(i).Has() {
		info := Call("C_LFGList.GetSearchResultInfo", ids.Get(i))
		if info.Has() && !info.Get("isDelisted").Has() {
			friends := Number(info.Get("numBNetFriends")) + Number(info.Get("numCharFriends")) + Number(info.Get("numGuildMates"))
			if mode == "all" || (mode == "friends" && friends > 0) || (mode == "recent" && Number(info.Get("age")) <= 300) || (mode == "score" && info.Get("leaderOverallDungeonScore").Has()) {
				detail := Format("%d   %dm", info.Get("numMembers"), Call("math.floor", Number(info.Get("age"))/60))
				if mode == "score" {
					detail = Text(info.Get("leaderOverallDungeonScore"))
				}
				b.Get("row").Invoke(info.Get("name"), detail)
			}
		}
		i++
	}
}
func main() {
	Private.Set("Render", render)
}

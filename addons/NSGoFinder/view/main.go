package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func numeric(info V, key string) float64 {
	v := info.Get(key)
	if suite.Get("safe").Invoke(v).Has() && v.Has() {
		return Number(v)
	}
	return 0
}
func render(b V, mode string) {
	api := World.Get("C_LFGList")
	if !api.Has() || !api.Get("GetSearchResults").Has() {
		return
	}
	ids := Nth(2, Call("C_LFGList.GetSearchResults"))
	if !ids.Has() {
		return
	}
	minimum := 0.0
	if Number(b.Get("choice")) == 2 {
		minimum = 1500
	} else if Number(b.Get("choice")) == 3 {
		minimum = 2500
	}
	rows := Table()
	i := 1
	for ids.Get(i).Has() {
		info := Call("C_LFGList.GetSearchResultInfo", ids.Get(i))
		if info.Has() && !info.Get("isDelisted").Has() {
			friends := numeric(info, "numBNetFriends") + numeric(info, "numCharFriends") + numeric(info, "numGuildMates")
			score := numeric(info, "leaderOverallDungeonScore")
			name := info.Get("name")
			if score >= minimum && (mode == "all" || mode == "friends" && friends > 0 || mode == "recent" && numeric(info, "age") <= 300 || mode == "score" && score > 0) && (Text(b.Get("query")) == "" || suite.Get("safe").Invoke(name).Has() && suite.Get("matches").Invoke(name, b.Get("query")).Has()) {
				Call("table.insert", rows, info)
			}
		}
		i++
	}
	if mode == "score" {
		Call("table.sort", rows, func(a, b V) bool {
			return numeric(a, "leaderOverallDungeonScore") > numeric(b, "leaderOverallDungeonScore")
		})
	}
	i = 1
	for rows.Get(i).Has() {
		info := rows.Get(i)
		detail := Format("%d   %dm", numeric(info, "numMembers"), Call("math.floor", numeric(info, "age")/60))
		if mode == "score" {
			detail = Text(numeric(info, "leaderOverallDungeonScore"))
		}
		b.Get("row").Invoke(info.Get("name"), detail, info)
		i++
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Pick", func(info V) {
		Call("print", Format(L("details"), numeric(info, "numMembers"), Call("math.floor", numeric(info, "age")/60), numeric(info, "requiredItemLevel")))
	})
}

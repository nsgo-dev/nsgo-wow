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
	b.Get("searchHint").Do("SetText", L("search"))
	if mode == "random" {
		hint := L("poolSearch")
		if b.Get("recruit").Has() && b.Get("recruit") != Wrap(1) {
			hint = L("requestSearch")
		}
		b.Get("searchHint").Do("SetText", hint)
		showRecruitment(b)
		return
	}
	api := World.Get("C_LFGList")
	if !api.Has() || !api.Get("GetSearchResultInfo").Has() {
		return
	}
	roleFilter(b)
	var ids V
	if api.Get("GetFilteredSearchResults").Has() {
		ids = Nth(2, Call("C_LFGList.GetFilteredSearchResults"))
	} else if api.Get("GetSearchResults").Has() {
		ids = Nth(2, Call("C_LFGList.GetSearchResults"))
	}
	if !visible(ids) {
		leaveGroupView(b)
		return
	}
	if visible(ids.Get(1)) {
		b.Set("emptyHint", L("noMatch"))
	} else if searchPanel().Has() {
		b.Set("emptyHint", L("noneListed"))
	}
	minimum := 0.0
	if Number(b.Get("choice")) == 2 {
		minimum = 1500
	} else if Number(b.Get("choice")) == 3 {
		minimum = 2500
	}
	rows := Table()
	i := 1
	for visible(ids.Get(i)) {
		info := Call("C_LFGList.GetSearchResultInfo", ids.Get(i))
		if suite.Get("safe").Invoke(info).Has() && info.Has() && suite.Get("safe").Invoke(info.Get("isDelisted")).Has() && !info.Get("isDelisted").Has() && visible(info.Get("name")) {
			friends := numeric(info, "numBNetFriends") + numeric(info, "numCharFriends") + numeric(info, "numGuildMates")
			score := numeric(info, "leaderOverallDungeonScore")
			name := info.Get("name")
			if score >= minimum && (mode == "all" || mode == "friends" && friends > 0 || mode == "recent" && visible(info.Get("age")) && numeric(info, "age") <= 300 || mode == "score" && score > 0) && matchesGroup(b, info, name) && needRole(b, info) {
				if sameGroup(b, info) {
					groupDetail(b, info)
					return
				}
				Call("table.insert", rows, info)
			}
		}
		i++
	}
	if b.Get("groupID").Has() {
		leaveGroupView(b)
	}
	if mode == "all" {
		sortNative(rows)
	}
	if mode == "score" {
		Call("table.sort", rows, func(a, b V) bool {
			return numeric(a, "leaderOverallDungeonScore") > numeric(b, "leaderOverallDungeonScore")
		})
	}
	i = 1
	for rows.Get(i).Has() {
		info := rows.Get(i)
		detail := Format(L("shortAge"), numeric(info, "numMembers"), Call("math.floor", numeric(info, "age")/60))
		if mode == "score" {
			detail = Text(numeric(info, "leaderOverallDungeonScore"))
		}
		b.Get("row").Invoke(info.Get("name"), detail, info)
		if Number(i) > Number(b.Get("page"))*9 && Number(i) <= Number(b.Get("page"))*9+9 {
			b.Get("subtitle").Invoke(summary(info))
		}
		i++
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Detail", showMembers)
	Private.Set("Switch", func(b V, mode string) {
		if (mode == "random") != (b.Get("mode") == Wrap("random")) {
			b.Set("choice", 1)
		}
		leaveGroupView(b)
		b.Set("recruit", nil)
		b.Set("openDungeon", nil)
	})
	Private.Set("Release", func(b V) { leaveGroupView(b); b.Set("recruit", nil); b.Set("need", nil); b.Set("openDungeon", nil) })
	Private.Set("Operate", func(b V, k int) {
		if b.Get("groupID").Has() {
			if k == 2 {
				review(b)
				return
			}
			leaveGroupView(b)
			return
		}
		b.Set("page", 0)
		if b.Get("mode") == Wrap("random") {
			b.Set("openDungeon", nil)
			b.Set("recruit", k)
			b.Set("choice", 1)
			b.Get("edit").Do("SetText", "")
			return
		}
		if b.Get("need") == Wrap(k) {
			b.Set("need", nil)
		} else {
			b.Set("need", k)
		}
	})
	Private.Set("Render", render)
	Private.Set("Pick", func(info V, mode string, b V) {
		if mode == "random" {
			if b.Get("openDungeon") == info.Get("dungeon") {
				b.Set("openDungeon", nil)
			} else {
				b.Set("openDungeon", info.Get("dungeon"))
			}
			return
		}
		if b.Get("groupID").Has() {
			leaveGroupView(b)
			return
		}
		if visible(info.Get("searchResultID")) {
			b.Set("returnPage", b.Get("page"))
			b.Set("page", 0)
			b.Set("groupID", info.Get("searchResultID"))
			b.Set("groupLabel", info.Get("name"))
			b.Set("groupLeader", field(info, "leaderName", ""))
		}
	})
}

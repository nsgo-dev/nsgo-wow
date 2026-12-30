package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func activity(info V) V {
	ids := info.Get("activityIDs")
	if visible(ids) && visible(ids.Get(1)) && World.Get("C_LFGList").Get("GetActivityInfoTable").Has() {
		a := Call("C_LFGList.GetActivityInfoTable", ids.Get(1))
		if visible(a) {
			return a
		}
	}
	return Wrap(nil)
}
func field(rec V, key, otherwise string) string {
	if rec.Has() && visible(rec.Get(key)) && rec.Get(key) != Wrap("") {
		return Text(rec.Get(key))
	}
	return otherwise
}
func matchesGroup(b, info, name V) bool {
	q := b.Get("query")
	match := suite.Get("matches")
	return Text(q) == "" || match.Invoke(name, q).Has() || match.Invoke(field(info, "leaderName", ""), q).Has() || match.Invoke(field(activity(info), "fullName", ""), q).Has()
}
func summary(info V) string {
	title := field(activity(info), "fullName", L("dungeon"))
	r := composition(info)
	if r.Has() {
		return Cat(title, "  ·  ", Format(L("compactRoles"), r.Get("TANK"), r.Get("HEALER"), r.Get("DAMAGER")))
	}
	return Cat(title, "  ·  ", L("partyOnly"))
}
func leaveGroupView(b V) {
	if b.Get("returnPage").Has() {
		b.Set("page", b.Get("returnPage"))
	}
	b.Set("groupLabel", nil)
	b.Set("groupLeader", nil)
	b.Set("groupID", nil)
	b.Set("returnPage", nil)
}
func groupDetail(b, info V) {
	if searchPanel().Has() && World.Get("LFGListSearchPanel_SelectResult").Has() && World.Get("LFGListSearchPanel_SignUp").Has() {
		b.Get("controls").Invoke(L("back"), L("apply"), nil, L("nativeHelp"))
	} else {
		b.Get("controls").Invoke(L("back"), nil, nil, L("useFinder"))
	}
	id := info.Get("searchResultID")
	b.Get("row").Invoke(info.Get("name"), L("selected"), info)
	b.Get("subtitle").Invoke(summary(info))
	b.Get("row").Invoke(field(info, "leaderName", L("head")), numeric(info, "leaderOverallDungeonScore"))
	b.Get("subtitle").Invoke(L("leaderScore"))
	b.Get("row").Invoke(L("requirements"), Cat(numeric(info, "requiredItemLevel"), " / ", numeric(info, "requiredDungeonScore")))
	b.Get("subtitle").Invoke(Format(L("age"), numeric(info, "numMembers"), Call("math.floor", numeric(info, "age")/60)))
	api := World.Get("C_LFGList")
	if api.Get("GetSearchResultEncounterInfo").Has() {
		killed := Call("C_LFGList.GetSearchResultEncounterInfo", id)
		k := 1
		for visible(killed) && visible(killed.Get(k)) && k <= 40 {
			b.Get("row").Invoke(killed.Get(k), L("cleared"))
			k++
		}
	}
	if !api.Get("GetSearchResultPlayerInfo").Has() {
		return
	}
	i := 1.0
	for i <= numeric(info, "numMembers") && i <= 40 {
		p := Call("C_LFGList.GetSearchResultPlayerInfo", id, i)
		if visible(p) {
			role := field(p, "assignedRole", "—")
			if role == "TANK" {
				role = L("roleTank")
			} else if role == "HEALER" {
				role = L("roleHeal")
			} else if role == "DAMAGER" {
				role = L("roleDps")
			}
			if visible(p.Get("isLeader")) {
				role = Cat(L("head"), " · ", role)
			}
			b.Get("row").Invoke(field(p, "name", Cat("#", i)), role)
			b.Get("subtitle").Invoke(Cat(field(p, "className", "—"), "  ·  ", field(p, "specName", "—")))
		}
		i++
	}
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func memberCounts(info V) V {
	id := info.Get("searchResultID")
	if visible(id) && World.Get("C_LFGList").Get("GetSearchResultMemberCounts").Has() {
		c := Call("C_LFGList.GetSearchResultMemberCounts", id)
		if visible(c) {
			return c
		}
	}
	return Wrap(nil)
}
func composition(info V) V {
	c := memberCounts(info)
	if c.Has() && visible(c.Get("TANK")) && visible(c.Get("HEALER")) && visible(c.Get("DAMAGER")) {
		return c
	}
	api := World.Get("C_LFGList")
	safe := suite.Get("safe")
	id := info.Get("searchResultID")
	total := numeric(info, "numMembers")
	if !api.Get("GetSearchResultPlayerInfo").Has() || !safe.Invoke(id).Has() || !id.Has() || total < 1 || total > 40 {
		return Wrap(nil)
	}
	roles := Table()
	roles.Set("TANK", 0)
	roles.Set("HEALER", 0)
	roles.Set("DAMAGER", 0)
	i := 1.0
	for i <= total {
		p := Call("C_LFGList.GetSearchResultPlayerInfo", id, i)
		if !safe.Invoke(p).Has() || !p.Has() {
			return Wrap(nil)
		}
		role := p.Get("assignedRole")
		if !safe.Invoke(role).Has() || !role.Has() || !roles.Get(role).Has() {
			return Wrap(nil)
		}
		roles.Set(role, Number(roles.Get(role))+1)
		i++
	}
	return roles
}
func needRole(b, info V) bool {
	k := b.Get("need")
	if !k.Has() {
		return true
	}
	c := memberCounts(info)
	key := "DAMAGER_REMAINING"
	if k == Wrap(1) {
		key = "TANK_REMAINING"
	} else if k == Wrap(2) {
		key = "HEALER_REMAINING"
	}
	if c.Has() && visible(c.Get(key)) {
		return Number(c.Get(key)) > 0
	}
	a := activity(info)
	if a.Has() && (numeric(a, "maxNumPlayers") != 5 || numeric(a, "categoryID") != 2) {
		return false
	}
	if !a.Has() && visible(info.Get("activityIDs")) {
		return false
	}
	if numeric(info, "numMembers") >= 5 {
		return false
	}
	roles := composition(info)
	if !roles.Has() {
		return false
	}
	if k == Wrap(1) {
		return roles.Get("TANK") == Wrap(0)
	}
	if k == Wrap(2) {
		return roles.Get("HEALER") == Wrap(0)
	}
	return Number(roles.Get("DAMAGER")) < 3
}
func roleFilter(b V) {
	tank := L("tank")
	heal := L("heal")
	dps := L("dps")
	k := b.Get("need")
	if k == Wrap(1) {
		tank = Cat("* ", tank)
	}
	if k == Wrap(2) {
		heal = Cat("* ", heal)
	}
	if k == Wrap(3) {
		dps = Cat("* ", dps)
	}
	b.Get("controls").Invoke(tank, heal, dps, L("roleHint"))
}
func showMembers(b, row, tip V) {
	info := row.Get("token")
	if !info.Has() {
		return
	}
	if info.Get("dungeon").Has() {
		tip.Do("AddLine", info.Get("name"), 1, 0.83, 0.57, true)
		tip.Do("AddLine", L("rewardHint"), 1, 1, 1, true)
		return
	}
	tip.Do("AddLine", Format(L("details"), numeric(info, "numMembers"), Call("math.floor", numeric(info, "age")/60), numeric(info, "requiredItemLevel")), 1, 0.83, 0.57, true)
	roles := composition(info)
	if roles.Has() {
		tip.Do("AddLine", Format(L("roles"), roles.Get("TANK"), roles.Get("HEALER"), roles.Get("DAMAGER")), 0.6, 0.9, 1, true)
	}
}

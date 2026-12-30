package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func visible(v V) bool { return suite.Get("safe").Invoke(v).Has() && v.Has() }
func decision(current, pending V) string {
	if visible(pending) && pending != Wrap("") && pending != Wrap("none") {
		return L("processing")
	}
	if !visible(current) {
		return "—"
	}
	if current == Wrap("applied") {
		return L("waiting")
	}
	if current == Wrap("invited") {
		return L("invited")
	}
	if current == Wrap("inviteaccepted") {
		return L("accepted")
	}
	if current == Wrap("timedout") {
		return L("expired")
	}
	if current == Wrap("cancelled") {
		return L("cancelled")
	}
	if current == Wrap("declined") || current == Wrap("declined_full") || current == Wrap("declined_delisted") || current == Wrap("invitedeclined") {
		return L("declined")
	}
	if current == Wrap("failed") {
		return L("failed")
	}
	return Text(current)
}
func showRecruitment(b V) {
	b.Get("controls").Invoke(L("pool"), L("outgoing"), L("incoming"), nil)
	page := b.Get("recruit")
	if !page.Has() || page == Wrap(1) {
		randomDungeons(b)
		return
	}
	labels := Table()
	labels.Set(1, L("every"))
	labels.Set(2, L("waiting"))
	labels.Set(3, L("invited"))
	b.Set("filterLabels", labels)
	b.Set("filterHint", L("useFinder"))
	api := World.Get("C_LFGList")
	b.Set("emptyHint", L("openGroup"))
	if !api.Has() {
		return
	}
	if page == Wrap(2) {
		outgoing(b, api)
	} else {
		incoming(b, api)
	}
}
func relevant(b, status V) bool {
	if !visible(status) || status == Wrap("none") {
		return false
	}
	return b.Get("choice") == Wrap(1) || b.Get("choice") == Wrap(2) && status == Wrap("applied") || b.Get("choice") == Wrap(3) && status == Wrap("invited")
}
func outgoing(b, api V) {
	if !api.Get("GetApplications").Has() || !api.Get("GetApplicationInfo").Has() || !api.Get("GetSearchResultInfo").Has() {
		return
	}
	ids := Call("C_LFGList.GetApplications")
	b.Set("emptyHint", L("noOut"))
	i := 1
	for visible(ids) && visible(ids.Get(i)) {
		id := ids.Get(i)
		_, state, pending, remaining := Results4(Call("C_LFGList.GetApplicationInfo", id))
		if relevant(b, state) {
			result := Call("C_LFGList.GetSearchResultInfo", id)
			label := Wrap(Cat("#", id))
			if visible(result) && visible(result.Get("name")) && result.Get("name") != Wrap("") {
				label = result.Get("name")
			}
			if suite.Get("matches").Invoke(label, b.Get("query")).Has() {
				status := decision(state, pending)
				if visible(remaining) && Number(remaining) > 0 && (state == Wrap("applied") || state == Wrap("invited")) {
					status = Cat(status, "  ", suite.Get("time").Invoke(remaining))
				}
				b.Get("row").Invoke(label, status)
			}
		}
		i++
	}
}
func incoming(b, api V) {
	if !api.Get("GetActiveEntryInfo").Has() || !api.Get("GetApplicants").Has() || !api.Get("GetApplicantInfo").Has() {
		return
	}
	entry := Call("C_LFGList.GetActiveEntryInfo")
	b.Set("emptyHint", L("noEntry"))
	if !visible(entry) {
		return
	}
	b.Set("emptyHint", L("noIn"))
	if visible(entry.Get("name")) {
		b.Set("filterHint", Cat(L("currentGroup"), " · ", entry.Get("name")))
	}
	ids := Call("C_LFGList.GetApplicants")
	i := 1
	for visible(ids) && visible(ids.Get(i)) {
		id := ids.Get(i)
		info := Call("C_LFGList.GetApplicantInfo", id)
		if visible(info) && relevant(b, info.Get("applicationStatus")) {
			count := numeric(info, "numMembers")
			if count > 0 && count <= 40 {
				group := Cat("#", i, "  ", Format(L("party"), count))
				status := decision(info.Get("applicationStatus"), info.Get("pendingApplicationStatus"))
				if api.Get("GetApplicantMemberInfo").Has() {
					j := 1.0
					shown := false
					for j <= count {
						name, _, class, _, ilevel, _, _, _, _, role, _, score := Results12(Call("C_LFGList.GetApplicantMemberInfo", id, j))
						label := Cat("#", i, ".", j)
						if visible(name) {
							label = Text(name)
						}
						if visible(class) {
							label = Cat(label, " · ", class)
						}
						if visible(role) {
							if role == Wrap("TANK") {
								label = Cat(L("roleTank"), " ", label)
							}
							if role == Wrap("HEALER") {
								label = Cat(L("roleHeal"), " ", label)
							}
							if role == Wrap("DAMAGER") {
								label = Cat(L("roleDps"), " ", label)
							}
						}
						if suite.Get("matches").Invoke(label, b.Get("query")).Has() {
							if !shown {
								b.Get("row").Invoke(group, status)
								shown = true
							}
							gear := "—"
							if visible(ilevel) {
								gear = Text(Call("math.floor", ilevel))
							}
							rating := "—"
							if visible(score) {
								rating = Text(score)
							}
							b.Get("row").Invoke(label, Format(L("profile"), gear, rating))
						}
						j++
					}
				} else if suite.Get("matches").Invoke(group, b.Get("query")).Has() {
					b.Get("row").Invoke(group, status)
				}
			}
		}
		i++
	}
}

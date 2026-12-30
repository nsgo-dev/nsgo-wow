package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func sameGroup(b, info V) bool {
	return b.Get("groupID").Has() && visible(info) && visible(info.Get("searchResultID")) && info.Get("searchResultID") == b.Get("groupID") && visible(info.Get("name")) && b.Get("groupLabel") == info.Get("name") && b.Get("groupLeader") == Wrap(field(info, "leaderName", ""))
}
func searchPanel() V {
	frame := World.Get("LFGListFrame")
	if frame.Has() {
		p := frame.Get("SearchPanel")
		if p.Has() && p.Get("IsVisible").Has() && p.Do("IsVisible").Has() && visible(p.Get("results")) {
			return p
		}
	}
	return Wrap(nil)
}

// Use the visible order only for an identical set of search results.
// Never sort or otherwise edit Blizzard's own table.
func sortNative(rows V) {
	panel := searchPanel()
	if !panel.Has() {
		return
	}
	native := panel.Get("results")
	ranks := Table()
	i := 1
	for visible(native.Get(i)) {
		ranks.Set(native.Get(i), i)
		i++
	}
	j := 1
	for rows.Get(j).Has() {
		id := rows.Get(j).Get("searchResultID")
		if !visible(id) || !ranks.Get(id).Has() {
			return
		}
		j++
	}
	Call("table.sort", rows, func(a, b V) bool {
		return Number(ranks.Get(a.Get("searchResultID"))) < Number(ranks.Get(b.Get("searchResultID")))
	})
}

// Open the game's review dialog only. Never submit an application.
func review(b V) {
	panel := searchPanel()
	id := b.Get("groupID")
	if !panel.Has() || !id.Has() || Call("InCombatLockdown").Has() || panel.Get("searching").Has() || !World.Get("LFGListSearchPanelUtil_CanSelectResult").Has() || !World.Get("LFGListSearchPanel_SelectResult").Has() || !World.Get("LFGListSearchPanel_SignUp").Has() {
		Call("print", L("cannot"))
		return
	}
	i := 1
	for visible(panel.Get("results").Get(i)) {
		if panel.Get("results").Get(i) == id {
			live := Call("C_LFGList.GetSearchResultInfo", id)
			if !sameGroup(b, live) || !suite.Get("safe").Invoke(live.Get("isDelisted")).Has() || live.Get("isDelisted").Has() || !Call("LFGListSearchPanelUtil_CanSelectResult", id).Has() {
				break
			}
			Call("LFGListSearchPanel_SelectResult", panel, id)
			button := panel.Get("SignUpButton")
			if panel.Get("selectedResult") == id && button.Has() && button.Do("IsEnabled").Has() {
				b.Do("Hide")
				Call("LFGListSearchPanel_SignUp", panel)
				return
			}
			break
		}
		i++
	}
	Call("print", L("cannot"))
}

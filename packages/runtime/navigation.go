package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func localText(en, cn, tw string) string {
	if locale() == "zhCN" {
		return cn
	}
	if locale() == "zhTW" {
		return tw
	}
	return en
}

func buttonAlpha(enabled bool) float64 {
	if enabled {
		return 1
	}
	return 0.42
}

func turnPage(b V, page float64) {
	if page < 0 || page*Number(b.Get("limit")) >= Number(b.Get("n")) {
		return
	}
	if b.Get("confirm").Has() {
		b.Get("confirm").Invoke(b)
	}
	hideModel(b)
	b.Set("page", page)
	refreshBoard(b)
}

func containsText(value, find V) bool {
	return safe(value) && value.Has() && suite.Get("matches").Invoke(value, find).Has()
}

// The current view owns the search field geometry.
func configureSearch(b V) {
	filterBox(b)
	hint := b.Get("searchHint")
	if !b.Get("filter").Has() {
		b.Set("find", "")
		hint.Do("SetText", localText("Find in list", "列表内查找", "清單內搜尋"))
	} else if b.Get("labels").Get("search").Has() {
		hint.Do("SetText", b.Get("labels").Get("search"))
	} else {
		hint.Do("SetText", localText("Search…", "搜索…", "搜尋…"))
	}
	b.Get("reload").Get("label").Do("SetText", localText("Refresh", "刷新", "重新整理"))
	hint.Do("Show")
	b.Get("clearFind").Do("Hide")
}

func usableTip(tip V) bool {
	return tip.Has() && tip.Get("IsOwned").Has() && (!tip.Get("IsForbidden").Has() || !tip.Do("IsForbidden").Has())
}
func hideDetail(b V) {
	tip := World.Get("GameTooltip")
	if b.Get("detail").Has() && usableTip(tip) && tip.Do("IsOwned", b.Get("detail")).Has() {
		tip.Do("Hide")
	}
	b.Set("detail", nil)
}
func showDetail(row V) {
	tip := World.Get("GameTooltip")
	if !usableTip(tip) {
		return
	}
	left := row.Get("left").Do("GetText")
	right := row.Get("right").Do("GetText")
	if !safe(left) || !safe(right) || !left.Has() {
		hideDetail(row.Do("GetParent"))
		return
	}
	b := row.Do("GetParent")
	tip.Do("SetOwner", row, "ANCHOR_RIGHT")
	tip.Do("SetText", left, 1, 1, 1, true)
	if right.Has() && Text(right) != "" {
		tip.Do("AddLine", right, 0.68, 0.91, 0.95, true)
	}
	if row.Get("subtitle").Has() && safe(row.Get("subtitle")) {
		tip.Do("AddLine", row.Get("subtitle"), 0.79, 0.8, 0.84, true)
	}
	if (b.Get("owner") == Wrap("NSGoEncounter") && (b.Get("mode") == Wrap("guide") || b.Get("mode") == Wrap("plan")) || b.Get("owner") == Wrap("NSGoMarket") && b.Get("mode") == Wrap("browse")) && row.Get("token").Has() {
		body := row.Get("token").Get("body")
		if body.Has() && safe(body) && Text(body) != "" {
			tip.Do("AddLine", body, 1, 0.91, 0.72, true)
		}
	}
	if b.Get("moreInfo").Has() {
		b.Get("moreInfo").Invoke(b, row, tip)
	}
	tip.Do("Show")
	b.Set("detail", row)
}

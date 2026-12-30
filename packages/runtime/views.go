package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func dock(b V, family string) {
	if b.Get("placed").Has() {
		return
	}
	b.Set("placed", true)
	x := 0.0
	y := 125.0
	if family == "letters" {
		x = 362
	}
	if family == "exchange" {
		x = 844
	}
	if family == "bars" {
		// Leave the default Cell group column free.
		x = 246
		y = 130
	}
	if family == "effects" {
		x = 52
		y = 580
	}
	if family == "pack" {
		// Reserve room on the right for the quest tracker and side bars.
		x = Number(Call("math.max", 16, Number(World.Get("UIParent").Do("GetWidth"))-738))
		y = 195
	}
	if x > 0 {
		b.Do("ClearAllPoints")
		b.Do("SetPoint", "TOPLEFT", World.Get("UIParent"), "TOPLEFT", x, -y)
	}
}

func noSearch(b V) {
	b.Get("edit").Do("Hide")
	b.Get("clearFind").Do("Hide")
}
func toolsAt(b V, x, y, w float64) float64 {
	if !b.Get("filter").Has() && Number(b.Get("n")) <= Number(b.Get("limit")) {
		wide := Number(b.Get("wide"))
		box(b.Get("title"), 48, 0, wide-238, 41)
		box(b.Get("findToggle"), wide-183, 9, 50, 23)
		box(b.Get("reload"), wide-131, 9, 66, 23)
		b.Get("reload").Do("Show")
		colorButton(b.Get("findToggle"), b.Get("finding").Has(), Number(b.Get("toneR")), Number(b.Get("toneG")), Number(b.Get("toneB")))
		b.Get("findToggle").Do("Show")
		if !b.Get("finding").Has() && b.Get("find") == Wrap("") {
			noSearch(b)
			return y
		}
		searchBox(b, x, y, w)
		return y + 30
	}
	pages := Number(b.Get("n")) > Number(b.Get("limit"))
	pager(b, pages, x+w-118, y)
	if pages {
		w = w - 124
	}
	searchBox(b, x, y, w-70)
	box(b.Get("reload"), x+w-65, y, 65, 24)
	b.Get("reload").Do("Show")
	return y + 30
}
func mailFolders(b V, x, y, w float64) {
	nav(b, x, y, w, 54, false)
	i := 1
	for i <= 4 {
		btn := b.Get("modes").Get(i)
		art := btn.Get("art")
		texture := "INV_Letter_15"
		if i == 2 {
			texture = "INV_Misc_PocketWatch_01"
		}
		if i == 3 {
			texture = "INV_Crate_03"
		}
		if i == 4 {
			texture = "INV_Misc_Coin_01"
		}
		art.Do("SetTexture", Cat("Interface\\Icons\\", texture))
		box(art, w/8-21, 6, 20, 20)
		art.Do("Show")
		if !btn.Get("amount").Has() {
			btn.Set("amount", textAt(btn, 0, 0, 24, "LEFT"))
		}
		box(btn.Get("amount"), w/8+3, 6, 28, 20)
		btn.Get("amount").Do("SetText", b.Get("mailCounts").Get(i))
		btn.Get("amount").Do("Show")
		box(btn.Get("label"), 0, 26, w/4-2, 24)
		i++
	}
}
func present(b V) {
	if !b.Get("design").Has() {
		return
	}
	family := Text(b.Get("design"))
	dock(b, family)
	w := Number(b.Get("wide"))
	hideControls(b)
	hideOperations(b)
	i := 1
	for i <= 9 {
		row := b.Get("rows").Get(i)
		if row.Get("quantity").Has() {
			row.Get("quantity").Do("Hide")
		}
		if row.Get("sender").Has() {
			row.Get("sender").Do("Hide")
		}
		i++
	}
	small := b.Get("collapsed").Has()
	b.Get("compact").Do("Show")
	b.Get("title").Do("Show")
	b.Get("empty").Do("SetJustifyH", "CENTER")
	if family == "letters" && !b.Get("mailHasData").Has() {
		noSearch(b)
		header(b, 42)
		b.Get("compact").Do("Hide")
		b.Get("title").Do("Hide")
		b.Get("empty").Do("SetJustifyH", "LEFT")
		box(b.Get("empty"), 50, 0, w-85, 42)
		b.Do("SetHeight", 42)
		return
	}
	if small {
		noSearch(b)
		header(b, 35)
		b.Do("SetHeight", entries(b, "mini", 10, 37, w-20)+4)
		return
	}
	x := 10.0
	y := 48.0
	space := w - 20
	header(b, 41)
	if family == "exchange" || family == "settings" {
		rail := 103.0
		if family == "settings" {
			rail = 94
		}
		x = rail + 14
		space = w - x - 10
		nav(b, 6, y, rail-6, 34, true)
		y = toolsAt(b, x, y, space)
		if family == "exchange" && b.Get("mode") == Wrap("browse") && Number(b.Get("n")) > 0 {
			a := b.Get("columnA")
			c := b.Get("columnB")
			box(a, x+4, y, space-232, 20)
			box(c, x+space-140, y, 132, 20)
			a.Do("SetText", localText("Item", "物品", "物品"))
			if b.Get("choice") != Wrap(3) && !b.Get("marketPage").Has() || b.Get("marketPage") == Wrap("buy") && b.Get("choice") != Wrap(3) {
				qty := b.Get("subhead")
				qty.Do("SetJustifyH", "RIGHT")
				box(qty, x+space-226, y, 80, 20)
				qty.Do("SetText", localText("Quantity", "数量", "數量"))
				qty.Do("Show")
			}
			c.Do("SetText", localText("Lowest price", "最低价", "最低價"))
			if b.Get("marketPage") == Wrap("cart") {
				a.Do("SetText", localText("Item × quantity", "物品 × 数量", "物品 × 數量"))
				c.Do("SetText", localText("Estimate", "预估小计", "預估小計"))
			} else if b.Get("marketPage") == Wrap("trail") {
				a.Do("SetText", localText("Date × stock", "时间 × 库存", "時間 × 庫存"))
			} else if b.Get("choice") == Wrap(3) {
				a.Do("SetText", localText("Watchlist", "我的比价", "我的比價"))
				c.Do("SetText", localText("Change", "价格变化", "價格變化"))
			}
			a.Do("Show")
			c.Do("Show")
			y = y + 22
		}
		y = entries(b, family, x, y, space) + 4
		if b.Get("mode") == Wrap("browse") || Number(b.Get("n")) > 0 || !b.Get("choice").Has() || b.Get("choice") != Wrap(1) || b.Get("filterHint").Has() {
			y = actions(b, x, y, space, true)
		}
		y = operations(b, x, y, space)
		y = Number(Call("math.max", y, 48+Number(b.Get("modeCount"))*34))
		box(b.Get("rail"), 0, 41, rail, y-32)
		b.Get("rail").Do("Show")
		b.Do("SetHeight", y+9)
		return
	}
	if family == "letters" {
		if !b.Get("sending").Has() {
			mailFolders(b, x, y, space)
			y = y + 60
		}
	} else if family == "pack" || family == "bindings" || family == "collection" {
		y = toolsAt(b, x, y, space)
		nav(b, x, y, space+2, 25, false)
		y = y + 32
	} else {
		nav(b, x, y, space+2, 25, false)
		y = y + 31
	}
	if family == "bars" || family == "effects" || family == "palette" {
		y = entries(b, family, x, y, space) + 4
		y = actions(b, x, y, space, !b.Get("choice").Has() || b.Get("filterHint").Has())
		y = toolsAt(b, x, y+4, space)
	} else {
		if family != "pack" && family != "bindings" && family != "collection" {
			y = toolsAt(b, x, y, space)
		}
		if b.Get("choice").Has() {
			y = actions(b, x, y, space, b.Get("filterHint").Has()) + 5
		}
		if b.Get("vaultSummary").Has() {
			summary := b.Get("subhead")
			summary.Do("SetText", b.Get("vaultSummary"))
			box(summary, x+4, y, space-8, 22)
			summary.Do("Show")
			y = y + 26
		}
		y = entries(b, family, x, y, space)
		if !b.Get("choice").Has() {
			y = actions(b, x, y+4, space, true)
		}
	}
	y = operations(b, x, y, space)
	b.Do("SetHeight", y+8)
}

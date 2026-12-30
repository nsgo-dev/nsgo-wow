package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Return the first free baseline below visible entries. Only the current
// page owns content. Never inspect combat values to measure a label.
func entries(b V, family string, x, y, w float64) float64 {
	n := Number(b.Get("n"))
	limit := Number(b.Get("limit"))
	if n == 0 {
		box(b.Get("empty"), x+8, y, w-16, 48)
		return y + 48
	}
	if limit == 120 {
		box(b.Get("slotGrid"), x, y, w, 230)
		return y + 231
	}
	count := Number(Call("math.min", limit, n-limit*Number(b.Get("page"))))
	if limit == 45 {
		i := 1.0
		for i <= count {
			tile := b.Get("bagTiles").Get(i)
			if tile.Has() {
				tile.Do("ClearAllPoints")
				tile.Do("SetPoint", "TOPLEFT", x+2+40*Number(Call("math.fmod", i-1, 9)), -y-46*Number(Call("math.floor", (i-1)/9)))
			}
			i++
		}
		return y + 46*Number(Call("math.ceil", count/9))
	}
	cols := 1.0
	step := 30.0
	gap := 2.0
	if family == "bars" || family == "mini" {
		step = 24
		gap = 1
	}
	if family == "letters" || family == "pack" && b.Get("stockMode").Has() {
		step = 45
	}
	if family == "journal" {
		step = 40
		gap = 3
	}
	if family == "exchange" {
		step = 34
	}
	if family == "tracks" {
		step = 37
		gap = 5
	}
	if family == "gear" {
		cols = 2
		step = 60
		gap = 5
	}
	if family == "collection" {
		cols = 3
		step = 103
		gap = 6
	}
	if family == "effects" {
		cols = 3
		step = 78
		gap = 4
	}
	if family == "palette" {
		cols = 3
		step = 84
		gap = 5
	}
	if family == "map" {
		step = 33
		gap = 3
	}
	if family == "settings" || family == "team" {
		step = 36
		gap = 3
	}
	if family != "mini" && (b.Get("vaultSummary").Has()) {
		cols = 3
		step = 84
		gap = 5
	}
	if family != "mini" && (b.Get("archivePage").Has() || b.Get("owner") == Wrap("NSGoKeys") && (b.Get("mode") == Wrap("week") || b.Get("mode") == Wrap("best")) || b.Get("owner") == Wrap("NSGoFinder") && b.Get("mode") != Wrap("random")) {
		step = 45
		gap = 2
	}
	width := (w+gap)/cols - gap
	height := step - gap
	i := 1.0
	for i <= count {
		row := b.Get("rows").Get(i)
		line := Number(Call("math.floor", (i-1)/cols))
		col := Number(Call("math.fmod", i-1, cols))
		box(row, x+col*(width+gap), y+line*step, width, height)
		styleEntry(b, row, family, width, height, i)
		i++
	}
	return y + step*Number(Call("math.ceil", count/cols))
}

func styleEntry(b, row V, family string, w, h, i float64) {
	left := row.Get("left")
	right := row.Get("right")
	icon := row.Get("icon")
	shade := row.Get("shade")
	bar := row.Get("bar")
	r := Number(b.Get("toneR"))
	g := Number(b.Get("toneG"))
	blue := Number(b.Get("toneB"))
	has := icon.Has() && icon.Do("IsShown").Has()
	if has {
		icon.Do("SetTexCoord", 0.07, 0.93, 0.07, 0.93)
	}
	shade.Do("SetColorTexture", 0.09, 0.096, 0.119, 1)
	if Number(Call("math.fmod", i, 2)) == 0 {
		shade.Do("SetColorTexture", 0.072, 0.078, 0.095, 1)
	}
	left.Do("SetJustifyH", "LEFT")
	right.Do("SetJustifyH", "RIGHT")
	left.Do("SetTextColor", 0.94, 0.93, 0.9)
	right.Do("SetTextColor", r, g, blue)
	font(left, "GameFontHighlight")
	font(right, "GameFontHighlightSmall")
	bar.Do("SetStatusBarColor", r*0.82, g*0.82, blue*0.82, 0.89)
	box(bar, 0, h-3, w, 3)
	if family == "collection" || family == "effects" || family == "palette" {
		shade.Do("SetColorTexture", r*0.125, g*0.135, blue*0.146, 1)
		size := 30.0
		if family == "collection" {
			size = 47
		}
		top := (h - 40) / 2
		if has {
			box(icon, (w-size)/2, 5, size, size)
			top = size + 6
		}
		left.Do("SetJustifyH", "CENTER")
		right.Do("SetJustifyH", "CENTER")
		box(left, 3, top, w-6, 20)
		box(right, 3, top+20, w-6, 17)
		if family == "effects" {
			font(left, "GameFontHighlightSmall")
		}
		return
	}
	start := 8.0
	size := h - 6
	if size > 34 {
		size = 34
	}
	if has {
		box(icon, 4, (h-size)/2, size, size)
		start = size + 10
	}
	if family != "mini" && row.Get("subtitle").Has() {
		if !row.Get("sender").Has() {
			row.Set("sender", textAt(row.Get("overlay"), 0, 0, 150, "LEFT"))
		}
		sub := row.Get("sender")
		font(sub, "GameFontHighlightSmall")
		sub.Do("SetTextColor", 0.76, 0.78, 0.81)
		sub.Do("SetText", row.Get("subtitle"))
		sub.Do("Show")
		if b.Get("vaultSummary").Has() {
			shade.Do("SetColorTexture", 0.075, 0.124, 0.147, 1)
			if i > 3 {
				shade.Do("SetColorTexture", 0.13, 0.115, 0.16, 1)
			}
			if i > 6 {
				shade.Do("SetColorTexture", 0.084, 0.141, 0.114, 1)
			}
			left.Do("SetJustifyH", "CENTER")
			right.Do("SetJustifyH", "CENTER")
			sub.Do("SetJustifyH", "CENTER")
			font(right, "GameFontNormalLarge")
			font(left, "GameFontHighlightSmall")
			box(left, 3, 5, w-6, 18)
			box(right, 3, 24, w-6, 26)
			box(sub, 3, 52, w-6, 18)
			return
		}
		sub.Do("SetJustifyH", "LEFT")
		box(sub, start, 22, w-start-6, 18)
		reserve := 96.0
		if b.Get("owner") == Wrap("NSGoFinder") {
			reserve = 122
		}
		if b.Get("owner") == Wrap("NSGoLedger") {
			reserve = 148
		}
		if family == "pack" {
			reserve = 110
		}
		box(left, start, 1, w-start-reserve-5, 20)
		box(right, w-reserve, 1, reserve-6, 20)
		return
	}
	if family == "gear" || family == "journal" || family == "pack" && b.Get("stockMode").Has() {
		if family == "journal" {
			shade.Do("SetColorTexture", 0.127, 0.109, 0.089, 1)
			left.Do("SetTextColor", 1, 0.86, 0.58)
			right.Do("SetTextColor", 0.82, 0.78, 0.70)
		} else {
			shade.Do("SetColorTexture", 0.088, 0.114, 0.15, 1)
		}
		right.Do("SetJustifyH", "LEFT")
		box(left, start, (h-37)/2, w-start-6, 20)
		box(right, start, (h-37)/2+20, w-start-6, 17)
		return
	}
	if family == "bars" || family == "mini" {
		box(bar, 0, 0, w, h)
		bar.Do("SetStatusBarColor", r*0.52, g*0.46, blue*0.48, 0.86)
		right.Do("SetTextColor", 1, 0.95, 0.86)
	}
	if family == "exchange" || family == "accounts" {
		font(right, "GameFontHighlight")
		right.Do("SetTextColor", 1, 0.81, 0.43)
	}
	if family == "map" {
		left.Do("SetTextColor", 0.64, 0.95, 0.84)
		right.Do("SetTextColor", 0.96, 0.89, 0.69)
	}
	split := w * 0.59
	if family == "exchange" || family == "settings" || family == "letters" {
		split = w * 0.55
	}
	if family == "bars" {
		split = w * 0.64
	}
	if b.Get("owner") == Wrap("NSGoFinder") && b.Get("mode") == Wrap("random") && row.Get("token").Has() {
		split = w - 91
	}
	box(left, start, 0, split-start-4, h)
	box(right, split, 0, w-split-8, h)
	if b.Get("design") == Wrap("exchange") && b.Get("mode") == Wrap("browse") && row.Get("token").Has() && row.Get("token").Get("count").Has() {
		if !row.Get("quantity").Has() {
			row.Set("quantity", textAt(row.Get("overlay"), 0, 0, 80, "RIGHT"))
			row.Get("quantity").Do("SetTextColor", 0.75, 0.86, 0.93)
		}
		box(left, start, 0, w-230-start, h)
		box(row.Get("quantity"), w-226, 0, 80, h)
		row.Get("quantity").Do("SetText", Format("%d", row.Get("token").Get("count")))
		row.Get("quantity").Do("Show")
		box(right, w-140, 0, 132, h)
	}
	if family == "letters" && row.Get("token").Has() {
		sender := b.Get("mailSenders").Get(row.Get("token"))
		if sender.Has() {
			if !row.Get("sender").Has() {
				row.Set("sender", textAt(row.Get("overlay"), 0, 0, 150, "LEFT"))
				font(row.Get("sender"), "GameFontHighlightSmall")
				row.Get("sender").Do("SetTextColor", 0.76, 0.73, 0.66)
			}
			row.Get("sender").Do("SetTextColor", 0.76, 0.73, 0.66)
			row.Get("sender").Do("SetJustifyH", "LEFT")
			row.Get("sender").Do("SetText", sender)
			box(row.Get("sender"), start, 22, split-start-4, 18)
			row.Get("sender").Do("Show")
			box(left, start, 2, w-start-7, 20)
			box(right, split, 22, w-split-8, 18)
		}
	}
}

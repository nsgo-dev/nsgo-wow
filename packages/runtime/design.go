package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// All views share paging and combat guards. Their presentation is chosen
// by what the player does with the data, independently of the pool slot.
func designFor(id string) string {
	if id == "NSGoMail" {
		return "letters"
	}
	if id == "NSGoMarket" {
		return "exchange"
	}
	if id == "NSGoInventory" {
		return "pack"
	}
	if id == "NSGoSlots" {
		return "bindings"
	}
	if id == "NSGoAuras" || id == "NSGoCooldowns" {
		return "effects"
	}
	if id == "NSGoCast" || id == "NSGoMeter" || id == "NSGoCombat" || id == "NSGoRange" {
		return "bars"
	}
	if id == "NSGoMounts" || id == "NSGoPets" {
		return "collection"
	}
	if id == "NSGoCompare" || id == "NSGoSets" || id == "NSGoStats" || id == "NSGoUpgrade" {
		return "gear"
	}
	if id == "NSGoCoords" || id == "NSGoRare" || id == "NSGoPins" || id == "NSGoWorld" {
		return "map"
	}
	if id == "NSGoQuests" || id == "NSGoStory" || id == "NSGoDialogue" || id == "NSGoEncounter" {
		return "journal"
	}
	if id == "NSGoCurrency" || id == "NSGoReputation" || id == "NSGoVault" {
		return "tracks"
	}
	if id == "NSGoTrade" || id == "NSGoLedger" || id == "NSGoVendor" {
		return "accounts"
	}
	if id == "NSGoMarks" || id == "NSGoBridge" {
		return "palette"
	}
	if id == "NSGoChat" || id == "NSGoPlates" || id == "NSGoTooltip" || id == "NSGoWhisper" {
		return "settings"
	}
	if id == "NSGoKeys" || id == "NSGoLocks" || id == "NSGoFinder" {
		return "team"
	}
	return "work"
}
func box(f V, x, y, w, h float64) {
	f.Do("ClearAllPoints")
	f.Do("SetSize", w, h)
	f.Do("SetPoint", "TOPLEFT", x, -y)
}
func strip(parent V, r, g, b, a float64) V {
	t := parent.Do("CreateTexture", nil, "BORDER")
	t.Do("SetColorTexture", r, g, b, a)
	return t
}
func font(t V, name string) {
	if World.Get(name).Has() {
		t.Do("SetFontObject", World.Get(name))
	}
}
func motif(b V, key string) V {
	t := b.Do("CreateTexture", nil, "ARTWORK")
	t.Do("SetTexCoord", 0.07, 0.93, 0.07, 0.93)
	b.Set(key, t)
	return t
}
func canvas(b V) {
	if b.Get("seal").Has() {
		return
	}
	motif(b, "seal")
	b.Set("findToggle", tool(b, 0, 0, 48, localText("Find", "查找", "查找"), Wrap(func() {
		b.Set("finding", !b.Get("finding").Has())
		if !b.Get("finding").Has() {
			b.Get("edit").Do("ClearFocus")
			b.Get("edit").Do("SetText", "")
		}
		present(b)
		if b.Get("finding").Has() && b.Get("edit").Get("SetFocus").Has() {
			b.Get("edit").Do("SetFocus")
		}
	})))
	b.Set("inset", strip(b, 0.12, 0.12, 0.14, 1))
	b.Set("line", strip(b, 0.82, 0.63, 0.3, 0.34))
	b.Set("glint", strip(b, 0.8, 0.6, 0.35, 0.85))
	b.Set("under", strip(b, 0.97, 0.7, 0.32, 1))
	b.Set("subhead", textAt(b, 0, 0, 220, "LEFT"))
	b.Set("columnA", textAt(b, 0, 0, 160, "LEFT"))
	b.Set("columnB", textAt(b, 0, 0, 140, "RIGHT"))
	b.Set("rail", strip(b, 0.10, 0.09, 0.09, 1))
	b.Get("subhead").Do("SetTextColor", 0.74, 0.76, 0.79)
	b.Get("columnA").Do("SetTextColor", 0.76, 0.71, 0.63)
	b.Get("columnB").Do("SetTextColor", 0.76, 0.71, 0.63)
	font(b.Get("columnA"), "GameFontHighlightSmall")
	font(b.Get("columnB"), "GameFontHighlightSmall")
	font(b.Get("subhead"), "GameFontHighlightSmall")
	i := 1
	for i <= 5 {
		btn := b.Get("modes").Get(i)
		motif(btn, "art")
		btn.Set("marker", strip(btn, 1, 0.8, 0.4, 1))
		i++
	}
}
func colorButton(btn V, active bool, r, g, b float64) {
	fill := btn.Get("fill")
	l := btn.Get("label")
	if active {
		fill.Do("SetColorTexture", r*0.21, g*0.22, b*0.25, 1)
		l.Do("SetTextColor", r, g, b)
	} else {
		fill.Do("SetColorTexture", 0.12, 0.128, 0.15, 1)
		l.Do("SetTextColor", 0.78, 0.8, 0.84)
	}
}
func beginDesign(b, meta V) {
	canvas(b)
	id := Text(meta.Get("id"))
	family := designFor(id)
	b.Set("design", family)
	b.Set("finding", nil)
	db := World.Get(Cat(id, "DB"))
	b.Set("placed", db.Has() && db.Get("panelX").Has() && db.Get("panelY").Has())
	b.Get("seal").Do("SetTexture", Cat("Interface\\Icons\\", meta.Get("icon")))
	r := 1.0
	g := 0.79
	blue := 0.44
	w := 412.0
	if family == "letters" {
		w = 344
	}
	if family == "exchange" {
		w = 570
	}
	if family == "effects" {
		r = 0.62
		g = 0.84
		blue = 1
		w = 360
	}
	if family == "bars" {
		r = 1
		g = 0.58
		blue = 0.38
		w = 358
	}
	if family == "collection" {
		r = 0.88
		g = 0.75
		blue = 1
		w = 486
	}
	if family == "gear" {
		r = 0.66
		g = 0.85
		blue = 1
		w = 436
	}
	if family == "map" {
		r = 0.47
		g = 0.91
		blue = 0.76
		w = 390
	}
	if family == "journal" {
		w = 424
	}
	if family == "tracks" {
		r = 0.68
		g = 0.9
		blue = 0.59
		w = 416
	}
	if family == "pack" || family == "bindings" {
		w = 376
	}
	if family == "settings" {
		w = 432
		r = 0.68
		g = 0.86
		blue = 1
	}
	if family == "team" {
		w = 396
		r = 0.98
		g = 0.63
		blue = 0.42
	}
	if family == "palette" {
		w = 450
		r = 0.65
		g = 0.94
		blue = 0.85
	}
	if family == "work" {
		w = 428
	}
	b.Set("toneR", r)
	b.Set("toneG", g)
	b.Set("toneB", blue)
	b.Set("wide", w)
	b.Do("SetWidth", w)
	b.Get("surface").Do("SetColorTexture", 0.053, 0.055, 0.072, 0.985)
	b.Get("accentEdge").Do("Hide")
	b.Get("close").Do("Show")
	b.Get("seal").Do("Show")
	b.Get("title").Do("Show")
	b.Get("compact").Do("Show")
	b.Get("subhead").Do("Hide")
	b.Get("columnA").Do("Hide")
	b.Get("columnB").Do("Hide")
	b.Get("rail").Do("Hide")
	b.Get("line").Do("Hide")
	b.Get("empty").Do("SetTextColor", 0.80, 0.80, 0.77)
	b.Get("empty").Do("SetJustifyH", "CENTER")
	b.Get("empty").Do("SetWordWrap", true)
	colorButton(b.Get("close"), false, r, g, blue)
	b.Get("close").Get("fill").Do("SetColorTexture", 0.12, 0.12, 0.14, 0)
	b.Get("close").Get("label").Do("SetTextColor", 1, 0.8, 0.68)
	font(b.Get("close").Get("label"), "GameFontNormalLarge")
	colorButton(b.Get("compact"), false, r, g, blue)
	colorButton(b.Get("reload"), false, r, g, blue)
	colorButton(b.Get("prev"), false, r, g, blue)
	colorButton(b.Get("next"), false, r, g, blue)
	total := 0
	i := 1
	for i <= 5 {
		if meta.Get(Cat("mode", i)).Has() {
			total++
		}
		i++
	}
	b.Set("modeCount", total)
}
func header(b V, h float64) {
	w := Number(b.Get("wide"))
	r := Number(b.Get("toneR"))
	g := Number(b.Get("toneG"))
	blue := Number(b.Get("toneB"))
	box(b.Get("inset"), 0, 0, w, h)
	box(b.Get("under"), 0, 0, 3, h)
	b.Get("under").Do("SetColorTexture", r, g, blue, 1)
	box(b.Get("glint"), 11, 7, h-14, h-14)
	b.Get("glint").Do("SetColorTexture", r, g, blue, 0.72)
	box(b.Get("seal"), 12, 8, h-16, h-16)
	box(b.Get("title"), h+7, 0, w-h-85, h)
	b.Get("title").Do("SetTextColor", r, g, blue)
	font(b.Get("title"), "GameFontNormalLarge")
	b.Get("total").Do("Hide")
	box(b.Get("compact"), w-59, (h-22)/2, 23, 22)
	box(b.Get("close"), w-31, (h-22)/2, 23, 22)
}
func nav(b V, x, y, w, h float64, vertical bool) {
	n := Number(b.Get("modeCount"))
	r := Number(b.Get("toneR"))
	g := Number(b.Get("toneG"))
	blue := Number(b.Get("toneB"))
	i := 1.0
	for i <= n {
		btn := b.Get("modes").Get(i)
		btn.Do("Show")
		btn.Get("art").Do("Hide")
		if btn.Get("amount").Has() {
			btn.Get("amount").Do("Hide")
		}
		btn.Get("label").Do("ClearAllPoints")
		btn.Get("label").Do("SetAllPoints")
		active := btn.Get("mode") == b.Get("mode")
		colorButton(btn, active, r, g, blue)
		mark := btn.Get("marker")
		mark.Do("SetShown", active)
		mark.Do("SetColorTexture", r, g, blue, 1)
		if vertical {
			box(btn, x, y+(i-1)*h, w, h-2)
			box(mark, 0, 0, 3, h-2)
		} else {
			step := w / n
			box(btn, x+(i-1)*step, y, step-2, h)
			if !active {
				btn.Get("fill").Do("SetColorTexture", 0.08, 0.083, 0.102, 1)
			}
			box(mark, 0, h-2, step-2, 2)
		}
		i++
	}
}
func searchBox(b V, x, y, w float64) {
	field := w
	if Text(b.Get("edit").Do("GetText")) != "" {
		field = w - 25
	}
	box(b.Get("edit"), x, y, field, 24)
	b.Get("searchHint").Do("SetWidth", field-10)
	b.Get("edit").Do("Show")
	box(b.Get("clearFind"), x+w-23, y, 22, 24)
	b.Get("clearFind").Do("SetShown", Text(b.Get("edit").Do("GetText")) != "")
}
func pager(b V, show bool, x, y float64) {
	b.Get("prev").Do("SetShown", show)
	b.Get("next").Do("SetShown", show)
	b.Get("pager").Do("SetShown", show)
	if show {
		box(b.Get("prev"), x, y, 23, 23)
		box(b.Get("pager"), x+24, y, 70, 23)
		box(b.Get("next"), x+95, y, 23, 23)
	}
}
func actions(b V, x, y, w float64, note bool) float64 {
	if !b.Get("action").Has() {
		return y
	}
	extra := b.Get("extras")
	extra.Do("Show")
	height := 26.0
	if note {
		height = 50
	}
	box(extra, x, y, w, height)
	step := w / 3
	i := 1.0
	for i <= 3 {
		btn := extra.Get(i)
		box(btn, (i-1)*step, 0, step-2, 25)
		enabled := b.Get("owner") != Wrap("NSGoSlots") || i == 3 || !b.Get("draft").Has() || b.Get("planKey") != Wrap("")
		btn.Do("SetEnabled", enabled)
		btn.Do("SetAlpha", buttonAlpha(enabled))
		active := b.Get("choice") == Wrap(i)
		if b.Get("owner") == Wrap("NSGoMeter") {
			active = i == 1 && b.Get("history").Has() || i == 2 && !b.Get("history").Has() && !b.Get("source").Has() && !b.Get("session").Has() || i == 3 && b.Get("rate").Has() && !b.Get("detailSpell").Has()
		}
		colorButton(btn, active, Number(b.Get("toneR")), Number(b.Get("toneG")), Number(b.Get("toneB")))
		i++
	}
	b.Get("note").Do("SetShown", note)
	if note {
		box(b.Get("note"), 3, 28, w-4, 20)
		if b.Get("slotPrompt").Has() {
			if !extra.Get("slots").Has() {
				extra.Set("slots", tool(extra, 0, 0, 134, "", Wrap(func() {
					if b.Get("owner") == Wrap("NSGoInventory") && b.Get("slotPrompt").Has() && !Call("InCombatLockdown").Has() {
						b.Set("page", 0)
						b.Get("action").Invoke(b, 4)
						refreshBoard(b)
					}
				})))
			}
			toggle := extra.Get("slots")
			box(b.Get("note"), 3, 28, w-144, 20)
			box(toggle, w-136, 28, 134, 21)
			toggle.Get("label").Do("SetText", b.Get("slotPrompt"))
			colorButton(toggle, true, 1, 0.8, 0.45)
			toggle.Do("Show")
		}
		font(b.Get("note"), "GameFontHighlightSmall")
		b.Get("note").Do("SetTextColor", 0.73, 0.76, 0.8)
	}
	return y + height
}
func hideControls(b V) {
	b.Get("findToggle").Do("Hide")
	if b.Get("extras").Has() && b.Get("extras").Get("slots").Has() {
		b.Get("extras").Get("slots").Do("Hide")
	}
	b.Get("reload").Do("Hide")

	b.Get("subhead").Do("Hide")
	b.Get("columnA").Do("Hide")
	b.Get("columnB").Do("Hide")
	b.Get("rail").Do("Hide")
	b.Get("line").Do("Hide")
	pager(b, false, 0, 0)
	if b.Get("extras").Has() {
		b.Get("extras").Do("Hide")
	}
	i := 1
	for i <= 5 {
		b.Get("modes").Get(i).Do("Hide")
		i++
	}
}

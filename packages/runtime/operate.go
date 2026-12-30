package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Keep operations separate from the three filter buttons. The current
// owner supplies labels each render; authorisation always comes from a click.
func operate(self V) {
	p := self.Do("GetParent")
	b := p.Do("GetParent")
	k := self.Get("opIndex")
	if !b.Get("owner").Has() || !b.Get("operate").Has() || !b.Get("ops").Has() || !b.Get("ops").Get(k).Has() || !p.Do("IsShown").Has() || Call("InCombatLockdown").Has() {
		return
	}
	owner := b.Get("owner")
	b.Get("operate").Invoke(b, k)
	if b.Get("owner") == owner && b.Do("IsShown").Has() {
		refreshBoard(b)
	}
}
func operationPanel(b V) V {
	if b.Get("opPanel").Has() {
		return b.Get("opPanel")
	}
	p := Call("CreateFrame", "Frame", nil, b)
	b.Set("opPanel", p)
	i := 1
	for i <= 3 {
		btn := tool(p, 0, 0, 98, "", Wrap(operate))
		btn.Set("opIndex", i)
		p.Set(i, btn)
		i++
	}
	note := textAt(p, 0, 0, 302, "LEFT")
	font(note, "GameFontHighlightSmall")
	note.Do("SetWordWrap", true)
	note.Do("SetTextColor", 0.85, 0.85, 0.83)
	p.Set("note", note)
	return p
}
func operations(b V, x, y, w float64) float64 {
	ops := b.Get("ops")
	if !b.Get("operate").Has() || !ops.Has() {
		return y
	}
	p := operationPanel(b)
	p.Do("Show")
	count := 1.0
	if ops.Get(2).Has() {
		count = 2
	}
	if ops.Get(3).Has() {
		count = 3
	}
	step := (w + 4) / count
	i := 1.0
	for i <= 3 {
		btn := p.Get(i)
		btn.Do("SetShown", ops.Get(i).Has())
		if ops.Get(i).Has() {
			box(btn, (i-1)*step, 2, step-4, 25)
			btn.Get("label").Do("SetText", ops.Get(i))
			active := i == 1
			if b.Get("owner") == Wrap("NSGoMeter") && b.Get("defenseChoice").Has() {
				active = b.Get("defenseChoice") == Wrap(i)
			}
			if b.Get("owner") == Wrap("NSGoPins") {
				active = i == 1 && b.Get("gatherEnabled").Has() && ops.Get(2).Has()
			}
			if b.Get("owner") == Wrap("NSGoDialogue") {
				active = false
			}
			if b.Get("owner") == Wrap("NSGoFinder") {
				active = b.Get("need") == Wrap(i)
				if b.Get("mode") == Wrap("random") {
					active = b.Get("recruit") == Wrap(i) || i == 1 && !b.Get("recruit").Has()
				}
			}
			if b.Get("owner") == Wrap("NSGoMissions") {
				active = b.Get("loot") == Wrap(i) || i == 1 && !b.Get("loot").Has()
			}
			if b.Get("owner") == Wrap("NSGoOrders") {
				active = i == 1 && b.Get("minTip").Has() || i == 2 && b.Get("netOnly").Has() || i == 3 && b.Get("recraft").Has()
				if b.Get("mode") == Wrap("catalog") {
					active = b.Get("materialPage") == Wrap(i) || i == 1 && !b.Get("materialPage").Has()
				}
			}
			colorButton(btn, active, Number(b.Get("toneR")), Number(b.Get("toneG")), Number(b.Get("toneB")))
		}
		i++
	}
	h := 30.0
	note := p.Get("note")
	note.Do("SetShown", ops.Get("note").Has())
	if ops.Get("note").Has() {
		box(note, 3, 29, w-6, 34)
		note.Do("SetText", ops.Get("note"))
		h = 64
	}
	entry := p.Get("entry")
	if b.Get("opInput").Has() {
		if !entry.Has() {
			entry = Call("CreateFrame", "EditBox", nil, p)
			p.Set("entry", entry)
			entry.Do("SetFontObject", "GameFontHighlightSmall")
			entry.Do("SetTextInsets", 6, 6, 0, 0)
			entry.Do("SetAutoFocus", false)
			entry.Do("SetMaxLetters", 4097)
			entry.Do("SetScript", "OnEscapePressed", func(self V) { self.Do("ClearFocus") })
			entry.Do("SetScript", "OnEnterPressed", func(self V) { self.Do("ClearFocus") })
			bg := entry.Do("CreateTexture", nil, "BACKGROUND")
			bg.Do("SetAllPoints")
			bg.Do("SetColorTexture", 0.04, 0.06, 0.09, 1)
		}
		box(entry, 0, h+2, w, 24)
		entry.Do("Show")
		if b.Get("opSelect").Has() {
			entry.Do("SetText", b.Get("opInput"))
			b.Set("opSelect", nil)
			if entry.Get("HighlightText").Has() {
				entry.Do("SetFocus")
				entry.Do("HighlightText")
			}
		}
		h = h + 30
	} else if entry.Has() {
		entry.Do("Hide")
		entry.Do("SetText", "")
	}
	box(p, x, y, w, h)
	return y + h
}
func hideOperations(b V) {
	if b.Get("opPanel").Has() {
		b.Get("opPanel").Do("Hide")
	}
}

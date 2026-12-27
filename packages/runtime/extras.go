package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Optional controls belong to the pooled frame. Only the current owner
// supplies actions, labels and row data.
func footer(b V) {
	if b.Get("extras").Has() {
		return
	}
	extra := Call("CreateFrame", "Frame", nil, b)
	extra.Do("SetSize", 356, 62)
	extra.Do("SetPoint", "TOPLEFT", 10, -340)
	b.Set("extras", extra)
	b.Set("note", textAt(extra, 0, 31, 356, "LEFT"))
	i := 1
	for i <= 3 {
		button := tool(extra, Number(i-1)*120, 0, 116, "", Wrap(func(self V) {
			if b.Get("action").Has() && !Call("InCombatLockdown").Has() {
				b.Set("page", 0)
				b.Get("action").Invoke(b, self.Get("index"))
				refreshBoard(b)
			}
		}))
		button.Set("index", i)
		extra.Set(i, button)
		i++
	}
}
func filterBox(b V) {
	if b.Get("edit").Has() {
		return
	}
	edit := Call("CreateFrame", "EditBox", nil, b.Get("extras"))
	edit.Do("SetSize", 195, 24)
	edit.Do("SetPoint", "TOPLEFT", 5, -31)
	edit.Do("SetFontObject", "GameFontHighlight")
	edit.Do("SetAutoFocus", false)
	edit.Do("SetMaxLetters", 64)
	bg := edit.Do("CreateTexture", nil, "BACKGROUND")
	bg.Do("SetAllPoints")
	bg.Do("SetColorTexture", 0.15, 0.22, 0.31, 1)
	edit.Do("SetScript", "OnEnterPressed", func(self V) { self.Do("ClearFocus") })
	edit.Do("SetScript", "OnEscapePressed", func(self V) { self.Do("SetText", ""); self.Do("ClearFocus") })
	edit.Do("SetScript", "OnTextChanged", func(self V) {
		if b.Get("filter").Has() && b.Get("query") != self.Do("GetText") {
			b.Set("query", self.Do("GetText"))
			b.Set("page", 0)
			refreshBoard(b)
		}
	})
	b.Set("edit", edit)
}
func bindExtras(b, impl V) {
	b.Set("action", impl.Get("ActionButton"))
	b.Set("filter", impl.Get("Filter"))
	b.Set("switch", impl.Get("Switch"))
	if b.Get("action").Has() {
		footer(b)
		b.Do("SetHeight", 404)
		b.Get("extras").Do("Show")
		note := b.Get("note")
		note.Do("ClearAllPoints")
		if b.Get("filter").Has() {
			filterBox(b)
			note.Do("SetPoint", "TOPLEFT", 206, -31)
			note.Do("SetWidth", 150)
		} else {
			note.Do("SetPoint", "TOPLEFT", 0, -31)
			note.Do("SetWidth", 356)
		}
		if b.Get("edit").Has() {
			b.Get("edit").Do("SetShown", b.Get("filter").Has())
		}
	}
}
func clearExtras(b V) {
	b.Set("action", nil)
	b.Set("filter", nil)
	b.Set("switch", nil)
	b.Set("context", nil)
	if b.Get("extras").Has() {
		b.Get("extras").Do("Hide")
		b.Get("note").Do("SetText", "")
		b.Do("SetHeight", Number(layout.Get("height")))
	}
	if b.Get("edit").Has() {
		b.Get("edit").Do("ClearFocus")
		b.Get("edit").Do("SetText", "")
	}
}
func itemIcon(b, texture V) {
	pos := Number(b.Get("n")) - 9*Number(b.Get("page"))
	if pos < 1 || pos > 9 || !texture.Has() {
		return
	}
	row := b.Get("rows").Get(pos)
	if !row.Get("icon").Has() {
		icon := row.Do("CreateTexture", nil, "ARTWORK")
		icon.Do("SetSize", 20, 20)
		icon.Do("SetPoint", "LEFT", 1, 0)
		row.Set("icon", icon)
	}
	row.Get("icon").Do("SetTexture", texture)
	row.Get("icon").Do("Show")
	row.Get("left").Do("ClearAllPoints")
	row.Get("left").Do("SetPoint", "TOPLEFT", 24, 0)
	row.Get("left").Do("SetWidth", 193)
}

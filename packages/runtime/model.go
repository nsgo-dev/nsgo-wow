package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func hideModel(b V) {
	p := b.Get("gallery")
	if !p.Has() {
		return
	}
	p.Do("Hide")
	p.Set("use", nil)
	p.Set("key", nil)
	p.Get("caption").Do("SetText", "")
	p.Get("source").Do("SetText", "")
	if p.Get("model").Get("ClearModel").Has() {
		p.Get("model").Do("ClearModel")
	}
}
func createModel(b V) V {
	p := Call("CreateFrame", "Frame", nil, b)
	p.Do("SetSize", 286, 378)
	p.Do("SetFrameStrata", "DIALOG")
	if p.Get("EnableMouse").Has() {
		p.Do("EnableMouse", true)
	}
	p.Do("SetClampedToScreen", true)
	bg := p.Do("CreateTexture", nil, "BACKGROUND")
	bg.Do("SetAllPoints")
	bg.Do("SetColorTexture", 0.042, 0.045, 0.06, 0.98)
	title := textAt(p, 10, 8, 232, "LEFT")
	title.Do("SetTextColor", 1, 0.84, 0.53)
	p.Set("caption", title)
	source := textAt(p, 11, 224, 264, "LEFT")
	font(source, "GameFontHighlightSmall")
	source.Do("SetWordWrap", true)
	source.Do("SetHeight", 105)
	p.Set("source", source)
	model := Call("CreateFrame", "PlayerModel", nil, p)
	box(model, 7, 38, 272, 184)
	p.Set("model", model)
	tool(p, 251, 6, 27, "×", Wrap(func() { hideModel(b) }))
	tool(p, 10, 340, 42, "<", Wrap(func() {
		p.Set("angle", Number(p.Get("angle"))-0.52)
		if model.Get("SetFacing").Has() {
			model.Do("SetFacing", p.Get("angle"))
		}
	}))
	tool(p, 56, 340, 42, ">", Wrap(func() {
		p.Set("angle", Number(p.Get("angle"))+0.52)
		if model.Get("SetFacing").Has() {
			model.Do("SetFacing", p.Get("angle"))
		}
	}))
	btn := tool(p, 104, 340, 172, "", Wrap(func() {
		if !Call("InCombatLockdown").Has() && p.Do("IsShown").Has() && p.Get("use").Has() && p.Get("module") == b.Get("owner") {
			p.Get("use").Invoke(p.Get("key"))
		}
	}))
	p.Set("action", btn)
	b.Set("gallery", p)
	return p
}
func showModel(b, key, display, title, source, label, use V) {
	if Call("InCombatLockdown").Has() {
		return
	}
	p := b.Get("gallery")
	if !p.Has() {
		p = createModel(b)
	}
	hideModel(b)
	p.Set("key", key)
	p.Set("module", b.Get("owner"))
	p.Set("use", use)
	p.Get("caption").Do("SetText", title)
	p.Get("source").Do("SetText", source)
	p.Get("action").Do("SetShown", use.Has())
	if use.Has() {
		p.Get("action").Get("label").Do("SetText", label)
	}
	p.Do("ClearAllPoints")
	if b.Get("GetRight").Has() && b.Do("GetRight").Has() && Number(b.Do("GetRight"))+292 > Number(World.Get("UIParent").Do("GetWidth")) {
		p.Do("SetPoint", "TOPRIGHT", b, "TOPLEFT", -6, 0)
	} else {
		p.Do("SetPoint", "TOPLEFT", b, "TOPRIGHT", 6, 0)
	}
	p.Do("Show")
	model := p.Get("model")
	p.Set("angle", 0.45)
	if display.Has() && model.Get("SetDisplayInfo").Has() {
		model.Do("SetDisplayInfo", display)
		if model.Get("SetFacing").Has() {
			model.Do("SetFacing", 0.45)
		}
	}
}

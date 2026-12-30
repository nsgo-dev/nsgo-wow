package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Map tiles come from the running client. Only visible rows acquire map
// buttons. No global world map pins, hooks or external textures are needed.
func mapSide(b V) V {
	f := Call("CreateFrame", "Frame", nil, b)
	bg := f.Do("CreateTexture", nil, "BACKGROUND")
	bg.Do("SetAllPoints")
	bg.Do("SetColorTexture", 0.027, 0.047, 0.085, 0.98)
	f.Set("title", textAt(f, 10, 7, 175, "LEFT"))
	f.Set("help", textAt(f, 182, 7, 170, "RIGHT"))
	f.Get("help").Do("SetText", localText("Click a pin to navigate", "点击标记导航", "點擊標記導航"))
	f.Get("help").Do("SetTextColor", 0.5, 0.94, 0.86)
	f.Set("tiles", Table())
	f.Set("pins", Table())
	f.Do("Hide")
	b.Set("atlasView", f)
	return f
}
func clearMap(b V) {
	f := b.Get("atlasView")
	if !f.Has() {
		return
	}
	f.Do("Hide")
	f.Set("active", nil)
	i := 1
	for f.Get("pins").Get(i).Has() {
		p := f.Get("pins").Get(i)
		p.Do("Hide")
		if p.Get("leader").Has() {
			p.Get("leader").Do("Hide")
		}
		p.Set("ownerID", nil)
		p.Set("name", nil)
		i++
	}
}
func setArea(b, f, id V) bool {
	// Fit the map onto the roomier side of the window.
	left := Number(b.Do("GetLeft")) - 16
	right := Number(World.Get("UIParent").Do("GetWidth")) - Number(b.Do("GetRight")) - 16
	width := Number(Call("math.min", 396, Call("math.max", left, right))) - 16
	if width < 218 {
		return false
	}
	f.Do("ClearAllPoints")
	if left >= right {
		f.Do("SetPoint", "TOPRIGHT", b, "TOPLEFT", -6, 0)
	} else {
		f.Do("SetPoint", "TOPLEFT", b, "TOPRIGHT", 6, 0)
	}
	if f.Get("map") == id && f.Get("width") == Wrap(width) {
		return true
	}
	layers := Call("C_Map.GetMapArtLayers", id)
	if !layers.Has() || !layers.Get(1).Has() {
		return false
	}
	layer := layers.Get(1)
	files := Call("C_Map.GetMapArtLayerTextures", id, 1)
	if !files.Has() || !files.Get(1).Has() {
		return false
	}
	w := Number(layer.Get("layerWidth"))
	h := Number(layer.Get("layerHeight"))
	tw := Number(layer.Get("tileWidth"))
	th := Number(layer.Get("tileHeight"))
	if w <= 0 || h <= 0 || tw <= 0 || th <= 0 || h > w*1.35 {
		return false
	}
	cols := Number(Call("math.ceil", w/tw))
	scale := width / w
	f.Do("SetSize", width+16, h*scale+42)
	f.Get("title").Do("SetText", mapName(id))
	f.Get("title").Do("SetWidth", width*0.49)
	f.Get("help").Do("ClearAllPoints")
	f.Get("help").Do("SetPoint", "TOPRIGHT", -9, -7)
	f.Get("help").Do("SetWidth", width*0.49)
	items := f.Get("tiles")
	i := 1
	tileCount := cols * Number(Call("math.ceil", h/th))
	for files.Get(i).Has() && Number(i) <= tileCount {
		t := items.Get(i)
		if !t.Has() {
			t = f.Do("CreateTexture", nil, "ARTWORK")
			items.Set(i, t)
		}
		x := Number(Call("math.fmod", i-1, cols)) * tw
		y := Number(Call("math.floor", Number(i-1)/cols)) * th
		dx := Number(Call("math.min", tw, w-x))
		dy := Number(Call("math.min", th, h-y))
		if dx > 0 && dy > 0 {
			t.Do("ClearAllPoints")
			t.Do("SetPoint", "TOPLEFT", 8+x*scale, -33-y*scale)
			t.Do("SetSize", dx*scale+0.35, dy*scale+0.35)
			t.Do("SetTexture", files.Get(i))
			t.Do("SetTexCoord", 0, dx/tw, 0, dy/th)
			t.Do("Show")
		} else {
			t.Do("Hide")
		}
		i++
	}
	for items.Get(i).Has() {
		items.Get(i).Do("Hide")
		i++
	}
	f.Set("width", width)
	f.Set("height", h*scale)
	f.Set("map", id)
	return true
}
func pinButton(f V) V {
	p := Call("CreateFrame", "Button", nil, f)
	p.Do("SetSize", 20, 20)
	fill := p.Do("CreateTexture", nil, "BACKGROUND")
	fill.Do("SetAllPoints")
	fill.Do("SetColorTexture", 0.02, 0.06, 0.10, 0.94)
	hl := p.Do("CreateTexture", nil, "HIGHLIGHT")
	hl.Do("SetAllPoints")
	hl.Do("SetColorTexture", 0.13, 0.67, 0.59, 0.66)
	label := p.Do("CreateFontString", nil, "OVERLAY", "GameFontHighlight")
	label.Do("SetAllPoints")
	label.Do("SetTextColor", 1, 0.86, 0.33)
	p.Set("label", label)
	p.Do("SetScript", "OnClick", func(self V) {
		if self.Get("ownerID").Has() && !Call("InCombatLockdown").Has() {
			if !waypoint(self.Get("ownerID"), self.Get("x"), self.Get("y")) {
				Call("print", localText("Waypoint unavailable", "这里无法导航", "這裡無法導航"))
			}
		}
	})
	p.Do("SetScript", "OnEnter", func(self V) {
		tip := World.Get("GameTooltip")
		if usableTip(tip) && self.Get("name").Has() {
			tip.Do("SetOwner", self, "ANCHOR_TOP")
			tip.Do("SetText", self.Get("name"))
			tip.Do("AddLine", Format("%.2f, %.2f", 100*Number(self.Get("x")), 100*Number(self.Get("y"))))
			tip.Do("Show")
		}
	})
	p.Do("SetScript", "OnLeave", func(self V) {
		tip := World.Get("GameTooltip")
		if usableTip(tip) && tip.Do("IsOwned", self).Has() {
			tip.Do("Hide")
		}
	})
	return p
}

// Keep a real point distinct from the clickable label. Search outward
// from the point, including edge and corner clusters of all nine rows.
func overlaps(pins V, x, y float64) bool {
	i := 1
	for pins.Get(i).Has() && pins.Get(i).Get("ownerID").Has() {
		p := pins.Get(i)
		if Number(Call("math.abs", Number(p.Get("px"))-x)) < 21 && Number(Call("math.abs", Number(p.Get("py"))-y)) < 21 {
			return true
		}
		i++
	}
	return false
}
func place(f, p V, x, y float64) {
	w := Number(f.Get("width"))
	h := Number(f.Get("height"))
	sx := x * w
	sy := y * h
	px := Number(Call("math.max", 10, Call("math.min", w-10, sx)))
	py := Number(Call("math.max", 10, Call("math.min", h-10, sy)))
	if overlaps(f.Get("pins"), px, py) {
		best := 100000.0
		dx := -3
		for dx <= 3 {
			dy := -3
			for dy <= 3 {
				nx := sx + 22*Number(dx)
				ny := sy + 22*Number(dy)
				d := Number(dx*dx + dy*dy)
				if d < best && nx >= 10 && nx <= w-10 && ny >= 10 && ny <= h-10 && !overlaps(f.Get("pins"), nx, ny) {
					best = d
					px = nx
					py = ny
				}
				dy++
			}
			dx++
		}
	}
	p.Set("px", px)
	p.Set("py", py)
	p.Do("ClearAllPoints")
	p.Do("SetPoint", "CENTER", f, "TOPLEFT", 8+px, -33-py)
	if (px != sx || py != sy) && f.Get("CreateLine").Has() {
		line := p.Get("leader")
		if !line.Has() {
			line = f.Do("CreateLine", nil, "OVERLAY")
			line.Do("SetColorTexture", 1, 0.85, 0.3, 0.95)
			line.Do("SetThickness", 1.5)
			p.Set("leader", line)
		}
		line.Do("SetStartPoint", "TOPLEFT", f, 8+sx, -33-sy)
		line.Do("SetEndPoint", "TOPLEFT", f, 8+px, -33-py)
		line.Do("Show")
	}
}
func labelPoint(b V, pos float64, index V) {
	row := b.Get("rows").Get(pos)
	row.Get("left").Do("SetText", Cat("|cffffd657", index, "|r  ", row.Get("left").Do("GetText")))
}
func addMapPin(b, id, x, y, title V) {
	api := World.Get("C_Map")
	pos := Number(b.Get("n")) - Number(b.Get("page"))*9
	if b.Get("collapsed").Has() || b.Get("skipIcon").Has() || pos < 1 || pos > 9 || !api.Has() || !api.Get("GetMapArtLayers").Has() || !api.Get("GetMapArtLayerTextures").Has() || !b.Get("GetLeft").Has() || !b.Do("GetLeft").Has() {
		return
	}
	if !safe(id) || !safe(x) || !safe(y) || !safe(title) || !id.Has() || !x.Has() || !y.Has() || Number(id) <= 0 || Number(x) < 0 || Number(x) > 1 || Number(y) < 0 || Number(y) > 1 {
		return
	}
	f := b.Get("atlasView")
	if !f.Has() {
		f = mapSide(b)
	}
	if !f.Get("active").Has() {
		if !setArea(b, f, id) {
			return
		}
		f.Set("active", true)
		f.Do("Show")
	}
	if f.Get("map") != id {
		return
	}
	i := 1
	pins := f.Get("pins")
	for pins.Get(i).Has() && pins.Get(i).Get("ownerID").Has() {
		old := pins.Get(i)
		if old.Get("x") == x && old.Get("y") == y {
			old.Set("name", Cat(old.Get("name"), " / ", title))
			labelPoint(b, pos, old.Get("marker"))
			return
		}
		i++
	}
	p := pins.Get(i)
	if !p.Has() {
		p = pinButton(f)
		pins.Set(i, p)
	}
	p.Set("x", x)
	p.Set("y", y)
	p.Set("name", title)
	place(f, p, Number(x), Number(y))
	p.Set("marker", b.Get("n"))
	p.Set("ownerID", id)
	p.Get("label").Do("SetText", Number(b.Get("n")))
	labelPoint(b, pos, b.Get("n"))
	p.Do("Show")
}

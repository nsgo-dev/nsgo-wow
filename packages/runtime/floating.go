package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Character-owned widgets have a persistent drag handle independent of
// the pooled tool windows. A widget can stay visible when its board closes.
func floating(id string, w, x, y float64) V {
	db := settings(id)
	f := panel(w, 32)
	f.Do("SetScript", "OnDragStop", func(self V) {
		self.Do("StopMovingOrSizing")
		db.Set("widgetLeft", self.Do("GetLeft"))
		db.Set("widgetBottom", self.Do("GetBottom"))
	})
	if db.Get("widgetLeft").Has() && db.Get("widgetBottom").Has() {
		f.Do("SetPoint", "BOTTOMLEFT", World.Get("UIParent"), "BOTTOMLEFT", db.Get("widgetLeft"), db.Get("widgetBottom"))
	} else {
		f.Do("SetPoint", "TOP", x, y)
	}
	i := 0
	for i < 3 {
		line := f.Do("CreateTexture", nil, "ARTWORK")
		line.Do("SetSize", 8, 2)
		line.Do("SetPoint", "TOPLEFT", 5, -11-Number(i)*5)
		line.Do("SetColorTexture", 0.38, 0.85, 0.85, 1)
		i++
	}
	f.Set("button", func(index int, left, width float64, title string, action V) {
		f.Set(index, tool(f, left, 4, width, title, action))
	})
	registry.Get(id).Set("widget", f)
	return f
}

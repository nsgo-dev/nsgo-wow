package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var edges V

func activePrefs() V {
	char := World.Get("NSGoHubDB")
	if char.Has() && char.Get("personal").Has() {
		return char
	}
	return World.Get("NSGoRuntimeDB")
}

// Own all decorative regions. No Blizzard textures or protected button
// attributes are replaced, so disabling the skin leaves the original UI.
func trim(frame V, enabled bool, theme string) {
	if !frame.Has() || !frame.Get("CreateTexture").Has() || frame.Get("IsForbidden").Has() && frame.Do("IsForbidden").Has() {
		return
	}
	edge := edges.Get(frame)
	if !edge.Has() && enabled {
		edge = frame.Do("CreateTexture", nil, "OVERLAY")
		edge.Do("SetPoint", "BOTTOMLEFT", frame, "BOTTOMLEFT", 2, 1)
		edge.Do("SetPoint", "BOTTOMRIGHT", frame, "BOTTOMRIGHT", -2, 1)
		edge.Do("SetHeight", 2)
		edges.Set(frame, edge)
	}
	if edge.Has() {
		if theme == "gold" {
			edge.Do("SetColorTexture", 1, 0.72, 0.29, 0.95)
		} else if theme == "violet" {
			edge.Do("SetColorTexture", 0.72, 0.57, 1, 0.95)
		} else {
			edge.Do("SetColorTexture", 0.35, 0.94, 0.84, 0.95)
		}
		edge.Do("SetShown", enabled)
	}
}
func restyle() {
	if Call("InCombatLockdown").Has() {
		return
	}
	db := activePrefs()
	enabled := db.Has() && db.Get("skin").Has()
	if !edges.Has() && !enabled {
		return
	}
	if !edges.Has() {
		edges = Table()
	}
	theme := "teal"
	if db.Has() && db.Get("theme").Has() {
		theme = Text(db.Get("theme"))
	}
	trim(World.Get("PlayerFrame"), enabled, theme)
	trim(World.Get("TargetFrame"), enabled, theme)
	trim(World.Get("FocusFrame"), enabled, theme)
	trim(World.Get("GameTooltip"), enabled, theme)
	trim(World.Get("ItemRefTooltip"), enabled, theme)
	trim(World.Get("ShoppingTooltip1"), enabled, theme)
	trim(World.Get("ShoppingTooltip2"), enabled, theme)
	i := 1
	for i <= 12 {
		trim(World.Get(Cat("ChatFrame", i)), enabled, theme)
		trim(World.Get(Cat("ActionButton", i)), enabled, theme)
		trim(World.Get(Cat("MultiBarBottomLeftButton", i)), enabled, theme)
		trim(World.Get(Cat("MultiBarBottomRightButton", i)), enabled, theme)
		trim(World.Get(Cat("MultiBarLeftButton", i)), enabled, theme)
		trim(World.Get(Cat("MultiBarRightButton", i)), enabled, theme)
		i++
	}
	if World.Get("NSGoWoW").Get("plateTheme").Has() {
		World.Get("NSGoWoW").Get("plateTheme").Invoke(theme, enabled)
	}
}

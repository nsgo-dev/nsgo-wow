package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// RAID_PLAYER_DISPELLABLE narrows harmful auras to the game's dispel filter. Pass icon data
// straight to the texture, without inspecting secret spell IDs.
func aura(f, u V) {
	f.Set("auraDirty", nil)
	icon := f.Get("aura")
	api := World.Get("C_UnitAuras")
	if db.Get("auras").Has() && api.Has() && api.Get("GetAuraDataByIndex").Has() {
		filter := "HARMFUL"
		if db.Get("auras") == Wrap("dispel") {
			filter = "HARMFUL|RAID_PLAYER_DISPELLABLE"
		}
		first := Call("C_UnitAuras.GetAuraDataByIndex", u, 1, filter)
		if first.Has() {
			if !icon.Has() {
				icon = f.Get("hp").Do("CreateTexture", nil, "OVERLAY")
				icon.Do("SetSize", 16, 16)
				icon.Do("SetPoint", "BOTTOM", 0, 4)
				f.Set("aura", icon)
			}
			icon.Do("SetTexture", first.Get("icon"))
			icon.Do("Show")
			return
		}
	}
	if icon.Has() {
		icon.Do("Hide")
	}
}

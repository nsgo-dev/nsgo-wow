package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

const colorKey = "chatClassColorOverride"

func colorValue() V {
	api := World.Get("C_CVar")
	if api.Has() && api.Get("GetCVar").Has() && api.Get("SetCVar").Has() {
		return api.Get("GetCVar").Invoke(colorKey)
	}
	return Wrap(nil)
}

// Save the player's exact override, including the per-channel default.
// If another UI changed it meanwhile, leave the newer setting alone.
func colorLabel() {
	db := suite.Get("db").Invoke(Name)
	now := colorValue()
	btn := bar.Get(8)
	title := L("colorEnable")
	if !now.Has() {
		title = L("colorMissing")
	} else if db.Get("colorApplied") == now && db.Get("colorPrevious").Has() {
		title = L("colorRestore")
	} else if now == Wrap("0") {
		title = L("colorDisable")
	}
	btn.Get("label").Do("SetText", title)
	if now == Wrap("0") {
		btn.Get("fill").Do("SetColorTexture", 0.08, 0.32, 0.26, 1)
	} else {
		btn.Get("fill").Do("SetColorTexture", 0.14, 0.21, 0.32, 1)
	}
}
func changeColor() {
	if Call("InCombatLockdown").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	now := colorValue()
	if !now.Has() {
		return
	}
	target := Wrap("0")
	if now == target {
		target = Wrap("1")
	}
	restore := db.Get("colorApplied") == now && db.Get("colorPrevious").Has()
	if restore {
		target = db.Get("colorPrevious")
	}
	World.Get("C_CVar").Get("SetCVar").Invoke(colorKey, target)
	if colorValue() == target {
		if restore {
			db.Set("colorPrevious", nil)
			db.Set("colorApplied", nil)
		} else {
			db.Set("colorPrevious", now)
			db.Set("colorApplied", target)
		}
	}
	colorLabel()
}

func insertMarker(i int) {
	if Call("InCombatLockdown").Has() || World.Get("CHAT_FOCUS_OVERRIDE").Has() {
		return
	}
	util := World.Get("ChatFrameUtil")
	if !util.Has() || !util.Get("GetActiveWindow").Has() {
		return
	}
	box := util.Get("GetActiveWindow").Invoke()
	token := Cat("{rt", i, "}")
	if box.Has() {
		if box.Get("Insert").Has() && (!box.Get("IsForbidden").Has() || !box.Do("IsForbidden").Has()) {
			box.Do("Insert", token)
		}
	} else if util.Get("OpenChat").Has() {
		util.Get("OpenChat").Invoke(token)
	}
}
func addMarker(i int) {
	bar.Get("button").Invoke(8+i, 17+Number(i-1)*41, 37, "", func() { insertMarker(i) })
	icon := bar.Get(8+i).Do("CreateTexture", nil, "ARTWORK")
	icon.Do("SetPoint", "CENTER")
	icon.Do("SetSize", 19, 19)
	icon.Do("SetTexture", Cat("Interface\\TargetingFrame\\UI-RaidTargetingIcon_", i))
}
func palette(show bool) {
	bar.Set("markers", show)
	i := 1
	for i <= 6 {
		if show {
			bar.Get(i).Do("Hide")
		} else {
			bar.Get(i).Do("Show")
		}
		i++
	}
	i = 9
	for i <= 16 {
		if show {
			bar.Get(i).Do("Show")
		} else {
			bar.Get(i).Do("Hide")
		}
		i++
	}
	title := L("markers")
	if show {
		title = L("channelsBack")
	}
	bar.Get(7).Get("label").Do("SetText", title)
}
func buildPalette() {
	bar.Get("button").Invoke(7, 347, 56, L("markers"), func() { palette(!bar.Get("markers").Has()) })
	bar.Get("button").Invoke(8, 407, 106, "", changeColor)
	i := 1
	for i <= 8 {
		addMarker(i)
		i++
	}
}

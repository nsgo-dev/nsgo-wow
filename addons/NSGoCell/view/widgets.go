package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func label(parent V, x, y float64, anchor string) V {
	f := parent.Do("CreateFontString", nil, "OVERLAY", "GameFontHighlightSmall")
	f.Do("SetPoint", anchor, parent, anchor, x, y)
	f.Do("SetWordWrap", false)
	f.Do("SetTextColor", 1, 1, 1)
	return f
}
func tool(parent V, title string, x float64, callback V) {
	b := Call("CreateFrame", "Button", nil, parent, "UIPanelButtonTemplate")
	width := 46
	if title == L("preview") {
		width = 66
	}
	b.Do("SetSize", width, 21)
	b.Do("SetPoint", "TOPRIGHT", parent, "TOPRIGHT", -x, -5)
	b.Do("SetText", title)
	b.Do("SetScript", "OnClick", callback)
}
func background(parent V) V {
	t := parent.Do("CreateTexture", nil, "BACKGROUND")
	t.Do("SetAllPoints")
	t.Do("SetColorTexture", 0.09, 0.13, 0.18, 1)
	return t
}
func bar(parent V) V {
	b := Call("CreateFrame", "StatusBar", nil, parent)
	b.Do("SetStatusBarTexture", "Interface\\Buttons\\WHITE8X8")
	b.Do("SetMinMaxValues", 0, 100)
	background(b)
	return b
}
func createCell(parent V, secure bool) V {
	var f V
	if secure {
		f = Call("CreateFrame", "Button", nil, parent, "SecureUnitButtonTemplate")
		f.Do("RegisterForClicks", "AnyUp")
		f.Do("SetAttribute", "*type1", "target")
		f.Do("SetAttribute", "*type2", "togglemenu")
		f.Do("SetScript", "OnEnter", enter)
		f.Do("SetScript", "OnLeave", leave)
	} else {
		f = Call("CreateFrame", "Frame", nil, parent)
	}
	f.Set("edge", background(f))
	hp := bar(f)
	hp.Do("SetPoint", "TOPLEFT", 2, -2)
	f.Set("hp", hp)
	power := bar(f)
	power.Do("SetPoint", "BOTTOMLEFT", 2, 2)
	power.Do("SetPoint", "BOTTOMRIGHT", -2, 2)
	power.Do("SetHeight", 3)
	power.Do("SetStatusBarColor", 0.2, 0.7, 1)
	f.Set("power", power)
	name := label(hp, 5, -4, "TOPLEFT")
	name.Do("SetJustifyH", "LEFT")
	font := name.Do("GetFont")
	if font.Has() {
		name.Do("SetFont", font, 13, "OUTLINE")
	}
	f.Set("who", name)
	f.Set("role", label(hp, 5, 3, "BOTTOMLEFT"))
	f.Set("value", label(hp, -5, 3, "BOTTOMRIGHT"))
	marker := hp.Do("CreateTexture", nil, "OVERLAY")
	marker.Do("SetSize", 13, 13)
	marker.Do("SetPoint", "TOPRIGHT", -4, -4)
	marker.Do("SetTexture", "Interface\\TargetingFrame\\UI-RaidTargetingIcons")
	marker.Do("Hide")
	f.Set("marker", marker)
	return f
}
func enter(f V) {
	tip := World.Get("GameTooltip")
	if f.Get("token").Has() && Call("UnitExists", f.Get("token")).Has() {
		tip.Do("SetOwner", f, "ANCHOR_RIGHT")
		tip.Do("SetUnit", f.Get("token"))
	}
}
func leave(f V) {
	tip := World.Get("GameTooltip")
	if tip.Do("IsOwned", f).Has() {
		tip.Do("Hide")
	}
}
func health(f, u V) {
	f.Get("hp").Do("SetValue", Call("UnitHealth", u))
	if db.Get("percent").Has() && World.Get("UnitHealthPercent").Has() && World.Get("CurveConstants").Has() && World.Get("CurveConstants").Get("ScaleTo100").Has() {
		f.Get("value").Do("SetFormattedText", "%.0f%%", Call("UnitHealthPercent", u, true, World.Get("CurveConstants").Get("ScaleTo100")))
	} else {
		f.Get("value").Do("SetText", "")
	}
}
func power(f, u V) {
	if db.Get("power").Has() {
		f.Get("power").Do("SetValue", Call("UnitPower", u))
	}
}
func refresh(f V, mask float64) {
	u := f.Get("token")
	if mask < 4 && !f.Get("inactive").Has() {
		if mask != 2 {
			health(f, u)
		}
		if mask != 1 {
			power(f, u)
		}
		return
	}
	if !Call("UnitExists", u).Has() {
		f.Set("auraDirty", nil)
		if f.Get("aura").Has() {
			f.Get("aura").Do("Hide")
		}
		f.Get("who").Do("SetText", "")
		f.Get("role").Do("SetText", "")
		f.Get("value").Do("SetText", "")
		f.Get("hp").Do("SetValue", 0)
		f.Get("power").Do("SetValue", 0)
		f.Get("marker").Do("Hide")
		f.Set("inactive", true)
		return
	}
	aura(f, u)
	f.Get("who").Do("SetText", Call("UnitName", u))
	color := World.Get("RAID_CLASS_COLORS").Get(safe(Nth(2, Call("UnitClass", u))))
	if color.Has() {
		f.Get("hp").Do("SetStatusBarColor", Number(color.Get("r"))*0.72, Number(color.Get("g"))*0.72, Number(color.Get("b"))*0.72)
	} else {
		f.Get("hp").Do("SetStatusBarColor", 0.26, 0.52, 0.64)
	}
	threat := safe(Call("UnitThreatSituation", u))
	if safe(Call("UnitIsUnit", u, "target")).Has() {
		f.Get("edge").Do("SetColorTexture", 1, 0.85, 0.3, 1)
	} else if threat.Has() && Number(threat) >= 2 {
		f.Get("edge").Do("SetColorTexture", 1, 0.25, 0.14, 1)
	} else {
		f.Get("edge").Do("SetColorTexture", 0.13, 0.18, 0.24, 1)
	}
	mark := safe(Call("GetRaidTargetIndex", u))
	if mark.Has() && Number(mark) > 0 {
		Call("SetRaidTargetIconTexture", f.Get("marker"), mark)
		f.Get("marker").Do("Show")
	} else {
		f.Get("marker").Do("Hide")
	}
	role := states.Get(safe(Call("GetReadyCheckStatus", u)))
	if !role.Has() {
		role = roles.Get(safe(Call("UnitGroupRolesAssigned", u)))
	}
	if !role.Has() {
		role = Wrap("")
	}
	offline := !safe(Call("UnitIsConnected", u)).Has()
	dead := safe(Call("UnitIsDeadOrGhost", u)).Has()
	f.Set("inactive", offline || dead)
	if offline || dead {
		if offline {
			role = Wrap(L("offline"))
		} else {
			role = Wrap(L("dead"))
		}
		f.Get("hp").Do("SetValue", 0)
		f.Get("power").Do("SetValue", 0)
		f.Get("value").Do("SetText", "")
	} else {
		f.Get("hp").Do("SetMinMaxValues", 0, Call("UnitHealthMax", u))
		health(f, u)
		if db.Get("power").Has() {
			f.Get("power").Do("SetMinMaxValues", 0, Call("UnitPowerMax", u))
			resource := safe(Nth(2, Call("UnitPowerType", u)))
			if Text(resource) == "RAGE" {
				f.Get("power").Do("SetStatusBarColor", 1, 0.26, 0.23)
			} else if Text(resource) == "ENERGY" {
				f.Get("power").Do("SetStatusBarColor", 1, 0.82, 0.2)
			} else {
				f.Get("power").Do("SetStatusBarColor", 0.2, 0.7, 1)
			}
			power(f, u)
		}
	}
	if safe(Call("UnitIsGroupLeader", u)).Has() {
		role = Wrap(Cat("★ ", role))
	}
	f.Get("role").Do("SetText", role)
}

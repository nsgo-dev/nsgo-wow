package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var bar V

func listBars(b, db V) {
	style := L("horizontal")
	if db.Get("barStyle") == Wrap(2) {
		style = L("vertical")
	} else if db.Get("barStyle") == Wrap(3) {
		style = L("blockBar")
	}
	b.Get("footer").Invoke(L("horizontal"), L("vertical"), L("blockBar"), Cat(style, " · ", L("chooseBar")))
	page := 1
	for page <= 10 {
		used := 0
		var icon V
		first := (page-1)*12 + 1
		i := first
		for i < first+12 {
			if Call("C_ActionBar.HasAction", i).Has() {
				used++
				if !icon.Has() {
					icon = texture(i)
				}
			}
			i++
		}
		label := Format(L("countBar"), used)
		if db.Get("restore").Has() && db.Get("pageBar") == Wrap(page) {
			label = L("activeBar")
		}
		b.Get("row").Invoke(Format(L("pageBar"), page, first, first+11), label, page)
		if icon.Has() {
			b.Get("icon").Invoke(icon)
		}
		b.Get("progress").Invoke(used, 12)
		page++
	}
}

// Only the visual regions change on cooldown or inventory events. The
// template handles user clicks. No code uses or rewrites a player's slots.
func paintBar(f V, event string) {
	api := World.Get("C_ActionBar")
	i := 1
	for i <= 12 {
		key := f.Get("keys").Get(i)
		slot := key.Get("slot")
		if slot.Has() {
			if event != "ACTIONBAR_UPDATE_COOLDOWN" {
				key.Get("image").Do("SetTexture", Call("C_ActionBar.GetActionTexture", slot))
			}
			cd := key.Get("cooldown")
			if api.Get("GetActionCooldown").Has() && cd.Get("SetCooldown").Has() {
				info := Call("C_ActionBar.GetActionCooldown", slot)
				if info.Has() {
					cd.Do("SetCooldown", info.Get("startTime"), info.Get("duration"))
				} else {
					cd.Do("SetCooldown", 0, 0)
				}
			}
		}
		i++
	}
}
func quickKey(f V) V {
	k := Call("CreateFrame", "Button", nil, f, "SecureActionButtonTemplate")
	k.Do("SetSize", 34, 34)
	k.Do("RegisterForClicks", "LeftButtonDown", "LeftButtonUp")
	k.Do("SetAttribute", "*type1", "action")
	bg := k.Do("CreateTexture", nil, "BACKGROUND")
	bg.Do("SetAllPoints")
	bg.Do("SetColorTexture", 0.11, 0.18, 0.25, 1)
	icon := k.Do("CreateTexture", nil, "ARTWORK")
	icon.Do("SetAllPoints")
	icon.Do("SetTexCoord", 0.06, 0.94, 0.06, 0.94)
	k.Set("image", icon)
	cd := Call("CreateFrame", "Cooldown", nil, k, "CooldownFrameTemplate")
	cd.Do("SetAllPoints")
	k.Set("cooldown", cd)
	label := k.Do("CreateFontString", nil, "OVERLAY", "GameFontHighlightSmall")
	label.Do("SetPoint", "TOPLEFT", 2, -1)
	k.Set("index", label)
	hover := k.Do("CreateTexture", nil, "HIGHLIGHT")
	hover.Do("SetAllPoints")
	hover.Do("SetColorTexture", 0.3, 0.8, 0.75, 0.3)
	k.Do("SetScript", "OnEnter", func(self V) {
		tip := World.Get("GameTooltip")
		if tip.Has() && tip.Get("SetAction").Has() && Call("C_ActionBar.HasAction", self.Get("slot")).Has() {
			tip.Do("SetOwner", self, "ANCHOR_RIGHT")
			tip.Do("SetAction", self.Get("slot"))
			tip.Do("Show")
		}
	})
	k.Do("SetScript", "OnLeave", func(self V) {
		tip := World.Get("GameTooltip")
		if tip.Has() && tip.Do("IsOwned", self).Has() {
			tip.Do("Hide")
		}
	})
	return k
}
func restoreBar() {
	if Call("InCombatLockdown").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	if !db.Get("restore").Has() || !db.Get("pageBar").Has() || Number(db.Get("pageBar")) < 1 || Number(db.Get("pageBar")) > 10 {
		if bar.Has() {
			bar.Do("Hide")
			bar.Do("UnregisterAllEvents")
		}
		return
	}
	if !bar.Has() {
		bar = suite.Get("floating").Invoke(Name, 460, 0, -170)
		bar.Set("keys", Table())
		bar.Do("SetScript", "OnDragStart", func(self V) {
			if !Call("InCombatLockdown").Has() {
				self.Do("StartMoving")
			}
		})
		bar.Do("SetScript", "OnDragStop", func(self V) {
			if !Call("InCombatLockdown").Has() {
				self.Do("StopMovingOrSizing")
				db.Set("widgetLeft", self.Do("GetLeft"))
				db.Set("widgetBottom", self.Do("GetBottom"))
			}
		})
		bar.Do("SetScript", "OnEvent", paintBar)
	}
	cols := 12
	if db.Get("barStyle") == Wrap(2) {
		cols = 1
	} else if db.Get("barStyle") == Wrap(3) {
		cols = 4
	}
	bar.Do("SetSize", 20+37*cols, 6+37*12/cols)
	offset := (Number(db.Get("pageBar")) - 1) * 12

	keys := bar.Get("keys")
	i := 1
	for i <= 12 {
		k := keys.Get(i)
		if !k.Has() {
			k = quickKey(bar)
			keys.Set(i, k)
		}
		k.Do("ClearAllPoints")
		k.Do("SetPoint", "TOPLEFT", 17+(i-1)%cols*37, -4-37*Number(Call("math.floor", Number(i-1)/Number(cols))))
		k.Set("slot", offset+Number(i))
		k.Do("SetAttribute", "action", offset+Number(i))
		k.Get("index").Do("SetText", offset+Number(i))
		i++
	}
	bar.Do("RegisterEvent", "ACTIONBAR_SLOT_CHANGED")
	bar.Do("RegisterEvent", "ACTIONBAR_UPDATE_COOLDOWN")
	bar.Do("RegisterEvent", "PLAYER_SPECIALIZATION_CHANGED")
	paintBar(bar, "")
	bar.Do("Show")
}
func toggleBar(page V) {
	if Call("InCombatLockdown").Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	if db.Get("restore").Has() && db.Get("pageBar") == page {
		db.Set("restore", nil)
		db.Set("pageBar", nil)
	} else {
		db.Set("pageBar", page)
		db.Set("restore", true)
	}
	restoreBar()
}

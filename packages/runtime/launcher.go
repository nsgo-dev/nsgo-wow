package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// A launcher belongs to its native window. Never replace the host's
// scripts or cause a deferred add-on to load just to draw this shortcut.
func sceneFrame(id V) V {
	if id == Wrap("NSGoMail") {
		return World.Get("MailFrame")
	}
	if id == Wrap("NSGoMarket") {
		return World.Get("AuctionHouseFrame")
	}
	if id == Wrap("NSGoInventory") {
		return World.Get("BankFrame")
	}
	if id == Wrap("NSGoTrade") {
		return World.Get("TradeFrame")
	}
	if id == Wrap("NSGoVendor") {
		return World.Get("MerchantFrame")
	}
	if id == Wrap("NSGoDialogue") {
		return World.Get("GossipFrame")
	}
	return Wrap(nil)
}

// Keep merchant actions beside stock and clear of the player's bags.
func positionScene(id, b V) {
	if id == Wrap("NSGoMail") || id == Wrap("NSGoMarket") {
		return
	}
	b.Do("ClearAllPoints")
	if id == Wrap("NSGoVendor") || id == Wrap("NSGoDialogue") || id == Wrap("NSGoTrade") {
		host := sceneFrame(id)
		if id == Wrap("NSGoDialogue") && World.Get("QuestFrame").Has() && World.Get("QuestFrame").Do("IsShown").Has() {
			host = World.Get("QuestFrame")
		}
		if host.Has() && host.Get("GetRight").Has() && host.Do("GetRight").Has() && host.Do("GetTop").Has() {
			b.Do("SetPoint", "TOPLEFT", World.Get("UIParent"), "BOTTOMLEFT", Number(host.Do("GetRight"))+8, host.Do("GetTop"))
			return
		}
	}
	b.Do("SetPoint", "RIGHT", World.Get("UIParent"), "RIGHT", -36, 0)
}
func launcher(meta V, kind string) {
	if kind != "arrive" || Call("InCombatLockdown").Has() {
		return
	}
	if meta.Get("id") == Wrap("NSGoDialogue") {
		attachShortcut(meta, World.Get("QuestFrame"), "questShortcut")
	}
	attachShortcut(meta, sceneFrame(meta.Get("id")), "shortcut")
}
func attachShortcut(meta, host V, field string) {
	if meta.Get(field).Has() {
		return
	}
	id := meta.Get("id")
	if !host.Has() || !host.Get("GetObjectType").Has() || host.Get("IsForbidden").Has() && host.Do("IsForbidden").Has() {
		return
	}
	caption := Cat("NSGo  ·  ", meta.Get("messages").Get("caption"))
	btn := tool(host, 0, 0, 156, caption, Wrap(func() {
		if Call("InCombatLockdown").Has() || !host.Do("IsShown").Has() {
			return
		}
		if windows.Has() && windows.Get(id).Has() {
			windows.Get(id).Do("Hide")
			return
		}
		arg := meta.Get("scene")
		if id == Wrap("NSGoMarket") {
			arg = Wrap("browse")
		}
		meta.Get("execute").Invoke(arg)
		if windows.Has() && windows.Get(id).Has() {
			b := windows.Get(id)
			b.Set("automatic", true)
			db := World.Get(Cat(id, "DB"))
			if !db.Has() || !db.Get("panelX").Has() {
				positionScene(id, b)
			}
			settleScene(id, b)
		}
	}))
	btn.Do("ClearAllPoints")
	btn.Do("SetPoint", "BOTTOMRIGHT", host, "TOPRIGHT", -10, 3)
	btn.Get("fill").Do("SetColorTexture", 0.09, 0.1, 0.115, 0.97)
	btn.Get("label").Do("SetTextColor", 1, 0.85, 0.5)
	btn.Do("SetScript", "OnHide", func() {
		if windows.Has() && windows.Get(id).Has() && windows.Get(id).Get("automatic").Has() {
			windows.Get(id).Do("Hide")
		}
	})
	meta.Set(field, btn)
}

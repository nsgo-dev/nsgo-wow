package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func render(b V, mode string) {
	if mode == "pull" {
		i := 5
		for i <= 20 {
			b.Get("row").Invoke(L("start"), Cat(i, " s"), i)
			i = i + 5
		}
		b.Get("row").Invoke(L("stop"), "×", 0)
		return
	}
	if !Call("UnitExists", mode).Has() {
		b.Get("row").Invoke(L("missing"), "—")
		return
	}
	current := Call("GetRaidTargetIndex", mode)
	readable := World.Get("NSGoWoW").Get("safe").Invoke(current).Has()
	i := 1
	for i <= 8 {
		label := World.Get(Cat("RAID_TARGET_", i))
		if !label.Has() {
			label = Wrap(i)
		}
		value := Wrap(i)
		if readable && current.Has() && Number(current) == Number(i) {
			value = Wrap(Cat("|cff87ffcb", L("marked"), "|r"))
		} else if b.Get("lastRequest") == value {
			value = Wrap(Cat("|cffffd07c", L("requested"), "|r"))
		}
		b.Get("row").Invoke(Cat("|TInterface\\TargetingFrame\\UI-RaidTargetingIcon_", i, ":18|t  ", label), value, i)
		i++
	}
	clear := "×"
	if !readable {
		clear = L("hidden")
	}
	if b.Get("lastRequest") == Wrap(0) {
		clear = L("requested")
	}
	b.Get("row").Invoke(L("clear"), clear, 0)
}

// The secure template dispatches the player's click. Never call SetRaidTarget
// from addon code. Detach all buttons before a different tool reuses the board.
var buttons = Table()

func detach(b V) {
	if Call("InCombatLockdown").Has() {
		return
	}
	i := 1
	for buttons.Get(i).Has() {
		btn := buttons.Get(i)
		btn.Do("Hide")
		btn.Do("ClearAllPoints")
		btn.Do("SetParent", World.Get("UIParent"))
		btn.Do("SetAttribute", "type1", nil)
		btn.Do("SetAttribute", "unit", nil)
		btn.Do("SetAttribute", "marker", nil)
		btn.Do("SetAttribute", "action", nil)
		btn.Do("SetAttribute", "macrotext1", nil)
		i++
	}
	b.Set("secureRows", nil)
}

// A submitted action and an icon confirmed by the client are separate states.
func acknowledge(self, mouse V) {
	if mouse != Wrap("LeftButton") || Call("InCombatLockdown").Has() {
		return
	}
	row := self.Do("GetParent")
	b := row.Do("GetParent")
	if !b.Has() || b.Get("owner") != Wrap(Name) || b.Get("mode") == Wrap("pull") || !row.Get("token").Has() {
		return
	}
	key := row.Get("token")
	if b.Get("lastRequest") == key {
		return
	}
	b.Set("lastRequest", key)
	if World.Get("C_Timer").Has() && World.Get("C_Timer").Get("After").Has() {
		Call("C_Timer.After", 0.1, func() {
			if b.Get("owner") == Wrap(Name) && b.Get("lastRequest").Has() {
				World.Get("NSGoWoW").Get("update").Invoke(Name)
			}
		})
	}
}
func clearRequest(b V) { b.Set("lastRequest", nil) }
func bind(b V) {
	if Call("InCombatLockdown").Has() {
		return
	}
	detach(b)
	if World.Get("NSGoWoW").Get("auditing").Has() {
		return
	}
	if Call("IsInRaid").Has() && !Call("UnitIsGroupLeader", "player").Has() && !Call("UnitIsGroupAssistant", "player").Has() {
		return
	}
	mode := b.Get("mode")
	i := 1
	for i <= 9 {
		row := b.Get("rows").Get(i)
		key := row.Get("token")
		if key.Has() && row.Do("IsShown").Has() {
			btn := buttons.Get(i)
			if !btn.Has() {
				btn = Call("CreateFrame", "Button", nil, row, "SecureActionButtonTemplate")
				btn.Do("RegisterForClicks", "LeftButtonDown", "LeftButtonUp")
				btn.Do("SetScript", "PreClick", acknowledge)
				hover := btn.Do("CreateTexture", nil, "HIGHLIGHT")
				hover.Do("SetAllPoints")
				hover.Do("SetColorTexture", 0.36, 0.89, 0.79, 0.16)
				buttons.Set(i, btn)
			} else {
				btn.Do("SetParent", row)
			}
			btn.Do("SetAllPoints", row)
			if mode == Wrap("pull") {
				btn.Do("SetAttribute", "type1", "macro")
				btn.Do("SetAttribute", "macrotext1", Cat("/countdown ", key))
			} else {
				btn.Do("SetAttribute", "type1", "raidtarget")
				btn.Do("SetAttribute", "unit", mode)
				btn.Do("SetAttribute", "marker", key)
				action := "set"
				if key == Wrap(0) {
					action = "clear"
				}
				btn.Do("SetAttribute", "action", action)
			}
			btn.Do("Show")
			b.Set("secureRows", true)
		}
		i++
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("BindRows", bind)
	Private.Set("Release", func(b V) { clearRequest(b); detach(b) })
	Private.Set("Switch", clearRequest)
	Private.Set("Event", func(b V, event string) {
		if event == "PLAYER_TARGET_CHANGED" && b.Get("mode") == Wrap("target") || event == "PLAYER_FOCUS_CHANGED" && b.Get("mode") == Wrap("focus") {
			clearRequest(b)
		}
	})
	Private.Set("Pick", func() { Call("print", L("permission")) })
}

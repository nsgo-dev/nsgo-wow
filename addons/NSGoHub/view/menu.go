package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// GameMenuFrame rebuilds its own button pool every time it opens. Our button
// belongs to the vertical layout but stays outside that pool.
func attachMenu() {
	menu := World.Get("GameMenuFrame")
	if !menu.Has() || World.Get("NSGoSuiteMenuButton").Has() || !menu.Get("GetLayoutChildren").Has() || Call("InCombatLockdown").Has() {
		return
	}
	children := menu.Do("GetLayoutChildren")
	index := -731.0
	if children.Get(1).Has() && children.Get(1).Get("layoutIndex").Has() {
		index = Number(Call("math.min", index, Number(children.Get(1).Get("layoutIndex"))-1))
	}
	button := Call("CreateFrame", "Button", "NSGoSuiteMenuButton", menu, "GameMenuFrameButtonTemplate")
	button.Set("layoutIndex", index)
	button.Do("SetText", Cat("|cffffd571", L("suite"), "|r"))
	button.Do("SetScript", "OnClick", func() {
		if Call("InCombatLockdown").Has() {
			Call("print", L("combat"))
			return
		}
		Call("HideUIPanel", menu)
		action("open", "")
	})
	button.Do("Show")
	menu.Do("MarkDirty")
}

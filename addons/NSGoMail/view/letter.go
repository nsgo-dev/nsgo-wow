package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func letterVisible() bool {
	f := World.Get("OpenMailFrame")
	if !f.Has() {
		return false
	}
	if f.Get("IsVisible").Has() {
		return f.Do("IsVisible").Has()
	}
	return f.Do("IsShown").Has()
}

// Temporarily give the native letter its own space. Never save the offset.
func syncLetter(b V) {
	shown := letterVisible()
	if b.Get("letterVisible").Has() == shown || Call("InCombatLockdown").Has() {
		return
	}
	root := World.Get("UIParent")
	if shown {
		host := World.Get("OpenMailFrame")
		if host.Get("GetRight").Has() && b.Get("GetLeft").Has() {
			x := b.Do("GetLeft")
			y := b.Do("GetTop")
			end := host.Do("GetRight")
			start := host.Do("GetLeft")
			if !x.Has() || !y.Has() || !start.Has() || !end.Has() {
				return
			}
			if Number(x) < Number(end)+6 && Number(x)+Number(b.Do("GetWidth")) > Number(start) {
				anchor := Table()
				anchor.Set("x", x)
				anchor.Set("y", y)
				b.Set("letterAnchor", anchor)
				b.Do("ClearAllPoints")
				b.Do("SetPoint", "TOPLEFT", root, "BOTTOMLEFT", Number(end)+8, y)
			}
		}
		b.Set("mailArm", nil)
		b.Set("mailPreview", nil)
	} else {
		anchor := b.Get("letterAnchor")
		if anchor.Has() {
			b.Do("ClearAllPoints")
			b.Do("SetPoint", "TOPLEFT", root, "BOTTOMLEFT", anchor.Get("x"), anchor.Get("y"))
			b.Set("letterAnchor", nil)
		}
		b.Set("mailMessage", nil)
	}
	b.Set("letterVisible", shown)
	suite.Get("update").Invoke(Name)
}
func previewItems(b, i, items V) {
	text := L("selectedItems")
	count := 0.0
	j := 1
	for j <= 12 && count < 6 && count < Number(items) {
		_, _, icon, qty := Results4(Call("GetInboxItem", i, j))
		if suite.Get("safe").Invoke(icon).Has() && icon.Has() && suite.Get("safe").Invoke(qty).Has() && qty.Has() {
			text = Cat(text, "  |T", icon, ":19|t")
			if Number(qty) > 1 {
				text = Cat(text, "×", qty)
			}
			count++
		}
		j++
	}
	if count > 0 {
		if count < Number(items) {
			text = Cat(text, "  +", Number(items)-count)
		}
		b.Set("mailStrip", text)
	}
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func pick(link V, mode string) {
	if !link.Has() {
		return
	}
	item := Call("string.match", link, "|H(.-)|h")
	if item.Has() {
		Call("SetItemRef", item, link, "LeftButton")
	}
}

func clearGrid(b V) {
	if !b.Get("bagTiles").Has() {
		return
	}
	i := 1
	for b.Get("bagTiles").Get(i).Has() {
		t := b.Get("bagTiles").Get(i)
		t.Do("Hide")
		t.Set("link", nil)
		t.Set("slot", nil)
		t.Set("itemID", nil)
		i++
	}
}

// Resolve the live bag slot again before any hardware-initiated movement.
func move(self V, drop bool) {
	b := self.Do("GetParent")
	api := World.Get("C_Container")
	if b.Get("owner") != Wrap(Name) || !self.Do("IsShown").Has() || b.Get("bank").Has() || Call("InCombatLockdown").Has() || !api.Get("PickupContainerItem").Has() || !World.Get("GetCursorInfo").Has() {
		return
	}
	cursor := Call("GetCursorInfo")
	if drop && cursor != Wrap("item") || !drop && cursor.Has() {
		return
	}
	bag := self.Get("bag")
	slot := self.Get("slot")
	if !bag.Has() || !slot.Has() || Number(bag) > 5 {
		return
	}
	current := Call("C_Container.GetContainerItemInfo", bag, slot)
	if current.Has() && (current.Get("isLocked").Has() || current.Get("hyperlink") != self.Get("link") || current.Get("itemID") != self.Get("itemID")) || !current.Has() && (self.Get("itemID").Has() || !drop) {
		Call("print", L("locked"))
		return
	}
	Call("C_Container.PickupContainerItem", bag, slot)
}
func offerItem(self V) bool {
	f := World.Get("AuctionHouseFrame")
	b := self.Do("GetParent")
	if !World.Get("IsAltKeyDown").Has() || !Call("IsAltKeyDown").Has() || !f.Has() || !f.Do("IsShown").Has() {
		return false
	}
	api := World.Get("C_AuctionHouse")
	loc := World.Get("ItemLocation")
	if b.Get("owner") != Wrap(Name) || b.Get("bank").Has() || !self.Do("IsShown").Has() || Call("InCombatLockdown").Has() || !self.Get("itemID").Has() || !f.Get("SetPostItem").Has() || !api.Has() || !api.Get("IsSellItemValid").Has() || !loc.Has() || !loc.Get("CreateFromBagAndSlot").Has() {
		return true
	}
	bag := self.Get("bag")
	slot := self.Get("slot")
	if Number(bag) < 0 || Number(bag) > 5 {
		return true
	}
	item := Call("C_Container.GetContainerItemInfo", bag, slot)
	if !item.Has() || item.Get("isLocked").Has() || item.Get("itemID") != self.Get("itemID") || item.Get("hyperlink") != self.Get("link") {
		Call("print", L("locked"))
		return true
	}
	place := loc.Do("CreateFromBagAndSlot", bag, slot)
	if place.Has() && place.Do("IsValid").Has() && Call("C_AuctionHouse.IsSellItemValid", place).Has() {
		f.Do("SetPostItem", place)
	} else {
		Call("print", L("notForSale"))
	}
	return true
}
func tile(b, item V, level string, bag, slot float64) {
	n := Number(b.Get("n")) + 1
	b.Set("n", n)
	pos := n - 45*Number(b.Get("page"))
	if pos < 1 || pos > 45 {
		return
	}
	tiles := b.Get("bagTiles")
	t := tiles.Get(pos)
	if !t.Has() {
		t = Call("CreateFrame", "Button", nil, b)
		t.Do("SetSize", 36, 40)
		col := Number(Call("math.fmod", pos-1, 9))
		t.Do("SetPoint", "TOPLEFT", 12+40*col, -72-46*Number(Call("math.floor", (pos-1)/9)))
		base := t.Do("CreateTexture", nil, "BACKGROUND")
		base.Do("SetAllPoints")
		t.Set("base", base)
		t.Do("RegisterForDrag", "LeftButton")
		t.Do("SetScript", "OnDragStart", func(self V) { move(self, false) })
		t.Do("SetScript", "OnReceiveDrag", func(self V) { move(self, true) })
		icon := t.Do("CreateTexture", nil, "ARTWORK")
		icon.Do("SetSize", 32, 32)
		icon.Do("SetPoint", "CENTER")
		t.Set("image", icon)
		count := t.Do("CreateFontString", nil, "OVERLAY", "GameFontHighlightSmall")
		count.Do("SetPoint", "BOTTOMRIGHT")
		t.Set("count", count)
		ilvl := t.Do("CreateFontString", nil, "OVERLAY", "GameFontNormalSmall")
		ilvl.Do("SetPoint", "TOPLEFT")
		t.Set("level", ilvl)
		t.Do("SetScript", "OnClick", func(self V) {
			if !Call("InCombatLockdown").Has() {
				if !offerItem(self) {
					pick(self.Get("link"), "")
				}
			}
		})
		t.Do("SetScript", "OnEnter", func(self V) {
			tip := World.Get("GameTooltip")
			if tip.Has() && self.Get("link").Has() {
				tip.Do("SetOwner", self, "ANCHOR_RIGHT")
				tip.Do("SetHyperlink", self.Get("link"))
			}
		})
		t.Do("SetScript", "OnLeave", func() {
			if World.Get("GameTooltip").Has() {
				World.Get("GameTooltip").Do("Hide")
			}
		})
		tiles.Set(pos, t)
	}
	t.Set("bag", bag)
	t.Set("slot", slot)
	t.Set("itemID", item.Get("itemID"))
	base := t.Get("base")
	base.Do("SetColorTexture", 0.12, 0.18, 0.27, 1)
	if item.Get("quality").Has() && World.Get("ITEM_QUALITY_COLORS").Has() {
		c := World.Get("ITEM_QUALITY_COLORS").Get(item.Get("quality"))
		if c.Has() {
			base.Do("SetColorTexture", c.Get("r"), c.Get("g"), c.Get("b"), 1)
		}
	}
	t.Set("link", item.Get("hyperlink"))
	t.Get("image").Do("SetTexture", item.Get("iconFileID"))
	t.Get("count").Do("SetText", "")
	if item.Get("stackCount").Has() && Number(item.Get("stackCount")) > 1 {
		t.Get("count").Do("SetText", item.Get("stackCount"))
	}
	t.Get("level").Do("SetText", level)
	t.Do("Show")
}
func scan(b V, mode string, bag float64, tab V) {
	q := b.Get("query")
	minLevel := Call("string.match", q, "^>=(%d+)$")
	if !minLevel.Has() {
		minLevel = Call("string.match", q, "^≥(%d+)$")
	}
	slot := 1.0
	slots := 0.0
	if tab.Has() {
		slots = Number(tab.Get("size"))
	} else {
		slots = Number(Call("C_Container.GetContainerNumSlots", bag))
	}
	for slot <= slots {
		var item V
		if tab.Has() {
			item = tab.Get(slot)
		} else {
			item = Call("C_Container.GetContainerItemInfo", bag, slot)
		}
		if !item.Has() && b.Get("gridMode").Has() && !b.Get("bank").Has() && mode == "all" && Text(q) == "" {
			b.Set("freeSlots", Number(b.Get("freeSlots"))+1)
			if b.Get("allSlots").Has() {
				tile(b, Table(), "", bag, slot)
			}
		} else if item.Has() && suite.Get("safe").Invoke(item.Get("itemName")).Has() {
			name := item.Get("itemName")
			id := item.Get("itemID")
			if !name.Has() {
				name = id
			}
			gear := id.Has() && World.Get("C_Item").Has() && World.Get("C_Item").Get("IsEquippableItem").Has() && Call("C_Item.IsEquippableItem", id).Has()
			match := mode == "all" || mode == "junk" && item.Get("quality").Has() && Number(item.Get("quality")) == 0 || mode == "reagent" && (bag == 5 || id.Has() && World.Get("C_Item").Has() && World.Get("C_Item").Get("GetItemInfo").Has() && Nth(17, Call("C_Item.GetItemInfo", id)).Has()) || mode == "gear" && gear
			if match && (minLevel.Has() && gear || suite.Get("matches").Invoke(name, b.Get("query")).Has() || id.Has() && Text(id) == Text(b.Get("query"))) {
				// Without a level filter only the visible page needs item levels.
				pos := Number(b.Get("n")) + 1 - Number(b.Get("page"))*Number(b.Get("limit"))
				level := ""
				if (minLevel.Has() || pos >= 1 && pos <= Number(b.Get("limit"))) && gear && item.Get("hyperlink").Has() && World.Get("C_Item").Get("GetDetailedItemLevelInfo").Has() {
					n := Call("C_Item.GetDetailedItemLevelInfo", item.Get("hyperlink"))
					if n.Has() {
						level = Text(n)
					}
				}
				if !minLevel.Has() || level != "" && Number(level) >= Number(minLevel) {
					if b.Get("gridMode").Has() {
						tile(b, item, level, bag, slot)
					} else {
						b.Get("row").Invoke(name, Format("%s   ×%d   %d-%d", level, item.Get("stackCount"), bag, slot), item.Get("hyperlink"))
						b.Get("icon").Invoke(item.Get("iconFileID"))
					}
				}
			}
		}
		slot++
	}
}
func bank(b V, mode string, kind V) bool {
	api := World.Get("C_Bank")
	if !api.Has() || !api.Get("CanViewBank").Has() || !api.Get("FetchPurchasedBankTabIDs").Has() || !kind.Has() || !Call("C_Bank.CanViewBank", kind).Has() {
		return false
	}
	ids := Call("C_Bank.FetchPurchasedBankTabIDs", kind)
	i := 1
	for ids.Has() && ids.Get(i).Has() {
		scan(b, mode, Number(ids.Get(i)), Wrap(nil))
		i++
	}
	return true
}
func render(b V, mode string) {
	clearGrid(b)
	b.Set("canRecord", nil)
	b.Set("freeSlots", 0)
	b.Set("slotPrompt", nil)
	if b.Get("stockMode").Has() {
		stockView(b, mode)
		return
	}
	stockButtons(b)
	style := L("grid")
	if b.Get("gridMode").Has() {
		b.Set("limit", 45)
		if !b.Get("bagTiles").Has() {
			b.Set("bagTiles", Table())
		}
		i := 1
		for i <= 9 {
			b.Get("rows").Get(i).Do("Hide")
			i++
		}
		style = L("list")
	} else {
		b.Set("limit", 9)
	}
	scope := L("bank")
	note := L("syntax")
	if World.Get("C_Container").Get("GetContainerItemInfo").Has() {
		if b.Get("bank").Has() {
			scope = L("bags")
			note = L("visit")
			if b.Get("archive").Has() {
				note = archive(b, mode)
			} else if World.Get("Enum").Has() && World.Get("Enum").Get("BankType").Has() {
				types := World.Get("Enum").Get("BankType")
				char := bank(b, mode, types.Get("Character"))
				account := bank(b, mode, types.Get("Account"))
				if char || account {
					b.Set("canRecord", true)
					note = L("bank")
				}
			}
		} else {
			bag := 0.0
			for bag <= 5 {
				scan(b, mode, bag, Wrap(nil))
				bag++
			}
		}
	}
	action := L("clear")
	if b.Get("bank").Has() && Text(b.Get("query")) == "" {
		action = L("archive")
		if b.Get("archive").Has() {
			action = L("live")
		} else if b.Get("canRecord").Has() {
			action = L("record")
		}
	}
	if !b.Get("bank").Has() && Text(b.Get("query")) == "" && World.Get("C_Container").Get("SortBags").Has() {
		action = L("sort")
		if b.Get("sortUntil").Has() && Number(Call("GetTime")) <= Number(b.Get("sortUntil")) {
			action = L("sortAgain")
		}
	}
	if mode == "all" && b.Get("gridMode").Has() && !b.Get("bank").Has() && Text(b.Get("query")) == "" {
		capacity := Number(b.Get("n"))
		if !b.Get("allSlots").Has() {
			capacity = capacity + Number(b.Get("freeSlots"))
		}
		note = Format(L("free"), b.Get("freeSlots"), capacity)
		if Number(b.Get("freeSlots")) > 0 {
			b.Set("slotPrompt", L("slots"))
			if b.Get("allSlots").Has() {
				b.Set("slotPrompt", L("filled"))
			}
		}
	} else if b.Get("gridMode").Has() && !b.Get("bank").Has() {
		note = L("drag")
	}
	b.Get("footer").Invoke(style, scope, action, note)
}
func release(b V) {
	b.Set("stockMode", nil)
	b.Set("stockMsg", nil)
	b.Set("forgetUntil", nil)
	clearGrid(b)
	b.Set("archive", nil)
	b.Set("canRecord", nil)
	b.Set("bank", nil)
	b.Set("gridMode", nil)
	b.Set("freeSlots", nil)
	b.Set("slotPrompt", nil)
	b.Set("allSlots", nil)
	b.Set("sortUntil", nil)
}
func main() {
	Private.Set("Render", render)
	Private.Set("Operate", stockAction)
	Private.Set("Pick", pick)
	Private.Set("Filter", true)
	Private.Set("Release", release)
	Private.Set("Open", func(b V, arg string) string {
		b.Set("archive", nil)
		b.Set("stockMode", nil)
		b.Set("stockMsg", nil)
		b.Set("allSlots", arg == "grid")
		if arg == "stock" || Call("string.match", arg, "^stock%s").Has() {
			b.Set("stockMode", true)
			b.Set("gridMode", true)
			b.Set("bank", nil)
			return Text(Call("string.gsub", arg, "^stock%s*", ""))
		}
		if arg == "archive" || arg == "bank" {
			b.Set("archive", arg == "archive")
			b.Set("gridMode", true)
			b.Set("bank", true)
			return ""
		}
		if arg == "grid" || arg == "" {
			b.Set("gridMode", true)
			b.Set("bank", nil)
			return ""
		}
		b.Set("gridMode", nil)
		b.Set("bank", nil)
		return arg
	})
	Private.Set("Confirm", func(b V) { b.Set("sortUntil", nil); b.Set("forgetUntil", nil) })
	Private.Set("ActionButton", func(b V, i int) {
		if b.Get("stockMode").Has() {
			manageStock(b, i)
			return
		}
		if i != 3 {
			b.Set("sortUntil", nil)
		}
		if i == 4 {
			b.Set("allSlots", !b.Get("allSlots").Has())
		} else if i == 1 {
			b.Set("gridMode", !b.Get("gridMode").Has())
		} else if i == 2 {
			b.Set("bank", !b.Get("bank").Has())
			b.Set("archive", nil)
		} else if b.Get("bank").Has() && Text(b.Get("query")) == "" {
			if b.Get("canRecord").Has() {
				recordBank(b)
			} else {
				b.Set("archive", !b.Get("archive").Has())
			}
		} else if !b.Get("bank").Has() && Text(b.Get("query")) == "" && World.Get("C_Container").Get("SortBags").Has() {
			now := Number(Call("GetTime"))
			if b.Get("sortUntil").Has() && now <= Number(b.Get("sortUntil")) {
				b.Set("sortUntil", nil)
				if !World.Get("GetCursorInfo").Has() || !Call("GetCursorInfo").Has() {
					Call("C_Container.SortBags")
				}
			} else {
				b.Set("sortUntil", now+5)
			}
		} else {
			b.Set("query", "")
			b.Get("edit").Do("SetText", "")
		}
	})
}

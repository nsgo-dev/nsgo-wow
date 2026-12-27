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
		i++
	}
}
func tile(b, item V, level string) {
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
		icon := t.Do("CreateTexture", nil, "ARTWORK")
		icon.Do("SetAllPoints")
		t.Set("image", icon)
		count := t.Do("CreateFontString", nil, "OVERLAY", "GameFontHighlightSmall")
		count.Do("SetPoint", "BOTTOMRIGHT")
		t.Set("count", count)
		ilvl := t.Do("CreateFontString", nil, "OVERLAY", "GameFontNormalSmall")
		ilvl.Do("SetPoint", "TOPLEFT")
		t.Set("level", ilvl)
		t.Do("SetScript", "OnClick", func(self V) {
			if !Call("InCombatLockdown").Has() {
				pick(self.Get("link"), "")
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
	t.Set("link", item.Get("hyperlink"))
	t.Get("image").Do("SetTexture", item.Get("iconFileID"))
	t.Get("count").Do("SetText", item.Get("stackCount"))
	t.Get("level").Do("SetText", level)
	t.Do("Show")
}
func scan(b V, mode string, bag float64) {
	q := b.Get("query")
	minLevel := Call("string.match", q, "^>=(%d+)$")
	if !minLevel.Has() {
		minLevel = Call("string.match", q, "^≥(%d+)$")
	}
	slot := 1.0
	slots := Number(Call("C_Container.GetContainerNumSlots", bag))
	for slot <= slots {
		item := Call("C_Container.GetContainerItemInfo", bag, slot)
		if item.Has() && suite.Get("safe").Invoke(item.Get("itemName")).Has() {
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
						tile(b, item, level)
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
		scan(b, mode, Number(ids.Get(i)))
		i++
	}
	return true
}
func render(b V, mode string) {
	clearGrid(b)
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
			if World.Get("Enum").Has() && World.Get("Enum").Get("BankType").Has() {
				types := World.Get("Enum").Get("BankType")
				char := bank(b, mode, types.Get("Character"))
				account := bank(b, mode, types.Get("Account"))
				if char || account {
					note = L("bank")
				}
			}
		} else {
			bag := 0.0
			for bag <= 5 {
				scan(b, mode, bag)
				bag++
			}
		}
	}
	b.Get("footer").Invoke(style, scope, L("clear"), Cat(note, "  ·  ", b.Get("n")))
}
func release(b V) { clearGrid(b); b.Set("bank", nil); b.Set("gridMode", nil) }
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
	Private.Set("Filter", true)
	Private.Set("Release", release)
	Private.Set("ActionButton", func(b V, i int) {
		if i == 1 {
			b.Set("gridMode", !b.Get("gridMode").Has())
		} else if i == 2 {
			b.Set("bank", !b.Get("bank").Has())
		} else {
			b.Set("query", "")
			b.Get("edit").Do("SetText", "")
		}
	})
}

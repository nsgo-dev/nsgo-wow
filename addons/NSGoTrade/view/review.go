package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func forget(b V) {
	b.Set("tradeBase", nil)
	b.Set("haveAccept", nil)
	b.Set("myReady", nil)
	b.Set("theirReady", nil)
	b.Set("tradeDiff", nil)
}
func capture() V {
	data := Table()
	data.Set(1, suite.Get("coin").Invoke(Call("GetPlayerTradeMoney")))
	data.Set(8, suite.Get("coin").Invoke(Call("GetTargetTradeMoney")))
	i := 1
	for i <= 6 {
		mine := Call("GetTradePlayerItemLink", i)
		theirs := Call("GetTradeTargetItemLink", i)
		data.Set(i+1, "—")
		data.Set(i+8, "—")
		if mine.Has() {
			data.Set(i+1, Cat(mine, " × ", Text(Nth(3, Call("GetTradePlayerItemInfo", i)))))
		}
		if theirs.Has() {
			data.Set(i+8, Cat(theirs, " × ", Text(Nth(3, Call("GetTradeTargetItemInfo", i)))))
		}
		i++
	}
	data.Set(15, serviceItem(true))
	data.Set(16, serviceItem(false))
	return data
}
func compare(b V) bool {
	b.Get("footer").Invoke(L("hold"), L("changes"), L("release"), L("hint"))
	if !b.Get("tradeBase").Has() {
		return false
	}
	old := b.Get("tradeBase")
	fresh := capture()
	i := 1
	changed := false
	for i <= 16 {
		if old.Get(i) != fresh.Get(i) {
			changed = true
			if b.Get("tradeDiff").Has() {
				who := L("mine")
				if i >= 8 {
					who = L("theirs")
				}
				num := (i - 1) % 7
				title := L("amount")
				if num > 0 {
					title = Format(L("slot"), num)
				}
				if i >= 15 {
					title = L("service")
					if i == 15 {
						who = L("mine")
					}
				}
				b.Get("row").Invoke(Cat(who, " · ", title), L("updated"))
				b.Get("row").Invoke(old.Get(i), L("before"))
				b.Get("row").Invoke(fresh.Get(i), L("now"))
			}
		}
		i++
	}
	if changed {
		b.Get("note").Do("SetText", L("updated"))
	} else {
		b.Get("note").Do("SetText", L("same"))
	}
	return changed && b.Get("tradeDiff").Has()
}
func compareAction(b V, i int) {
	if b.Get("mode") == Wrap("plan") {
		if i == 3 {
			b.Set("offerList", nil)
		}
		b.Set("onlyPlan", i == 2)
		return
	}
	if !openTrade() {
		forget(b)
		return
	}
	if i == 1 {
		b.Set("tradeBase", capture())
		b.Set("tradeDiff", nil)
	} else if i == 2 {
		b.Set("tradeDiff", !b.Get("tradeDiff").Has())
	} else {
		forget(b)
	}
}

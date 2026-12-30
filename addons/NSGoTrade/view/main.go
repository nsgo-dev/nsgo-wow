package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func side(b V, mine, summary bool) float64 {
	gold := 0.0
	name := L("theirs")
	if mine {
		gold = Number(Call("GetPlayerTradeMoney"))
		name = L("mine")
	} else {
		gold = Number(Call("GetTargetTradeMoney"))
	}
	if b.Get("haveAccept").Has() {
		flag := b.Get("theirReady")
		if mine {
			flag = b.Get("myReady")
		}
		name = Cat(name, " · ", accepted(flag))
	}
	b.Get("row").Invoke(name, suite.Get("coin").Invoke(gold))
	stacks := 0
	units := 0.0
	i := 1
	for i <= 6 {
		var link V
		var count V
		if mine {
			link = Call("GetTradePlayerItemLink", i)
			if link.Has() {
				count = Nth(3, Call("GetTradePlayerItemInfo", i))
			}
		} else {
			link = Call("GetTradeTargetItemLink", i)
			if link.Has() {
				count = Nth(3, Call("GetTradeTargetItemInfo", i))
			}
		}
		if link.Has() {
			stacks++
			if count.Has() {
				units = units + Number(count)
			}
			if !summary {
				b.Get("row").Invoke(link, count)
			}
		}
		i++
	}
	if summary {
		b.Get("row").Invoke(L("stacks"), Format("%d / %d", stacks, units))
	}
	if serviceItem(mine) != "—" {
		b.Get("row").Invoke(serviceItem(mine), L("service"))
	}
	return gold
}
func render(b V, mode string) {
	if mode == "plan" {
		renderPlan(b)
		return
	}
	b.Get("footer").Invoke(L("hold"), L("changes"), L("release"), L("hint"))
	if !openTrade() {
		forget(b)
		return
	}
	if compare(b) {
		return
	}
	if mode == "review" {
		mine := side(b, true, true)
		theirs := side(b, false, true)
		sign := "+"
		if theirs < mine {
			sign = "-"
		}
		b.Get("row").Invoke(L("net"), Cat(sign, suite.Get("coin").Invoke(Call("math.abs", theirs-mine))))
		if b.Get("offerList").Has() && b.Get("offerList").Get(1).Has() {
			b.Get("row").Invoke(L("plan"), checkOffer(b.Get("offerList")))
		}
		b.Get("row").Invoke(L("verify"), "")
		return
	}
	if mode != "theirs" {
		side(b, true, false)
	}
	if mode != "mine" {
		side(b, false, false)
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", planPick)
	Private.Set("Release", func(b V) { forget(b); b.Set("offerList", nil); b.Set("onlyPlan", nil) })
	Private.Set("ActionButton", compareAction)
	Private.Set("Switch", func(b V, mode string) { b.Set("tradeDiff", nil) })
	Private.Set("Event", func(b V, event string, mine, theirs V) {
		if event == "TRADE_ACCEPT_UPDATE" {
			b.Set("haveAccept", true)
			b.Set("myReady", mine)
			b.Set("theirReady", theirs)
		}
		if event == "TRADE_MONEY_CHANGED" || event == "TRADE_PLAYER_ITEM_CHANGED" || event == "TRADE_TARGET_ITEM_CHANGED" {
			b.Set("haveAccept", nil)
			b.Set("myReady", nil)
			b.Set("theirReady", nil)
		}
		if event == "TRADE_CLOSED" || event == "TRADE_SHOW" {
			forget(b)
		}
	})
}

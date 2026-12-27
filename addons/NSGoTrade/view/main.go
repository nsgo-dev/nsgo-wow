package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func side(b V, mine bool) {
	gold := 0.0
	if mine {
		gold = Number(Call("GetPlayerTradeMoney"))
		b.Get("row").Invoke(L("mine"), suite.Get("coin").Invoke(gold))
	} else {
		gold = Number(Call("GetTargetTradeMoney"))
		b.Get("row").Invoke(L("theirs"), suite.Get("coin").Invoke(gold))
	}
	i := 1
	for i <= 6 {
		if mine {
			link := Call("GetTradePlayerItemLink", i)
			if link.Has() {
				b.Get("row").Invoke(link, Nth(3, Call("GetTradePlayerItemInfo", i)))
			}
		} else {
			link := Call("GetTradeTargetItemLink", i)
			if link.Has() {
				b.Get("row").Invoke(link, Nth(3, Call("GetTradeTargetItemInfo", i)))
			}
		}
		i++
	}
}
func render(b V, mode string) {
	if !World.Get("TradeFrame").Has() || !World.Get("TradeFrame").Do("IsShown").Has() {
		return
	}
	if mode != "theirs" {
		side(b, true)
	}
	if mode != "mine" {
		side(b, false)
	}
}
func main() {
	Private.Set("Render", render)
}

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
	return gold
}
func render(b V, mode string) {
	if !World.Get("TradeFrame").Has() || !World.Get("TradeFrame").Do("IsShown").Has() {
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
func main() { Private.Set("Render", render) }

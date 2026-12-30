package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if currencies(b) {
		return
	}
	if !World.Get("C_CurrencyInfo").Has() || !World.Get("C_CurrencyInfo").Get("GetCurrencyListSize").Has() {
		return
	}
	query := b.Get("query")
	direct := Call("string.match", query, "^%d+$")
	n := Number(Call("C_CurrencyInfo.GetCurrencyListSize"))
	if direct.Has() && (Number(direct) < 1 || Number(direct) > 2147483647 || !World.Get("C_CurrencyInfo").Get("GetCurrencyInfo").Has()) {
		return
	}
	common := Table()
	if mode == "common" && !direct.Has() {
		if !World.Get("C_CurrencyInfo").Get("GetCurrencyInfo").Has() {
			return
		}
		common = suite.Get("fields").Invoke("3316,3437,3438,3439,3440,3441,1792,1602,1166,2032,2003,3008,2815,1220,824,738,515", ",")
		n = 0
		for common.Get(n + 1).Has() {
			n++
		}
	}
	if direct.Has() {
		n = 1
	}
	i := 1.0
	for i <= n {
		var a V
		if direct.Has() {
			a = Call("C_CurrencyInfo.GetCurrencyInfo", Number(direct))
		} else if mode == "common" {
			a = Call("C_CurrencyInfo.GetCurrencyInfo", Number(common.Get(i)))
			if a.Has() && (a.Get("currencyID") != Wrap(Number(common.Get(i))) || !a.Get("name").Has() || a.Get("name") == Wrap("")) {
				a = Wrap(nil)
			}
		} else {
			a = Call("C_CurrencyInfo.GetCurrencyListInfo", i)
		}
		if a.Has() && !a.Get("isHeader").Has() && a.Get("quantity").Has() && (direct.Has() || suite.Get("matches").Invoke(a.Get("name"), query).Has()) {
			title := a.Get("name")
			key := a.Get("currencyID")
			token := Table()
			token.Set("id", key)
			token.Set("index", i)
			token.Set("direct", direct.Has() || mode == "common")
			token.Set("tracked", a.Get("isShowInBackpack").Has())
			if a.Get("isShowInBackpack").Has() {
				title = Wrap(Cat("* ", title))
			}
			if key.Has() && key == b.Get("pendingCurrency") && Number(Call("GetTime")) <= Number(b.Get("currencyUntil")) {
				if a.Get("isShowInBackpack").Has() {
					title = Wrap(L("untrack"))
				} else {
					title = Wrap(L("track"))
				}
			}
			value := Number(a.Get("quantity"))
			limit := 0.0
			if a.Get("maxQuantity").Has() {
				limit = Number(a.Get("maxQuantity"))
			}
			if mode != "week" && a.Get("useTotalEarnedForMaxQty").Has() && a.Get("totalEarned").Has() && (mode == "near" || Number(b.Get("choice")) != 1) {
				value = Number(a.Get("totalEarned"))
			}
			if mode == "week" {
				value = Number(a.Get("quantityEarnedThisWeek"))
				limit = Number(a.Get("maxWeeklyQuantity"))
			}
			if mode == "common" || mode == "all" || mode == "bag" && a.Get("isShowInBackpack").Has() || mode == "week" && limit > 0 || mode == "near" && limit > 0 && value >= 0.9*limit {
				before := b.Get("n")
				choice := Number(b.Get("choice"))
				if choice == 2 && limit > 0 {
					b.Get("row").Invoke(title, Cat(L("left"), "  ", Call("math.max", 0, limit-value)), token)
				} else if choice == 3 && limit > 0 && value >= limit {
					b.Get("row").Invoke(title, Cat(value, " / ", limit), token)
				} else if choice == 1 && limit > 0 {
					b.Get("row").Invoke(title, Cat(value, " / ", limit), token)
				} else if choice == 1 {
					b.Get("row").Invoke(title, value, token)
				}
				if b.Get("n") != before {
					b.Get("icon").Invoke(a.Get("iconFileID"))
					b.Get("progress").Invoke(value, limit)
				}
			}
		}
		i++
	}
}
func cancel(b V) { b.Set("pendingCurrency", nil); b.Set("currencyUntil", nil) }
func pick(token V, mode string, b V) {
	id := token.Get("id")
	if !id.Has() {
		return
	}
	now := Number(Call("GetTime"))
	if id != b.Get("pendingCurrency") || now > Number(b.Get("currencyUntil")) {
		b.Set("pendingCurrency", id)
		b.Set("currencyUntil", now+5)
		return
	}
	cancel(b)
	var live V
	if token.Get("direct").Has() {
		live = Call("C_CurrencyInfo.GetCurrencyInfo", id)
	} else {
		live = Call("C_CurrencyInfo.GetCurrencyListInfo", token.Get("index"))
	}
	if !live.Has() || live.Get("currencyID") != id || live.Get("isShowInBackpack").Has() != token.Get("tracked").Has() {
		return
	}
	api := World.Get("C_CurrencyInfo")
	if api.Get("SetCurrencyBackpackByID").Has() {
		Call("C_CurrencyInfo.SetCurrencyBackpackByID", id, !token.Get("tracked").Has())
	} else if !token.Get("direct").Has() && api.Get("SetCurrencyBackpack").Has() {
		Call("C_CurrencyInfo.SetCurrencyBackpack", token.Get("index"), !token.Get("tracked").Has())
	}
}
func main() {
	Private.Set("Operate", recordCurrency)
	Private.Set("Release", suite.Get("clearAccountView"))
	Private.Set("Switch", suite.Get("clearAccountView"))
	Private.Set("Pick", pick)
	Private.Set("Confirm", cancel)

	Private.Set("Filter", true)
	Private.Set("Render", render)
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("C_CurrencyInfo").Has() || !World.Get("C_CurrencyInfo").Get("GetCurrencyListSize").Has() {
		return
	}
	n := Number(Call("C_CurrencyInfo.GetCurrencyListSize"))
	i := 1.0
	for i <= n {
		a := Call("C_CurrencyInfo.GetCurrencyListInfo", i)
		if a.Has() && !a.Get("isHeader").Has() && suite.Get("matches").Invoke(a.Get("name"), b.Get("query")).Has() {
			value := Number(a.Get("quantity"))
			limit := Number(a.Get("maxQuantity"))
			if mode != "week" && a.Get("useTotalEarnedForMaxQty").Has() && a.Get("totalEarned").Has() && (mode == "near" || Number(b.Get("choice")) != 1) {
				value = Number(a.Get("totalEarned"))
			}
			if mode == "week" {
				value = Number(a.Get("quantityEarnedThisWeek"))
				limit = Number(a.Get("maxWeeklyQuantity"))
			}
			if mode == "all" || mode == "bag" && a.Get("isShowInBackpack").Has() || mode == "week" && limit > 0 || mode == "near" && limit > 0 && value >= 0.9*limit {
				choice := Number(b.Get("choice"))
				if choice == 2 && limit > 0 {
					b.Get("row").Invoke(a.Get("name"), Cat(L("left"), "  ", Call("math.max", 0, limit-value)))
				} else if choice == 3 && limit > 0 && value >= limit {
					b.Get("row").Invoke(a.Get("name"), Cat(value, " / ", limit))
				} else if choice == 1 && limit > 0 {
					b.Get("row").Invoke(a.Get("name"), Cat(value, " / ", limit))
				} else if choice == 1 {
					b.Get("row").Invoke(a.Get("name"), value)
				}
			}
		}
		i++
	}
}
func main() {
	Private.Set("Filter", true)
	Private.Set("Render", render)
}

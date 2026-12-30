package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func capture() V {
	api := World.Get("C_CurrencyInfo")
	if !api.Has() || !api.Get("GetCurrencyListSize").Has() || !api.Get("GetCurrencyListInfo").Has() {
		return Wrap(nil)
	}
	n := Number(Call("C_CurrencyInfo.GetCurrencyListSize"))
	data := Table()
	i := 1.0
	for i <= n {
		a := Call("C_CurrencyInfo.GetCurrencyListInfo", i)
		if !a.Has() {
			return Wrap(nil)
		}
		if !a.Get("isHeader").Has() {
			id := a.Get("currencyID")
			safe := suite.Get("safe")
			if !safe.Invoke(id).Has() || !safe.Invoke(a.Get("quantity")).Has() || !safe.Invoke(a.Get("name")).Has() || !a.Get("name").Has() || !id.Has() || !a.Get("quantity").Has() {
				return Wrap(nil)
			}
			r := Table()
			r.Set("id", id)
			r.Set("name", a.Get("name"))
			r.Set("qty", a.Get("quantity"))
			r.Set("icon", a.Get("iconFileID"))
			Call("table.insert", data, r)
		}
		i++
	}
	if !data.Get(1).Has() {
		return Wrap(nil)
	}
	return data
}
func recordCurrency(b V, k int) {
	cancel(b)
	var data V
	if k == 2 {
		data = capture()
	}
	suite.Get("accountAction").Invoke(b, k, data)
}
func currencies(b V) bool {
	if !suite.Get("accountControls").Invoke(b, L("altNote")).Has() {
		return false
	}
	labels := Table()
	labels.Set(1, L("each"))
	labels.Set(2, L("owned"))
	labels.Set(3, L("zero"))
	b.Set("filterLabels", labels)
	list := suite.Get("db").Invoke("NSGoRuntime").Get(Name)
	i := 1
	for list.Has() && list.Get(i).Has() {
		rec := list.Get(i)
		j := 1
		for rec.Get(j).Has() {
			r := rec.Get(j)
			q := b.Get("query")
			choice := b.Get("choice")
			if (choice == Wrap(1) || choice == Wrap(2) && Number(r.Get("qty")) > 0 || choice == Wrap(3) && Number(r.Get("qty")) == 0) && (suite.Get("matches").Invoke(Cat(r.Get("name"), " ", rec.Get("owner")), q).Has() || q == Wrap(Text(r.Get("id")))) {
				b.Get("row").Invoke(r.Get("name"), r.Get("qty"))
				b.Get("subtitle").Invoke(Cat(rec.Get("owner"), "  ·  ", rec.Get("date")))
				b.Get("icon").Invoke(r.Get("icon"))
			}
			j++
		}
		i++
	}
	return true
}

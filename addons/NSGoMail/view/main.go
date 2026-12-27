package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("MailFrame").Has() || !World.Get("MailFrame").Do("IsShown").Has() {
		return
	}
	n := Number(Call("GetInboxNumItems"))
	sum := 0.0
	i := 1.0
	for i <= n {
		title := Nth(4, Call("GetInboxHeaderInfo", i))
		days := Nth(7, Call("GetInboxHeaderInfo", i))
		money := Nth(5, Call("GetInboxHeaderInfo", i))
		cod := Nth(6, Call("GetInboxHeaderInfo", i))
		items := Nth(8, Call("GetInboxHeaderInfo", i))
		if days.Has() && money.Has() && cod.Has() && suite.Get("safe").Invoke(title).Has() {
			if mode == "inbox" || (mode == "urgent" && Number(days) <= 2) || (mode == "items" && items.Has() && Number(items) > 0) || (mode == "cod" && Number(cod) > 0) {
				value := Format(L("days"), days)
				if Number(cod) > 0 {
					value = Cat("COD  ", suite.Get("coin").Invoke(cod))
				} else if Number(money) > 0 {
					sum = sum + Number(money)
				}
				b.Get("row").Invoke(title, value, i)
			}
		}
		i++
	}
	if sum > 0 {
		b.Get("row").Invoke(L("money"), suite.Get("coin").Invoke(sum))
	}
}
func pick(i V, mode string) {
	if !World.Get("MailFrame").Do("IsShown").Has() {
		return
	}
	Call("print", Nth(3, Call("GetInboxHeaderInfo", i)), Nth(4, Call("GetInboxHeaderInfo", i)))
	j := 1
	for j <= 12 {
		link := Call("GetInboxItemLink", i, j)
		if link.Has() {
			Call("print", link, Nth(4, Call("GetInboxItem", i, j)))
		}
		j++
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

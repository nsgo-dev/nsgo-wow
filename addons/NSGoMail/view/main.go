package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("MailFrame").Has() || !World.Get("MailFrame").Do("IsShown").Has() {
		return
	}
	n := Number(Call("GetInboxNumItems"))
	sum := 0.0
	attachments := 0.0
	unread := 0
	choice := Number(b.Get("choice"))
	i := 1.0
	for i <= n {
		_, _, sender, title, money, cod, days, items, read := Results9(Call("GetInboxHeaderInfo", i))
		safe := suite.Get("safe")
		if safe.Invoke(days).Has() && safe.Invoke(money).Has() && safe.Invoke(cod).Has() && safe.Invoke(read).Has() && safe.Invoke(items).Has() && days.Has() && money.Has() && cod.Has() && safe.Invoke(title).Has() && (choice == 1 || choice == 2 && Number(money) > 0 || choice == 3 && !read.Has()) && (suite.Get("matches").Invoke(title, b.Get("query")).Has() || safe.Invoke(sender).Has() && suite.Get("matches").Invoke(sender, b.Get("query")).Has()) {
			if mode == "inbox" || (mode == "urgent" && Number(days) <= 2) || (mode == "items" && items.Has() && Number(items) > 0) || (mode == "cod" && Number(cod) > 0) {
				if !read.Has() {
					unread++
				}
				if items.Has() {
					attachments = attachments + Number(items)
				}
				value := Format(L("days"), days)
				if Number(cod) > 0 {
					value = Cat("COD  ", suite.Get("coin").Invoke(cod))
				} else if Number(money) > 0 {
					sum = sum + Number(money)
					if mode != "urgent" {
						value = Text(suite.Get("coin").Invoke(money))
					}
				}
				b.Get("row").Invoke(title, value, i)
			}
		}
		i++
	}
	if unread > 0 {
		b.Get("row").Invoke(L("unread"), unread)
	}
	if attachments > 0 {
		b.Get("row").Invoke(L("attachments"), attachments)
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
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

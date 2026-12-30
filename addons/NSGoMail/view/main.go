package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func mailboxOpen() bool {
	frame := World.Get("MailFrame")
	if !frame.Has() {
		return false
	}
	if frame.Get("IsVisible").Has() {
		return frame.Do("IsVisible").Has()
	}
	return frame.Do("IsShown").Has()
}
func remaining(days V) string {
	minutes := Number(Call("math.floor", Number(days)*1440))
	if minutes < 1 {
		return L("expiring")
	}
	if minutes < 60 {
		return Format(L("minutes"), minutes)
	}
	if minutes < 1440 {
		return Format(L("hours"), Call("math.floor", minutes/60), Call("math.fmod", minutes, 60))
	}
	return Format(L("days"), Call("math.floor", minutes/1440), Call("math.floor", Number(Call("math.fmod", minutes, 1440))/60))
}
func render(b V, mode string) {
	b.Set("mailVisible", mailboxOpen())
	if b.Get("sending") != Wrap(sending()) {
		resetQueue(b)
		closeContacts(b)
		b.Set("choice", 1)
		b.Set("page", 0)
		b.Set("sending", sending())
	}
	b.Set("mailHasData", false)
	b.Set("mailStrip", nil)
	b.Set("mailSenders", Table())
	if !b.Get("mailVisible").Has() {
		return
	}
	if b.Get("sending").Has() {
		contacts(b)
		return
	}
	scope := Cat(mode, "/", b.Get("choice"), "/", b.Get("query"))
	if b.Get("mailScope") != Wrap(scope) && !b.Get("mailRun").Has() {
		resetQueue(b)
	}
	b.Set("mailScope", scope)
	selected := 0
	gold := 0.0
	selectedItems := 0.0
	loading := false
	candidates := Table()
	b.Set("mailCandidates", candidates)
	n := Number(Call("GetInboxNumItems"))
	b.Set("totalMail", n)
	b.Set("emptyHint", L("noMatch"))
	if n == 0 {
		b.Set("emptyHint", L("zero"))
		if b.Get("mailMessage").Has() {
			b.Set("emptyHint", b.Get("mailMessage"))
		} else if b.Get("mailRun").Has() {
			b.Set("emptyHint", L("taking"))
		}
	}
	b.Set("mailHasData", n > 0)
	counts := Table()
	counts.Set(1, n)
	counts.Set(2, 0)
	counts.Set(3, 0)
	counts.Set(4, 0)
	b.Set("mailCounts", counts)
	sum := 0.0
	attachments := 0.0
	unread := 0
	choice := Number(b.Get("choice"))
	i := 1.0
	for i <= n {
		_, _, sender, title, money, cod, days, items, read := Results9(Call("GetInboxHeaderInfo", i))
		safe := suite.Get("safe")
		if safe.Invoke(days).Has() && days.Has() && Number(days) <= 2 {
			counts.Set(2, Number(counts.Get(2))+1)
		}
		if safe.Invoke(items).Has() && items.Has() && Number(items) > 0 {
			counts.Set(3, Number(counts.Get(3))+1)
		}
		if safe.Invoke(cod).Has() && cod.Has() && Number(cod) > 0 {
			counts.Set(4, Number(counts.Get(4))+1)
		}
		if safe.Invoke(sender).Has() {
			b.Get("mailSenders").Set(i, sender)
		}
		if safe.Invoke(days).Has() && safe.Invoke(money).Has() && safe.Invoke(cod).Has() && safe.Invoke(read).Has() && safe.Invoke(items).Has() && days.Has() && money.Has() && cod.Has() && safe.Invoke(title).Has() && (choice == 1 || choice == 2 && Number(money) > 0 || choice == 3 && !read.Has()) && (suite.Get("matches").Invoke(title, b.Get("query")).Has() || safe.Invoke(sender).Has() && suite.Get("matches").Invoke(sender, b.Get("query")).Has()) {
			if mode == "inbox" || (mode == "urgent" && Number(days) <= 2) || (mode == "items" && items.Has() && Number(items) > 0) || (mode == "cod" && Number(cod) > 0) {
				if !read.Has() {
					unread++
				}
				if items.Has() {
					attachments = attachments + Number(items)
				}
				value := remaining(days)
				if Number(cod) > 0 {
					value = Cat("COD  ", suite.Get("coin").Invoke(cod))
				} else if Number(money) > 0 {
					sum = sum + Number(money)
					if mode != "urgent" {
						value = Text(suite.Get("coin").Invoke(money))
					}
				}
				var art V
				if items.Has() && Number(items) > 0 && World.Get("GetInboxItem").Has() {
					texture := Nth(3, Call("GetInboxItem", i, 1))
					if safe.Invoke(texture).Has() {
						art = texture
					}
				}
				if safe.Invoke(sender).Has() && eligible(sender, title, money, cod, items) {
					key := queueKey(Wrap(i), sender, title, money, items)
					if key == "!" {
						loading = true
					} else if !protectedLetter(Wrap(i)) {
						candidates.Set(i, key)
						if b.Get("mailSelected").Get(i) == Wrap(key) {
							selected++
							gold = gold + Number(money)
							if items.Has() {
								selectedItems = selectedItems + Number(items)
								if choice != 2 && selected == 1 && Number(items) > 0 {
									previewItems(b, Wrap(i), items)
								}
								if selected > 1 {
									b.Set("mailStrip", nil)
								}
							}
							b.Get("mailSenders").Set(i, Cat("|cff94dfac[+] |r", sender))
						}
					}
				}
				b.Get("row").Invoke(title, value, i)
				if art.Has() {
					b.Get("icon").Invoke(art)
				} else if read.Has() {
					b.Get("icon").Invoke("Interface\\Icons\\INV_Letter_01")
				} else {
					b.Get("icon").Invoke("Interface\\Icons\\INV_Letter_15")
				}
			}
		}
		i++
	}
	if n > 0 && mode != "cod" {
		batchButtons(b, selected, gold, selectedItems, loading)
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
func pick(i V, mode string, b V) {
	if b.Get("sending").Has() {
		selectName(b, i)
		return
	}
	if b.Get("mailRun").Has() {
		return
	}
	b.Set("mailArm", nil)
	b.Set("mailMessage", nil)
	if mailboxOpen() && b.Get("mailCandidates").Has() && b.Get("mailCandidates").Get(i).Has() {
		selected := b.Get("mailSelected")
		key := b.Get("mailCandidates").Get(i)
		if selected.Get(i) == key {
			selected.Set(i, nil)
		} else {
			selected.Set(i, key)
		}
		return
	}
	if !mailboxOpen() || !World.Get("GetInboxItemLink").Has() || !World.Get("GetInboxItem").Has() {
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
	Private.Set("Detail", details)
	Private.Set("Confirm", closeContacts)
	Private.Set("Operate", func(b V, k int) {
		if b.Get("sending").Has() {
			addName(b)
		} else {
			collect(b, k)
		}
	})
	Private.Set("Event", received)
	Private.Set("Switch", func(b V) { resetQueue(b) })
	Private.Set("Open", func(b V, arg string) string {
		b.Do("SetScript", "OnUpdate", tickMail)
		return arg
	})
	Private.Set("Release", func(b V) {
		resetQueue(b)
		closeContacts(b)
		b.Set("sending", nil)
		b.Set("mailSelected", nil)
		b.Set("mailCandidates", nil)
		b.Set("mailStrip", nil)
		b.Set("letterAnchor", nil)
		b.Set("letterVisible", nil)
		b.Set("totalMail", nil)
		b.Do("SetScript", "OnUpdate", nil)
		b.Set("mailVisible", nil)
		b.Set("mailHasData", nil)
		b.Set("mailSenders", nil)
		b.Set("mailCounts", nil)
	})
	Private.Set("Filter", true)
	Private.Set("Render", render)
	Private.Set("Pick", pick)
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// No mail body, incoming sender or recipient is stored automatically.
func sending() bool {
	f := World.Get("SendMailFrame")
	return mailboxOpen() && f.Has() && f.Do("IsShown").Has() && World.Get("SendMailNameEditBox").Has()
}
func closeContacts(b V) {
	b.Set("mailContact", nil)
	b.Set("mailDelete", nil)
	b.Set("bookNote", nil)
}
func contacts(b V) {
	b.Set("mailHasData", true)
	labels := Table()
	labels.Set(1, L("fill"))
	labels.Set(2, L("pin"))
	labels.Set(3, L("forget"))
	b.Set("filterLabels", labels)
	b.Set("filterHint", L("bookHelp"))
	note := L("addHelp")
	if b.Get("bookNote").Has() {
		note = Text(b.Get("bookNote"))
	}
	b.Get("controls").Invoke(L("addName"), nil, nil, note)
	b.Set("emptyHint", L("newBook"))
	list := suite.Get("db").Invoke(Name).Get("contacts")
	i := 1
	for list.Has() && list.Get(i).Has() {
		name := list.Get(i)
		if suite.Get("matches").Invoke(name, b.Get("query")).Has() {
			label := labels.Get(b.Get("choice"))
			if b.Get("mailContact") == name {
				label = Wrap(L("deleteAgain"))
			}
			b.Get("row").Invoke(name, label, name)
		}
		i++
	}
}
func addName(b V) {
	closeContacts(b)
	if !sending() || Call("InCombatLockdown").Has() {
		return
	}
	name := World.Get("SendMailNameEditBox").Do("GetText")
	if !suite.Get("safe").Invoke(name).Has() || !name.Has() || name == Wrap("") || Number(Call("string.len", name)) > 128 || Call("string.find", name, "[|%c]").Has() {
		b.Set("bookNote", L("enterName"))
		return
	}
	db := suite.Get("db").Invoke(Name)
	if !db.Get("contacts").Has() {
		db.Set("contacts", Table())
	}
	list := db.Get("contacts")
	i := 1
	for list.Get(i).Has() {
		if list.Get(i) == name {
			Call("table.remove", list, i)
			break
		}
		i++
	}
	if list.Get(50).Has() {
		b.Set("bookNote", L("bookFull"))
		return
	}
	Call("table.insert", list, 1, name)
	b.Set("page", 0)
	b.Set("bookNote", L("added"))
}
func selectName(b, name V) {
	if !sending() || Call("InCombatLockdown").Has() {
		return
	}
	list := suite.Get("db").Invoke(Name).Get("contacts")
	i := 1
	for list.Has() && list.Get(i).Has() {
		if list.Get(i) == name {
			choice := b.Get("choice")
			if choice == Wrap(3) {
				now := Number(Call("GetTime"))
				if b.Get("mailContact") != name || now > Number(b.Get("mailDelete")) {
					b.Set("mailContact", name)
					b.Set("mailDelete", now+5)
					return
				}
				Call("table.remove", list, i)
				closeContacts(b)
				return
			}
			closeContacts(b)
			if choice == Wrap(2) {
				Call("table.remove", list, i)
				Call("table.insert", list, 1, name)
				b.Set("page", 0)
				return
			}
			field := World.Get("SendMailNameEditBox")
			if field.Do("GetText") != Wrap("") {
				b.Set("bookNote", L("occupied"))
				return
			}
			field.Do("SetText", name)
			b.Set("bookNote", L("reviewName"))
			return
		}
		i++
	}
}
func details(b, row, tip V) {
	if !mailboxOpen() || b.Get("sending").Has() || Call("InCombatLockdown").Has() {
		return
	}
	i := row.Get("token")
	if !i.Has() || Number(i) > Number(Call("GetInboxNumItems")) {
		return
	}
	sender := b.Get("mailSenders").Get(i)
	if sender.Has() {
		tip.Do("AddLine", sender, 0.94, 0.81, 0.55, true)
	}
	if !World.Get("GetInboxItemLink").Has() || !World.Get("GetInboxItem").Has() {
		return
	}
	j := 1
	for j <= 12 {
		link := Call("GetInboxItemLink", i, j)
		if suite.Get("safe").Invoke(link).Has() && link.Has() {
			qty := Nth(4, Call("GetInboxItem", i, j))
			if suite.Get("safe").Invoke(qty).Has() && qty.Has() {
				tip.Do("AddLine", Cat(link, " ×", qty), 1, 1, 1, true)
			}
		}
		j++
	}
}

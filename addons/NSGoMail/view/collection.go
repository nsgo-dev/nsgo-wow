package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Everything here is session-local. An auction invoice, plain letter or COD
// can still be inspected, but never enters the collection queue.
func eligible(sender, title, money, cod, items V) bool {
	return sender.Has() && title.Has() && Number(cod) == 0 && (Number(money) > 0 || items.Has() && Number(items) > 0)
}
func keyFor(sender, title, money, items V) string {
	return Cat(sender, "\031", title, "\031", money, "\031", Text(items))
}
func attachmentKey(i, items V) string {
	if !items.Has() || Number(items) == 0 {
		return ""
	}
	if !World.Get("GetInboxItemLink").Has() || !World.Get("GetInboxItem").Has() {
		return "!"
	}
	found := 0.0
	key := ""
	j := 1
	for j <= 12 {
		link := Call("GetInboxItemLink", i, j)
		if !suite.Get("safe").Invoke(link).Has() {
			return "!"
		}
		if link.Has() {
			found++
			key = Cat(key, "\031", j, link)
			if World.Get("GetInboxItem").Has() {
				qty := Nth(4, Call("GetInboxItem", i, j))
				if !suite.Get("safe").Invoke(qty).Has() || !qty.Has() {
					return "!"
				}
				key = Cat(key, "/", qty)
				if found == Number(items) {
					return key
				}
			}
		}
		j++
	}
	return "!"
}
func queueKey(i, sender, title, money, items V) string {
	links := attachmentKey(i, items)
	if links == "!" {
		return "!"
	}
	return Cat(keyFor(sender, title, money, items), "\031", links)
}
func resetQueue(b V) {
	b.Set("mailSelected", Table())
	b.Set("mailRun", nil)
	b.Set("mailPreview", nil)
	b.Set("mailArm", nil)
	b.Set("mailMessage", nil)
	b.Set("mailScope", nil)
}
func abortQueue(b V, msg string) {
	// Keep the result through the next inbox refresh in this same filter.
	scope := b.Get("mailScope")
	resetQueue(b)
	b.Set("mailScope", scope)
	b.Set("mailMessage", msg)
}
func nextLetter(b V) {
	run := b.Get("mailRun")
	if !run.Has() {
		return
	}
	row := run.Get(run.Get("next"))
	if !row.Has() {
		label := L("finished")
		if run.Get("goldOnly").Has() {
			label = L("goldDone")
		}
		abortQueue(b, Format(label, Number(run.Get("next"))-1))
		return
	}
	action := World.Get("AutoLootMailItem")
	if run.Get("goldOnly").Has() {
		action = World.Get("TakeInboxMoney")
	}
	if !mailboxOpen() || sending() || Call("InCombatLockdown").Has() || !action.Has() || World.Get("OpenMailFrame").Has() && World.Get("OpenMailFrame").Do("IsShown").Has() {
		abortQueue(b, L("halted"))
		return
	}
	i := row.Get("i")
	if Number(i) > Number(Call("GetInboxNumItems")) {
		abortQueue(b, L("changed"))
		return
	}
	_, _, sender, title, money, cod, _, items := Results8(Call("GetInboxHeaderInfo", i))
	safe := suite.Get("safe")
	if !safe.Invoke(sender).Has() || !safe.Invoke(title).Has() || !safe.Invoke(money).Has() || !safe.Invoke(cod).Has() || !safe.Invoke(items).Has() || !money.Has() || !cod.Has() || !eligible(sender, title, money, cod, items) || run.Get("goldOnly").Has() && Number(money) <= 0 || row.Get("key") != Wrap(queueKey(i, sender, title, money, items)) || protectedLetter(i) {
		abortQueue(b, L("changed"))
		return
	}
	run.Set("sent", Call("GetTime"))
	run.Set("ready", nil)
	ok, _ := Results2(Call("pcall", action, i))
	if !ok.Has() {
		abortQueue(b, L("halted"))
	}
}
func received(b V, event string) {
	if event == "MAIL_CLOSED" || event == "MAIL_SHOW" || event == "PLAYER_REGEN_DISABLED" {
		resetQueue(b)
		return
	}
	run := b.Get("mailRun")
	if !run.Has() {
		if event == "MAIL_INBOX_UPDATE" {
			b.Set("mailArm", nil)
		}
		return
	}
	if event == "MAIL_FAILED" {
		abortQueue(b, L("halted"))
		return
	}
	if event == "MAIL_SUCCESS" && run.Get("sent").Has() {
		run.Set("sent", nil)
		run.Set("next", Number(run.Get("next"))+1)
		run.Set("ready", Number(Call("GetTime"))+0.45)
	}
}
func tickMail(b V) {
	if b.Get("owner") != Wrap(Name) {
		return
	}
	syncLetter(b)
	if b.Get("automatic").Has() && b.Get("mailVisible").Has() && !mailboxOpen() {
		b.Do("Hide")
		return
	}
	if b.Get("sending") != Wrap(sending()) || b.Get("mailVisible") != Wrap(mailboxOpen()) {
		resetQueue(b)
		suite.Get("update").Invoke(Name)
		return
	}
	run := b.Get("mailRun")
	if !run.Has() && !b.Get("mailArm").Has() {
		return
	}
	now := Number(Call("GetTime"))
	if run.Has() {
		if run.Get("sent").Has() && now > Number(run.Get("sent"))+9 {
			abortQueue(b, L("halted"))
		} else if run.Get("ready").Has() && now >= Number(run.Get("ready")) {
			nextLetter(b)
		} else {
			return
		}
	} else if now > Number(b.Get("mailArm")) {
		b.Set("mailArm", nil)
	} else {
		return
	}
	suite.Get("update").Invoke(Name)
}
func collect(b V, k int) {
	if !mailboxOpen() || Call("InCombatLockdown").Has() {
		return
	}
	if k == 3 {
		resetQueue(b)
		return
	}
	if b.Get("mailRun").Has() {
		return
	}
	b.Set("mailMessage", nil)
	if letterVisible() {
		b.Set("mailArm", nil)
		b.Set("mailMessage", L("closeLetter"))
		return
	}
	if k == 2 {
		b.Set("mailArm", nil)
		b.Set("mailSelected", b.Get("mailCandidates"))
		return
	}
	goldOnly := b.Get("choice") == Wrap(2)
	if goldOnly && !World.Get("TakeInboxMoney").Has() || !goldOnly && !World.Get("AutoLootMailItem").Has() {
		b.Set("mailMessage", L("halted"))
		return
	}
	run := Table()
	run.Set("next", 1)
	run.Set("goldOnly", goldOnly)
	i := Number(b.Get("totalMail"))
	for i > 0 {
		key := b.Get("mailSelected").Get(i)
		if key.Has() && b.Get("mailCandidates").Get(i) == key {
			r := Table()
			r.Set("i", i)
			r.Set("key", key)
			Call("table.insert", run, r)
		}
		i--
	}
	if !run.Get(1).Has() {
		b.Set("mailMessage", L("choose"))
		return
	}
	if !b.Get("mailArm").Has() || Number(Call("GetTime")) > Number(b.Get("mailArm")) {
		b.Set("mailArm", Number(Call("GetTime"))+5)
		b.Set("mailPreview", run)
		return
	}
	old := b.Get("mailPreview")
	j := 1
	for old.Get(j).Has() || run.Get(j).Has() {
		if !old.Get(j).Has() || !run.Get(j).Has() || old.Get(j).Get("i") != run.Get(j).Get("i") || old.Get(j).Get("key") != run.Get(j).Get("key") || old.Get("goldOnly") != run.Get("goldOnly") {
			abortQueue(b, L("changed"))
			return
		}
		j++
	}
	b.Set("mailArm", nil)
	b.Set("mailRun", run)
	b.Set("mailPreview", nil)
	nextLetter(b)
}
func protectedLetter(i V) bool {
	gm := Nth(13, Call("GetInboxHeaderInfo", i))
	return !suite.Get("safe").Invoke(gm).Has() || gm.Has()
}
func batchButtons(b V, selected int, gold, attachments float64, loading bool) {
	note := L("choose")
	label := Format(L("take"), selected)
	if b.Get("choice") == Wrap(2) {
		note = L("goldHint")
		label = Format(L("goldTake"), selected)
	}
	if b.Get("mailStrip").Has() {
		note = Text(b.Get("mailStrip"))
	}
	if loading {
		note = L("pendingItems")
	}
	if b.Get("mailMessage").Has() {
		note = Text(b.Get("mailMessage"))
	}
	if b.Get("mailArm").Has() {
		label = Format(L("sure"), selected)
		note = Format(L("preview"), attachments, suite.Get("coin").Invoke(gold))
		if b.Get("choice") == Wrap(2) {
			note = Format(L("goldPreview"), suite.Get("coin").Invoke(gold))
		}
	}
	if b.Get("mailRun").Has() {
		label = L("taking")
		note = Format(L("done"), Number(b.Get("mailRun").Get("next"))-1)
	}
	if letterVisible() {
		note = L("closeLetter")
	}
	b.Get("controls").Invoke(label, L("select"), L("cancel"), note)
}

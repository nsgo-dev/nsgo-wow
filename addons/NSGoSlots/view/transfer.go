package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// The exchange format contains only slot numbers, spell IDs and item IDs.
// Do not run text or import macro indices, which are local to a character.
func encodeSlots() string {
	out := "NSB1"
	i := 1
	for i <= 120 {
		key := readSlot(i)
		kind, id := Results2(Call("string.match", key, "^(%a+) (%d+)$"))
		if id.Has() && (kind == Wrap("spell") || kind == Wrap("item")) {
			out = Cat(out, ";", i, ":", kind, ":", id)
		}
		i++
	}
	return out
}
func decodeSlots(code string) V {
	if Number(Call("string.len", code)) > 4096 || Call("string.sub", code, 1, 4) != Wrap("NSB1") {
		return Wrap(nil)
	}
	draft := Table()
	tail := Text(Call("string.sub", code, 5))
	n := 0
	for tail != "" && n < 120 {
		slot, kind, id, rest := Results4(Call("string.match", tail, "^;(%d+):(%a+):(%d+)(.*)$"))
		if !slot.Has() || Number(slot) < 1 || Number(slot) > 120 || draft.Get(Number(slot)).Has() || kind != Wrap("spell") && kind != Wrap("item") || Number(id) < 1 || Number(id) > 2147483647 {
			return Wrap(nil)
		}
		draft.Set(Number(slot), Cat(kind, " ", Number(id)))
		tail = Text(rest)
		n++
	}
	if n == 0 || tail != "" {
		return Wrap(nil)
	}
	return draft
}
func disarm(b V) {
	b.Set("slotsConfirm", nil)
	b.Set("slotsDeadline", nil)
}
func quitDraft(b V) {
	disarm(b)
	b.Set("draft", nil)
	b.Set("draftMsg", nil)
	b.Set("opInput", nil)
	b.Set("opSelect", nil)
	b.Set("planKey", nil)
	b.Set("applying", nil)
	if b.Get("opPanel").Has() && b.Get("opPanel").Get("entry").Has() {
		b.Get("opPanel").Get("entry").Do("ClearFocus")
		b.Get("opPanel").Get("entry").Do("SetText", "")
	}
}

// An undo record covers only writes we observed succeeding. Never erase
// an action just because a saved snapshot or share code omitted it.
func pendingSlot(draft V, i int, current string) V {
	key := draft.Get(i)
	if !key.Has() || key == Wrap(current) {
		return Wrap(nil)
	}
	after := draft.Get("applied")
	if after.Has() && after.Get(i) != Wrap(current) {
		return Wrap(nil)
	}
	if key == Wrap("—") {
		if after.Has() && (Call("string.match", current, "^spell %d+$").Has() || Call("string.match", current, "^item %d+$").Has()) {
			return key
		}
		return Wrap(nil)
	}
	if Call("string.match", key, "^spell %d+$").Has() || Call("string.match", key, "^item %d+$").Has() {
		return key
	}
	return Wrap(nil)
}
func previewSlots(b, db V) {
	draft := b.Get("draft")
	msg := L("shareHelp")
	if b.Get("draftMsg").Has() {
		msg = Text(b.Get("draftMsg"))
	}
	if !draft.Has() {
		b.Get("footer").Invoke(L("fromSave"), L("copy"), L("paste"), msg)
		b.Get("row").Invoke(L("snapshot"), "+", 1)
		if db.Get("time").Has() {
			b.Get("row").Invoke(Format(L("replaced"), db.Get("time")), "120")
		}
		if db.Get("undo").Has() {
			b.Get("row").Invoke(L("oldLayout"), L("review"), 2)
		}
		if b.Get("opInput").Has() {
			b.Get("controls").Invoke(L("readCode"), L("cancelEdit"), nil, L("format"))
		}
		return
	}
	k := ""
	i := 1
	for i <= 120 {
		current := readSlot(i)
		key := pendingSlot(draft, i, current)
		if key.Has() {
			k = Cat(k, i, "=", current, ">", key, ";")
			b.Get("row").Invoke(Cat(slotName(i), " ", describe(Wrap(current))), Cat("→ ", describe(key)))
		}
		i++
	}
	if b.Get("planKey") != Wrap(k) {
		disarm(b)
	}
	b.Set("planKey", k)
	b.Set("emptyHint", L("same"))
	fill := L("fill")
	replace := L("replace")
	if draft.Get("applied").Has() {
		replace = L("rollback")
	}
	if b.Get("slotsConfirm") == Wrap(1) {
		fill = L("again")
	}
	if b.Get("slotsConfirm") == Wrap(2) {
		replace = L("again")
	}
	if !b.Get("draftMsg").Has() {
		msg = L("reviewHelp")
		if k == "" {
			msg = ""
		}
	}
	if draft.Get("applied").Has() && k != "" && (!b.Get("draftMsg").Has() || b.Get("slotsConfirm").Has()) {
		msg = L("undoHelp")
	}
	b.Get("footer").Invoke(fill, replace, L("backSave"), msg)
}
func placeSlot(i int, key string) bool {
	if Call("InCombatLockdown").Has() || !World.Get("GetCursorInfo").Has() || Call("GetCursorInfo").Has() || !World.Get("PlaceAction").Has() || !World.Get("ClearCursor").Has() {
		return false
	}
	if key == "—" {
		if !World.Get("PickupAction").Has() {
			return false
		}
		ok, _ := Results2(Call("pcall", World.Get("PickupAction"), i))
		if Call("GetCursorInfo").Has() {
			Call("ClearCursor")
		}
		return ok.Has() && readSlot(i) == "—"
	}
	kind, id := Results2(Call("string.match", key, "^(%a+) (%d+)$"))
	if !id.Has() {
		return false
	}
	var pickup V
	if kind == Wrap("spell") {
		if World.Get("C_Spell").Has() {
			pickup = World.Get("C_Spell").Get("PickupSpell")
		}
		if !pickup.Has() {
			pickup = World.Get("PickupSpell")
		}
	} else if kind == Wrap("item") {
		if World.Get("C_Item").Has() {
			pickup = World.Get("C_Item").Get("PickupItem")
		}
		if !pickup.Has() {
			pickup = World.Get("PickupItem")
		}
	}
	if !pickup.Has() {
		return false
	}
	ok, _ := Results2(Call("pcall", pickup, Number(id)))
	cursor, item, _, spell := Results4(Call("GetCursorInfo"))
	if !ok.Has() || cursor != kind || kind == Wrap("item") && item != Wrap(Number(id)) || kind == Wrap("spell") && spell != Wrap(Number(id)) || Call("InCombatLockdown").Has() {
		if cursor.Has() {
			Call("ClearCursor")
		}
		return false
	}
	placed, _ := Results2(Call("pcall", World.Get("PlaceAction"), i))
	Call("ClearCursor")
	return placed.Has() && readSlot(i) == key
}
func applyDraft(b, db V, k int) {
	if !b.Get("draft").Has() || Call("InCombatLockdown").Has() || b.Get("planKey") == Wrap("") {
		return
	}
	now := Number(Call("GetTime"))
	if b.Get("slotsConfirm") != Wrap(k) || now > Number(b.Get("slotsDeadline")) {
		b.Set("slotsConfirm", k)
		b.Set("slotsDeadline", now+5)
		b.Set("draftMsg", L("reviewHelp"))
		return
	}
	disarm(b)
	backup := Table()
	applied := Table()
	backup.Set("applied", applied)
	sig := ""
	i := 1
	for i <= 120 {
		current := readSlot(i)
		backup.Set(i, current)
		wanted := pendingSlot(b.Get("draft"), i, current)
		if wanted.Has() {
			sig = Cat(sig, i, "=", current, ">", wanted, ";")
		}
		i++
	}
	if sig != Text(b.Get("planKey")) || !World.Get("GetCursorInfo").Has() || Call("GetCursorInfo").Has() || Text(b.Get("find")) != "" {
		b.Set("draftMsg", L("recheck"))
		return
	}
	changed := 0
	skipped := 0
	i = 1
	for i <= 120 {
		old := backup.Get(i)
		want := pendingSlot(b.Get("draft"), i, Text(old))
		if want.Has() {
			if old == Wrap("—") || k == 2 && (Call("string.match", old, "^spell %d+$").Has() || Call("string.match", old, "^item %d+$").Has()) {
				b.Set("applying", true)
				ok := Wrap(readSlot(i)) == old && placeSlot(i, Text(want))
				b.Set("applying", nil)
				if ok {
					applied.Set(i, want)
					changed++
				} else {
					skipped++
				}
			} else {
				skipped++
			}
		}
		i++
	}
	if changed > 0 {
		db.Set("undo", backup)
	}
	b.Set("draftMsg", Format(L("restored"), changed, skipped))
}
func slotActions(b V, k int) {
	db := suite.Get("db").Invoke(Name)
	if b.Get("draft").Has() {
		if k == 3 {
			quitDraft(b)
		} else {
			applyDraft(b, db, k)
		}
		return
	}
	quitDraft(b)
	if k == 1 {
		if db.Get("time").Has() {
			b.Set("draft", db)
		} else {
			b.Set("draftMsg", L("noneSaved"))
		}
		return
	}
	if k == 2 {
		b.Set("opInput", encodeSlots())
	} else {
		b.Set("opInput", "")
	}
	b.Set("opSelect", true)
}
func parseDraft(b V, k int) {
	box := b.Get("opPanel").Get("entry")
	if !box.Has() {
		return
	}
	code := Text(box.Do("GetText"))
	if k == 2 {
		quitDraft(b)
		return
	}
	draft := decodeSlots(code)
	if !draft.Has() {
		b.Set("draftMsg", L("invalidCode"))
		return
	}
	quitDraft(b)
	b.Set("draft", draft)
	b.Set("page", 0)
}
func dragSlot(b, self V, drop bool) {
	if b.Get("owner") != Wrap(Name) || b.Get("limit") != Wrap(120) || Call("InCombatLockdown").Has() || !World.Get("GetCursorInfo").Has() {
		return
	}
	cursor := Call("GetCursorInfo")
	slot := self.Get("slot")
	if !slot.Has() || !self.Do("IsShown").Has() || Wrap(readSlotAt(Number(slot))) != self.Get("actionKey") {
		return
	}
	if drop && cursor.Has() && World.Get("PlaceAction").Has() {
		Call("PlaceAction", slot)
	} else if !drop && !cursor.Has() && self.Get("actionKey") != Wrap("—") && World.Get("PickupAction").Has() {
		Call("PickupAction", slot)
	}
}

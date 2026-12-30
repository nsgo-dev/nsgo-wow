package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var cards V
var noteCard V

func tactics() V {
	if cards.Has() {
		return cards
	}
	result := Table()
	result.Set(1, suite.Get("fields").Invoke(L("card1"), "~"))
	result.Set(2, suite.Get("fields").Invoke(L("card2"), "~"))
	result.Set(3, suite.Get("fields").Invoke(L("card3"), "~"))
	result.Set(4, suite.Get("fields").Invoke(L("card4"), "~"))
	result.Set(5, suite.Get("fields").Invoke(L("card5"), "~"))
	result.Set(6, suite.Get("fields").Invoke(L("card6"), "~"))
	result.Set(7, suite.Get("fields").Invoke(L("card7"), "~"))
	result.Set(8, suite.Get("fields").Invoke(L("card8"), "~"))
	result.Set(9, suite.Get("fields").Invoke(L("card9"), "~"))
	result.Set(10, suite.Get("fields").Invoke(L("card10"), "~"))
	result.Set(11, suite.Get("fields").Invoke(L("card11"), "~"))
	result.Set(12, suite.Get("fields").Invoke(L("card12"), "~"))
	result.Set(13, suite.Get("fields").Invoke(L("card13"), "~"))
	result.Set(14, suite.Get("fields").Invoke(L("card14"), "~"))

	cards = result
	return cards
}
func toggleCard(id V) {
	if noteCard.Has() && (noteCard.Get("bossID") == id && noteCard.Do("IsShown").Has() || !id.Has()) {
		noteCard.Do("Hide")
		return
	}
	if !id.Has() {
		return
	}
	if !noteCard.Has() {
		noteCard = suite.Get("floating").Invoke(Name, 375, 0, -92)
		noteCard.Do("SetSize", 375, 106)
		noteCard.Get("button").Invoke(1, 338, 28, "×", func() { noteCard.Do("Hide"); suite.Get("update").Invoke(Name) })
		i := 1
		for i <= 4 {
			line := noteCard.Do("CreateFontString", nil, "OVERLAY", "GameFontHighlight")
			line.Do("SetPoint", "TOPLEFT", 19, -6-24*(i-1))
			line.Do("SetSize", 314, 22)
			line.Do("SetJustifyH", "LEFT")
			if i == 1 {
				line.Do("SetTextColor", 0.38, 0.92, 0.86)
			} else {
				line.Do("SetWidth", 350)
			}
			noteCard.Set(Cat("line", i), line)
			i++
		}
	}
	data := tactics().Get(id)
	noteCard.Set("bossID", id)
	noteCard.Get("line1").Do("SetText", data.Get(1))
	i := 2
	for i <= 4 {
		noteCard.Get(Cat("line", i)).Do("SetText", Cat("|cffffd657", i-1, "|r  ", data.Get(i)))
		i++
	}
	noteCard.Do("Show")
}
func plan(b V) {
	rows := tactics()
	chosen := b.Get("cardID")
	if !chosen.Has() {
		b.Get("footer").Invoke(L("venom"), L("lair"), L("worldBoss"), L("planHelp"))
		i := 1
		for rows.Get(i).Has() {
			group := L("venom")
			if i > 10 {
				group = L("worldBoss")
			} else if i > 8 {
				group = L("lair")
			}
			if !b.Get("cardFilter").Has() || b.Get("cardFilter") == Wrap(group) {
				entry := Table()
				entry.Set("cardID", i)
				entry.Set("body", rows.Get(i).Get(2))
				b.Get("row").Invoke(rows.Get(i).Get(1), group, entry)
			}
			i++
		}
		return
	}
	label := L("pinCard")
	if noteCard.Has() && noteCard.Do("IsShown").Has() && noteCard.Get("bossID") == chosen {
		label = L("unpinCard")
	}
	b.Get("footer").Invoke(L("back"), label, L("nextBoss"), L("season"))
	row := rows.Get(chosen)
	b.Get("row").Invoke(row.Get(1), L("plan"))
	i := 2
	for i <= 4 {
		entry := Table()
		entry.Set("body", row.Get(i))
		entry.Set("pin", chosen)
		b.Get("row").Invoke(row.Get(i), Cat("0", i-1), entry)
		i++
	}
}
func changePlan(b V, i int) {
	id := b.Get("cardID")
	if id.Has() {
		if i == 1 {
			b.Set("cardID", nil)
		} else if i == 2 {
			toggleCard(id)
		} else {
			next := Number(id) + 1
			if !tactics().Get(next).Has() {
				next = 1
			}
			b.Set("cardID", next)
		}
	} else {
		label := L("venom")
		if i == 2 {
			label = L("lair")
		} else if i == 3 {
			label = L("worldBoss")
		}
		if b.Get("cardFilter") == Wrap(label) {
			b.Set("cardFilter", nil)
		} else {
			b.Set("cardFilter", label)
		}
	}
	clearSearch(b)
}

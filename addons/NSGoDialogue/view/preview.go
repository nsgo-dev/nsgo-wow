package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Keep reward offers in memory only. A presentation addon can hide QuestFrame
// while the server is still providing the quest's reward APIs.
var recent = Table()
var talking = false

func collectQuest() V {
	if !World.Get("GetTitleText").Has() {
		return Wrap(nil)
	}
	title := Call("GetTitleText")
	if !title.Has() || title == Wrap("") {
		return Wrap(nil)
	}
	rec := Table()
	rec.Set("name", title)
	if World.Get("GetQuestID").Has() {
		rec.Set("id", Call("GetQuestID"))
	}
	if World.Get("UnitName").Has() {
		rec.Set("npc", Call("UnitName", "npc"))
	}
	if World.Get("GetRewardMoney").Has() {
		rec.Set("gold", Call("GetRewardMoney"))
	}
	if World.Get("GetRewardXP").Has() {
		rec.Set("xp", Call("GetRewardXP"))
	}
	if World.Get("GetQuestItemInfo").Has() {
		if World.Get("GetNumQuestChoices").Has() {
			collectItems(rec, "choice", Call("GetNumQuestChoices"))
		}
		if World.Get("GetNumQuestRewards").Has() {
			collectItems(rec, "reward", Call("GetNumQuestRewards"))
		}
	}
	return rec
}
func collectItems(rec V, kind string, count V) {
	if !count.Has() {
		return
	}
	i := 1.0
	for i <= Number(count) {
		name, texture, qty := Results3(Call("GetQuestItemInfo", kind, i))
		r := Table()
		r.Set("name", name)
		r.Set("icon", texture)
		r.Set("qty", qty)
		r.Set("kind", kind)
		Call("table.insert", rec, r)
		i++
	}
}
func observe(kind string) {
	if kind == "finish" {
		talking = false
		return
	}
	if Call("InCombatLockdown").Has() || kind == "update" && !talking {
		return
	}
	talking = true
	r := collectQuest()
	if !r.Has() {
		return
	}
	last := recent.Get(1)
	if last.Has() && last.Get("id") == r.Get("id") && last.Get("name") == r.Get("name") {
		if !r.Get("npc").Has() {
			r.Set("npc", last.Get("npc"))
		}
		recent.Set(1, r)
	} else {
		Call("table.insert", recent, 1, r)
		recent.Set(6, nil)
	}
}
func renderRecord(b, rec V, live bool) {
	if !rec.Has() {
		return
	}
	labels := Table()
	labels.Set(1, L("fullQuest"))
	labels.Set(2, L("guaranteed"))
	labels.Set(3, L("choose"))
	b.Set("filterLabels", labels)
	title := L("inPerson")
	note := L("liveNote")
	if !live {
		title = L("recent")
		note = L("remembered")
		if recent.Get(2).Has() {
			n := 2
			for recent.Get(n + 1).Has() {
				n++
			}
			note = Cat(recordIndex(b), " / ", n, "   ", note)
			b.Get("controls").Invoke(L("newer"), L("first"), L("older"), nil)
		}
	}
	if rec.Get("npc").Has() && rec.Get("npc") != Wrap("") {
		title = Cat(title, " · ", rec.Get("npc"))
	}
	b.Set("filterHint", note)
	b.Set("emptyHint", L("noReward"))
	q := b.Get("query")
	check := World.Get("NSGoWoW").Get("matches")
	all := check.Invoke(rec.Get("name"), q).Has() || check.Invoke(title, q).Has()
	choice := b.Get("choice")
	if all && choice == Wrap(1) {
		b.Get("row").Invoke(rec.Get("name"), title)
		money := rec.Get("gold")
		if money.Has() && Number(money) > 0 {
			b.Get("row").Invoke(L("gold"), World.Get("NSGoWoW").Get("coin").Invoke(money))
		}
		xp := rec.Get("xp")
		if xp.Has() && Number(xp) > 0 {
			b.Get("row").Invoke(L("xp"), xp)
		}
	}
	i := 1
	for rec.Get(i).Has() {
		item := rec.Get(i)
		opt := item.Get("kind") == Wrap("choice")
		tag := L("guaranteed")
		if opt {
			tag = L("choose")
		}
		name := item.Get("name")
		if !name.Has() {
			name = Wrap(L("loading"))
		}
		if item.Get("qty").Has() {
			tag = Cat(tag, " ×", item.Get("qty"))
		}
		if (choice == Wrap(1) || choice == Wrap(2) && !opt || choice == Wrap(3) && opt) && (all || check.Invoke(name, q).Has()) {
			b.Get("row").Invoke(name, tag)
			if item.Get("icon").Has() {
				b.Get("icon").Invoke(item.Get("icon"))
			}
		}
		i++
	}
}
func recordIndex(b V) float64 {
	if b.Get("recordIndex").Has() && recent.Get(b.Get("recordIndex")).Has() {
		return Number(b.Get("recordIndex"))
	}
	return 1
}
func turnRecord(b V, k int) {
	i := recordIndex(b)
	if k == 1 {
		i--
	} else if k == 3 {
		i++
	} else {
		i = 1
	}
	if recent.Get(i).Has() {
		b.Set("recordIndex", i)
		b.Set("page", 0)
	}
}

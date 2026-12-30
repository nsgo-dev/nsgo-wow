package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var atlas = Config()

func lookup(id V) V {
	part := atlas.Get(Cat("q", Call("math.floor", Number(id)/100)))
	if !part.Has() {
		return Wrap(nil)
	}
	data := Call("string.match", part, Cat("\n", id, "|([^\n]+)"))
	if !data.Has() {
		return Wrap(nil)
	}
	return suite.Get("fields").Invoke(data, "|")
}
func done(id V) bool {
	api := World.Get("C_QuestLog")
	return api.Has() && api.Get("IsQuestFlaggedCompleted").Has() && Call("C_QuestLog.IsQuestFlaggedCompleted", Number(id)).Has()
}
func location(id V) string {
	if Number(id) == 0 {
		return L("unmapped")
	}
	return Text(suite.Get("mapName").Invoke(id))
}
func questTitle(id, record V) string {
	api := World.Get("C_QuestLog")
	if api.Has() && api.Get("GetTitleForQuestID").Has() {
		name := Call("C_QuestLog.GetTitleForQuestID", Number(id))
		if name.Has() && Text(name) != "" {
			return Text(name)
		}
	}
	if record.Has() {
		return Text(record.Get(1))
	}
	return Cat("#", id)
}
func action(key string, value V) V {
	t := Table()
	t.Set(key, value)
	return t
}
func pin(b V, label string, data V) bool {
	if !data.Has() || Text(data) == "" {
		return false
	}
	parts := suite.Get("fields").Invoke(data, ",")
	b.Get("row").Invoke(Cat(label, " · ", location(parts.Get(1))), Cat(parts.Get(2), ", ", parts.Get(3)), action("pin", parts))
	b.Get("pin").Invoke(Number(parts.Get(1)), Number(parts.Get(2))/100, Number(parts.Get(3))/100, label)
	return true
}
func questRow(b, id, record V, prefix string) {
	complete := done(id)
	if prefix == "" && b.Get("missingOnly").Has() && complete {
		return
	}
	status := L("open")
	if complete {
		status = L("complete")
	}
	name := questTitle(id, record)
	if record.Has() && Text(record.Get(3)) != "" {
		name = Cat("[", record.Get(3), "] ", name)
	}
	if record.Has() {
		b.Get("row").Invoke(Cat(prefix, name), Cat("#", id, "  ", status), action("quest", id))
	} else {
		b.Get("row").Invoke(Cat(prefix, name), status)
	}
}
func linked(b V, data V, label string) {
	iter, iterState := Results2(Call("string.gmatch", data, "%d+"))
	id := iter.Invoke(iterState)
	for id.Has() {
		questRow(b, id, lookup(id), Cat(label, " · "))
		id = iter.Invoke(iterState)
	}
}
func detail(b, id V) {
	r := lookup(id)
	if !r.Has() {
		b.Get("row").Invoke(L("lookup"), id)
		return
	}
	title := questTitle(id, r)
	status := L("open")
	if done(id) {
		status = L("complete")
	}
	b.Get("row").Invoke(title, Cat("#", id, "  ", status))
	if suite.Get("locale").Invoke() != Wrap("enUS") {
		b.Get("row").Invoke(r.Get(1), L("localName"))
	}
	b.Get("row").Invoke(L("openMap"), location(r.Get(2)), action("zone", r.Get(2)))
	start := pin(b, L("giver"), r.Get(4))
	goal := pin(b, L("goal"), r.Get(6))
	finish := pin(b, L("finish"), r.Get(5))
	if !start && !goal && !finish {
		b.Get("row").Invoke(L("noPins"), "")
	}
	linked(b, r.Get(7), L("requires"))
	linked(b, r.Get(8), L("nextQuest"))
}
func atlasList(b V) {
	q := Text(b.Get("query"))
	id := b.Get("detailQuest")
	zone := b.Get("atlasZone")
	if b.Get("atlasQuery") != Wrap(q) {
		b.Set("detailQuest", nil)
		b.Set("atlasQuery", q)
		id = Wrap(nil)
	}
	numeric := Call("string.match", q, "^%d+$")
	if !id.Has() && numeric.Has() && Number(numeric) < 1000000 {
		id = Wrap(Text(Number(numeric)))
	}
	filter := L("missing")
	if b.Get("missingOnly").Has() {
		filter = L("allQuests")
	}
	b.Get("footer").Invoke(L("current"), L("maps"), filter, Format(L("countAtlas"), Number(atlas.Get("count"))))
	if id.Has() {
		b.Get("footer").Invoke(L("back"), L("maps"), L("credit"), L("allTitle"))
		detail(b, id)
		return
	}
	if zone.Has() {
		b.Get("footer").Invoke(L("back"), L("maps"), filter, location(zone))
		ids := atlas.Get(Cat("m", zone))
		if ids.Has() {
			iter, iterState := Results2(Call("string.gmatch", ids, "%d+"))
			key := iter.Invoke(iterState)
			for key.Has() {
				r := lookup(key)
				if r.Has() && (q == "" || suite.Get("matches").Invoke(r.Get(1), q).Has() || suite.Get("matches").Invoke(questTitle(key, r), q).Has()) {
					questRow(b, key, r, "")
				}
				key = iter.Invoke(iterState)
			}
		}
		return
	}
	if q == "" {
		current := Call("C_Map.GetBestMapForUnit", "player")
		if current.Has() && atlas.Get(Cat("m", current)).Has() {
			b.Get("row").Invoke(location(current), L("current"), action("zone", current))
		}
	}
	maps, mapsState := Results2(Call("string.gmatch", atlas.Get("zones"), "%d+"))
	key := maps.Invoke(mapsState)
	for key.Has() {
		title := location(key)
		if suite.Get("matches").Invoke(title, q).Has() {
			count := Nth(2, Call("string.gsub", atlas.Get(Cat("m", key)), ",", ""))
			b.Get("row").Invoke(title, Format(L("countAtlas"), Number(count)+1), action("zone", key))
		}
		key = maps.Invoke(mapsState)
	}
	// Scan compact buckets only on a query. Instantiate matching records only.
	if q != "" && Number(Call("string.len", q)) >= 2 {
		pages, pagesState := Results2(Call("string.gmatch", atlas.Get("pages"), "%d+"))
		page := pages.Invoke(pagesState)
		needle := Call("string.lower", q)
		matches := 0
		for page.Has() {
			block := atlas.Get(Cat("q", page))
			if Call("string.find", Call("string.lower", block), needle, 1, true).Has() {
				iter, iterState := Results2(Call("string.gmatch", block, "[^\n]+"))
				line := iter.Invoke(iterState)
				for line.Has() {
					name := Call("string.match", line, "^%d+|([^|]*)")
					if suite.Get("matches").Invoke(name, needle).Has() {
						key = Call("string.match", line, "^%d+")
						questRow(b, key, lookup(key), "")
						matches++
						if matches >= 150 {
							b.Get("row").Invoke(L("more"), "150")
							return
						}
					}
					line = iter.Invoke(iterState)
				}
			}
			page = pages.Invoke(pagesState)
		}
	}
}
func clearAtlas(b V) {
	b.Set("atlasZone", nil)
	b.Set("detailQuest", nil)
	b.Set("atlasQuery", nil)
	b.Set("missingOnly", nil)
}
func resetQuery(b V) {
	b.Set("page", 0)
	b.Set("query", "")
	b.Set("atlasQuery", "")
	b.Get("edit").Do("SetText", "")
	b.Get("clearFind").Do("Hide")
	b.Get("searchHint").Do("Show")
}
func atlasPick(b, t V) {
	if t.Get("pin").Has() {
		p := t.Get("pin")
		if !suite.Get("waypoint").Invoke(Number(p.Get(1)), Number(p.Get(2))/100, Number(p.Get(3))/100).Has() {
			Call("print", L("blocked"))
		}
	} else if t.Get("quest").Has() {
		b.Set("page", 0)
		b.Set("detailQuest", t.Get("quest"))
	} else if t.Get("zone").Has() {
		b.Set("atlasZone", t.Get("zone"))
		b.Set("detailQuest", nil)
		resetQuery(b)
	}
}
func atlasButton(b V, i int) {
	viewing := b.Get("detailQuest").Has() || Call("string.match", b.Get("query"), "^%d+$").Has()
	if i == 2 {
		clearAtlas(b)
		resetQuery(b)
	} else if i == 3 {
		if viewing {
			Call("print", atlas.Get("credit"))
		} else {
			b.Set("missingOnly", !b.Get("missingOnly").Has())
			if !b.Get("atlasZone").Has() && b.Get("query") == Wrap("") {
				b.Set("atlasZone", Call("C_Map.GetBestMapForUnit", "player"))
			}
		}
	} else if viewing {
		b.Set("detailQuest", nil)
		if Call("string.match", b.Get("query"), "^%d+$").Has() {
			resetQuery(b)
		}
	} else if b.Get("atlasZone").Has() {
		b.Set("atlasZone", nil)
		resetQuery(b)
	} else {
		b.Set("atlasZone", Call("C_Map.GetBestMapForUnit", "player"))
		resetQuery(b)
	}
}

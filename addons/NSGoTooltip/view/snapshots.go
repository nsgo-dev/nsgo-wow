package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var lastList V
var revision V
var index V

// Rebuild once per capture. Keep saved counts separate from the live inventory.
func showStock(tip, id V) {
	list := suite.Get("db").Invoke("NSGoRuntime").Get("stocks")
	if list != lastList || revision != suite.Get("stockRevision") {
		index = Table()
		lastList = list
		revision = suite.Get("stockRevision")
		i := 1
		for list.Has() && list.Get(i).Has() {
			source := list.Get(i)
			rows := source.Get("rows")
			j := 1
			for rows.Has() && rows.Get(j).Has() {
				row := rows.Get(j)
				key := row.Get("id")
				if key.Has() && row.Get("count").Has() {
					if !index.Get(key).Has() {
						index.Set(key, Table())
					}
					match := index.Get(key)
					entry := Table()
					entry.Set("src", source)
					entry.Set("qty", row.Get("count"))
					Call("table.insert", match, entry)
				}
				j++
			}
			i++
		}
	}
	if !index.Has() || !index.Get(id).Has() {
		return
	}
	matches := index.Get(id)
	i := 1
	sum := 0.0
	for matches.Get(i).Has() {
		sum = sum + Number(matches.Get(i).Get("qty"))
		i++
	}
	tip.Do("AddDoubleLine", L("snapshots"), Text(sum))
	n := i - 1
	i = 1
	for i <= n && i <= 5 {
		entry := matches.Get(i)
		src := entry.Get("src")
		label := L("bagSource")
		if src.Get("kind") == Wrap("bank") {
			label = L("personal")
		}
		if src.Get("kind") == Wrap("guild") {
			label = L("guild")
		}
		if src.Get("kind") == Wrap("shared") {
			label = L("shared")
		} else {
			label = Cat(label, " · ", src.Get("owner"))
		}
		tip.Do("AddDoubleLine", label, Cat(entry.Get("qty"), "  ·  ", src.Get("date")), 0.70, 0.88, 0.95, 0.88, 0.88, 0.88)
		i++
	}
	if n > 5 {
		tip.Do("AddLine", Format(L("more"), n-5))
	}
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Read the character's own dungeon pool. The game remains responsible
// for role selection, joining, and leaving a queue.
func randomDungeons(b V) {
	labels := Table()
	labels.Set(1, L("joinable"))
	labels.Set(2, L("xpOnly"))
	labels.Set(3, L("showAll"))
	b.Set("filterLabels", labels)
	b.Set("emptyHint", L("openDungeon"))
	if !World.Get("GetNumRandomDungeons").Has() || !World.Get("GetLFGRandomDungeonInfo").Has() || !World.Get("IsLFGDungeonJoinable").Has() {
		return
	}
	safe := suite.Get("safe")
	n := Call("GetNumRandomDungeons")
	if !safe.Invoke(n).Has() || !n.Has() {
		return
	}
	if Number(n) > 0 {
		b.Set("emptyHint", L("noneHere"))
	}
	choice := Number(b.Get("choice"))
	i := 1.0
	for i <= Number(n) {
		id, name := Results2(Call("GetLFGRandomDungeonInfo", i))
		if safe.Invoke(id).Has() && id.Has() && safe.Invoke(name).Has() && name.Has() && suite.Get("matches").Invoke(name, b.Get("query")).Has() {
			available, player, hide := Results3(Call("IsLFGDungeonJoinable", id))
			if safe.Invoke(available).Has() && safe.Invoke(player).Has() && safe.Invoke(hide).Has() && (available.Has() || choice == 3 && (!hide.Has() || player.Has())) {
				info := Table()
				info.Set("dungeon", id)
				info.Set("name", name)
				status := L("locked")
				if available.Has() {
					status = L("joinable")
				} else if player.Has() {
					status = L("partyBlock")
				}
				if World.Get("GetLFGDungeonRewards").Has() {
					_, money, _, xp, _, rewards, _, _ := Results8(Call("GetLFGDungeonRewards", id))
					if safe.Invoke(money).Has() && money.Has() {
						info.Set("gold", money)
					}
					if safe.Invoke(xp).Has() && xp.Has() {
						info.Set("xp", xp)
					}
					if safe.Invoke(rewards).Has() && rewards.Has() {
						info.Set("num", rewards)
					}
				}
				if choice != 2 || numeric(info, "xp") > 0 {
					b.Get("row").Invoke(name, status, info)
					if id == b.Get("openDungeon") {
						if info.Get("gold").Has() {
							b.Get("row").Invoke(L("gold"), suite.Get("coin").Invoke(info.Get("gold")))
						}
						if info.Get("xp").Has() {
							b.Get("row").Invoke(L("experience"), info.Get("xp"))
						}
						j := 1.0
						for j <= numeric(info, "num") && j <= 20 && World.Get("GetLFGDungeonRewardInfo").Has() {
							item, icon, count := Results3(Call("GetLFGDungeonRewardInfo", id, j))
							if safe.Invoke(item).Has() && item.Has() && safe.Invoke(count).Has() && count.Has() {
								b.Get("row").Invoke(item, Cat("× ", count))
								if safe.Invoke(icon).Has() && icon.Has() {
									b.Get("icon").Invoke(icon)
								}
							}
							j++
						}
						if !info.Get("gold").Has() && !info.Get("xp").Has() {
							b.Get("row").Invoke(L("pending"), "")
						}
					}
				}
			}
		}
		i++
	}
	if b.Get("n") != Wrap(0) {
		b.Set("filterHint", L("rewardHint"))
	}
}

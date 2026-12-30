package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("C_ChallengeMode").Has() || !World.Get("C_MythicPlus").Has() {
		return
	}
	row := b.Get("row")
	if mode == "week" || mode == "best" {
		b.Set("emptyHint", L("noWeek"))
		if mode == "best" {
			b.Set("emptyHint", L("noBest"))
		}
		runs := Call("C_MythicPlus.GetRunHistory", false, false)
		i := 1
		if !runs.Has() {
			return
		}
		if mode == "best" {
			winners := Table()
			maps := Table()
			for runs.Get(i).Has() {
				candidate := runs.Get(i)
				id := candidate.Get("mapChallengeModeID")
				if candidate.Get("completed") != Wrap(false) {
					old := winners.Get(id)
					if !old.Has() {
						Call("table.insert", maps, id)
					}
					if !old.Has() || Number(candidate.Get("level")) > Number(old.Get("level")) || candidate.Get("level") == old.Get("level") && Number(candidate.Get("durationSec")) < Number(old.Get("durationSec")) {
						winners.Set(id, candidate)
					}
				}
				i++
			}
			runs = Table()
			i = 1
			for maps.Get(i).Has() {
				runs.Set(i, winners.Get(maps.Get(i)))
				i++
			}
			Call("table.sort", runs, func(a, b V) bool { return Number(a.Get("level")) > Number(b.Get("level")) })
			i = 1
		}
		for runs.Get(i).Has() {
			run := runs.Get(i)
			name, _, seconds := Results3(Call("C_ChallengeMode.GetMapUIInfo", run.Get("mapChallengeModeID")))
			row.Invoke(name, Cat("+", run.Get("level"), "  ", suite.Get("time").Invoke(run.Get("durationSec"))))
			if run.Get("completed") == Wrap(false) {
				b.Get("subtitle").Invoke(L("unfinished"))
			} else if seconds.Has() && Number(seconds) > 0 {
				left := Number(seconds) - Number(run.Get("durationSec"))
				status := L("timed")
				if left < 0 {
					status = L("over")
				}
				b.Get("subtitle").Invoke(Cat(status, "  ·  ", suite.Get("time").Invoke(Call("math.abs", left))))
			}
			i++
		}
		return
	}
	if mode == "key" || !Call("C_ChallengeMode.IsChallengeModeActive").Has() {
		var key V
		if World.Get("C_MythicPlus").Get("GetOwnedKeystoneChallengeMapID").Has() {
			key = Call("C_MythicPlus.GetOwnedKeystoneChallengeMapID")
		}
		if key.Has() && Number(key) > 0 {
			row.Invoke(Call("C_ChallengeMode.GetMapUIInfo", key), Cat("+", Call("C_MythicPlus.GetOwnedKeystoneLevel")))
		}
		if mode == "key" && World.Get("C_ChallengeMode").Get("GetMapTable").Has() {
			pool := Call("C_ChallengeMode.GetMapTable")
			i := 1
			for pool.Has() && pool.Get(i).Has() {
				name, _, limit, icon := Results4(Call("C_ChallengeMode.GetMapUIInfo", pool.Get(i)))
				if name.Has() && limit.Has() && Number(limit) > 0 {
					label := name
					if pool.Get(i) == key {
						label = Wrap(Cat("* ", name))
					}
					row.Invoke(label, Cat(L("pool"), " · ", suite.Get("time").Invoke(limit)))
					if icon.Has() {
						b.Get("icon").Invoke(icon)
					}
				}
				i++
			}
		}
		return
	}
	id := Call("C_ChallengeMode.GetActiveChallengeMapID")
	if !id.Has() {
		return
	}
	row.Invoke(Call("C_ChallengeMode.GetMapUIInfo", id), Cat("+", Call("C_ChallengeMode.GetActiveKeystoneInfo")))
	limit := Nth(3, Call("C_ChallengeMode.GetMapUIInfo", id))
	if limit.Has() {
		row.Invoke(L("limit"), suite.Get("time").Invoke(limit))
	}
	var left V
	if World.Get("GetWorldElapsedTime").Has() {
		elapsed := Nth(2, Call("GetWorldElapsedTime", 1))
		if elapsed.Has() {
			row.Invoke(L("elapsed"), suite.Get("time").Invoke(elapsed))
			if limit.Has() {
				left = Wrap(Number(limit) - Number(elapsed))
			}
		}
	}
	deaths := Call("C_ChallengeMode.GetDeathCount")
	if deaths.Has() {
		row.Invoke(L("deaths"), deaths)
		row.Invoke(L("lost"), suite.Get("time").Invoke(Nth(2, Call("C_ChallengeMode.GetDeathCount"))))
	}
	affixes := Nth(2, Call("C_ChallengeMode.GetActiveKeystoneInfo"))
	i := 1
	for affixes.Has() && affixes.Get(i).Has() {
		row.Invoke(Call("C_ChallengeMode.GetAffixInfo", affixes.Get(i)), "")
		i++
	}
	if left.Has() {
		title := L("remain")
		if Number(left) < 0 {
			title = L("over")
		}
		row.Invoke(title, suite.Get("time").Invoke(left))
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Tick", 1)
	Private.Set("Switch", func(b V, mode string) {
		b.Set("tick", nil)
		if mode == "active" {
			b.Set("tick", 1)
		}
	})
}

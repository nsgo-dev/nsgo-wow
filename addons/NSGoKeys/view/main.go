package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func render(b V, mode string) {
	if !World.Get("C_ChallengeMode").Has() || !World.Get("C_MythicPlus").Has() {
		return
	}
	row := b.Get("row")
	if mode == "week" {
		runs := Call("C_MythicPlus.GetRunHistory", false, false)
		i := 1
		for runs.Get(i).Has() {
			run := runs.Get(i)
			row.Invoke(Call("C_ChallengeMode.GetMapUIInfo", run.Get("mapChallengeModeID")), Cat("+", run.Get("level"), "  ", suite.Get("time").Invoke(run.Get("durationSec"))))
			i++
		}
		return
	}
	if mode == "key" || !Call("C_ChallengeMode.IsChallengeModeActive").Has() {
		key := Call("C_MythicPlus.GetOwnedKeystoneChallengeMapID")
		if key.Has() && Number(key) > 0 {
			row.Invoke(Call("C_ChallengeMode.GetMapUIInfo", key), Cat("+", Call("C_MythicPlus.GetOwnedKeystoneLevel")))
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
	if World.Get("GetWorldElapsedTime").Has() {
		elapsed := Nth(2, Call("GetWorldElapsedTime", 1))
		if elapsed.Has() {
			row.Invoke(L("elapsed"), suite.Get("time").Invoke(elapsed))
		}
	}
	deaths := Call("C_ChallengeMode.GetDeathCount")
	if deaths.Has() {
		row.Invoke(L("deaths"), deaths)
		row.Invoke(L("lost"), suite.Get("time").Invoke(Nth(2, Call("C_ChallengeMode.GetDeathCount"))))
	}
	affixes := Nth(2, Call("C_ChallengeMode.GetActiveKeystoneInfo"))
	i := 1
	for affixes.Get(i).Has() {
		row.Invoke(Call("C_ChallengeMode.GetAffixInfo", affixes.Get(i)), "")
		i++
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Tick", 1)
}

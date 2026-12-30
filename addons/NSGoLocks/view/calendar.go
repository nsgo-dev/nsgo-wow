package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func resetSpan(seconds V) string {
	return Format(L("timeLeft"), Call("math.floor", Number(seconds)/3600), Call("math.fmod", Call("math.floor", Number(seconds)/60), 60))
}
func calendar(b V) {
	labels := Table()
	labels.Set(1, L("both"))
	labels.Set(2, L("today"))
	labels.Set(3, L("worldBoss"))
	b.Set("filterLabels", labels)
	b.Set("emptyHint", L("noTimers"))
	api := World.Get("C_DateAndTime")
	choice := Number(b.Get("choice"))
	if api.Has() && choice != 3 {
		if api.Get("GetSecondsUntilDailyReset").Has() {
			clockRow(b, L("daily"), Call("C_DateAndTime.GetSecondsUntilDailyReset"))
		}
		if api.Get("GetSecondsUntilWeeklyReset").Has() {
			clockRow(b, L("weekly"), Call("C_DateAndTime.GetSecondsUntilWeeklyReset"))
		}
	}
	if !World.Get("GetNumSavedWorldBosses").Has() || !World.Get("GetSavedWorldBossInfo").Has() {
		return
	}
	i := 1.0
	n := Number(Call("GetNumSavedWorldBosses"))
	for i <= n {
		name, _, seconds := Results3(Call("GetSavedWorldBossInfo", i))
		if name.Has() {
			clockRow(b, Text(name), seconds)
		}
		i++
	}
}
func clockRow(b V, name string, seconds V) {
	suite := World.Get("NSGoWoW")
	if !suite.Get("safe").Invoke(seconds).Has() || !seconds.Has() || Number(seconds) < 0 || (b.Get("choice") == Wrap(2) && Number(seconds) > 86400) || !suite.Get("matches").Invoke(name, b.Get("query")).Has() {
		return
	}
	b.Get("row").Invoke(name, resetSpan(seconds))
}

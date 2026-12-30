package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Manual snapshots only. Record a given character once and keep the latest
// 100 captures in most recently updated order for each module.
func captureAccount(key string, data V) bool {
	if !data.Has() || !World.Get("GetRealmName").Has() || Call("InCombatLockdown").Has() {
		return false
	}
	name := Call("UnitName", "player")
	realm := Call("GetRealmName")
	if !safe(name) || !safe(realm) || !name.Has() || !realm.Has() || realm == Wrap("") {
		return false
	}
	owner := Cat(name, "-", realm)
	db := settings("NSGoRuntime")
	if !db.Get(key).Has() {
		db.Set(key, Table())
	}
	rows := db.Get(key)
	i := 1
	for rows.Get(i).Has() {
		if rows.Get(i).Get("owner") == Wrap(owner) {
			Call("table.remove", rows, i)
			break
		}
		i++
	}
	data.Set("owner", owner)
	data.Set("date", Call("date", "%m-%d %H:%M"))
	Call("table.insert", rows, 1, data)
	rows.Set(101, nil)
	return true
}
func clearAccountView(b V) {
	b.Set("archivePage", nil)
	b.Set("archiveError", nil)
	b.Set("eraseTime", nil)
}
func accountAction(b V, k int, data V) {
	b.Set("page", 0)
	b.Set("archiveError", nil)
	if k != 3 {
		b.Set("eraseTime", nil)
	}
	if k == 1 {
		b.Set("archivePage", !b.Get("archivePage").Has())
		return
	}
	if k == 2 {
		if captureAccount(Text(b.Get("owner")), data) {
			b.Set("archivePage", true)
		} else {
			b.Set("archiveError", true)
		}
		return
	}
	if k == 3 && b.Get("archivePage").Has() {
		now := Number(Call("GetTime"))
		if b.Get("eraseTime").Has() && now <= Number(b.Get("eraseTime")) {
			settings("NSGoRuntime").Set(b.Get("owner"), nil)
			b.Set("eraseTime", nil)
		} else {
			b.Set("eraseTime", now+5)
		}
	}
}
func accountControls(b V, note string) bool {
	back := localText("View alts", "跨角色查询", "跨角色查詢")
	save := localText("Save current", "记录当前角色", "記錄目前角色")
	var erase V
	if b.Get("archivePage").Has() {
		back = localText("Back", "返回", "返回")
		erase = Wrap(localText("Clear records", "清空全部快照", "清空全部快照"))
		if b.Get("eraseTime").Has() && Number(Call("GetTime")) <= Number(b.Get("eraseTime")) {
			erase = Wrap(localText("Confirm (5s)", "5 秒内确认", "5 秒內確認"))
		}
		b.Set("emptyHint", localText("No saved snapshots.", "尚未保存快照。", "尚未儲存快照。"))
	}
	if b.Get("archiveError").Has() {
		note = localText("No readable data. Snapshot unchanged.", "未读到完整数据，保留原记录。", "未讀到完整資料，保留原紀錄。")
	}
	b.Get("controls").Invoke(back, save, erase, note)
	return b.Get("archivePage").Has()
}

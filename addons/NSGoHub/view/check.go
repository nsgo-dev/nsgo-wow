package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// An explicit out-of-combat smoke test. Only default, read-only views
// are opened. Do not select modes or take over an existing tool.
func checkSuite() {
	if Call("InCombatLockdown").Has() {
		Call("print", L("combat"))
		return
	}
	suite := World.Get("NSGoWoW")
	report := Table()
	failed := Table()
	total := Number(catalog.Get("count")) + 1
	registered := 0
	opened := 0
	skipped := 0
	errors := 0
	i := 0.0
	for i < total {
		id := Wrap(Name)
		if i > 0 {
			id = catalog.Get(Text(i))
		}
		meta := registry.Get(id)
		key := Cat("NSGOWOW_", Call("string.upper", id))
		valid := meta.Has() && meta.Get("execute").Has() && World.Get("SlashCmdList").Get(key) == meta.Get("execute")
		if valid {
			registered++
			if meta.Get("mode1").Has() {
				windows := suite.Get("windows")
				if windows.Has() && windows.Get(id).Has() {
					skipped++
				} else {
					suite.Set("auditing", true)
					ok, reason := Results2(Call("pcall", meta.Get("execute"), ""))
					suite.Set("auditing", nil)
					windows = suite.Get("windows")
					valid = ok.Has() && windows.Has() && windows.Get(id).Has() && windows.Get(id).Do("IsShown").Has() && windows.Get(id).Get("mode") == meta.Get("mode1")
					if !ok.Has() && suite.Get("safe").Invoke(reason).Has() {
						Call("print", Cat(id, "  ", reason))
					}
					if windows.Has() && windows.Get(id).Has() {
						closed := Call("pcall", meta.Get("execute"), "hide")
						valid = valid && closed.Has() && !windows.Get(id).Has()
					}
					if valid {
						opened++
					}
				}
			}
		}
		if !valid {
			errors++
			failed.Set(errors, id)
			Call("print", Cat("|cffff9070NSGo  ×  ", id, "|r"))
		}
		i++
	}
	report.Set("registered", registered)
	report.Set("total", total)
	report.Set("opened", opened)
	report.Set("skipped", skipped)
	report.Set("errors", errors)
	report.Set("failed", failed)
	report.Set("time", Call("date", "%Y-%m-%d %H:%M:%S"))
	report.Set("version", registry.Get(Name).Get("version"))
	suite.Get("db").Invoke("NSGoRuntime").Set("lastCheck", report)
	Call("print", Format(L("checkResult"), registered, total, opened, skipped, errors))
}

// Exercise view rendering and cleanup without clicking rows, switching
// recording, or replacing windows already in use. Counts include hints.
func auditModes() {
	if Call("InCombatLockdown").Has() {
		Call("print", L("combat"))
		return
	}
	suite := World.Get("NSGoWoW")
	report := Table()
	rows := Table()
	rendered := 0
	empty := 0
	skipped := 0
	failed := 0
	i := 1.0
	for i <= Number(catalog.Get("count")) {
		id := catalog.Get(Text(i))
		meta := registry.Get(id)
		j := 1
		for meta.Has() && meta.Get(Cat("mode", j)).Has() {
			mode := meta.Get(Cat("mode", j))
			key := Cat(id, ".", mode)
			windows := suite.Get("windows")
			if mode == Wrap("on") || mode == Wrap("off") || windows.Has() && windows.Get(id).Has() {
				skipped++
				rows.Set(key, -2)
			} else {
				suite.Set("auditing", true)
				ok, reason := Results2(Call("pcall", meta.Get("execute"), mode))
				suite.Set("auditing", nil)
				windows = suite.Get("windows")
				n := -1.0
				if windows.Has() && windows.Get(id).Has() {
					b := windows.Get(id)
					if ok.Has() && b.Do("IsShown").Has() && b.Get("mode") == mode {
						n = Number(b.Get("n"))
					}
					closed := Call("pcall", meta.Get("execute"), "hide")
					if !closed.Has() || windows.Get(id).Has() {
						n = -1
					}
				}
				rows.Set(key, n)
				if n < 0 {
					failed++
					Call("print", Cat("|cffff9070NSGo × ", key, "|r"))
					if !ok.Has() && suite.Get("safe").Invoke(reason).Has() {
						Call("print", reason)
					}
				} else {
					rendered++
					if n == 0 {
						empty++
					}
				}
			}
			j++
		}
		i++
	}
	report.Set("rendered", rendered)
	report.Set("empty", empty)
	report.Set("skipped", skipped)
	report.Set("errors", failed)
	report.Set("rows", rows)
	report.Set("version", registry.Get(Name).Get("version"))
	report.Set("time", Call("date", "%Y-%m-%d %H:%M:%S"))
	suite.Get("db").Invoke("NSGoRuntime").Set("lastAudit", report)
	Call("print", Format(L("auditResult"), rendered, empty, skipped, failed))
}

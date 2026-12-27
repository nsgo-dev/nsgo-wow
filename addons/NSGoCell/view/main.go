package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var cfg = Config()
var db V
var root V
var preview V
var slots = Table()
var headers = Table()
var units = Table()
var modifiers = Table()
var roles = Table()
var states = Table()
var events V
var masks = Table()
var scheduled bool
var redraw bool
var active = 0.0

func safe(x V) V {
	if World.Get("issecretvalue").Has() && Call("issecretvalue", x).Has() {
		return Wrap(nil)
	}
	return x
}
func execute(arg string) { World.Get("NSGoWoW").Get("registry").Get(Name).Get("execute").Invoke(arg) }
func initSettings() {
	if db.Has() {
		return
	}
	key := Cat(Name, "DB")
	db = World.Get(key)
	if !db.Has() {
		db = Table()
		World.Set(key, db)
	}
	if !db.Get("bindings").Has() {
		db.Set("bindings", Table())
	}
	if !db.Get("scale").Has() {
		db.Set("scale", 1)
	}
	if !db.Get("x").Has() {
		db.Set("x", 34)
		db.Set("y", -230)
	}
	if Text(db.Get("power")) == "nil" {
		db.Set("power", true)
	}
	if Text(db.Get("percent")) == "nil" {
		db.Set("percent", true)
	}
}
func info(arg string) {
	if arg == "mem" {
		if !World.Get("UpdateAddOnMemoryUsage").Has() || !World.Get("GetAddOnMemoryUsage").Has() {
			Call("print", L("noMemory"))
			return
		}
		Call("UpdateAddOnMemoryUsage")
		opt := 0.0
		if preview.Has() {
			opt = Number(Call("GetAddOnMemoryUsage", Cat(Name, "_Options")))
		}
		Call("print", Format(L("memory"), Call("GetAddOnMemoryUsage", Name), opt, Call("GetAddOnMemoryUsage", "NSGoRuntime")))
		return
	}
	Call("print", L("help"))
	Call("print", L("settings"))
	Call("print", Cat("/nscell columns   ", L("columns"), "  8 / 4 / 2"))
	Call("print", L("bindHelp"))
}
func bind(arg string) bool {
	bindings := db.Get("bindings")
	if arg == "bind" {
		i := 1
		for i <= 6 {
			key := modifiers.Get(i)
			if bindings.Get(key).Has() {
				Call("print", Cat(key, "    ", bindings.Get(key)))
			}
			i++
		}
		Call("print", L("example"))
		return false
	}
	key := Call("string.match", arg, "^bind%s+(%a+[12])%s+%d+$")
	if !key.Has() || !modifiers.Get(key).Has() {
		Call("print", L("usage"))
		return false
	}
	id := Number(Call("string.match", arg, "(%d+)$"))
	if id == 0 {
		bindings.Set(key, nil)
		Call("print", Cat(L("cleared"), key))
	} else if id > 2147483647 || !Call("C_Spell.GetSpellName", id).Has() {
		Call("print", L("spellMissing"))
		return false
	} else {
		bindings.Set(key, id)
		Call("print", Cat(key, "    ", Call("C_Spell.GetSpellName", id)))
	}
	return true
}
func configure(arg string) bool {
	if arg == "layout" {
		return true
	}
	if arg == "" {
		db.Set("hidden", !db.Get("hidden").Has())
	} else if arg == "lock" || arg == "sort" || arg == "power" || arg == "percent" {
		db.Set(arg, !db.Get(arg).Has())
		if db.Get(arg).Has() {
			Call("print", Cat("NSGo Cell  ", arg, L("enabled")))
		} else {
			Call("print", Cat("NSGo Cell  ", arg, L("disabled")))
		}
	} else if arg == "columns" {
		limit := 4.0
		if db.Get("columns") == Wrap(4) {
			limit = 2
		} else if db.Get("columns") == Wrap(2) {
			limit = 8
		}
		db.Set("columns", limit)
		Call("print", Cat("NSGo Cell   ", L("columns"), "   ", limit))
	} else if arg == "reset" {
		db.Set("columns", nil)
		db.Set("x", 34)
		db.Set("y", -230)
		db.Set("width", nil)
		db.Set("height", nil)
		db.Set("gap", nil)
		db.Set("lock", false)
		db.Set("hidden", false)
		db.Set("scale", 1)
	} else if arg == "large" {
		db.Set("scale", 1.15)
	} else if arg == "small" {
		db.Set("scale", 0.85)
	} else if arg == "normal" {
		db.Set("scale", 1)
	} else {
		return bind(arg)
	}
	return true
}
func show(arg string) {
	if arg == "live" {
		if preview.Has() {
			preview.Invoke(0)
		}
		return
	}
	if !preview.Has() {
		opt := Cat(Name, "_Options")
		if !World.Get(opt).Has() {
			Call("C_AddOns.LoadAddOn", opt)
		}
		if !World.Get(opt).Has() {
			Call("print", L("noPreview"))
			return
		}
		preview = World.Get(opt).Invoke(createCell, label, tool, execute, db)
	}
	if arg == "test" {
		arg = "20"
	}
	preview.Invoke(Number(arg))
}
func action(kind, arg string) {
	if kind == "info" {
		info(arg)
		return
	}
	initSettings()
	if kind == "preview" {
		show(arg)
		return
	}
	if kind == "roster" {
		redraw = true
		schedule()
		return
	}
	if configure(arg) {
		draw()
		if preview.Has() {
			preview.Invoke(-1)
		}
	}
}
func main() {
	Private.Set("Action", action)
	roles.Set("TANK", L("tank"))
	roles.Set("HEALER", L("heal"))
	roles.Set("DAMAGER", L("damage"))
	states.Set("ready", L("ready"))
	states.Set("waiting", L("waiting"))
	states.Set("notready", L("notReady"))
	i := 1
	for i <= 6 {
		mod := "shift"
		if i > 4 {
			mod = "alt"
		} else if i > 2 {
			mod = "ctrl"
		}
		key := Cat(mod, (i-1)%2+1)
		modifiers.Set(i, key)
		modifiers.Set(key, mod)
		i++
	}
	events = Call("CreateFrame", "Frame")
	events.Do("SetScript", "OnEvent", onEvent)
	masks.Set("UNIT_AURA", 5)
	unitEvent("UNIT_HEALTH")
	unitEvent("UNIT_MAXHEALTH")
	unitEvent("UNIT_POWER_UPDATE")
	unitEvent("UNIT_MAXPOWER")
	unitEvent("UNIT_DISPLAYPOWER")
	unitEvent("UNIT_CONNECTION")
	unitEvent("UNIT_FLAGS")
	unitEvent("UNIT_NAME_UPDATE")
	unitEvent("UNIT_THREAT_SITUATION_UPDATE")
	masks.Set("UNIT_HEALTH", 1)
	masks.Set("UNIT_POWER_UPDATE", 2)
	events.Do("RegisterEvent", "PLAYER_TARGET_CHANGED")
	events.Do("RegisterEvent", "RAID_TARGET_UPDATE")
	events.Do("RegisterEvent", "READY_CHECK")
	events.Do("RegisterEvent", "READY_CHECK_CONFIRM")
	events.Do("RegisterEvent", "READY_CHECK_FINISHED")
	events.Do("RegisterEvent", "PARTY_LEADER_CHANGED")
	events.Do("RegisterEvent", "PLAYER_ALIVE")
	events.Do("RegisterEvent", "PLAYER_UNGHOST")
	events.Do("RegisterEvent", "PLAYER_DEAD")
}

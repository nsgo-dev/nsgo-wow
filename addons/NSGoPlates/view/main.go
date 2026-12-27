package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

var events V
var units = Table()
var labels = Table()

func update(unit V) {
	label := units.Get(unit)
	if label.Has() {
		label.Do("SetFormattedText", "%.0f%%", Call("UnitHealthPercent", unit, true, World.Get("CurveConstants").Get("ScaleTo100")))
	}
}
func detach(unit V) {
	if units.Get(unit).Has() {
		units.Get(unit).Do("Hide")
		units.Set(unit, nil)
	}
}
func attach(unit V) {
	plate := Call("C_NamePlate.GetNamePlateForUnit", unit)
	if !plate.Has() || plate.Do("IsForbidden").Has() {
		return
	}
	if !labels.Get(plate).Has() {
		l := plate.Do("CreateFontString", nil, "OVERLAY", "GameFontHighlightSmall")
		l.Do("SetPoint", "BOTTOM", plate, "TOP", 0, 1)
		labels.Set(plate, l)
	}
	units.Set(unit, labels.Get(plate))
	update(unit)
	labels.Get(plate).Do("Show")
}
func event(self V, kind string, unit V) {
	if !suite.Get("safe").Invoke(unit).Has() {
		return
	}
	if kind == "NAME_PLATE_UNIT_ADDED" {
		attach(unit)
	} else if kind == "NAME_PLATE_UNIT_REMOVED" {
		detach(unit)
	} else {
		update(unit)
	}
}
func configure(enabled bool) {
	if !World.Get("C_NamePlate").Has() || !World.Get("UnitHealthPercent").Has() || !World.Get("CurveConstants").Has() {
		return
	}
	if enabled && !events.Has() {
		events = Call("CreateFrame", "Frame")
		events.Do("SetScript", "OnEvent", event)
	}
	if events.Has() {
		events.Do("UnregisterAllEvents")
		if enabled {
			events.Do("RegisterEvent", "NAME_PLATE_UNIT_ADDED")
			events.Do("RegisterEvent", "NAME_PLATE_UNIT_REMOVED")
			events.Do("RegisterEvent", "UNIT_HEALTH")
			events.Do("RegisterEvent", "UNIT_MAXHEALTH")
		}
		i := 1
		for i <= 60 {
			token := Wrap(Cat("nameplate", i))
			detach(token)
			if enabled && Call("UnitExists", token).Has() {
				attach(token)
			}
			i++
		}
	}
}
func render(b V, mode string) {
	db := suite.Get("db").Invoke(Name)
	if (mode == "on" || mode == "off") && db.Get("enabled").Has() != (mode == "on") && !Call("InCombatLockdown").Has() {
		db.Set("enabled", mode == "on")
		configure(mode == "on")
	}
	state := L("off")
	if db.Get("enabled").Has() {
		state = L("on")
	}
	b.Get("row").Invoke(L("hp"), state)
	if World.Get("C_NamePlate").Has() {
		plates := Call("C_NamePlate.GetNamePlates")
		n := 0
		for plates.Get(n + 1).Has() {
			n++
		}
		b.Get("row").Invoke(L("count"), n)
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Signal", func(task string) {
		if World.Get(Cat(Name, "DB")).Has() && World.Get(Cat(Name, "DB")).Get("enabled").Has() {
			configure(true)
		}
	})
}

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

var events V
var units = Table()
var labels = Table()

var theme = "teal"
var skinned bool

func style(l V) {
	if !skinned {
		l.Do("SetTextColor", 1, 1, 1)
	} else if theme == "violet" {
		l.Do("SetTextColor", 0.8, 0.69, 1)
	} else if theme == "gold" {
		l.Do("SetTextColor", 1, 0.82, 0.44)
	} else {
		l.Do("SetTextColor", 0.47, 0.91, 0.84)
	}
}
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

		labels.Set(plate, l)
	}
	l := labels.Get(plate)
	db := suite.Get("db").Invoke(Name)
	l.Do("ClearAllPoints")
	if db.Get("below").Has() {
		l.Do("SetPoint", "TOP", plate, "BOTTOM", 0, -1)
	} else {
		l.Do("SetPoint", "BOTTOM", plate, "TOP", 0, 1)
	}
	size := 11.0
	if db.Get("size").Has() {
		size = Number(db.Get("size"))
	}
	font := l.Do("GetFont")
	if font.Has() {
		l.Do("SetFont", font, size, "OUTLINE")
	}
	style(l)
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
	if mode == "style" {
		size := 11.0
		if db.Get("size").Has() {
			size = Number(db.Get("size"))
		}
		place := L("above")
		if db.Get("below").Has() {
			place = L("below")
		}
		b.Get("row").Invoke(L("scale"), size, "size")
		b.Get("row").Invoke(L("place"), place, "below")
	}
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
	suite.Set("plateTheme", func(key string, enabled bool) {
		theme = key
		skinned = enabled
		i := 1
		for i <= 60 {
			label := units.Get(Cat("nameplate", i))
			if label.Has() {
				style(label)
			}
			i++
		}
	})
	Private.Set("Render", render)
	Private.Set("Pick", func(key string) {
		if Call("InCombatLockdown").Has() {
			return
		}
		db := suite.Get("db").Invoke(Name)
		if key == "size" {
			size := 13.0
			if db.Get("size").Has() {
				size = Number(db.Get("size")) + 2
			}
			if size > 15 {
				size = 11
			}
			db.Set("size", size)
		} else if key == "below" {
			db.Set("below", !db.Get("below").Has())
		}
		if db.Get("enabled").Has() {
			configure(true)
		}
	})
	Private.Set("Signal", func(task string) {
		if World.Get(Cat(Name, "DB")).Has() && World.Get(Cat(Name, "DB")).Get("enabled").Has() {
			configure(true)
		}
	})
}

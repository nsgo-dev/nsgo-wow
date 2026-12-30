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

// Team and class indicators only use public values. The percentage is
// passed directly to the font string even when its numeric value is hidden.
func decorate(unit V) {
	l := units.Get(unit)
	if !l.Has() {
		return
	}
	db := suite.Get("db").Invoke(Name)
	safe := suite.Get("safe")
	style(l)
	if db.Get("class").Has() && World.Get("UnitIsPlayer").Has() && World.Get("RAID_CLASS_COLORS").Has() {
		player := Call("UnitIsPlayer", unit)
		if safe.Invoke(player).Has() && player.Has() {
			class := Nth(2, Call("UnitClass", unit))
			if safe.Invoke(class).Has() && class.Has() {
				color := World.Get("RAID_CLASS_COLORS").Get(class)
				if color.Has() {
					l.Do("SetTextColor", color.Get("r"), color.Get("g"), color.Get("b"))
				}
			}
		}
	}
	if db.Get("target").Has() && World.Get("UnitIsUnit").Has() {
		match := Call("UnitIsUnit", unit, "target")
		if safe.Invoke(match).Has() && match.Has() {
			l.Do("SetTextColor", 1, 0.82, 0.23)
			l.Do("SetFormattedText", ">  %.0f%%  <", Call("UnitHealthPercent", unit, true, World.Get("CurveConstants").Get("ScaleTo100")))
			highlighted.Set(unit, true)
			return
		}
	}
	highlighted.Set(unit, nil)
	update(unit)
}

var highlighted = Table()

func update(unit V) {
	label := units.Get(unit)
	if label.Has() {
		pattern := "%.0f%%"
		if highlighted.Get(unit).Has() {
			pattern = ">  %.0f%%  <"
		}
		label.Do("SetFormattedText", pattern, Call("UnitHealthPercent", unit, true, World.Get("CurveConstants").Get("ScaleTo100")))
	}
}
func detach(unit V) {
	if units.Get(unit).Has() {
		units.Get(unit).Do("Hide")
		units.Set(unit, nil)
		highlighted.Set(unit, nil)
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
	units.Set(unit, labels.Get(plate))
	decorate(unit)
	labels.Get(plate).Do("Show")
}
func event(self V, kind string, unit V) {
	if kind == "PLAYER_TARGET_CHANGED" {
		i := 1
		for i <= 60 {
			decorate(Wrap(Cat("nameplate", i)))
			i++
		}
		return
	}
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
			if suite.Get("db").Invoke(Name).Get("target").Has() {
				events.Do("RegisterEvent", "PLAYER_TARGET_CHANGED")
			}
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
		focus := L("off")
		tint := L("off")
		if db.Get("target").Has() {
			focus = L("on")
		}
		if db.Get("class").Has() {
			tint = L("on")
		}
		b.Get("row").Invoke(L("target"), focus, "target")
		b.Get("row").Invoke(L("classTint"), tint, "class")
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
				decorate(Wrap(Cat("nameplate", i)))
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
		} else if key == "below" || key == "target" || key == "class" {
			db.Set(key, !db.Get(key).Has())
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

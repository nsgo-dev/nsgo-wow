package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var suite = World.Get("NSGoWoW")

func show(b V, unit string) {
	if !Call("UnitExists", unit).Has() {
		return
	}
	spell, _, icon, _, finish, _, _, locked := Results8(Call("UnitCastingInfo", unit))
	channel := suite.Get("safe").Invoke(spell).Has() && !spell.Has()
	choice := Number(b.Get("choice"))
	if channel && choice == 2 || !channel && choice == 3 {
		return
	}

	tag := L("cast")
	if channel {
		if !World.Get("UnitChannelInfo").Has() {
			return
		}
		name, _, texture, _, end, _, immune, _ := Results8(Call("UnitChannelInfo", unit))
		spell = name
		if suite.Get("safe").Invoke(spell).Has() && !spell.Has() {
			return
		}
		tag = L("channel")
		finish = end
		locked = immune
		icon = texture
	}
	if suite.Get("safe").Invoke(locked).Has() && Text(locked) != "nil" {
		tag = L("can")
		if locked.Has() {
			tag = L("cannot")
		}
	}
	if suite.Get("safe").Invoke(finish).Has() && finish.Has() {
		tag = Format("%s %.1f", tag, Call("math.max", 0, Number(finish)/1000-Number(Call("GetTime"))))
	}
	b.Get("row").Invoke(spell, Cat(unit, "  ", tag))
	if suite.Get("safe").Invoke(icon).Has() {
		b.Get("icon").Invoke(icon)
	}
}
func render(b V, mode string) {
	if !World.Get("UnitCastingInfo").Has() {
		return
	}
	if mode == "units" {
		show(b, "player")
		show(b, "target")
		show(b, "focus")
		return
	}
	limit := 5.0
	if mode == "party" {
		show(b, "player")
		limit = 4
	} else if mode == "raid" {
		limit = Number(Call("math.min", 40, Call("GetNumGroupMembers")))
	}
	i := 1.0
	for i <= limit {
		show(b, Cat(mode, i))
		i++
	}
}
func main() { Private.Set("Render", render); Private.Set("Tick", 0.2) }

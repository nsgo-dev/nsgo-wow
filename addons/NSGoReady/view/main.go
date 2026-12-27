package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var ready int
var no int
var waiting int
var missing V

func report(kind, arg string) {
	if kind == "start" {
		if !Call("IsInGroup").Has() || (!Call("UnitIsGroupLeader", "player").Has() && !Call("UnitIsGroupAssistant", "player").Has()) {
			Call("print", L("leader"))
			return
		}
		if World.Get("DoReadyCheck").Has() {
			Call("DoReadyCheck")
		} else if World.Get("C_PartyInfo").Has() && World.Get("C_PartyInfo").Get("DoReadyCheck").Has() {
			Call("C_PartyInfo.DoReadyCheck")
		} else {
			Call("print", L("unsupported"))
		}
		return
	}
	if kind == "missing" && missing.Has() {
		if !missing.Get(1).Has() {
			Call("print", L("clear"))
			return
		}
		j := 1
		for missing.Get(j).Has() {
			Call("print", missing.Get(j))
			j++
		}
		return
	}
	if kind == "summary" {
		Call("print", Format(L("summary"), ready, no, waiting))
		return
	}
	n := Number(Call("math.max", 1, Call("GetNumGroupMembers")))
	raid := Call("IsInRaid").Has()
	tanks := 0
	heals := 0
	damage := 0
	if kind == "snapshot" || kind == "missing" {
		missing = Table()
	}
	ready = 0
	no = 0
	waiting = 0
	i := 1.0
	for i <= n {
		unit := "player"
		if raid {
			unit = Cat("raid", i)
		} else if i > 1 {
			unit = Cat("party", i-1)
		}
		if kind == "report" {
			role := Call("UnitGroupRolesAssigned", unit)
			if !World.Get("issecretvalue").Has() || !Call("issecretvalue", role).Has() {
				if Text(role) == "TANK" {
					tanks++
				} else if Text(role) == "HEALER" {
					heals++
				} else if Text(role) == "DAMAGER" {
					damage++
				}
			}
		}
		status := Call("GetReadyCheckStatus", unit)
		if !World.Get("issecretvalue").Has() || !Call("issecretvalue", status).Has() {
			if kind == "snapshot" || kind == "missing" {
				connected := Call("UnitIsConnected", unit)
				player := Call("UnitName", unit)
				safe := World.Get("NSGoWoW").Get("safe")
				if safe.Invoke(player).Has() && player.Has() && safe.Invoke(connected).Has() && (!connected.Has() || Text(status) == "notready" || Text(status) == "waiting") {
					label := L("absent")
					if connected.Has() && Text(status) == "waiting" {
						label = L("pending")
					}
					Call("table.insert", missing, Cat(label, "  ·  ", player))
				}
			}
			if Text(status) == "ready" {
				ready++
			} else if Text(status) == "notready" {
				no++
			} else if Text(status) == "waiting" {
				waiting++
			}
		}
		i++
	}
	if kind == "missing" {
		report("missing", "")
		missing = Wrap(nil)
		return
	}
	if kind == "report" {
		Call("print", Format(L("roles"), n, tanks, heals, damage, ready, waiting))
	}
}
func main() { Private.Set("Action", report) }

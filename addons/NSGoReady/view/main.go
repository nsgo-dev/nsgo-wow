package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var ready int
var no int
var waiting int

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
	if kind == "summary" {
		Call("print", Format(L("summary"), ready, no, waiting))
		return
	}
	n := Number(Call("math.max", 1, Call("GetNumGroupMembers")))
	raid := Call("IsInRaid").Has()
	tanks := 0
	heals := 0
	damage := 0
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
	if kind == "report" {
		Call("print", Format(L("roles"), n, tanks, heals, damage, ready, waiting))
	}
}
func main() { Private.Set("Action", report) }

package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Compact mode preserves the active query and page. Reflow the same
// content on expansion, including controls changed by live events.
func changeSize(b V) {
	if b.Get("secureRows").Has() && Call("InCombatLockdown").Has() {
		return
	}
	cancelAction(b)
	hideDetail(b)
	if b.Get("collapsed").Has() {
		b.Set("collapsed", nil)
		b.Get("compact").Get("label").Do("SetText", "-")
		if b.Get("atlasView").Has() && b.Get("atlasView").Get("active").Has() {
			b.Get("atlasView").Do("Show")
		}
	} else {
		hideModel(b)
		b.Set("collapsed", true)
		b.Get("edit").Do("ClearFocus")
		if b.Get("atlasView").Has() {
			b.Get("atlasView").Do("Hide")
		}
		b.Get("compact").Get("label").Do("SetText", "+")
	}
	present(b)
}
func expand(b V) {
	if b.Get("collapsed").Has() {
		changeSize(b)
	}
}
func placeBoard(b, id V) {
	db := World.Get(Cat(id, "DB"))
	b.Do("ClearAllPoints")
	if db.Has() && db.Get("panelX").Has() && db.Get("panelY").Has() {
		b.Do("SetPoint", "TOPLEFT", World.Get("UIParent"), "BOTTOMLEFT", db.Get("panelX"), db.Get("panelY"))
	} else {
		b.Do("SetPoint", "CENTER", b.Get("offset"), -Number(b.Get("offset")))
	}
}

// Blizzard windows can still report their old visibility during the
// opening/closing event. Recheck on the next frame without reopening a
// closed tool or redirecting a callback to a different panel owner.
func settleScene(id, b V) {
	if World.Get("C_Timer").Has() && World.Get("C_Timer").Get("After").Has() {
		Call("C_Timer.After", 0, func() {
			if windows.Has() && windows.Get(id) == b && b.Get("owner") == id && b.Do("IsShown").Has() {
				refreshBoard(b)
			}
		})
	}
}

// Only close a window that this scene opened. A slash command or manual
// close ends that ownership, even when the same frame is reused.
func scene(meta, impl V, kind string) {
	launcher(meta, kind)
	id := meta.Get("id")
	if windows.Has() && windows.Get(id).Has() {
		b := windows.Get(id)
		if kind == "depart" && b.Get("automatic").Has() {
			b.Do("Hide")
		} else {
			settleScene(id, b)
		}
		return
	}
	db := World.Get(Cat(id, "DB"))
	if kind != "arrive" || !db.Has() || !db.Get("autoOpen").Has() || !meta.Get("scene").Has() || Call("InCombatLockdown").Has() {
		return
	}
	openBoard(meta, impl, Text(meta.Get("scene")))
	if windows.Has() && windows.Get(id).Has() {
		b := windows.Get(id)
		b.Set("automatic", true)
		settleScene(id, b)
		if !db.Get("panelX").Has() {
			positionScene(id, b)
		}
	}
}

// Keep at most one stack entry per visible tool. Leave space for each
// board's row buttons, status bars and text before the next background.
var stack = Table()

func unstack(b V) {
	i := 1
	for stack.Get(i).Has() {
		if stack.Get(i) == b {
			Call("table.remove", stack, i)
			return
		}
		i++
	}
}
func front(b V) {
	if !b.Get("owner").Has() {
		return
	}
	unstack(b)
	Call("table.insert", stack, b)
	i := 1
	for stack.Get(i).Has() {
		f := stack.Get(i)
		level := i * 8
		if f.Get("stackLevel") != Wrap(level) && (!f.Get("secureRows").Has() || !Call("InCombatLockdown").Has()) {
			f.Do("SetFrameLevel", level)
			f.Set("stackLevel", level)
			j := 1
			for j <= 9 {
				r := f.Get("rows").Get(j)
				r.Get("overlay").Do("SetFrameLevel", Number(r.Get("bar").Do("GetFrameLevel"))+1)
				j++
			}
		}
		i++
	}
}

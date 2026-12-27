package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var desk V
var section = 1
var rankPage = 0
var binding = "shift1"

func workspaceBar(x, y float64) {
	root.Set("quick", flat(root, x, y, 101, 34, L("quick"), Wrap(func() { openDesk(1) })))
	root.Set("profiles", flat(root, x+108, y, 101, 34, L("profiles"), Wrap(func() { openDesk(2) })))
	root.Set("pin", flat(root, x+216, y, 104, 34, L("pin"), Wrap(togglePin)))
}
func entry(i int, text, key string, active bool) {
	b := desk.Get(i)
	b.Set("key", key)
	b.Get("caption").Do("SetText", text)
	b.Do("SetEnabled", key != "")
	paint(b, active)
	b.Do("Show")
}
func tabButton(index int, title string) {
	t := flat(desk, 22+Number(index-1)*159, 22, 152, 34, title, Wrap(func() { openDesk(index) }))
	desk.Get("tabs").Set(index, t)
}
func createDesk() {
	desk = Call("CreateFrame", "Frame", "NSGoWorkspace", World.Get("UIParent"))
	desk.Do("SetFrameStrata", "FULLSCREEN_DIALOG")
	desk.Do("SetSize", 720, 530)
	desk.Do("SetPoint", "CENTER")
	desk.Do("EnableMouse", true)
	desk.Do("SetClampedToScreen", true)
	if World.Get("UISpecialFrames").Has() {
		Call("table.insert", World.Get("UISpecialFrames"), "NSGoWorkspace")
	}
	backdrop(desk, 720, 530)
	scene(desk, 1, 1, 718, 102)
	desk.Set("tabs", Table())
	desk.Set("headings", Table())
	tabButton(1, L("quick"))
	tabButton(2, L("profiles"))
	tabButton(3, L("diagnostics"))
	tabButton(4, L("editor"))
	desk.Set("close", flat(desk, 663, 22, 34, 34, "×", Wrap(func() { desk.Do("Hide") })))
	desk.Set("note", ink(desk, "GameFontHighlight", 24, 62, 660, 34, "LEFT", ""))
	i := 1
	for i <= 16 {
		x := 24 + Number((i-1)%2)*340
		y := 117 + Number(Call("math.floor", (i-1)/2))*42
		desk.Set(i, flat(desk, x, y, 331, 35, "", Wrap(deskClick)))
		i++
	}
	surface(desk, 24, 458, 671, 46, 2)
	input := Call("CreateFrame", "EditBox", nil, desk)
	place(input, desk, 36, 462, 646, 36)
	input.Do("SetFontObject", "GameFontHighlight")
	input.Do("SetAutoFocus", false)
	input.Do("SetMaxLetters", 512)
	input.Do("SetScript", "OnEscapePressed", func(self V) { self.Do("ClearFocus") })
	input.Do("SetScript", "OnEnterPressed", func(self V) {
		self.Do("ClearFocus")
		if section == 4 {
			setBinding()
		}
	})
	desk.Set("input", input)
	hint := ink(desk, "GameFontHighlight", 36, 462, 646, 36, "LEFT", "")
	muted(hint)
	desk.Set("placeholder", hint)
	input.Do("SetScript", "OnTextChanged", func(self V) { hint.Do("SetShown", Text(self.Do("GetText")) == "") })
	desk.Set("help", ink(desk, "GameFontHighlight", 36, 462, 648, 36, "LEFT", ""))
	desk.Do("SetScript", "OnHide", func() {
		input.Do("ClearFocus")
		if !Call("InCombatLockdown").Has() {
			showHub()
		}
	})
}
func openDesk(index int) {
	if Call("InCombatLockdown").Has() {
		return
	}
	if !desk.Has() {
		createDesk()
	}
	if index != section {
		rankPage = 0
	}
	section = index
	root.Do("Hide")
	fit(desk, 720, 530, scaleValue())
	desk.Get("input").Do("SetText", "")
	refreshDesk()
	desk.Do("Show")
}
func refreshDesk() {
	i := 1
	for i <= 16 {
		desk.Get(i).Do("Hide")
		if desk.Get("headings").Get(i).Has() {
			desk.Get("headings").Get(i).Do("Hide")
		}
		if section == 3 {
			position(i, 24+Number((i-1)%2)*340, 117+Number(Call("math.floor", (i-1)/2))*42, 331)
		}
		if i <= 4 {
			paint(desk.Get("tabs").Get(i), section == i)
		}
		i++
	}
	desk.Get("help").Do("Show")
	desk.Get("help").Do("SetText", "")
	desk.Get("input").Do("ClearFocus")
	desk.Get("input").Do("Hide")
	desk.Get("placeholder").Do("Hide")
	if section == 1 {
		shortcuts()
	} else if section == 2 {
		profiles()
	} else if section == 3 {
		diagnostics()
	} else {
		cellEditor()
	}
	if desk.Get("input").Do("IsShown").Has() {
		hint := desk.Get("placeholder")
		if section == 4 {
			hint.Do("SetText", L("editHint"))
		} else {
			hint.Do("SetText", L("shareHint"))
		}
		hint.Do("SetShown", Text(desk.Get("input").Do("GetText")) == "")
	}
}
func deskClick(self V) {
	if Call("InCombatLockdown").Has() {
		return
	}
	key := Text(self.Get("key"))
	if key == "" {
		return
	}
	if section == 1 {
		page = 0
		group = ""
		query = ""
		selected = key
		locate = true
		remember(key)
		desk.Do("Hide")
	} else if section == 2 {
		profileClick(key)
	} else if section == 3 {
		if key == "prev" {
			rankPage--
		} else if key == "next" {
			rankPage++
		}
		refreshDesk()
	} else {
		editCell(key)
	}
}
func diagnosticRow(list V, id string, meta V, enabled bool) {
	row := Table()
	state := L("unloaded")
	kb := 0.0
	if enabled {
		state = L("readyState")
		kb = Number(Call("GetAddOnMemoryUsage", id))
		if World.Get(Cat(id, "_Options")).Has() {
			kb = kb + Number(Call("GetAddOnMemoryUsage", Cat(id, "_Options")))
		}
		if meta.Has() && meta.Get("view").Has() && !meta.Get("view").Get("Render").Has() {
			state = L("deferred")
		}
		if suite.Get("windows").Has() && suite.Get("windows").Get(id).Has() {
			state = L("running")
		}
	}
	row.Set("kb", kb)
	row.Set("label", Format("%s    %.1f KiB    ·    %s", id, kb, state))
	Call("table.insert", list, row)
}
func diagnostics() {
	desk.Get("note").Do("SetText", L("rankHint"))
	if !World.Get("GetAddOnMemoryUsage").Has() || !World.Get("UpdateAddOnMemoryUsage").Has() {
		desk.Get("help").Do("SetText", L("noMemory"))
		return
	}
	Call("UpdateAddOnMemoryUsage")
	list := Table()
	diagnosticRow(list, "NSGoRuntime", Wrap(nil), true)
	diagnosticRow(list, "NSGoHub", registry.Get("NSGoHub"), true)
	i := 1
	for Number(i) <= Number(catalog.Get("count")) {
		id := Text(catalog.Get(Text(i)))
		meta := registry.Get(id)
		diagnosticRow(list, id, meta, meta.Has())
		i++
	}
	Call("table.sort", list, func(a, b V) bool {
		if a.Get("kb") == b.Get("kb") {
			return Text(a.Get("label")) < Text(b.Get("label"))
		}
		return Number(a.Get("kb")) > Number(b.Get("kb"))
	})
	i = 1
	for i <= 14 && list.Get(rankPage*14+i).Has() {
		entry(i, Text(list.Get(rankPage*14+i).Get("label")), "", i == 1)
		i++
	}
	if rankPage > 0 {
		entry(15, L("prev"), "prev", false)
	} else {
		entry(15, L("refresh"), "refresh", false)
	}
	if list.Get(rankPage*14 + 15).Has() {
		entry(16, L("next"), "next", false)
	} else {
		entry(16, L("refresh"), "refresh", false)
	}
	desk.Get("help").Do("SetText", Format("%d / %d     ·     /nswow mem", rankPage+1, Call("math.ceil", (Number(catalog.Get("count"))+2)/14)))
}

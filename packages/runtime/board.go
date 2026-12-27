package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var layout = Config()
var windows V
var spare V
var allocated = 0

func settings(id string) V {
	key := Cat(id, "DB")
	if !World.Get(key).Has() {
		World.Set(key, Table())
	}
	return World.Get(key)
}
func safe(value V) bool {
	return !World.Get("issecretvalue").Has() || !Call("issecretvalue", value).Has()
}
func clock(seconds float64) string {
	n := Number(Call("math.abs", seconds))
	return Format("%02d:%02d", Call("math.floor", n/60), Call("math.fmod", n, 60))
}
func waypoint(id, x, y V) bool {
	if Call("InCombatLockdown").Has() || !safe(id) || !safe(x) || !safe(y) || !id.Has() || !x.Has() || !y.Has() {
		return false
	}
	if World.Get("C_Map").Get("CanSetUserWaypointOnMap").Has() && Call("C_Map.CanSetUserWaypointOnMap", id).Has() {
		Call("C_Map.SetUserWaypoint", Call("UiMapPoint.CreateFromCoordinates", id, x, y))
		Call("C_SuperTrack.SetSuperTrackedUserWaypoint", true)
		return true
	}
	return false
}
func textAt(parent V, x, y, width float64, align string) V {
	t := parent.Do("CreateFontString", nil, "OVERLAY", "GameFontHighlight")
	t.Do("SetSize", width, 21)
	t.Do("SetPoint", "TOPLEFT", x, -y)
	t.Do("SetWordWrap", false)
	t.Do("SetJustifyH", align)
	return t
}
func tool(parent V, x, y, width float64, title string, fn V) V {
	b := Call("CreateFrame", "Button", nil, parent)
	b.Do("SetSize", width, 24)
	b.Do("SetPoint", "TOPLEFT", x, -y)
	// Use native regions here so a standalone tool needs no Hub atlas.
	bg := b.Do("CreateTexture", nil, "BACKGROUND")
	bg.Do("SetAllPoints")
	bg.Do("SetColorTexture", 0.14, 0.21, 0.32, 1)
	b.Set("fill", bg)
	hover := b.Do("CreateTexture", nil, "HIGHLIGHT")
	hover.Do("SetAllPoints")
	hover.Do("SetColorTexture", 0.42, 0.86, 0.87, 0.18)
	t := b.Do("CreateFontString", nil, "OVERLAY", "GameFontHighlightSmall")
	t.Do("SetAllPoints")
	t.Do("SetWordWrap", false)
	t.Do("SetText", title)
	b.Set("label", t)
	b.Do("SetScript", "OnClick", fn)
	return b
}
func addRow(b, label, value, token, maximum V, numeric bool) {
	n := Number(b.Get("n")) + 1
	b.Set("n", n)
	pos := n - 9*Number(b.Get("page"))
	if pos < 1 || pos > 9 {
		return
	}
	row := b.Get("rows").Get(pos)
	if row.Get("icon").Has() && row.Get("icon").Do("IsShown").Has() {
		row.Get("icon").Do("Hide")
		row.Get("left").Do("ClearAllPoints")
		row.Get("left").Do("SetPoint", "TOPLEFT", 5, 0)
		row.Get("left").Do("SetWidth", 212)
	}
	row.Set("token", token)
	row.Get("hover").Do("SetShown", token.Has() && b.Get("pick").Has())
	row.Get("left").Do("SetText", label)
	if numeric {
		row.Get("right").Do("SetFormattedText", "%.0f", value)
	} else {
		row.Get("right").Do("SetText", value)
	}
	if numeric && safe(maximum) && maximum.Has() && Number(maximum) > 0 {
		row.Get("bar").Do("SetMinMaxValues", 0, maximum)
		row.Get("bar").Do("SetValue", value)
		row.Get("bar").Do("Show")
	} else {
		row.Get("bar").Do("Hide")
	}
	row.Do("Show")
}
func updateBoard(id string) {
	if !windows.Has() {
		return
	}
	b := windows.Get(id)
	if b.Has() && b.Do("IsShown").Has() {
		refreshBoard(b)
	}
}
func refreshBoard(b V) {
	b.Set("n", 0)
	b.Get("render").Invoke(b, b.Get("mode"))
	n := Number(b.Get("n"))
	limit := Number(b.Get("limit"))
	if n <= Number(b.Get("page"))*limit && Number(b.Get("page")) > 0 {
		b.Set("page", 0)
		b.Set("n", 0)
		b.Get("render").Invoke(b, b.Get("mode"))
		n = Number(b.Get("n"))
	}
	if b.Get("choice").Has() {
		paintFilters(b)
	}
	start := Number(b.Get("page")) * limit
	i := n - start + 1
	for i <= 9 {
		r := b.Get("rows").Get(i)
		if r.Do("IsShown").Has() {
			r.Set("token", nil)
			r.Get("left").Do("SetText", "")
			r.Get("right").Do("SetText", "")
			r.Do("Hide")
		}
		i++
	}
	b.Get("empty").Do("SetShown", n == 0)
	b.Get("prev").Do("SetEnabled", start > 0)
	b.Get("next").Do("SetEnabled", n > start+limit)
	b.Get("pager").Do("SetText", Format("%d / %d", Number(b.Get("page"))+1, Call("math.max", 1, Call("math.ceil", n/limit))))
}
func stopBoard(b V) {
	if b.Get("cancel").Has() {
		b.Get("cancel").Invoke()
	}
	if b.Get("ticker").Has() {
		b.Get("ticker").Do("Cancel")
		b.Set("ticker", nil)
	}
}

// Notify only on mode/visibility changes, never on a data refresh or tick.
func boardChanged(id V) {
	if suite.Get("boardChanged").Has() {
		suite.Get("boardChanged").Invoke(id)
	}
}
func changeMode(b V, mode string) {
	stopBoard(b)
	if b.Get("switch").Has() {
		b.Get("switch").Invoke(b, mode)
	}
	b.Set("mode", mode)
	b.Set("page", 0)
	i := 1
	for i <= 4 {
		btn := b.Get("modes").Get(i)
		if Text(btn.Get("mode")) == mode {
			btn.Get("fill").Do("SetColorTexture", 0.12, 0.34, 0.36, 1)
			btn.Get("label").Do("SetTextColor", 0.53, 0.97, 0.89)
		} else {
			btn.Get("fill").Do("SetColorTexture", 0.14, 0.21, 0.32, 1)
			btn.Get("label").Do("SetTextColor", 0.78, 0.85, 0.94)
		}
		i++
	}
	b.Get("title").Do("SetText", Cat("|cff77e8d6", b.Get("caption"), "|r    ", b.Get("labels").Get(mode)))
	b.Do("Show")
	refreshBoard(b)
	if b.Get("tick").Has() {
		b.Set("ticker", Call("C_Timer.NewTicker", b.Get("tick"), func() {
			if b.Do("IsShown").Has() {
				refreshBoard(b)
			}
		}))
	}
	boardChanged(b.Get("owner"))
}
func rowClick(self V) {
	b := self.Do("GetParent")
	if !Call("InCombatLockdown").Has() && b.Get("pick").Has() && self.Get("token").Has() {
		b.Get("pick").Invoke(self.Get("token"), b.Get("mode"), b)
		refreshBoard(b)
	}
}

// A closed board releases all module state. WoW frames live for the
// duration of the session, so reuse them across unrelated tools.
func releaseBoard(b V) {
	// Hiding UIParent also fires OnHide. A pooled frame must stay hidden
	// when its parent is shown again.
	if !b.Get("owner").Has() {
		return
	}
	stopBoard(b)
	b.Do("UnregisterAllEvents")
	owner := b.Get("owner")
	windows.Set(owner, nil)
	b.Set("owner", nil)
	if b.Do("IsShown").Has() {
		b.Do("Hide")
	}
	if b.Get("release").Has() {
		b.Get("release").Invoke(b)
		b.Set("release", nil)
	}
	clearExtras(b)
	b.Set("render", nil)
	b.Set("pick", nil)
	b.Set("cancel", nil)
	b.Set("labels", nil)
	b.Set("query", "")
	i := 1
	for i <= 9 {
		r := b.Get("rows").Get(i)
		r.Set("token", nil)
		r.Get("left").Do("SetText", "")
		r.Get("right").Do("SetText", "")
		i++
	}
	b.Set("free", spare)
	spare = b
	boardChanged(owner)
}

func allocateBoard() V {
	allocated++
	name := Cat("NSGoToolPanel", allocated)
	b := makePanel(Number(layout.Get("width")), Number(layout.Get("height")), Wrap(name))
	if World.Get("UISpecialFrames").Has() {
		Call("table.insert", World.Get("UISpecialFrames"), name)
	}
	b.Do("SetPoint", "CENTER", (allocated-1)%6*24, -(allocated-1)%6*24)
	b.Do("SetFrameStrata", "HIGH")
	b.Do("SetScript", "OnHide", releaseBoard)
	b.Do("SetScript", "OnEvent", func(self V) {
		if self.Get("cancel").Has() {
			self.Get("cancel").Invoke()
		}
		if self.Do("IsShown").Has() {
			refreshBoard(self)
		}
	})
	b.Do("EnableMouseWheel", true)
	b.Do("SetScript", "OnMouseWheel", func(self V, delta float64) {
		page := Number(self.Get("page"))
		if delta > 0 && page > 0 {
			page--
		} else if delta < 0 && (page+1)*Number(self.Get("limit")) < Number(self.Get("n")) {
			page++
		} else {
			return
		}
		self.Set("page", page)
		refreshBoard(self)
	})
	b.Set("title", textAt(b, 12, 10, 320, "LEFT"))
	tool(b, 339, 8, 27, "×", Wrap(func() { b.Do("Hide") }))
	b.Set("modes", Table())
	i := 1
	for i <= 4 {
		btn := tool(b, 10+(Number(i)-1)*90, Number(layout.Get("1")), 86, "", Wrap(func(self V) { changeMode(b, Text(self.Get("mode"))) }))
		b.Get("modes").Set(i, btn)
		i++
	}
	b.Set("rows", Table())
	i = 1
	for i <= 9 {
		r := Call("CreateFrame", "Button", nil, b)
		r.Do("SetPoint", "TOPLEFT", 10, -Number(layout.Get(Text(i+1))))
		r.Do("SetSize", 356, 22)
		bg := r.Do("CreateTexture", nil, "BACKGROUND")
		bg.Do("SetAllPoints")
		bg.Do("SetColorTexture", 0.1, 0.16, 0.26, 0.9)
		bar := Call("CreateFrame", "StatusBar", nil, r)
		bar.Do("SetAllPoints")
		bar.Do("SetStatusBarTexture", "Interface\\Buttons\\WHITE8X8")
		bar.Do("SetStatusBarColor", 0.12, 0.47, 0.49, 0.76)
		bar.Do("EnableMouse", false)
		r.Set("bar", bar)
		overlay := Call("CreateFrame", "Frame", nil, r)
		overlay.Do("SetAllPoints")
		overlay.Do("SetFrameLevel", Number(bar.Do("GetFrameLevel"))+1)
		overlay.Do("EnableMouse", false)
		r.Set("left", textAt(overlay, 5, 0, 212, "LEFT"))
		r.Set("right", textAt(overlay, 222, 0, 129, "RIGHT"))
		r.Get("right").Do("SetTextColor", 0.65, 0.92, 0.92)
		r.Do("SetScript", "OnClick", rowClick)
		hover := r.Do("CreateTexture", nil, "HIGHLIGHT")
		hover.Do("SetAllPoints")
		hover.Do("SetColorTexture", 0.42, 0.86, 0.87, 0.18)
		r.Set("hover", hover)
		b.Get("rows").Set(i, r)
		i++
	}
	b.Set("empty", textAt(b, 12, 160, 352, "CENTER"))

	y := Number(layout.Get("11"))
	b.Set("prev", tool(b, 10, y, 40, "<", Wrap(func() { b.Set("page", Number(b.Get("page"))-1); refreshBoard(b) })))
	b.Set("pager", textAt(b, 53, y, 70, "CENTER"))
	b.Set("next", tool(b, 126, y, 40, ">", Wrap(func() { b.Set("page", Number(b.Get("page"))+1); refreshBoard(b) })))
	b.Set("reload", tool(b, 194, y, 172, "", Wrap(func() { refreshBoard(b) })))
	b.Set("row", func(label, value, token V) { addRow(b, label, value, token, Wrap(nil), false) })
	b.Set("number", func(label, value, maximum, token V) { addRow(b, label, value, token, maximum, true) })
	b.Set("icon", func(texture V) { itemIcon(b, texture) })
	b.Set("footer", func(a, c, d, note V) {
		extra := b.Get("extras")
		extra.Get(1).Get("label").Do("SetText", a)
		extra.Get(2).Get("label").Do("SetText", c)
		extra.Get(3).Get("label").Do("SetText", d)
		b.Get("note").Do("SetText", note)
	})
	return b
}
func createBoard(meta, impl V) V {
	b := spare
	if b.Has() {
		spare = b.Get("free")
		b.Set("free", nil)
	} else {
		b = allocateBoard()
	}
	b.Set("limit", 9)
	b.Set("owner", meta.Get("id"))
	b.Set("release", impl.Get("Release"))
	bindExtras(b, impl)
	if impl.Get("events").Has() {
		index := 1
		for impl.Get("events").Get(index).Has() {
			b.Do("RegisterEvent", impl.Get("events").Get(index))
			index++
		}
	}
	b.Set("cancel", impl.Get("Cancel"))
	b.Set("labels", meta.Get("messages"))
	b.Set("caption", Cat("NSGo  ·  ", meta.Get("messages").Get("caption")))
	b.Set("render", impl.Get("Render"))
	b.Set("pick", impl.Get("Pick"))
	b.Set("tick", impl.Get("Tick"))
	b.Get("empty").Do("SetText", meta.Get("messages").Get("empty"))
	b.Get("reload").Get("label").Do("SetText", Cat("/", meta.Get("command"), "   ↻"))
	i := 1
	for i <= 4 {
		btn := b.Get("modes").Get(i)
		mode := meta.Get(Cat("mode", i))
		btn.Set("mode", mode)
		if mode.Has() {
			btn.Get("label").Do("SetText", meta.Get("messages").Get(mode))
		}
		btn.Do("SetShown", mode.Has())
		i++
	}
	return b
}
func openBoard(meta, impl V, arg string) {
	if !windows.Has() {
		windows = Table()
		suite.Set("windows", windows)
	}
	id := meta.Get("id")
	b := windows.Get(id)
	if arg == "hide" {
		if b.Has() {
			b.Do("Hide")
		}
		return
	}
	if impl.Get("deferred").Has() && !impl.Get("Render").Has() {
		opt := Cat(id, "_Options")
		Call("C_AddOns.LoadAddOn", opt)
		if !impl.Get("Render").Has() {
			Call("print", Cat("NSGo  ", opt, "  ", meta.Get("messages").Get("loadFailure")))
			return
		}
		// Release the registration-only dictionary and share the full
		// localized view with Hub and subsequent instances of this panel.
		meta.Set("messages", impl.Get("messages"))
		World.Set(opt, true)
	}
	if !b.Has() {
		b = createBoard(meta, impl)
		windows.Set(id, b)
	}
	mode := Text(meta.Get("mode1"))
	query := arg
	first := Call("string.match", arg, "^%S+")
	// Only parse a mode prefix for views that accept a query. Keep actions
	// such as enabling message capture restricted to exact commands.
	allow := b.Get("filter").Has() || Text(id) == "NSGoMeter" || Text(id) == "NSGoPins" || Text(id) == "NSGoRange"
	i := 1
	for i <= 4 {
		key := meta.Get(Cat("mode", i))
		if key.Has() && arg == Text(key) {
			mode = arg
			query = ""
		} else if allow && key.Has() && key == first && Text(key) != "on" && Text(key) != "off" && Text(key) != "clear" {
			mode = Text(key)
			query = Text(Call("string.gsub", arg, "^%S+%s+", ""))
		}
		i++
	}
	b.Set("query", query)
	if b.Get("filter").Has() {
		b.Get("edit").Do("SetText", b.Get("query"))
		b.Get("searchHint").Do("SetShown", Text(b.Get("query")) == "")
	}
	changeMode(b, mode)
}

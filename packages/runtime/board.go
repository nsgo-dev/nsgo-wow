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
	// Local find never changes a module's command input (e.g. add or save).
	b.Set("skipIcon", false)
	if b.Get("find").Has() && Text(b.Get("find")) != "" && !containsText(label, b.Get("find")) && !containsText(value, b.Get("find")) {
		b.Set("skipIcon", true)
		return
	}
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
	row.Set("subtitle", nil)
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
	if b.Get("bindRows").Has() && Call("InCombatLockdown").Has() {
		return
	}
	b.Set("ops", nil)
	b.Set("emptyHint", nil)
	b.Set("filterLabels", nil)
	b.Set("filterHint", nil)
	clearMap(b)
	hovered := b.Get("detail")
	b.Set("n", 0)
	b.Get("render").Invoke(b, b.Get("mode"))
	n := Number(b.Get("n"))
	limit := Number(b.Get("limit"))
	if n <= Number(b.Get("page"))*limit && Number(b.Get("page")) > 0 {
		b.Set("page", Call("math.max", 0, Number(Call("math.ceil", n/limit))-1))
		b.Set("n", 0)
		clearMap(b)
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
			r.Set("subtitle", nil)
			r.Set("token", nil)
			r.Get("left").Do("SetText", "")
			r.Get("right").Do("SetText", "")
			r.Do("Hide")
		}
		i++
	}
	if n == 0 {
		message := b.Get("labels").Get("empty")
		if b.Get("filter").Has() && Text(b.Get("query")) != "" || b.Get("find").Has() && Text(b.Get("find")) != "" {
			message = Wrap(localText("No matches. Clear the search to show all rows.", "没有匹配项，清空搜索可查看全部。", "沒有符合的項目，清除搜尋可查看全部。"))
		}
		if b.Get("owner") == Wrap("NSGoMail") && !b.Get("mailHasData").Has() {
			message = b.Get("labels").Get("empty")
		}
		if b.Get("emptyHint").Has() && (Text(b.Get("query")) == "" || b.Get("owner") == Wrap("NSGoMail") && !b.Get("mailHasData").Has()) && (!b.Get("find").Has() || b.Get("find") == Wrap("")) {
			message = b.Get("emptyHint")
		}
		b.Get("empty").Do("SetText", message)
	}
	if hovered.Has() {
		tip := World.Get("GameTooltip")
		if !hovered.Do("IsShown").Has() || !usableTip(tip) || !tip.Do("IsOwned", hovered).Has() {
			hideDetail(b)
		} else {
			showDetail(hovered)
		}
	}
	b.Get("empty").Do("SetShown", n == 0)
	b.Get("total").Do("SetText", Format("%d", n))

	b.Get("prev").Do("SetAlpha", buttonAlpha(start > 0))
	b.Get("next").Do("SetAlpha", buttonAlpha(n > start+limit))
	b.Get("prev").Do("SetEnabled", start > 0)
	b.Get("next").Do("SetEnabled", n > start+limit)
	b.Get("pager").Do("SetText", Format("%d / %d", Number(b.Get("page"))+1, Call("math.max", 1, Call("math.ceil", n/limit))))
	present(b)
	if b.Get("bindRows").Has() {
		b.Get("bindRows").Invoke(b)
	}
}
func cancelAction(b V) {
	if b.Get("confirm").Has() {
		b.Get("confirm").Invoke(b)
	}
	if b.Get("cancel").Has() {
		b.Get("cancel").Invoke()
	}
}
func stopBoard(b V) {
	cancelAction(b)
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
	if b.Get("bindRows").Has() && Call("InCombatLockdown").Has() {
		return
	}
	hideModel(b)
	expand(b)
	stopBoard(b)
	if b.Get("switch").Has() {
		b.Get("switch").Invoke(b, mode)
	}
	b.Set("mode", mode)
	b.Set("page", 0)
	paintSelection(b)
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
func paintSelection(b V) {
	b.Get("title").Do("SetText", b.Get("caption"))
	db := World.Get("NSGoHubDB")
	if !db.Has() || !db.Get("personal").Has() {
		db = World.Get("NSGoRuntimeDB")
	}
	if db.Has() && db.Get("theme").Has() {
		r := 0.47
		g := 0.91
		blue := 0.84
		if db.Get("theme") == Wrap("gold") {
			r = 1
			g = 0.82
			blue = 0.44
		}
		if db.Get("theme") == Wrap("violet") {
			r = 0.84
			g = 0.73
			blue = 1
		}
		b.Set("toneR", r)
		b.Set("toneG", g)
		b.Set("toneB", blue)
	}
}
func rowClick(self V) {
	b := self.Do("GetParent")
	if !Call("InCombatLockdown").Has() && b.Get("pick").Has() && self.Get("token").Has() {
		owner := b.Get("owner")
		b.Get("pick").Invoke(self.Get("token"), b.Get("mode"), b)
		if b.Get("owner") == owner && b.Do("IsShown").Has() {
			refreshBoard(b)
		}
	}
}

// A closed board releases all module state. WoW frames live for the
// duration of the session, so reuse them across unrelated tools.
func releaseBoard(b V) {
	if b.Get("secureRows").Has() && Call("InCombatLockdown").Has() {
		return
	}
	// Hiding UIParent also fires OnHide. A pooled frame must stay hidden
	// when its parent is shown again.
	if !b.Get("owner").Has() {
		return
	}
	expand(b)
	hideDetail(b)
	stopBoard(b)
	b.Do("UnregisterAllEvents")
	owner := b.Get("owner")
	clearMap(b)
	unstack(b)
	windows.Set(owner, nil)
	b.Set("design", nil)
	b.Set("owner", nil)
	b.Set("automatic", nil)
	if b.Do("IsShown").Has() {
		b.Do("Hide")
	}
	if b.Get("release").Has() {
		b.Get("release").Invoke(b)
		b.Set("release", nil)
	}
	hideModel(b)
	clearExtras(b)
	b.Set("operate", nil)
	b.Set("moreInfo", nil)
	b.Set("ops", nil)
	hideOperations(b)
	b.Set("beforeEvent", nil)
	b.Set("render", nil)
	b.Set("pick", nil)
	b.Set("bindRows", nil)
	b.Set("cancel", nil)
	b.Set("confirm", nil)
	b.Set("labels", nil)
	b.Set("query", "")
	b.Set("find", nil)
	b.Set("skipIcon", nil)
	b.Set("tick", nil)
	b.Set("mode", nil)
	i := 1
	for i <= 9 {
		r := b.Get("rows").Get(i)
		r.Set("token", nil)
		r.Set("subtitle", nil)
		if r.Get("sender").Has() {
			r.Get("sender").Do("SetText", "")
		}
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
	b.Set("offset", (allocated-1)%6*24)
	b.Do("SetFrameStrata", "HIGH")
	b.Do("SetScript", "OnMouseDown", front)
	b.Do("SetScript", "OnHide", releaseBoard)
	b.Do("SetScript", "OnEvent", func(self, event, unit, guid, spell V) {
		if self.Get("beforeEvent").Has() && self.Get("beforeEvent").Invoke(self, event, unit, guid, spell).Has() {
			return
		}
		cancelAction(self)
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
		turnPage(self, page)
	})
	b.Do("SetScript", "OnDragStop", func(self V) {
		self.Do("StopMovingOrSizing")
		if self.Get("owner").Has() {
			self.Set("placed", true)
			self.Set("letterAnchor", nil)
			db := settings(Text(self.Get("owner")))
			db.Set("panelX", self.Do("GetLeft"))
			db.Set("panelY", self.Do("GetTop"))
			if self.Get("atlasView").Has() && self.Get("atlasView").Get("active").Has() {
				refreshBoard(self)
			}
		}
	})
	b.Set("title", textAt(b, 12, 10, 238, "LEFT"))
	b.Set("compact", tool(b, 306, 8, 27, "-", Wrap(func() { changeSize(b) })))
	b.Set("total", textAt(b, 253, 10, 45, "RIGHT"))
	b.Set("close", tool(b, 339, 8, 27, "×", Wrap(func() {
		if !b.Get("secureRows").Has() || !Call("InCombatLockdown").Has() {
			b.Do("Hide")
		}
	})))
	b.Set("modes", Table())
	i := 1
	for i <= 5 {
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
		r.Set("shade", bg)
		bg.Do("SetAllPoints")
		bg.Do("SetColorTexture", 0.09, 0.145, 0.235, 0.94)
		if i%2 == 0 {
			bg.Do("SetColorTexture", 0.066, 0.111, 0.185, 0.94)
		}
		bar := Call("CreateFrame", "StatusBar", nil, r)
		bar.Do("SetPoint", "TOPLEFT", 218, 0)
		bar.Do("SetPoint", "BOTTOMRIGHT", 0, 0)
		bar.Do("SetStatusBarTexture", "Interface\\Buttons\\WHITE8X8")
		bar.Do("SetStatusBarColor", 0.12, 0.47, 0.49, 0.76)
		bar.Do("EnableMouse", false)
		r.Set("bar", bar)
		overlay := Call("CreateFrame", "Frame", nil, r)
		r.Set("overlay", overlay)
		overlay.Do("SetAllPoints")
		overlay.Do("SetFrameLevel", Number(bar.Do("GetFrameLevel"))+1)
		overlay.Do("EnableMouse", false)
		r.Set("left", textAt(overlay, 5, 0, 212, "LEFT"))
		r.Set("right", textAt(overlay, 222, 0, 129, "RIGHT"))
		r.Get("right").Do("SetTextColor", 0.65, 0.92, 0.92)
		r.Do("SetScript", "OnClick", rowClick)
		r.Do("SetScript", "OnEnter", showDetail)
		r.Do("SetScript", "OnLeave", func(self V) { hideDetail(self.Do("GetParent")) })
		hover := r.Do("CreateTexture", nil, "HIGHLIGHT")
		hover.Do("SetAllPoints")
		hover.Do("SetColorTexture", 0.42, 0.86, 0.87, 0.18)
		r.Set("hover", hover)
		b.Get("rows").Set(i, r)
		i++
	}
	b.Set("empty", textAt(b, 24, 137, 328, "CENTER"))
	b.Get("empty").Do("SetHeight", 88)
	b.Get("empty").Do("SetWordWrap", true)
	b.Get("empty").Do("SetTextColor", 0.76, 0.83, 0.93)

	y := Number(layout.Get("11"))
	b.Set("prev", tool(b, 10, y, 40, "<", Wrap(func() { turnPage(b, Number(b.Get("page"))-1) })))
	b.Set("pager", textAt(b, 53, y, 70, "CENTER"))
	b.Set("next", tool(b, 126, y, 40, ">", Wrap(func() { turnPage(b, Number(b.Get("page"))+1) })))
	b.Set("reload", tool(b, 194, y, 172, "", Wrap(func() { cancelAction(b); refreshBoard(b) })))
	b.Set("controls", func(a, c, d, note V) {
		ops := Table()
		ops.Set(1, a)
		ops.Set(2, c)
		ops.Set(3, d)
		ops.Set("note", note)
		b.Set("ops", ops)
	})
	b.Set("row", func(label, value, token V) { addRow(b, label, value, token, Wrap(nil), false) })
	b.Set("number", func(label, value, maximum, token V) { addRow(b, label, value, token, maximum, true) })
	b.Set("pin", func(id, x, y, title V) { addMapPin(b, id, x, y, title) })
	b.Set("subtitle", func(value V) {
		pos := Number(b.Get("n")) - 9*Number(b.Get("page"))
		if pos >= 1 && pos <= 9 && !b.Get("skipIcon").Has() {
			b.Get("rows").Get(pos).Set("subtitle", value)
		}
	})
	b.Set("icon", func(texture V) { itemIcon(b, texture) })
	b.Set("progress", func(value, max V) {
		pos := Number(b.Get("n")) - 9*Number(b.Get("page"))
		if b.Get("skipIcon").Has() || pos < 1 || pos > 9 || !safe(value) || !safe(max) || !value.Has() || !max.Has() || Number(max) <= 0 {
			return
		}
		bar := b.Get("rows").Get(pos).Get("bar")
		bar.Do("SetMinMaxValues", 0, max)
		bar.Do("SetValue", Call("math.min", max, Call("math.max", 0, value)))
		bar.Do("Show")
	})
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
	placeBoard(b, meta.Get("id"))
	b.Set("n", 0)
	b.Set("limit", 9)
	b.Set("owner", meta.Get("id"))
	b.Set("release", impl.Get("Release"))
	b.Set("operate", impl.Get("Operate"))
	b.Set("moreInfo", impl.Get("Detail"))
	b.Set("beforeEvent", impl.Get("Event"))
	bindExtras(b, impl)
	if impl.Get("Confirm").Has() {
		b.Do("RegisterEvent", "PLAYER_REGEN_DISABLED")
	}
	if impl.Get("events").Has() {
		index := 1
		for impl.Get("events").Get(index).Has() {
			b.Do("RegisterEvent", impl.Get("events").Get(index))
			index++
		}
	}
	b.Set("cancel", impl.Get("Cancel"))
	b.Set("confirm", impl.Get("Confirm"))
	b.Set("labels", meta.Get("messages"))
	b.Set("caption", meta.Get("messages").Get("caption"))
	beginDesign(b, meta)
	b.Set("render", impl.Get("Render"))
	b.Set("pick", impl.Get("Pick"))
	b.Set("bindRows", impl.Get("BindRows"))
	b.Set("tick", impl.Get("Tick"))
	b.Get("empty").Do("SetText", meta.Get("messages").Get("empty"))
	configureSearch(b)
	i := 1
	for i <= 5 {
		btn := b.Get("modes").Get(i)
		mode := meta.Get(Cat("mode", i))
		btn.Set("mode", mode)
		step := 90.0
		if meta.Get("mode5").Has() {
			step = 72
		}
		btn.Do("ClearAllPoints")
		btn.Do("SetPoint", "TOPLEFT", 10+Number(i-1)*step, -Number(layout.Get("1")))
		btn.Do("SetWidth", step-4)
		if mode.Has() {
			btn.Get("label").Do("SetText", meta.Get("messages").Get(mode))
		}
		btn.Do("SetShown", mode.Has())
		i++
	}
	return b
}
func loadView(meta, impl V) bool {
	id := meta.Get("id")
	if impl.Get("deferred").Has() && !impl.Get("Render").Has() {
		opt := Cat(id, "_Options")
		Call("C_AddOns.LoadAddOn", opt)
		if !impl.Get("Render").Has() {
			Call("print", Cat("NSGo  ", opt, "  ", meta.Get("messages").Get("loadFailure")))
			return false
		}
		// Release the registration-only dictionary and share the full
		// localized view with Hub and subsequent instances of this panel.
		meta.Set("messages", impl.Get("messages"))
		World.Set(opt, true)
	}
	return true
}
func openBoard(meta, impl V, arg string) {
	if !windows.Has() {
		windows = Table()
		suite.Set("windows", windows)
	}
	id := meta.Get("id")
	if id == Wrap("NSGoMarks") && Call("InCombatLockdown").Has() {
		return
	}
	b := windows.Get(id)
	if arg == "hide" {
		if b.Has() {
			b.Do("Hide")
		}
		return
	}
	if !loadView(meta, impl) {
		return
	}
	if !b.Has() {
		b = createBoard(meta, impl)
		windows.Set(id, b)
	}
	front(b)
	expand(b)
	b.Set("automatic", nil)
	if impl.Get("Open").Has() {
		arg = Text(impl.Get("Open").Invoke(b, arg))
	}
	mode := Text(meta.Get("mode1"))
	query := arg
	first := Call("string.match", arg, "^%S+")
	// Only parse a mode prefix for views that accept a query. Keep actions
	// such as enabling message capture restricted to exact commands.
	allow := b.Get("filter").Has() || Text(id) == "NSGoMeter" || Text(id) == "NSGoPins" || Text(id) == "NSGoRange" || Text(id) == "NSGoSlots" || Text(id) == "NSGoRare" || Text(id) == "NSGoEncounter"
	i := 1
	for i <= 5 {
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
	if !b.Get("filter").Has() {
		b.Set("find", "")
		b.Get("clearFind").Do("Hide")
		b.Get("searchHint").Do("Show")
		b.Get("edit").Do("SetText", "")
	} else {
		b.Get("clearFind").Do("SetShown", query != "")
		b.Get("edit").Do("SetText", b.Get("query"))
		b.Get("searchHint").Do("SetShown", Text(b.Get("query")) == "")
	}
	changeMode(b, mode)
}

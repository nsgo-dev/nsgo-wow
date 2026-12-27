package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var wizard V
var staged = 100.0
var restoreHub bool

func layoutName() string {
	db := World.Get("NSGoRuntimeDB")
	if db.Has() && (Text(db.Get("layout")) == "dark" || Text(db.Get("layout")) == "classic") {
		return Text(db.Get("layout"))
	}
	return ""
}
func scaleValue() float64 {
	db := World.Get("NSGoRuntimeDB")
	if db.Has() && Call("type", db.Get("hubScale")) == Wrap("number") {
		return Number(Call("math.max", 75, Call("math.min", 130, db.Get("hubScale"))))
	}
	return 100
}
func fit(panel V, width, height, scale float64) {
	parent := World.Get("UIParent")
	panel.Do("SetScale", Call("math.min", scale/100, (Number(parent.Do("GetWidth"))-20)/width, (Number(parent.Do("GetHeight"))-20)/height))
}
func sizePanel() {
	if dark {
		fit(root, 972, 620, scaleValue())
		root.Get("scaleText").Do("SetText", Format("%d%%", scaleValue()))
		root.Get("zoom").Do("SetValue", scaleValue())
	} else {
		fit(root, 768, 480, scaleValue())
	}
}
func applyLayout(layout string, scale float64) {
	if Call("InCombatLockdown").Has() {
		Call("print", L("combat"))
		return
	}
	if !World.Get("NSGoRuntimeDB").Has() {
		World.Set("NSGoRuntimeDB", Table())
	}
	db := World.Get("NSGoRuntimeDB")
	db.Set("layout", layout)
	db.Set("hubScale", scale)
	restoreHub = false
	if wizard.Has() {
		wizard.Do("Hide")
	}
	showHub()
}
func adjust(parent V, step float64) {
	n := scaleValue()
	if parent == wizard {
		n = staged
	}
	n = Number(Call("math.max", 75, Call("math.min", 130, n+step)))
	if step == 0 {
		n = 100
	}
	if parent == wizard {
		staged = n
		parent.Get("scaleText").Do("SetText", Format("%d%%", n))
	} else if !Call("InCombatLockdown").Has() {
		World.Get("NSGoRuntimeDB").Set("hubScale", n)
		sizePanel()
	}
}
func scaleControls(parent V, x, y float64) {
	flat(parent, x, y, 34, 32, "−", Wrap(func() { adjust(parent, -5) }))
	parent.Set("scaleText", ink(parent, "GameFontHighlight", x+36, y, 68, 32, "CENTER", ""))
	parent.Set("increase", flat(parent, x+106, y, 34, 32, "+", Wrap(func() { adjust(parent, 5) })))
	flat(parent, x+148, y, 106, 32, L("defaultScale"), Wrap(func() { adjust(parent, 0) }))
}

// A small schematic of each option keeps setup independent of both full
// panels. No tool, preview or protected frame is opened during setup.
func miniature(parent V, sidebar bool) {
	box(parent, 17, 17, 266, 123, 0.034, 0.033, 0.037)
	if sidebar {
		box(parent, 18, 18, 264, 2, 0.95, 0.74, 0.13)
		box(parent, 24, 25, 57, 9, 0.19, 0.57, 0.81)
		box(parent, 90, 25, 185, 9, 0.16, 0.16, 0.17)
		i := 0
		for i < 7 {
			y := 40 + Number(i)*13
			if i == 0 {
				box(parent, 24, y, 57, 10, 0.68, 0.51, 0.09)
			} else {
				box(parent, 24, y, 57, 10, 0.15, 0.15, 0.16)
			}
			i++
		}
		i = 0
		for i < 3 {
			y := 40 + Number(i)*31
			box(parent, 90, y, 185, 27, 0.09, 0.09, 0.1)
			box(parent, 96, y+5, 49, 3, 0.91, 0.68, 0.08)
			box(parent, 96, y+13, 82, 8, 0.19, 0.19, 0.2)
			box(parent, 184, y+13, 83, 8, 0.19, 0.19, 0.2)
			box(parent, 203+Number(i)*14, y+12, 7, 10, 0.91, 0.7, 0.17)
			i++
		}
	} else {
		box(parent, 18, 18, 264, 121, 0.21, 0.17, 0.14)
		box(parent, 18, 18, 264, 2, 0.8, 0.59, 0.23)
		box(parent, 24, 24, 88, 13, 0.93, 0.73, 0.39)
		box(parent, 118, 24, 46, 13, 0.53, 0.1, 0.045)
		box(parent, 170, 24, 46, 13, 0.53, 0.1, 0.045)
		box(parent, 222, 24, 53, 13, 0.08, 0.064, 0.05)
		box(parent, 24, 42, 251, 10, 0.09, 0.07, 0.05)
		i := 0
		for i < 6 {
			x := 24 + Number(i%2)*74
			y := 58 + Number(Call("math.floor", i/2))*25
			box(parent, x, y, 70, 21, 0.12, 0.1, 0.085)
			box(parent, x+4, y+4, 13, 13, 0.76, 0.4+Number(i%3)*0.12, 0.16)
			box(parent, x+22, y+9, 39, 3, 0.76, 0.64, 0.45)
			i++
		}
		box(parent, 174, 58, 101, 71, 0.13, 0.1, 0.085)
		box(parent, 181, 65, 52, 5, 0.89, 0.71, 0.32)
		box(parent, 181, 79, 86, 9, 0.23, 0.19, 0.15)
		box(parent, 181, 94, 86, 9, 0.23, 0.19, 0.15)
		box(parent, 181, 111, 42, 10, 0.58, 0.12, 0.04)
	}
}
func card(x float64, key, title, description string) V {
	b := flat(wizard, x, 105, 300, 259, "", Wrap(func() { applyLayout(key, staged) }))
	b.Set("layoutChoice", key)
	// Keep the miniature above the button fill.
	b.Get("fill").Do("SetDrawLayer", "BACKGROUND", 1)
	preview := Call("CreateFrame", "Frame", nil, b)
	preview.Do("SetAllPoints")
	preview.Do("EnableMouse", false)
	miniature(preview, key == "dark")
	ink(b, "GameFontNormalLarge", 10, 151, 280, 26, "CENTER", title)
	note := ink(b, "GameFontHighlightSmall", 12, 178, 276, 35, "CENTER", description)
	note.Do("SetTextColor", 0.78, 0.78, 0.8)
	note.Do("SetWordWrap", true)
	t := b.Get("caption")
	t.Do("ClearAllPoints")
	place(t, b, 16, 218, 268, 29)
	return b
}
func showSetup() {
	if Call("InCombatLockdown").Has() {
		Call("print", L("combat"))
		return
	}
	if !wizard.Has() {
		wizard = Call("CreateFrame", "Frame", "NSGoHubSetup", World.Get("UIParent"))
		wizard.Do("SetFrameStrata", "FULLSCREEN_DIALOG")
		wizard.Do("SetScript", "OnHide", func() {
			if restoreHub && !Call("InCombatLockdown").Has() {
				root.Do("Show")
			}
			restoreHub = false
		})
		wizard.Do("SetPoint", "CENTER")
		wizard.Do("SetSize", 668, 443)
		wizard.Do("EnableMouse", true)
		wizard.Do("SetClampedToScreen", true)
		if World.Get("UISpecialFrames").Has() {
			Call("table.insert", World.Get("UISpecialFrames"), "NSGoHubSetup")
		}
		box(wizard, 0, 0, 668, 443, 0.012, 0.012, 0.015)
		box(wizard, 2, 2, 664, 439, 0.069, 0.069, 0.078)
		box(wizard, 2, 2, 664, 3, 0.95, 0.76, 0.19)
		ink(wizard, "GameFontNormal", 24, 15, 620, 20, "CENTER", Cat("NSGo    /    ", cfg.Get("version")))
		t := ink(wizard, "GameFontNormalLarge", 24, 37, 620, 28, "CENTER", L("choose"))
		t.Do("SetTextColor", 1, 1, 1)
		note := ink(wizard, "GameFontHighlight", 24, 68, 620, 27, "CENTER", L("explain"))
		note.Do("SetTextColor", 0.79, 0.79, 0.82)
		wizard.Set("classic", card(24, "classic", L("classic"), L("classicHint")))
		wizard.Set("dark", card(344, "dark", L("dark"), L("darkHint")))
		ink(wizard, "GameFontNormal", 25, 383, 113, 32, "LEFT", L("size"))
		scaleControls(wizard, 142, 383)
		wizard.Set("dismiss", flat(wizard, 514, 383, 130, 32, L("later"), Wrap(func() { wizard.Do("Hide") })))
	}
	if root.Has() && root.Do("IsShown").Has() {
		restoreHub = true
		root.Do("Hide")
	}
	staged = scaleValue()
	wizard.Get("scaleText").Do("SetText", Format("%d%%", staged))
	current := layoutName()
	classic := wizard.Get("classic")
	sidebar := wizard.Get("dark")
	paint(classic, current == "classic")
	paint(sidebar, current == "dark")
	classic.Get("caption").Do("SetText", L("use"))
	sidebar.Get("caption").Do("SetText", L("use"))
	if current != "" {
		wizard.Get(current).Get("caption").Do("SetText", Cat(L("current"), "  ·  ", L("selectLayout")))
		wizard.Get("dismiss").Get("caption").Do("SetText", L("cancel"))
	}
	fit(wizard, 668, 443, 100)
	wizard.Do("Show")
}

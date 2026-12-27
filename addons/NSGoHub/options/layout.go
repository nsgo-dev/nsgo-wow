package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var wizard V
var staged = 100.0
var restoreHub bool
var preset = ""

func layoutName() string {
	db := prefs()
	if db.Has() && (Text(db.Get("layout")) == "dark" || Text(db.Get("layout")) == "classic") {
		return Text(db.Get("layout"))
	}
	return ""
}
func scaleValue() float64 {
	db := prefs()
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
		fit(root, 1024, 700, scaleValue())
		root.Get("scaleText").Do("SetText", Format("%d%%", scaleValue()))
		root.Get("zoom").Do("SetValue", scaleValue())
	} else {
		fit(root, 900, 598, scaleValue())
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
	db := prefs()
	db.Set("layout", layout)
	db.Set("hubScale", scale)
	if wizard.Has() && wizard.Do("IsShown").Has() && preset != "" {
		recommend(preset)
		preset = ""
	}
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
		ensurePrefs().Set("hubScale", n)
		sizePanel()
	}
}
func scaleControls(parent V, x, y float64) {
	flat(parent, x, y, 34, 32, "−", Wrap(func() { adjust(parent, -5) }))
	parent.Set("scaleText", ink(parent, "GameFontHighlight", x+36, y, 68, 32, "CENTER", ""))
	parent.Set("increase", flat(parent, x+106, y, 34, 32, "+", Wrap(func() { adjust(parent, 5) })))
	flat(parent, x+148, y, 106, 32, L("defaultScale"), Wrap(func() { adjust(parent, 0) }))
}

// The two layout thumbnails live in the same atlas as the controls, so
// setup never needs to instantiate a full panel just to show its preview.
func card(x float64, key, title, description string) V {
	b := flat(wizard, x, 170, 341, 276, "", Wrap(func() { applyLayout(key, staged) }))
	b.Get("bg").Do("Hide")
	b.Get("glow").Do("SetSize", 341, 276)
	panel(b, 0, 0, 341, 276)
	thumb := tex(b, "ARTWORK", 20, 17, 301, 145)
	if key == "dark" {
		crop(thumb, 307, 335, 300, 168)
	} else {
		crop(thumb, 2, 335, 300, 168)
	}
	b.Set("layoutChoice", key)
	ink(b, "GameFontNormalLarge", 20, 170, 300, 26, "LEFT", title)
	note := ink(b, "GameFontHighlightSmall", 20, 197, 300, 24, "LEFT", description)
	muted(note)
	t := b.Get("caption")
	t.Do("ClearAllPoints")
	place(t, b, 20, 229, 300, 32)
	b.Set("select", surface(b, 20, 229, 300, 32, 1))
	return b
}
func highlightCard(b V, active bool) {
	sprite(b.Get("select"), 1)
	accent(b.Get("caption"))
	b.Get("caption").Do("SetText", L("use"))
	if active {
		sprite(b.Get("select"), 6)
		b.Get("caption").Do("SetTextColor", 0.04, 0.14, 0.19)
		b.Get("caption").Do("SetText", Cat(L("current"), "  ·  ", L("selectLayout")))
	}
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
				details()
				root.Do("Show")
			}
			restoreHub = false
		})
		wizard.Do("SetPoint", "CENTER")
		wizard.Do("SetSize", 768, 536)
		wizard.Do("EnableMouse", true)
		wizard.Do("SetClampedToScreen", true)
		if World.Get("UISpecialFrames").Has() {
			Call("table.insert", World.Get("UISpecialFrames"), "NSGoHubSetup")
		}
		backdrop(wizard, 768, 536)
		scene(wizard, 1, 1, 766, 182)
		symbol(wizard, 28, 21, 32, 40)
		accent(ink(wizard, "GameFontNormal", 69, 24, 350, 26, "LEFT", Cat("NSGo    /    v", cfg.Get("version"))))
		ink(wizard, "GameFontNormalHuge", 31, 61, 475, 42, "LEFT", L("choose"))
		note := ink(wizard, "GameFontHighlight", 32, 106, 395, 43, "LEFT", L("explain"))
		note.Do("SetWordWrap", true)
		note.Do("SetTextColor", 0.8, 0.88, 0.97)
		wizard.Set("classic", card(32, "classic", L("classic"), L("classicHint")))
		wizard.Set("dark", card(395, "dark", L("dark"), L("darkHint")))
		ink(wizard, "GameFontNormal", 32, 474, 116, 32, "LEFT", L("size"))
		scaleControls(wizard, 149, 474)
		wizard.Set("preset", flat(wizard, 415, 474, 171, 32, "", Wrap(func(self V) {
			if preset == "" {
				preset = "starter"
				self.Get("caption").Do("SetText", L("preset"))
			} else if preset == "starter" {
				preset = "role"
				self.Get("caption").Do("SetText", L("role"))
			} else {
				preset = ""
				self.Get("caption").Do("SetText", L("noPreset"))
			}
			paint(self, preset != "")
		})))
		wizard.Set("dismiss", flat(wizard, 599, 474, 137, 32, L("later"), Wrap(func() { wizard.Do("Hide") })))
	}
	if root.Has() && root.Do("IsShown").Has() {
		restoreHub = true
		root.Do("Hide")
	}
	preset = ""
	wizard.Get("preset").Get("caption").Do("SetText", L("noPreset"))
	paint(wizard.Get("preset"), false)
	staged = scaleValue()
	wizard.Get("scaleText").Do("SetText", Format("%d%%", staged))
	current := layoutName()
	highlightCard(wizard.Get("classic"), current == "classic")
	highlightCard(wizard.Get("dark"), current == "dark")
	if current != "" {
		wizard.Get("dismiss").Get("caption").Do("SetText", L("cancel"))
	}
	fit(wizard, 768, 536, 100)
	wizard.Do("Show")
}

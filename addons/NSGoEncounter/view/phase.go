package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// The player marks transitions. We don't infer phases from protected combat data.
var strip V
var activePlan V
var rehearsal = false
var phase = 0.0
var anchor = 0.0

func endPlan() {
	pull++
	activePlan = Wrap(nil)
	rehearsal = false
	if strip.Has() {
		strip.Do("Hide")
	}
}
func phaseOf(entry V) float64 {
	if entry.Get("phase").Has() {
		return Number(entry.Get("phase"))
	}
	return 1
}
func paintStrip() {
	if !activePlan.Has() {
		return
	}
	elapsed := Number(Call("GetTime")) - anchor
	i := 1
	var upcoming V
	next := false
	for activePlan.Get(i).Has() && i <= 12 {
		entry := activePlan.Get(i)
		if phaseOf(entry) == phase && Number(entry.Get("at")) > elapsed && !upcoming.Has() {
			upcoming = entry
		}
		if phaseOf(entry) == phase+1 {
			next = true
		}
		i++
	}
	strip.Get("advance").Do("SetShown", next)
	title := L("live")
	if rehearsal {
		title = L("practice")
	}
	strip.Get("title").Do("SetText", Cat(title, "  ·  P", phase, "     ", suite.Get("time").Invoke(elapsed)))
	if upcoming.Has() {
		strip.Get("next").Do("SetText", Format("%0.1fs   %s", Number(upcoming.Get("at"))-elapsed, upcoming.Get("text")))
	} else if next {
		strip.Get("next").Do("SetText", L("awaitPhase"))
	} else {
		// Keep the last alert visible for a second before releasing the strip.
		if elapsed > Number(activePlan.Get(i-1).Get("at"))+1 {
			endPlan()
			return
		}
		strip.Get("next").Do("SetText", L("finished"))
	}
}
func startPhase(stage float64) {
	if !activePlan.Has() {
		return
	}
	pull++
	anchor = Number(Call("GetTime"))
	phase = stage
	i := 1
	for activePlan.Get(i).Has() && i <= 12 {
		tip := activePlan.Get(i)
		if phaseOf(tip) == phase {
			scheduleTip(pull, Number(tip.Get("at")), Text(tip.Get("text")))
		}
		i++
	}
	paintStrip()
}
func stripText(y float64, font string) V {
	label := strip.Do("CreateFontString", nil, "OVERLAY", font)
	label.Do("SetPoint", "TOPLEFT", 13, y)
	label.Do("SetSize", 242, 22)
	label.Do("SetJustifyH", "LEFT")
	label.Do("SetWordWrap", false)
	return label
}
func beginPlan(notes V, practice bool) {
	endPlan()
	if !notes.Has() || !notes.Get(1).Has() || !World.Get("C_Timer").Has() || !World.Get("C_Timer").Get("After").Has() {
		return
	}
	if !strip.Has() {
		strip = suite.Get("panel").Invoke(388, 62)
		strip.Do("SetPoint", "TOP", 0, -212)
		strip.Get("accentEdge").Do("SetColorTexture", 0.99, 0.68, 0.22, 1)
		strip.Set("title", stripText(-7, "GameFontHighlightSmall"))
		strip.Set("next", stripText(-31, "GameFontHighlight"))
		strip.Get("next").Do("SetTextColor", 1, 0.83, 0.42)
		strip.Set("advance", suite.Get("smallButton").Invoke(strip, 258, 18, 88, L("advance"), func() {
			if activePlan.Has() && strip.Get("advance").Do("IsShown").Has() {
				startPhase(phase + 1)
			}
		}))
		suite.Get("smallButton").Invoke(strip, 351, 18, 27, "×", endPlan)
		strip.Do("SetScript", "OnUpdate", func(self, dt V) {
			if !activePlan.Has() || !self.Do("IsShown").Has() {
				return
			}
			delay := 0.0
			if self.Get("delay").Has() {
				delay = Number(self.Get("delay"))
			}
			delay = delay + Number(dt)
			if delay >= 0.1 {
				paintStrip()
				delay = 0
			}
			self.Set("delay", delay)
		})
	}
	activePlan = notes
	rehearsal = practice
	strip.Do("Show")
	startPhase(1)
}

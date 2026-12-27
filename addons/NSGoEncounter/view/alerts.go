package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var alerts V
var lastAlert = -10.0

func speak() bool {
	v := World.Get("C_VoiceChat")
	if !v.Has() || !v.Get("GetTtsVoices").Has() || !v.Get("SpeakText").Has() {
		return false
	}
	voices := Call("C_VoiceChat.GetTtsVoices")
	if !voices.Has() || !voices.Get(1).Has() {
		return false
	}
	// Speak only our own localized phrase. No restricted boss data is used.
	return Call("pcall", v.Get("SpeakText"), voices.Get(1).Get("voiceID"), L("notice"), 0, 80, false).Has()
}
func notify(test bool) {
	db := suite.Get("db").Invoke(Name)
	now := Number(Call("GetTime"))
	if !test && (!db.Get("alerts").Has() || now-lastAlert < 2) {
		return
	}
	if !test {
		lastAlert = now
	}
	if World.Get("UIErrorsFrame").Has() {
		World.Get("UIErrorsFrame").Do("AddMessage", L("notice"), 1, 0.72, 0.25)
	} else {
		Call("print", L("notice"))
	}
	if db.Get("voice").Has() && !speak() && test {
		Call("print", L("noVoice"))
	}
}
func listen() {
	if alerts.Has() {
		alerts.Do("UnregisterAllEvents")
	}
	db := World.Get("NSGoEncounterDB")
	if !db.Has() || !db.Get("alerts").Has() || !World.Get("C_EncounterTimeline").Has() {
		return
	}
	if !alerts.Has() {
		alerts = Call("CreateFrame", "Frame")
		alerts.Do("SetScript", "OnEvent", func() { notify(false) })
	}
	alerts.Do("RegisterEvent", "ENCOUNTER_TIMELINE_EVENT_HIGHLIGHT")
}
func state(key string) string {
	if suite.Get("db").Invoke(Name).Get(key).Has() {
		return L("on")
	}
	return L("off")
}
func alertButton(b V, i int) {
	db := suite.Get("db").Invoke(Name)
	if i == 1 {
		db.Set("alerts", !db.Get("alerts").Has())
	} else if i == 2 {
		db.Set("voice", !db.Get("voice").Has())
		if db.Get("voice").Has() {
			db.Set("alerts", true)
		}
	} else {
		notify(true)
		return
	}
	listen()
}

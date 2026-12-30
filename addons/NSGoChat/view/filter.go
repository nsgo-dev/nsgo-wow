package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var installed bool
var blocked = Table()

func hideLine(self, event, message V) bool {
	if !suite.Get("safe").Invoke(message).Has() || !message.Has() {
		return false
	}
	text := Call("string.lower", message)
	i := 1
	for blocked.Get(i).Has() {
		if Call("string.find", text, blocked.Get(i), 1, true).Has() {
			return true
		}
		i++
	}
	return false
}
func configureFilter() bool {
	db := suite.Get("db").Invoke(Name)
	enable := db.Get("muteEnabled").Has()
	if enable == installed {
		return true
	}
	util := World.Get("ChatFrameUtil")
	add := World.Get("ChatFrame_AddMessageEventFilter")
	remove := World.Get("ChatFrame_RemoveMessageEventFilter")
	if util.Has() && util.Get("AddMessageEventFilter").Has() && util.Get("RemoveMessageEventFilter").Has() {
		add = util.Get("AddMessageEventFilter")
		remove = util.Get("RemoveMessageEventFilter")
	}
	if !add.Has() || !remove.Has() {
		return false
	}
	f := remove
	if enable {
		f = add
	}
	f.Invoke("CHAT_MSG_CHANNEL", hideLine)
	f.Invoke("CHAT_MSG_YELL", hideLine)
	f.Invoke("CHAT_MSG_SAY", hideLine)
	installed = enable
	return true
}
func closeFilter(b V) {
	if b.Get("opPanel").Has() && b.Get("opPanel").Get("entry").Has() {
		box := b.Get("opPanel").Get("entry")
		box.Do("ClearFocus")
		box.Do("SetText", "")
	}
	b.Set("opInput", nil)
	b.Set("opSelect", nil)
	b.Set("muteNote", nil)
}
func filterControls(b V) {
	db := suite.Get("db").Invoke(Name)
	label := L("enableMute")
	if installed {
		label = L("disableMute")
	}
	note := L("channels")
	if b.Get("muteNote").Has() {
		note = Text(b.Get("muteNote"))
	}
	if b.Get("opInput").Has() {
		b.Get("controls").Invoke(L("applyMute"), L("dismiss"), nil, note)
	} else {
		count := 0
		for db.Get("words").Has() && db.Get("words").Get(count+1).Has() {
			count++
		}
		b.Get("controls").Invoke(Format(L("words"), count), label, nil, note)
	}
}
func filterAction(b V, k int) {
	db := suite.Get("db").Invoke(Name)
	if b.Get("opInput").Has() {
		if k == 2 {
			closeFilter(b)
			return
		}
		src := Text(b.Get("opPanel").Get("entry").Do("GetText"))
		if Number(Call("string.len", src)) > 512 || Call("string.find", src, "[|%c]").Has() {
			b.Set("muteNote", L("badWords"))
			return
		}
		items := suite.Get("fields").Invoke(Call("string.gsub", src, "，", ","), ",")
		list := Table()
		i := 1
		for items.Get(i).Has() {
			term := Call("string.match", items.Get(i), "^%s*(.-)%s*$")
			if term.Has() && term != Wrap("") {
				Call("table.insert", list, Call("string.lower", term))
			}
			i++
		}
		db.Set("words", list)
		blocked = list
		closeFilter(b)
	} else if k == 1 {
		input := ""
		if db.Get("words").Has() {
			input = Text(Call("table.concat", db.Get("words"), ","))
		}
		b.Set("opInput", input)
		b.Set("opSelect", true)
		b.Set("muteNote", L("editWords"))
		return
	} else if k == 2 && installed {
		db.Set("muteEnabled", nil)
	}
	if k == 1 || !installed {
		if db.Get("words").Has() && db.Get("words").Get(1).Has() {
			db.Set("muteEnabled", true)
		} else {
			db.Set("muteEnabled", nil)
			b.Set("muteNote", L("editWords"))
		}
	}
	if !configureFilter() {
		db.Set("muteEnabled", nil)
		b.Set("muteNote", L("noFilter"))
	}
}

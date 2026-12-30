package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Keep the original visual settings for this UI session only.
var originals = Table()

func usable(frame V) bool {
	return frame.Has() && (!frame.Get("IsForbidden").Has() || !frame.Do("IsForbidden").Has()) && frame.Get("GetFont").Has() && frame.Get("GetFading").Has() && frame.Get("SetFading").Has() && frame.Get("SetFont").Has()
}

var suite = World.Get("NSGoWoW")
var bar V

func draftChannel(command string) {
	if Call("InCombatLockdown").Has() || World.Get("CHAT_FOCUS_OVERRIDE").Has() {
		return
	}
	util := World.Get("ChatFrameUtil")
	if util.Has() && util.Get("OpenChat").Has() {
		if util.Get("GetActiveWindow").Has() && util.Get("GetActiveWindow").Invoke().Has() {
			return
		}
		util.Get("OpenChat").Invoke(command)
	} else if World.Get("ChatFrame_OpenChat").Has() && (!World.Get("ChatEdit_GetActiveWindow").Has() || !Call("ChatEdit_GetActiveWindow").Has()) {
		Call("ChatFrame_OpenChat", command)
	}
}
func channel(i int, title, command string) {
	bar.Get("button").Invoke(i, 17+Number(i-1)*55, 51, title, func() { draftChannel(command) })
}

// A zone change can reassign the same channel number to a different name.
func joinedChannel(index V) V {
	if !World.Get("GetChannelName").Has() {
		return Wrap(nil)
	}
	id, name := Results2(Call("GetChannelName", index))
	if suite.Get("safe").Invoke(id).Has() && id == index && suite.Get("safe").Invoke(name).Has() && name.Has() && name != Wrap("") {
		return name
	}
	return Wrap(nil)
}
func channelRows(b V) {
	i := 1
	for i <= 10 {
		name := joinedChannel(Wrap(i))
		if name.Has() {
			token := Table()
			token.Set("joinedIndex", i)
			token.Set("joinedName", name)
			b.Get("row").Invoke(Cat(i, ". ", name), L("draft"), token)
		}
		i++
	}
}
func restore() {
	db := suite.Get("db").Invoke(Name)
	if db.Get("words").Has() {
		blocked = db.Get("words")
	}
	configureFilter()
	if !suite.Get("db").Invoke(Name).Get("restore").Has() {
		if bar.Has() {
			bar.Do("Hide")
		}
		return
	}
	if !bar.Has() {
		bar = suite.Get("floating").Invoke(Name, 518, 0, -164)
		channel(1, L("say"), "/s ")
		channel(2, L("party"), "/p ")
		channel(3, L("guild"), "/g ")
		channel(4, L("raid"), "/raid ")
		channel(5, L("instance"), "/i ")
		channel(6, L("whisper"), "/w ")
		buildPalette()
	}
	palette(false)
	colorLabel()
	bar.Do("Show")
}
func render(b V, mode string) {
	filterControls(b)
	toggle := L("showBar")
	if suite.Get("db").Invoke(Name).Get("restore").Has() {
		toggle = L("hideBar")
	}
	b.Get("footer").Invoke(toggle, L("larger"), L("smaller"), L("barHelp"))

	i := 1
	for i <= 10 {
		f := World.Get(Cat("ChatFrame", i))
		if usable(f) && (f.Do("IsShown").Has() || originals.Get(f).Has()) {
			title := Wrap(Format(L("label"), i))
			if World.Get("GetChatWindowInfo").Has() {
				name := Call("GetChatWindowInfo", i)
				if name.Has() && Text(name) != "" {
					title = name
				}
			}
			size := Nth(2, f.Do("GetFont"))
			if size.Has() {
				fading := L("off")
				if f.Do("GetFading").Has() {
					fading = L("on")
				}
				value := Cat(Format("%.0f", size), "  ·  ", fading)
				if mode == "font" {
					next := Number(size) + 2
					if next > 22 {
						next = 10
					}
					value = Format("%.0f  →  %.0f", size, next)
				} else if mode == "fade" {
					value = fading
				} else if mode == "reset" {
					value = L("default")
					if originals.Get(f).Has() {
						value = L("original")
					}
				}
				b.Get("row").Invoke(title, value, f)
			}
		}
		i++
	}
	if mode == "windows" {
		channelRows(b)
	}
	if mode == "font" || mode == "fade" {
		b.Get("row").Invoke(L("hint"), "")
	}
}
func pick(f V, mode string) {
	if mode == "windows" && f.Has() && f.Get("joinedIndex").Has() {
		index := f.Get("joinedIndex")
		if joinedChannel(index) == f.Get("joinedName") && f.Get("joinedName").Has() {
			draftChannel(Cat("/", index, " "))
		}
		return
	}
	if !usable(f) || mode == "windows" {
		return
	}
	if mode == "reset" {
		state := originals.Get(f)
		if state.Has() {
			f.Do("SetFont", state.Get("path"), state.Get("size"), state.Get("flags"))
			f.Do("SetFading", state.Get("fade"))
			originals.Set(f, nil)
		}
		return
	}
	if mode == "font" {
		resize(f, true, true)
	} else if mode == "fade" {
		resize(f, false, true)
	}
}
func resize(f V, larger, cycle bool) {
	path, size, flags := Results3(f.Do("GetFont"))
	if !path.Has() || !size.Has() {
		return
	}
	if !originals.Get(f).Has() {
		state := Table()
		state.Set("path", path)
		state.Set("size", size)
		state.Set("flags", flags)
		state.Set("fade", f.Do("GetFading"))
		originals.Set(f, state)
	}
	if cycle && !larger {
		f.Do("SetFading", !f.Do("GetFading").Has())
	} else {
		n := Number(size) + 2
		if !larger {
			n = Number(size) - 2
		}
		if !cycle && (n < 10 || n > 22) {
			return
		}
		if n > 22 {
			n = 10
		}
		f.Do("SetFont", path, n, flags)
	}
}
func main() {
	Private.Set("Render", render)
	Private.Set("Pick", pick)
	Private.Set("Restore", restore)
	Private.Set("Operate", filterAction)
	Private.Set("Switch", closeFilter)
	Private.Set("Release", closeFilter)
	Private.Set("ActionButton", func(b V, i int) {
		if i == 1 {
			db := suite.Get("db").Invoke(Name)
			db.Set("restore", !db.Get("restore").Has())
			restore()
			return
		}
		j := 1
		for j <= 10 {
			f := World.Get(Cat("ChatFrame", j))
			if usable(f) && f.Do("IsShown").Has() {
				resize(f, i == 2, false)
			}
			j++
		}
	})
}

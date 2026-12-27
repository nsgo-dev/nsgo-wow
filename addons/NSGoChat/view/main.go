package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

// Keep the original visual settings for this UI session only.
var originals = Table()

func usable(frame V) bool {
	return frame.Has() && (!frame.Get("IsForbidden").Has() || !frame.Do("IsForbidden").Has()) && frame.Get("GetFont").Has() && frame.Get("GetFading").Has() && frame.Get("SetFading").Has() && frame.Get("SetFont").Has()
}
func render(b V, mode string) {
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
	if mode == "font" || mode == "fade" {
		b.Get("row").Invoke(L("hint"), "")
	}
}
func pick(f V, mode string) {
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
	if mode == "fade" {
		f.Do("SetFading", !f.Do("GetFading").Has())
	} else if mode == "font" {
		n := Number(size) + 2
		if n > 22 {
			n = 10
		}
		f.Do("SetFont", path, n, flags)
	}
}
func main() { Private.Set("Render", render); Private.Set("Pick", pick) }

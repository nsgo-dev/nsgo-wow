package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

var cfg = Config()

func setup(cell, label, tool, execute, db V) V {
	root := World.Get("NSGoWoW").Get("panel").Invoke(400, 300)
	root.Do("SetPoint", "CENTER")
	root.Do("SetFrameStrata", "DIALOG")
	root.Do("Hide")
	title := label.Invoke(root, 10, -10, "TOPLEFT")
	tool.Invoke(root, "5", 158, func() { execute.Invoke("5") })
	tool.Invoke(root, "20", 108, func() { execute.Invoke("20") })
	tool.Invoke(root, "40", 58, func() { execute.Invoke("40") })
	tool.Invoke(root, L("close"), 8, func() { execute.Invoke("live") })
	tool.Invoke(root, L("sort"), 220, func() { execute.Invoke("sort") })
	tool.Invoke(root, L("power"), 270, func() { execute.Invoke("power") })
	tool.Invoke(root, L("percent"), 320, func() { execute.Invoke("percent") })
	tool.Invoke(root, L("wrapGroups"), 370, func() { execute.Invoke("columns") })
	cells := Table()
	headers := Table()
	count := 0.0
	return Wrap(func(n float64) {
		if n == -1 {
			n = count
		}
		count = n
		if n == 0 {
			root.Do("Hide")
			return
		}
		w := Number(cfg.Get("raidwidth"))
		h := Number(cfg.Get("raidheight"))
		gap := Number(cfg.Get("raidgap"))
		if db.Get("width").Has() {
			w = Number(db.Get("width"))
		}
		if db.Get("height").Has() {
			h = Number(db.Get("height"))
		}
		if db.Get("gap").Has() {
			gap = Number(db.Get("gap"))
		}
		cols := n / 5
		if db.Get("columns") == Wrap(2) || db.Get("columns") == Wrap(4) {
			cols = Number(Call("math.min", cols, db.Get("columns")))
		}
		band := 24 + 5*(h+gap)
		height := 36 + Number(Call("math.ceil", n/5/cols))*band
		width := Number(Call("math.max", 620, 10+cols*(w+gap)-gap))
		root.Do("SetSize", width, height)
		root.Do("SetScale", Call("math.min", db.Get("scale"), (Number(World.Get("UIParent").Do("GetWidth"))-24)/width, (Number(World.Get("UIParent").Do("GetHeight"))-24)/height))
		title.Do("SetText", Cat("|cff62dfc0NSGo Cell|r    ", L("preview"), " ", n, "   ·   ", cols, " × ", Call("math.ceil", n/5/cols)))
		i := 1.0
		for i <= 40 {
			col := Number(Call("math.floor", (i-1)/5))
			row := Number(Call("math.fmod", i-1, 5))
			offset := Number(Call("math.floor", col/cols)) * band
			x := (width-cols*(w+gap)+gap)/2 + Number(Call("math.fmod", col, cols))*(w+gap)
			if row == 0 {
				if i <= n && !headers.Get(i).Has() {
					headers.Set(i, label.Invoke(root, 0, 0, "TOPLEFT"))
				}
				header := headers.Get(i)
				if header.Has() {
					header.Do("ClearAllPoints")
					header.Do("SetPoint", "TOPLEFT", root, "TOPLEFT", x, -34-offset)
					header.Do("SetText", Cat(L("group"), col+1))
					header.Do("SetShown", i <= n)
				}
			}
			if i <= n {
				if !cells.Get(i).Has() {
					cells.Set(i, cell.Invoke(root, false))
				}
				f := cells.Get(i)
				f.Do("ClearAllPoints")
				f.Do("SetPoint", "TOPLEFT", root, "TOPLEFT", x, -53-offset-row*(h+gap))
				f.Do("SetSize", w, h)
				f.Do("Show")
				pct := 40 + Number(Call("math.fmod", i*23, 61))
				hp := f.Get("hp")
				hp.Do("SetValue", pct)
				job := row
				if !db.Get("sort").Has() {
					job = Number(Call("math.fmod", i+col, 5))
				}
				role := L("damage")
				hp.Do("SetStatusBarColor", 0.16, 0.43, 0.7)
				if job == 0 {
					role = L("tank")
					hp.Do("SetStatusBarColor", 0.64, 0.33, 0.19)
				} else if job == 1 {
					role = L("heal")
					hp.Do("SetStatusBarColor", 0.11, 0.54, 0.42)
				} else if job == 3 {
					hp.Do("SetStatusBarColor", 0.54, 0.29, 0.63)
				}
				f.Get("role").Do("SetText", role)
				f.Get("who").Do("SetText", Format(L("member"), i))
				f.Get("power").Do("SetShown", db.Get("power"))
				f.Get("power").Do("SetValue", 20+Number(Call("math.fmod", i*7, 80)))
				if db.Get("power").Has() {
					hp.Do("SetPoint", "BOTTOMRIGHT", -2, 6)
				} else {
					hp.Do("SetPoint", "BOTTOMRIGHT", -2, 2)
				}
				if db.Get("percent").Has() {
					f.Get("value").Do("SetText", Cat(pct, "%"))
				} else {
					f.Get("value").Do("SetText", "")
				}
			} else if cells.Get(i).Has() {
				cells.Get(i).Do("Hide")
			}
			i++
		}
		root.Do("Show")
	})
}
func main() { World.Set(Name, setup) }

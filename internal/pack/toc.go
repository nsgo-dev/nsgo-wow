package pack

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// WoW uses Category for folding and Group for a single level of indentation.
// Every distribution contains Runtime, even when Hub is absent.
type listEntry struct {
	title, section, notes string
}

var runtimeListing = map[string]listEntry{
	"enUS": {"Core Library", "", "Shared runtime required by all NSGo add-ons. Keep this enabled."},
	"zhCN": {"基础库", "", "所有 NSGo 插件共用的运行库，请保持启用。"},
	"zhTW": {"基礎庫", "", "所有 NSGo 插件共用的執行階段，請保持啟用。"},
}

func (b *Builder) toc(f Files, id, version, icon string, listing map[string]listEntry, extra string, scripts ...string) {
	if icon == "" {
		icon = "INV_Misc_EngGizmos_19"
	}
	var out strings.Builder
	fmt.Fprintf(&out, "## Interface: %d\n## Version: %s\n", b.Interface, version)
	fmt.Fprintf(&out, "## Category: NSGo Suite\n## Category-zhCN: NSGo 整合包\n## Category-zhTW: NSGo 整合包\n## Group: %s\n## IconTexture: Interface\\Icons\\%s\n", Runtime, icon)
	for _, locale := range slices.Sorted(maps.Keys(listing)) {
		entry := listing[locale]
		suffix := "-" + locale
		if locale == "enUS" {
			suffix = ""
		}
		title := entry.title
		if strings.HasSuffix(id, "_Options") {
			label := "Options"
			switch locale {
			case "zhCN":
				label = "选项"
			case "zhTW":
				label = "選項"
			}
			if b.Addons[strings.TrimSuffix(id, "_Options")].Deferred {
				label = "On demand"
				if locale == "zhCN" {
					label = "按需加载"
				} else if locale == "zhTW" {
					label = "按需載入"
				}
			}
			title += " |cff9baec2(" + label + ")|r"
		}
		if id == Runtime || b.Addons[id].Catalog {
			title = "|cff54dbc5" + title + "|r"
		} else {
			title = "|cff9baec2[" + entry.section + "]|r " + title
		}
		fmt.Fprintf(&out, "## Title%s: [NSGo] %s\n## Notes%s: %s\n", suffix, title, suffix, entry.notes)
	}
	out.WriteString(extra)
	out.WriteString(strings.Join(scripts, "\n"))
	out.WriteByte('\n')
	f[id+"/"+id+".toc"] = []byte(out.String())
}

package pack

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var localeCode = regexp.MustCompile("^[a-z]{2}[A-Z]{2}$")
var placeholder = regexp.MustCompile(`%([-+0-9.]*[dfs]|%)`)

// Missing translations fall back to English at build time. Only the selected
// dictionary is constructed on the client. Notes belong to the TOC alone.
func loadLocales(dir string, a Addon) (map[string]map[string]string, map[string]listEntry, error) {
	base := map[string]string{}
	files, err := os.ReadDir(filepath.Join(dir, "locales"))
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, err
	}
	if len(files) > 0 {
		if err = read(filepath.Join(dir, "locales", "enUS.json"), &base); err != nil {
			return nil, nil, err
		}
		if base == nil {
			return nil, nil, fmt.Errorf("empty English catalog")
		}
	}
	if _, ok := base["listTitle"]; !ok {
		base["listTitle"] = strings.TrimPrefix(a.Title, "NSGo ")
	}
	base["category"] = a.Category
	base["description"] = a.Description
	result := map[string]map[string]string{"enUS": base}

	for _, file := range files {
		name := file.Name()
		if name == "enUS.json" || strings.HasPrefix(name, ".") {
			continue
		}
		code := strings.TrimSuffix(name, ".json")
		if !localeCode.MatchString(code) || name == code {
			return nil, nil, fmt.Errorf("invalid locale %q", name)
		}
		var translation map[string]string
		if err = read(filepath.Join(dir, "locales", name), &translation); err != nil {
			return nil, nil, err
		}
		dict := maps.Clone(base)
		for key, value := range translation {
			original, exists := base[key]
			if !exists || strings.TrimSpace(value) == "" || strings.ContainsAny(value, "\r\n\x00") {
				return nil, nil, fmt.Errorf("%s: invalid translation %q", code, key)
			}
			if !slices.Equal(placeholder.FindAllString(original, -1), placeholder.FindAllString(value, -1)) {
				return nil, nil, fmt.Errorf("%s: format mismatch in %s", code, key)
			}
			dict[key] = value
		}
		result[code] = dict
	}
	listing := make(map[string]listEntry, len(result))
	for code, dict := range result {
		name := dict["listTitle"]
		if strings.ContainsAny(name, "\r\n\x00") || strings.TrimSpace(name) == "" && a.Title != "" {
			return nil, nil, fmt.Errorf("%s: invalid listTitle", code)
		}
		listing[code] = listEntry{name, dict["category"], dict["description"]}
		delete(dict, "description")
		delete(dict, "listTitle")
	}
	// Newly scaffolded modules may have no translations yet. Keep the
	// suite's localized category and options labels in every distribution.
	for _, code := range []string{"zhCN", "zhTW"} {
		if _, ok := listing[code]; !ok {
			listing[code] = listing["enUS"]
		}
	}
	return result, listing, nil
}

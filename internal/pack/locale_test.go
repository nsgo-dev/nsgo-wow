package pack

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTranslationValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "locales")
	if err := os.Mkdir(path, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(path, name+".json"), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("enUS", `{"count":"Count %d","help":"Help"}`)
	write("zhCN", `{"count":"数量 %d"}`)
	dict, _, err := loadLocales(dir, Addon{Category: "Group"})
	if err != nil {
		t.Fatal(err)
	}
	if dict["zhCN"]["help"] != "Help" {
		t.Fatal("missing fallback")
	}
	for _, bad := range []string{`{"count":"%s"}`, `{"count":"%d %d"}`, `{"unknown":"?"}`} {
		write("zhCN", bad)
		if _, _, err = loadLocales(dir, Addon{}); err == nil {
			t.Fatal(bad)
		}
	}
}

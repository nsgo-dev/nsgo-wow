package tests

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-luavm"
	"github.com/nsgo-dev/nsgo-wow/internal/pack"
	lua "github.com/yuin/gopher-lua"
)

func builder(t *testing.T) *pack.Builder {
	t.Helper()
	s, err := pack.Open("..")
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Builder()
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func TestDistributions(t *testing.T) {
	b := builder(t)
	groups := [][]string{b.IDs}
	for _, ids := range b.Profiles {
		groups = append(groups, ids)
	}
	for _, id := range b.IDs {
		groups = append(groups, []string{id})
	}
	l := lua.NewState()
	defer l.Close()
	var shared []byte
	for _, ids := range groups {
		f, err := b.Files(ids)
		if err != nil {
			t.Fatal(err)
		}
		selected, err := b.Resolve(ids)
		if err != nil {
			t.Fatal(err)
		}
		copies := 0
		for path, data := range f {
			copies += bytes.Count(data, []byte(luavm.Runtime()))
			if strings.HasSuffix(path, ".lua") {
				if _, err := l.Load(bytes.NewReader(data), path); err != nil {
					t.Fatal(err)
				}
			} else if strings.HasSuffix(path, ".toc") {
				dir := filepath.Dir(path)
				checkListing(t, dir, data, f)
				if dir != pack.Runtime && !strings.HasSuffix(dir, "_Options") && !slices.Contains(selected, dir) {
					t.Fatal("unselected plugin", dir)
				}
				if strings.HasSuffix(dir, "_Options") && !strings.Contains(string(data), "## LoadOnDemand: 1") {
					t.Fatal(path)
				}
				for line := range strings.SplitSeq(string(data), "\n") {
					if strings.HasSuffix(line, ".lua") && f[dir+"/"+line] == nil {
						t.Fatal("missing", line)
					}
				}
			} else if path == "NSGoHub_Options/Suite.tga" {
				if !slices.Contains(selected, "NSGoHub") || len(data) != 18+1024*512*4 || data[2] != 2 || data[16] != 32 {
					t.Fatal("invalid Hub texture")
				}
			} else {
				t.Fatal(path)
			}
		}
		if copies != 1 {
			t.Fatalf("%v: %d interpreters", ids, copies)
		}
		rt := f["NSGoRuntime/Runtime.lua"]
		if shared != nil && !bytes.Equal(shared, rt) {
			t.Fatal("incompatible runtime variants")
		}
		shared = rt
		for _, id := range selected {
			if !bytes.Contains(f[id+"/"+id+".toc"], []byte("## Dependencies: NSGoRuntime")) {
				t.Fatal(id)
			}
		}
		var buf bytes.Buffer
		if err := f.Zip(&buf); err != nil {
			t.Fatal(err)
		}
		r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if err != nil || len(r.File) != len(f) {
			t.Fatal("bad zip", err)
		}
	}
}
func TestRepeatableBuild(t *testing.T) {
	build := func() []byte {
		b := builder(t)
		f, err := b.Files(b.IDs)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := f.Zip(&buf); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	if !bytes.Equal(build(), build()) {
		t.Fatal("non-deterministic output")
	}
}
func TestDependencies(t *testing.T) {
	s := pack.Suite{Addons: map[string]pack.Addon{"A": {Requires: []string{"B", "C"}}, "B": {Requires: []string{"C"}}, "C": {}}}
	got, err := s.Resolve([]string{"A", "B"})
	if err != nil || !slices.Equal(got, []string{"C", "B", "A"}) {
		t.Fatal(got, err)
	}
	for _, dep := range []string{"A", "missing"} {
		s.Addons["C"] = pack.Addon{Requires: []string{dep}}
		if _, err = s.Resolve([]string{"A"}); err == nil {
			t.Fatal(dep)
		}
	}
}
func TestNoScriptSources(t *testing.T) {
	err := filepath.WalkDir("..", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "dist") {
			return filepath.SkipDir
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".lua", ".luac", ".toc":
			t.Error("generated file in source tree", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Check the game's own AddOns list independently of the Hub registry.
func checkListing(t *testing.T, id string, toc []byte, files pack.Files) {
	t.Helper()
	fields := map[string]string{}
	for line := range strings.SplitSeq(string(toc), "\n") {
		if field, ok := strings.CutPrefix(line, "## "); ok {
			key, value, ok := strings.Cut(field, ": ")
			if !ok || fields[key] != "" {
				t.Fatalf("%s: malformed or duplicate directive %q", id, line)
			}
			fields[key] = value
		}
	}
	for key, want := range map[string]string{"Category": "NSGo Suite", "Category-zhCN": "NSGo 整合包", "Category-zhTW": "NSGo 整合包", "Group": pack.Runtime} {
		if fields[key] != want {
			t.Errorf("%s: %s = %q, want %q", id, key, fields[key], want)
		}
	}
	if !strings.HasPrefix(fields["IconTexture"], `Interface\Icons\`) {
		t.Errorf("%s: no built-in icon", id)
	}
	for _, suffix := range []string{"", "-zhCN", "-zhTW"} {
		if !strings.HasPrefix(fields["Title"+suffix], "[NSGo] ") || fields["Notes"+suffix] == "" {
			t.Errorf("%s: missing title or notes for %q", id, suffix)
		}
	}
	deps := fields["Dependencies"]
	if id == pack.Runtime {
		if deps != "" {
			t.Errorf("shared runtime depends on %q", deps)
		}
		return
	}
	if parent, ok := strings.CutSuffix(id, "_Options"); ok && deps != parent {
		t.Errorf("%s: options must depend on %s", id, parent)
	}
	for _, dep := range strings.Split(deps, ", ") {
		if dep == id || files[dep+"/"+dep+".toc"] == nil {
			t.Errorf("%s: invalid dependency %s", id, dep)
		}
	}
}

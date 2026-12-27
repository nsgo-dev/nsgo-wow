package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo-wow/internal/pack"
)

func TestScaffold(t *testing.T) {
	dir := t.TempDir()
	root := "../.."
	for _, d := range []string{"addons", "packages"} {
		if err := os.CopyFS(filepath.Join(dir, d), os.DirFS(filepath.Join(root, d))); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(filepath.Join(root, "suite.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "suite.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
	s, err := pack.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{"../NSGoOops", "nsx"}, {"NSGoRuntime", "nsx"}, {"NSGoHello", "nscell"}, {"NSGoCell", "nsx"}} {
		if err := scaffold(s, pair[0], pair[1]); err == nil {
			t.Fatal("accepted", pair)
		}
	}
	if err = scaffold(s, "NSGoHello", "nshello"); err != nil {
		t.Fatal(err)
	}
	s, err = pack.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(s.IDs, "NSGoHello") {
		t.Fatal("missing new plugin")
	}
	b, err := s.Builder()
	if err != nil {
		t.Fatal(err)
	}
	f, err := b.Files([]string{"NSGoHello"})
	if err != nil {
		t.Fatal(err)
	}
	if len(f) != 5 {
		t.Fatal("unexpected files", len(f))
	}
}

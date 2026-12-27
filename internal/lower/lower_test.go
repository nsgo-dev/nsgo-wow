package lower

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRejectUnsupportedAdapters(t *testing.T) {
	c, err := New("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, body := range []string{
		"a,b:=Results2(World);Call(\"print\",a,b)", "Call()", "Call(Name)", "Call(\"invalid-api\")", "Call(\"print\", missing)", "Call(\"print\", Cat())",
		"switch Name {case \"a\": Call(\"print\",Name)}",
	} {
		path := filepath.Join(dir, "main.go")
		code := "package main\nimport . \"" + nativePath + "\"\nfunc main(){" + body + "}\n"
		if err = os.WriteFile(path, []byte(code), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err = c.Compile(dir, Inputs{}); err == nil || !strings.Contains(err.Error(), "main.go:3:") {
			t.Errorf("bad diagnostic %s: %v", body, err)
		}
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo-wow/internal/pack"
)

func scaffold(s *pack.Suite, id, command string) error {
	if err := s.CheckNew(id, command); err != nil {
		return err
	}
	dir := filepath.Join(s.Root, "addons", id)
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}
	if err := os.Mkdir(filepath.Join(dir, "view"), 0755); err != nil {
		return err
	}
	meta, err := json.MarshalIndent(pack.Addon{Title: "NSGo " + strings.TrimPrefix(id, "NSGo"), Command: command, Description: "New add-on", Category: "Tools", Version: "0.1.0"}, "", "  ")
	if err != nil {
		return err
	}
	for name, data := range map[string]string{
		"addon.json": string(meta) + "\n",
		"main.go": `package main

import "github.com/nsgo-dev/nsgo-wow/packages/api"

func show(arg string) { api.Action("show", arg) }
func main()           { api.Slash(show) }
`,
		"view/main.go": `package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func show(kind, arg string) { Call("print", Name, arg) }
func main()                 { Private.Set("Action", show) }
`,
	} {
		if err = os.WriteFile(filepath.Join(dir, name), []byte(data), 0644); err != nil {
			return err
		}
	}
	return nil
}
func run(args []string) error {
	s, err := pack.Open(".")
	if err != nil {
		return err
	}
	usage := fmt.Errorf("wowpack list | all | build | profile NAME | one ID | new ID COMMAND")
	if len(args) == 0 {
		return usage
	}
	if args[0] == "new" && len(args) == 3 {
		return scaffold(s, args[1], args[2])
	}
	if args[0] == "list" && len(args) == 1 {
		for _, id := range s.IDs {
			a := s.Addons[id]
			fmt.Printf("%-18s /%-12s %s   %s\n", id, a.Command, a.Category, a.Description)
		}
		return nil
	}
	b, err := s.Builder()
	if err != nil {
		return err
	}
	write := func(name string, ids []string) error {
		if err := b.Write("dist", name, ids); err != nil {
			return err
		}
		fmt.Printf("dist/%s.zip\n", name)
		return nil
	}
	switch {
	case len(args) == 2 && args[0] == "one":
		return write(args[1], []string{args[1]})
	case len(args) == 2 && args[0] == "profile":
		if _, ok := s.Profiles[args[1]]; !ok {
			return fmt.Errorf("unknown profile %q", args[1])
		}
		return write(s.Name+"-"+args[1], s.Profiles[args[1]])
	case len(args) == 1 && (args[0] == "all" || args[0] == "build"):
		if err = write(s.Name, s.IDs); err != nil {
			return err
		}
		if args[0] == "all" {
			for _, name := range slices.Sorted(maps.Keys(s.Profiles)) {
				if err = write(s.Name+"-"+name, s.Profiles[name]); err != nil {
					return err
				}
			}
			for _, id := range s.IDs {
				if err = write(id, []string{id}); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return usage
}
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

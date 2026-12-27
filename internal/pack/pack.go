// Package pack discovers independent add-ons, resolves dependency closures,
// and emits deterministic archives with one shared runtime.
package pack

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/nsgo-dev/nsgo-luavm"
	"github.com/nsgo-dev/nsgo-wow/internal/lower"
	"github.com/nsgo-dev/nsgo-wow/internal/skin"
	"github.com/nsgo-dev/nsgo-wow/packages/grid"
)

const Runtime = "NSGoRuntime"
const apiPath = "github.com/nsgo-dev/nsgo-wow/packages/api"

// AddonLink is a fixed integration entry, never a user-supplied command.
type AddonLink struct {
	Addon   string `json:"addon"`
	Module  string `json:"module,omitempty"`
	Key     string `json:"key,omitempty"`
	Command string `json:"command,omitempty"`
}

type Addon struct {
	Links       []AddonLink `json:"links,omitempty"`
	Modes       []string    `json:"modes,omitempty"`
	ID          string      `json:"-"`
	Icon        string      `json:"icon,omitempty"`
	Title       string      `json:"title"`
	Category    string      `json:"category"`
	Description string      `json:"description"`
	Version     string      `json:"version"`
	Command     string      `json:"command"`
	Action      string      `json:"action,omitempty"`
	Requires    []string    `json:"requires,omitempty"`
	Grid        bool        `json:"grid,omitempty"`
	Deferred    bool        `json:"deferred,omitempty"`
	Catalog     bool        `json:"catalog,omitempty"`
}
type Suite struct {
	Name      string              `json:"name"`
	Version   string              `json:"version"`
	Interface int                 `json:"interface"`
	Profiles  map[string][]string `json:"profiles"`
	Root      string              `json:"-"`
	Addons    map[string]Addon    `json:"-"`
	IDs       []string            `json:"-"`
}

var validIcon = regexp.MustCompile(`^[A-Za-z0-9_]{1,100}$`)
var validID = regexp.MustCompile(`^NSGo[A-Z][A-Za-z0-9]{0,38}$`)
var externalCommand = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
var handlerKey = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)
var validCommand = regexp.MustCompile(`^ns[a-z0-9]{1,20}$`)
var validVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
var validProfile = regexp.MustCompile(`^[a-z][a-z0-9-]{0,30}$`)

func read(name string, v any) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err = d.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("trailing data in %s", name)
	}
	return nil
}
func Open(root string) (*Suite, error) {
	s := &Suite{Root: root, Addons: map[string]Addon{}}
	if err := read(filepath.Join(root, "suite.json"), s); err != nil {
		return nil, err
	}
	if strings.EqualFold(s.Name, Runtime) || !validID.MatchString(s.Name) || !validVersion.MatchString(s.Version) || s.Interface < 10000 || s.Interface > 999999 {
		return nil, fmt.Errorf("invalid suite.json")
	}
	entries, err := os.ReadDir(filepath.Join(root, "addons"))
	if err != nil {
		return nil, err
	}
	taken := map[string]string{strings.ToLower(Runtime): Runtime, strings.ToLower(s.Name): s.Name}
	commands := map[string]string{}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		id := e.Name()
		if !validID.MatchString(id) {
			return nil, fmt.Errorf("invalid plugin ID %q", id)
		}
		a := Addon{ID: id}
		if err := read(filepath.Join(root, "addons", id, "addon.json"), &a); err != nil {
			return nil, err
		}
		if (a.Icon != "" && !validIcon.MatchString(a.Icon)) || !validVersion.MatchString(a.Version) || !validCommand.MatchString(a.Command) || a.Title == "" || a.Description == "" || a.Category == "" || strings.ContainsAny(a.Title+a.Description+a.Category, "\r\n\x00") {
			return nil, fmt.Errorf("%s: invalid metadata", id)
		}
		if other := taken[strings.ToLower(id)]; other != "" {
			return nil, fmt.Errorf("%s conflicts with %s", id, other)
		}
		if other := commands[a.Command]; other != "" {
			return nil, fmt.Errorf("/%s shared by %s and %s", a.Command, id, other)
		}
		taken[strings.ToLower(id)] = id
		commands[a.Command] = id
		s.IDs = append(s.IDs, id)
		s.Addons[id] = a
	}
	if len(s.IDs) == 0 {
		return nil, fmt.Errorf("empty suite")
	}
	if _, err = s.Resolve(s.IDs); err != nil {
		return nil, err
	}
	for k, v := range s.Profiles {
		if !validProfile.MatchString(k) || len(v) == 0 || k == "full" {
			return nil, fmt.Errorf("invalid profile %q", k)
		}
		if _, err = s.Resolve(v); err != nil {
			return nil, fmt.Errorf("%s: %w", k, err)
		}
	}
	return s, nil
}
func (s *Suite) Resolve(ids []string) ([]string, error) {
	seen := map[string]int{}
	var out []string
	var visit func(string) error
	visit = func(id string) error {
		a, ok := s.Addons[id]
		if !ok {
			return fmt.Errorf("unknown addon %q", id)
		}
		if seen[id] == 1 {
			return fmt.Errorf("dependency cycle at %s", id)
		}
		if seen[id] == 2 {
			return nil
		}
		seen[id] = 1
		for _, dep := range a.Requires {
			if err := visit(dep); err != nil {
				return err
			}
		}
		seen[id] = 2
		out = append(out, id)
		return nil
	}
	for _, id := range ids {
		if err := visit(id); err != nil {
			return nil, err
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no plugins selected")
	}
	return out, nil
}

type Files map[string][]byte
type Builder struct {
	*Suite
	cache    map[string]Files
	api      string
	runtime  []byte
	compiler *lower.Compiler
}

func (s *Suite) Builder() (*Builder, error) {
	api, err := os.ReadFile(filepath.Join(s.Root, "packages/api/api.go"))
	if err != nil {
		return nil, err
	}
	compiler, err := lower.New(s.Root)
	if err != nil {
		return nil, err
	}
	list, err := grid.List()
	if err != nil {
		return nil, err
	}
	runtime, err := compiler.Compile(filepath.Join(s.Root, "packages/runtime"), lower.Inputs{VM: []byte(luavm.Runtime()), Config: list})
	if err != nil {
		return nil, err
	}
	return &Builder{s, map[string]Files{}, string(api), runtime, compiler}, nil
}
func (b *Builder) build(id string, ids []string) (Files, error) {
	a := b.Addons[id]
	if f := b.cache[id]; f != nil && !a.Catalog {
		return f, nil
	}
	dir := filepath.Join(b.Root, "addons", id)
	f := Files{}
	meta := map[string]string{"id": id, "title": a.Title, "command": a.Command, "category": a.Category, "action": a.Action, "version": a.Version}
	cfg := map[string]string{"id": id}
	if len(a.Links) > 0 {
		seen := map[string]bool{}
		for i, e := range a.Links {
			key := strings.ToLower(e.Addon)
			_, ok := b.Addons[e.Module]
			if key == "" || seen[key] || strings.ContainsAny(key, " /\\|\t\n") || (e.Module != "" && !ok) || (e.Command == "") != (e.Key == "") || e.Command != "" && (!externalCommand.MatchString(e.Command) || !handlerKey.MatchString(e.Key)) {
				return nil, fmt.Errorf("%s: invalid addon link %q", id, e.Addon)
			}
			seen[key] = true
			prefix := fmt.Sprint(i + 1)
			cfg[prefix+"id"] = e.Addon
			cfg[prefix+"related"] = e.Module
			cfg[prefix+"key"] = e.Key
			if e.Command != "" {
				cfg[prefix+"alias"] = "/" + e.Command
			}
		}
	}
	if a.Grid {
		for _, d := range []struct {
			key  string
			w, n int
		}{{"raid", 943, 8}, {"party", 174, 1}} {
			g, err := grid.Grid(d.w, d.n)
			if err != nil {
				return nil, err
			}
			for k, v := range g {
				cfg[d.key+k] = v
			}
		}
	}
	if a.Catalog {
		for _, other := range ids {
			if id == other {
				continue
			}
			i := fmt.Sprint(len(cfg))
			cfg[i] = other
		}
		cfg["count"] = fmt.Sprint(len(cfg) - 1)
	}
	// Game-level commands and logic use the shared VM. Native adapters are
	// lowered separately so protected UI values stay on the client side.
	program, err := luavm.Compile(dir, luavm.Host{Path: apiPath, Source: b.api})
	if err != nil {
		return nil, err
	}
	locales, listing, err := loadLocales(dir, a)
	if err != nil {
		return nil, err
	}
	if len(a.Modes) > 0 {
		if len(a.Modes) > 4 || locales["enUS"]["empty"] == "" {
			return nil, fmt.Errorf("%s: panels need an empty label and up to four modes", id)
		}
		for lang, dict := range locales {
			dict["caption"] = listing[lang].title
			if a.Deferred {
				dict["loadFailure"] = map[string]string{"enUS": "Enable this component in AddOns.", "zhCN": "请在插件列表中启用该组件。", "zhTW": "請在插件清單啟用此元件。"}[lang]
			}
		}
	}
	seen := map[string]bool{"hide": true}

	for i, mode := range a.Modes {
		if seen[mode] || !validProfile.MatchString(mode) || locales["enUS"][mode] == "" {
			return nil, fmt.Errorf("invalid panel mode %q", mode)
		}
		seen[mode] = true
		meta[fmt.Sprintf("mode%d", i+1)] = mode
	}

	viewDir := filepath.Join(dir, "view")
	if a.Deferred {
		if len(a.Modes) == 0 {
			return nil, fmt.Errorf("%s: only panels can defer the view", id)
		}
		if _, err := os.Stat(filepath.Join(dir, "options")); !os.IsNotExist(err) {
			return nil, fmt.Errorf("%s: options directory already in use", id)
		}
		opt := id + "_Options"
		data, err := b.compiler.Compile(viewDir, lower.Inputs{Config: cfg, Locales: locales, Deferred: id})
		if err != nil {
			return nil, err
		}
		f[opt+"/Options.lua"] = data
		b.toc(f, opt, a.Version, a.Icon, listing, "## Dependencies: "+id+"\n## LoadOnDemand: 1\n", "Options.lua")
		// Hub needs the mode names for search before a panel has ever
		// opened. Keep only registration labels until the view loads.
		for code, dict := range locales {
			menu := map[string]string{"category": dict["category"], "loadFailure": dict["loadFailure"]}
			for _, mode := range a.Modes {
				menu[mode] = dict[mode]
			}
			locales[code] = menu
		}
		viewDir = filepath.Join(b.Root, "packages/deferred")
	}
	view, err := b.compiler.Compile(viewDir, lower.Inputs{Config: cfg, Locales: locales})
	if err != nil {
		return nil, err
	}
	entry, err := b.compiler.Compile(filepath.Join(b.Root, "packages/entry"), lower.Inputs{Program: program, Config: meta})
	if err != nil {
		return nil, err
	}
	f[id+"/View.lua"] = view
	f[id+"/Program.lua"] = entry
	deps := append([]string{Runtime}, a.Requires...)
	b.toc(f, id, a.Version, a.Icon, listing, fmt.Sprintf("## Dependencies: %s\n## SavedVariablesPerCharacter: %sDB\n", strings.Join(deps, ", "), id), "View.lua", "Program.lua")
	if _, err = os.Stat(filepath.Join(dir, "options")); err == nil {
		opt := id + "_Options"
		inputs := lower.Inputs{Config: cfg, Locales: locales, Parent: id}
		if id == "NSGoHub" {
			// Defer the full Hub vocabulary to the same on-demand boundary as its widgets.
			panelLocales, _, err := loadLocales(filepath.Join(dir, "options"), a)
			if err != nil {
				return nil, err
			}
			inputs.Locales = panelLocales
			inputs.Parent = ""
			f[opt+"/Suite.tga"] = skin.Atlas()
			cfg["version"] = b.Version
			for _, other := range b.IDs {
				module := b.Addons[other]
				for _, e := range module.Links {
					term := " " + e.Addon + " " + e.Command
					cfg[other+"Aliases"] += term
					if e.Module != "" {
						cfg[e.Module+"Aliases"] += term
					}
				}
				if len(module.Modes) > 0 {
					cfg[other+"Board"] = "1"
					_, labels, err := loadLocales(filepath.Join(b.Root, "addons", other), module)
					if err != nil {
						return nil, err
					}
					for code, dict := range panelLocales {
						label, ok := labels[code]
						if !ok {
							label = labels["enUS"]
						}
						dict[other] = label.title
						dict[other+"About"] = label.notes
					}
				}
				cfg[other+"Symbol"] = fmt.Sprint(skin.Symbol(other))
				cfg[other+"Group"] = module.Category
			}
		}
		data, err := b.compiler.Compile(filepath.Join(dir, "options"), inputs)
		if err != nil {
			return nil, err
		}
		b.toc(f, opt, a.Version, a.Icon, listing, "## Dependencies: "+id+"\n## LoadOnDemand: 1\n", "Options.lua")
		f[opt+"/Options.lua"] = data
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if !a.Catalog {
		b.cache[id] = f
	}
	return f, nil
}
func (b *Builder) Files(ids []string) (Files, error) {
	selected, err := b.Resolve(ids)
	if err != nil {
		return nil, err
	}
	f := Files{Runtime + "/Runtime.lua": b.runtime}
	b.toc(f, Runtime, b.Version, "INV_Misc_Book_09", runtimeListing, "## SavedVariables: NSGoRuntimeDB\n", "Runtime.lua")
	for _, id := range selected {
		tree, err := b.build(id, selected)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", id, err)
		}
		for path, data := range tree {
			f[path] = data
		}
	}
	return f, nil
}
func (f Files) Zip(w io.Writer) error {
	z := zip.NewWriter(w)
	var paths []string
	for path := range f {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		file, err := z.Create(path)
		if err != nil {
			return err
		}
		if _, err = file.Write(f[path]); err != nil {
			return err
		}
	}
	return z.Close()
}
func (b *Builder) Write(out, name string, ids []string) error {
	f, err := b.Files(ids)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(out, 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(out, "pack-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err = file.Chmod(0644); err == nil {
		err = f.Zip(file)
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), filepath.Join(out, name+".zip"))
}

func (s *Suite) CheckNew(id, command string) error {
	if !validID.MatchString(id) || !validCommand.MatchString(command) || strings.EqualFold(id, Runtime) || strings.EqualFold(id, s.Name) {
		return fmt.Errorf("invalid or reserved name %q or command %q", id, command)
	}
	for name, a := range s.Addons {
		if strings.EqualFold(name, id) || command == a.Command {
			return fmt.Errorf("conflict with %s", name)
		}
	}
	return nil
}

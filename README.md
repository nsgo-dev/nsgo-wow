# NSGo WoW

English · [简体中文](README.zh-CN.md)

Seven World of Warcraft Retail add-ons written in Go. Install the whole suite, choose a profile, or use a single add-on. All of them share one [nsgo-luavm](https://github.com/nsgo-dev/nsgo-luavm) interpreter. The repository contains Go source, translations, and build configuration. The packager generates the Lua files and TOC manifests inside the release ZIPs.

## Install

Build a ZIP or download the NSGoWoW artifact from a successful [Actions run](https://github.com/nsgo-dev/nsgo-wow/actions). Unpack the artifact first, then choose one of these ZIPs.

| ZIP | Contents |
| --- | --- |
| NSGoWoW.zip | All seven add-ons |
| NSGoWoW-raid.zip | Hub, Cell, Ready, Gear, Pulse |
| NSGoWoW-daily.zip | Hub, Bags, Gear, Map, Pulse |
| NSGoCell.zip and other single add-ons | One add-on and its dependencies |

Exit the game. Extract the folders in the selected ZIP directly into `_retail_/Interface/AddOns/`. Keep the shared `NSGoRuntime` folder and any `_Options` folders. Single add-ons from the same build can share this directory. Back up older versions before replacing them. The current target is Interface 120107.

Open the game’s AddOns list and expand **NSGo Suite**. Keep **[NSGo] Core Library** (NSGoRuntime) enabled. The indented rows are individually selectable. Disabling Control Center (Hub) does not disable the other tools. Options components depend on their respective add-ons and load on demand. Restart the game after updating manifests to refresh the list.

## Open the control center

With Hub enabled, press **Esc → NSGo Suite** outside combat, or type `/nswow`. Filter the left column by category, name or slash command. Selecting a tile displays its controls on the right. Use **AddOns** to open the native add-on manager. Press Esc to dismiss the panel.

The Hub skin is generated in Go at build time. The options component loads its texture, translations and widgets on first use. Keep the `NSGoHub_Options` directory alongside `NSGoHub` when installing an update.

## Languages

The suite follows the client language by default. English, Simplified Chinese and Traditional Chinese are supported. Other locales fall back to English. With Hub enabled, choose a preference below, then run `/reload`. The preference applies to all characters on the account. The game's own AddOns list uses the client locale.

| Command | Language |
| --- | --- |
| `/nswow lang auto` | Follow the game client |
| `/nswow lang enUS` | English |
| `/nswow lang zhCN` | Simplified Chinese |
| `/nswow lang zhTW` | Traditional Chinese |

## Commands

| Add-on | Command | What it does |
| --- | --- | --- |
| Hub | `/nswow` | Open the panel. Use `list` to list modules and `mem` to report memory, counting the runtime once. |
| Cell | `/nscell` | Toggle raid frames. Use `help` for controls and `mem` for the frame, preview and runtime breakdown. |
| Ready | `/nsready` | Report group roles and ready status. Leaders and assistants can use `start` to begin a check. |
| Gear | `/nsgear` | Check the lowest durability. Warns when it falls below 20%. |
| Bags | `/nsbags` | Show bag and reagent capacity. Warns below five free regular slots. |
| Map | `/nsmap` | Show coordinates. Use `save`, `show` or `clear` for one saved location per character. |
| Pulse | `/nspulse` | Toggle a draggable FPS, latency and time display. Supports `on`, `off` and `reset`. |

### Raid frames

Cell works independently of third-party raid frames. Left-click to target and right-click for the unit menu. Try `/nscell 5`, `/nscell 20` or `/nscell 40` for a preview. Use `/nscell live` to exit. Entering combat closes the preview. Secure button layout changes wait until combat ends.

- `/nscell sort` toggles role sorting within each group. Use `power` and `percent` for resource bars and health percentages.
- `/nscell lock` locks the position. Use `reset` to restore the layout, or `small`, `normal` and `large` to change scale.
- `/nscell bind shift1 2061` binds a spell to Shift and left-click. Combine shift, ctrl or alt with 1 or 2. Use spell ID 0 to clear a binding. `/nscell bind` lists bindings.

## Build and test

Use the Go toolchain specified in go.mod. Run these commands from the repository root. Output goes to dist.

```sh
make test
make list
make build
make all
make addon ID=NSGoCell
make profile NAME=daily
```

`make build` creates the full suite. `make all` builds every distribution. You can also run `go run ./cmd/wowpack all`. Tests cover dependency resolution, reproducibility, one interpreter per archive, simulated client events, locale selection, callback errors and 40-player update bursts. Use the game client to verify actual memory use, secure actions and rendering.

## Add a module

```sh
make new ID=NSGoHello CMD=nshello
make test
make addon ID=NSGoHello
```

The full suite discovers new add-ons automatically. Edit the profiles in suite.json to include one in a curated pack.

| File under addons/NSGoHello | Purpose |
| --- | --- |
| addon.json | English metadata, command, optional dependencies and default action |
| main.go | Event policy and commands compiled for the shared VM using packages/api |
| view/main.go | Game API calls and widgets using packages/native |
| options/main.go | Optional on-demand component loaded by the parent |
| locales/enUS.json | Optional English message keys |
| locales/zhCN.json and locales/zhTW.json | Translated messages, category and description |

For the native AddOns list, set `icon` in addon.json to a built-in icon name such as `INV_Misc_Bag_08` and translate `listTitle` in each locale. The packager supplies the shared category and group.

Use `L("key")` in views and `api.Notify("key")` for VM notifications. Preserve format placeholders in translations. Missing keys fall back to English. Each add-on constructs only the selected dictionary. Cell shares it with its options component. Hub loads its larger panel dictionary from options/locales on demand.

## Architecture

Each add-on has its own program state, register pool, callbacks and private table. A shared event frame dispatches low-frequency events with error handling per subscriber. This separation does not provide a security sandbox.

Cell uses NSGo to calculate grid geometry at build time. Its widget adapter coalesces unit events per frame and sends health and power values directly to native controls. Hub and Cell load their extra panels on demand. Pulse stops its ticker when hidden.

The VM supports a subset of Go. The separate adapter compiler in internal/lower checks Go types and accepts a dot import of packages/native, simple variables, functions, conditionals and condition-only loops. Use Cat to concatenate text, Nth for multiple return values and Has for client truthiness.

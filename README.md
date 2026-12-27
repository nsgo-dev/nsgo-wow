# NSGo WoW

English · [简体中文](README.zh-CN.md)

38 World of Warcraft Retail add-ons written in Go. Install the whole suite, choose a profile, or use a single add-on. All of them share one [nsgo-luavm](https://github.com/nsgo-dev/nsgo-luavm) interpreter. The repository contains Go source, translations, and build configuration. The packager generates the Lua files and TOC manifests inside the release ZIPs.

## Install

Build a ZIP or download the NSGoWoW artifact from a successful [Actions run](https://github.com/nsgo-dev/nsgo-wow/actions). Unpack the artifact first, then choose one of these ZIPs.

| ZIP | Contents |
| --- | --- |
| NSGoWoW.zip | All 38 add-ons |
| NSGoWoW-raid.zip | Raid frames, combat tools, boss timers, Mythic+, group finder and nameplates |
| NSGoWoW-daily.zip | Inventory, vendor, ledger, auctions, orders, pets and missions |
| NSGoWoW-map.zip | Coordinates, pins, quests, NPC dialogue and rare sightings |
| NSGoWoW-ui.zip | Performance, action slots, nameplates, gear, tooltips and whispers |
| NSGoCell.zip and other single add-ons | One add-on and its dependencies |

Exit the game. Extract the folders in the selected ZIP directly into `_retail_/Interface/AddOns/`. Keep the shared `NSGoRuntime` folder and any `_Options` folders. Single add-ons from the same build can share this directory. Back up older versions before replacing them. The current target is Interface 120107.

Open the game’s AddOns list and expand **NSGo Suite**. Keep **[NSGo] Core Library** (NSGoRuntime) enabled. The indented rows are individually selectable. Disabling Control Center (Hub) does not disable the other tools. Options components depend on their respective add-ons and load on demand. Restart the game after updating manifests to refresh the list.

## Open the control center

On first entry, choose **Classic** for icon tiles or **Sidebar** for a dark settings panel. Existing users with no layout preference also see the chooser. It waits for combat to end. **Decide later** dismisses it until the next login or UI reload.

Both layouts share module settings. Select **Layout** or run `/nswow setup` to revisit the choice. Switch instantly with `/nswow classic` or `/nswow dark`. Layout and scale default to account scope and can be switched to per-character profiles. Individual character settings stay intact. Set the preferred size from 75% to 130% in the chooser. The panel shrinks to fit smaller screens. In Sidebar, scroll to change pages and release the scale slider to resize.

With Hub enabled, press **Esc → NSGo Suite** outside combat, or type `/nswow`. Filter by category, name, tool mode or slash command such as `/nsmeter heal`. Both layouts show the active tool mode. Entering combat closes the settings window. Selecting a module displays its controls on the right. Use **AddOns** to open the native add-on manager. Press Esc to dismiss the panel.

Go combines the [observatory painting](internal/skin/observatory.png), original line icons, thumbnails and controls into one 1024 × 512 texture at build time. EveryAPI generated the painting with gpt-image-2 using [this prompt](internal/skin/observatory.txt). Builds need no image service or API credentials. The options component loads its texture, translations and widgets on first use. Keep the `NSGoHub_Options` directory alongside `NSGoHub` when installing an update.

## Profiles and tools in 0.5.0

Keep all 66 folders for a full install. There are 38 modules, a shared runtime and 27 on-demand components. Restart the game after installing the new components. Disabled components can be restored from the game's AddOns list.

- Choose a preset in setup or open **Profiles**. Starter, class, role and exploration presets replace favorites with shortcuts for installed modules. Shortcuts keeps up to eight favorites and eight recently used modules.
- Pick account or character scope. Export copies a selectable `NS1` code into the input. Import validates the entire code before applying layout, scale, accent, optional game accents and favorites. It excludes spell bindings, history, messages and other private data.
- The optional game accents add trim to action buttons, portraits, chat windows and tooltips and tint enabled NSGo nameplate percentages. Diagnostics ranks modules by memory including loaded views and marks open windows.
- In **Cell editor**, select Shift, Ctrl or Alt with either mouse button. Enter a spell ID or 0 to clear. Adjust raid width, height and spacing. The optional icon shows the first harmful aura or the first one the game considers dispellable by the player.
- `/nsbag` offers a searchable list and a 45-slot icon grid. Filter by name, item ID or type and inspect gear levels. Bank browsing reads accessible character and account tabs while at a bank. It does not move items.
- `/nsmeter heal` shows current rankings. After combat, choose History and a session, then select a player for available spell details. Switch between totals and rates. History comes from the game.
- `/nsboss` has optional text alerts and system speech for timeline highlights. Alerts are throttled to one every two seconds. Use Test alert to check speech availability. Both controls start off.
- `/nsrare zone` filters client markers by type and atlas name. Some markers may not be recognized. `/nspin save` records gathering nodes, rares and treasures. Use Next stop to follow saved points in zone order. Ending the route keeps the current user waypoint. No offline spawn database is included.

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

## Tool panels

Use a Hub category or the commands below. Try `/nsmeter heal`, search bags with `/nsbag ore`, or save a point on the current map with `/nspin 45 32 Meet here`. Drag windows to compare tools side by side. Press Esc or append `hide` to the command to close a tool.

### Coverage

The independent modules use game data. The timeline shows up to nine upcoming client events. The meter uses the built-in session. Map tools use current sightings and saved pins. Load auctions, orders, group results and mail in the game first. Per-boss strategy scripts, historical market prices, full gathering databases and expansion quest chains remain outside this version.

### Actions and privacy

To spend personal gold on repairs or sell all junk, click the same merchant action twice within five seconds. Inventory changes, switching modes and closing the tool cancel confirmation. Trades, mission tables and orders are read-only. Gear comparison uses the lowest equipped level for the same equipment type, without checking class suitability. Action snapshots only show differences. Whisper recording starts off. When enabled, it keeps the last 30 regular whispers in memory for this session. Closing the window leaves recording on. Use `/nswhisper off` to stop and clear.

### Combat

| Tool | Command | Modes | Use |
| --- | --- | --- | --- |
| Aura monitor | `/nsaura` | `buffs` `debuffs` `target` | Player buffs, debuffs and target debuffs with remaining durations when available |
| Cast monitor | `/nscast` | `units` `boss` | Player, target, focus and boss cast names and channel status |
| Combat status | `/nscombat` | `live` `history` `on` `off` | Combat stopwatch, on-screen indicator and recent durations |
| Boss timers | `/nsboss` | `timeline` `boss` `attempts` | Game timeline, boss health and encounter attempts |
| Combat meter | `/nsmeter` | `damage` `heal` `interrupt` `overall` | Damage, healing, interrupts and overall damage |
| Nameplates | `/nsplates` | `status` `on` `off` | Add health percentages above visible nameplates. Activate under Enable. |
| Spell range | `/nsrange` | `check` `party` | Enter /nsrange spellID to test your chosen spell on target and focus |

### Group and raid

| Tool | Command | Modes | Use |
| --- | --- | --- | --- |
| Group finder | `/nsfind` | `all` `friends` `recent` `score` | Filter existing group finder results by friends, age or score |
| Mythic+ | `/nskeys` | `active` `key` `week` | Active dungeon timer, deaths, keystone and weekly runs |
| Lockouts | `/nslocks` | `raid` `dungeon` `boss` | Saved raids and dungeons, boss progress and reset time |
| Raid markers | `/nsmark` | `target` `pull` | Click a row to mark your target or start a group countdown |

### Daily tools

| Tool | Command | Modes | Use |
| --- | --- | --- | --- |
| Gear comparison | `/nscompare` | `higher` `all` `lower` | Compare bag item levels with equipped slots. Click an item to inspect. |
| Currency caps | `/nscurrency` | `all` `week` `near` `bag` | Filter visible currencies by name, weekly cap or backpack tracking. |
| Bag browser | `/nsbag` | `all` `gear` `junk` `reagent` | Search by name, filter gear and junk, click a row for its tooltip |
| Gold ledger | `/nsgold` | `balance` `history` | Character balance, income, spending and the last 40 changes |
| Mail manager | `/nsmail` | `inbox` `urgent` `items` `cod` | Review expiring letters, attachments and COD before collecting mail |
| Auction tracker | `/nsah` | `owned` `unit` `bids` `expires` | Check owned auctions, per-item prices, bids and expiry |
| Mission tables | `/nsmissions` | `active` `ready` `offers` | Check garrison, class hall, BfA and covenant missions. Read only. |
| Crafting orders | `/nsorders` | `tips` `npc` `ready` `expires` | See loaded crafting orders, tips and time remaining. No automatic claims. |
| Pet collection | `/nspets` | `all` `star` `train` `trade` | Use /nspets name. Filter by favorites, training level or tradability. |
| Trade review | `/nstrade` | `both` `mine` `theirs` | Compare both sides of an open trade including gold and item quantities |
| Vendor helper | `/nsvendor` | `review` `service` | Review junk and repair costs. Click an action at a merchant to confirm it. |

### Maps and quests

| Tool | Command | Modes | Use |
| --- | --- | --- | --- |
| NPC dialogue | `/nsdialog` | `active` `offers` `options` | Read current NPC options and quest states. Click a quest to track it after accepting. |
| Map notes | `/nspin` | `zone` `all` `save` `remove` | Click a saved point to navigate. Use /nspin 45 32 label for custom coordinates. |
| Quest journal | `/nsquest` | `all` `watch` `done` `route` | Click to toggle tracking, or select Route and click a quest to navigate |
| Rare radar | `/nsrare` | `near` `zone` `alive` | Live treasures, rares and map events provided by the client. Click to navigate. |
| World quests | `/nsworld` | `zone` `soon` `watched` | Current zone tasks, time remaining and click-to-route map pins |

### Interface

| Tool | Command | Modes | Use |
| --- | --- | --- | --- |
| Action bars | `/nsslots` | `diff` `layout` `save` | Save a 120-slot snapshot and compare changes without modifying buttons |
| Equipment stats | `/nsstats` | `level` `wear` `stats` | Item levels, durability, secondary stats and attributes |
| Item tooltip | `/nstip` | `status` `on` `off` | Opt in to item ID, level and owned count on item tooltips |
| Whisper inbox | `/nswhisper` | `inbox` `on` `off` | Opt in for this session. Off clears all messages. Click a row to read locally. |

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

For a tool panel, declare one to four `modes` in addon.json and translate each mode plus `empty`. Register with `api.Panel()` and use `api.RefreshOn` for events to receive while visible. See NSGoInventory. The runtime reuses closed windows and renders nine rows per window. Registration-only modules can release their VM state when the entry point returns.

## Architecture

Each add-on has its own program state, register pool, callbacks and private table. A shared event frame dispatches low-frequency events with error handling per subscriber. This separation does not provide a security sandbox.

Cell uses NSGo to calculate grid geometry at build time. Its widget adapter coalesces unit events per frame and sends health and power values directly to native controls. Hub and Cell load their extra panels on demand. Pulse stops its ticker when hidden.

The VM supports a subset of Go. The separate adapter compiler in internal/lower checks Go types and accepts a dot import of packages/native, simple variables, functions, conditionals and condition-only loops. Use Cat to concatenate text, Nth for multiple return values and Has for client truthiness.

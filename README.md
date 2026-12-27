# NSGo WoW

English · [简体中文](README.zh-CN.md)

48 World of Warcraft Retail add-ons written in Go. Install the whole suite, choose a profile, or use a single add-on. All of them share one [nsgo-luavm](https://github.com/nsgo-dev/nsgo-luavm) interpreter. The repository contains Go source, translations, and build configuration. The packager generates the Lua files and TOC manifests inside the release ZIPs.

## Install

Build a ZIP or download the NSGoWoW artifact from a successful [Actions run](https://github.com/nsgo-dev/nsgo-wow/actions). Unpack the artifact first, then choose one of these ZIPs.

| ZIP | Contents |
| --- | --- |
| NSGoWoW.zip | All 48 add-ons |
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

## New in 0.7.0

The suite has 41 tool panels with 162 modes. The ten new modules load their views on demand. Both layouts offer **Addon links** when NSGoBridge is enabled. Search for DBM or Plater in Hub, or type `/nsbridge catalog DBM`. Use `/nsbridge overlap` to find loaded add-ons with related NSGo tools.

The [integration list and in-game checks](docs/acceptance-0.7.md) cover 48 third-party add-on folders. Nineteen have fixed slash commands that can run after the loaded handler and alias are verified. Other entries provide status, version and related tools where available. The suite leaves external add-ons and their settings in place. These tools implement selected workflows independently. Restart the game after adding the new folders.

| Tool | Example | Modes | Use |
| --- | --- | --- | --- |
| Addon links | `/nsbridge catalog DBM` | `installed` `loaded` `overlap` `catalog` | Inspect the installed list, loaded state and related NSGo tools. Only verified commands can launch an external add-on. |
| Spell cooldowns | `/nscd bars` | `watch` `active` `bars` `remove` | Select an action bar spell or use /nscd add 2061. Track up to 24 spells. Restricted values stay hidden. |
| Great Vault | `/nsvault next` | `all` `next` `earned` `left` | Check the next threshold per category. Select a tier to preview available rewards without claiming them. |
| Upgrade planner | `/nsupgrade gain` | `worn` `bags` `gain` `capped` | Rank worn and bag items by potential item level gain. Check tracks, caps and character or warband bests. |
| Equipment sets | `/nssets equip` | `sets` `missing` `items` `equip` | Review saved equipment sets. To equip, click a complete set twice within five seconds outside combat. |
| Reputation | `/nsrep near` | `all` `near` `renown` `tracked` | Expand groups in the reputation panel. Check progress, renown and account-wide factions. Click to track. |
| Mount finder | `/nsmounts missing` | `owned` `usable` `missing` `list` | Search by mount ID or name. View sources, filter favorites and build a separate character wishlist. |
| Quest chains | `/nsstory campaign` | `zone` `campaign` `todo` `route` | Browse visible zone chains, inspect missing steps and set a waypoint from the route tab. |
| Map cursor | `/nscoords cursor` | `cursor` `player` `saved` `remove` | Point at the world map and hold Shift until frozen. Save up to 20 positions or navigate. Distance uses map units, not yards. |
| Chat windows | `/nschat font` | `windows` `font` `fade` `reset` | Cycle the text size for each visible chat window, toggle fading and restore this session’s original appearance. Messages are never read. |

Both layouts accept multiple search terms in any order. Tools with a search field accept the mode before a query, such as `/nsbag gear >=250`. Use `/nscell columns` or the Cell editor to switch between 8, 4 and 2 groups per row. See the [earlier module checklist](docs/acceptance-0.6.md) for the original 38 modules.

## Profiles and tools

Keep all 86 folders for a full install. There are 48 modules, a shared runtime and 37 on-demand components. Restart the game after installing the new components. Disabled components can be restored from the game's AddOns list.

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
| Ready | `/nsready` | Report group roles and ready status. Leaders and assistants can use `start` to begin a check. Use missing to review absentees. |
| Gear | `/nsgear` | Cycle durability warnings with next, disable with off, restore 20% with default and inspect damaged slots with detail. |
| Bags | `/nsbags` | Cycle free-slot warnings with next, disable with off, restore five with default and inspect each bag with detail. |
| Map | `/nsmap` | Save a point with save and navigate with go. Re-save older text-only points. |
| Pulse | `/nspulse` | Use compact for a narrow bar and stats for session minimum FPS and peak world latency. |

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
| Aura monitor | `/nsaura` | `buffs` `debuffs` `target` `focus` | Inspect stacks and filter visible auras by name or remaining duration. |
| Cast monitor | `/nscast` | `units` `boss` `party` `raid` | Separate casts from channels and see timing and interruptibility when available. |
| Combat status | `/nscombat` | `live` `history` `on` `off` | Compare mean, total and longest combat duration over 5, 10 or 20 fights. |
| Boss timers | `/nsboss` | `timeline` `boss` `attempts` | Review attempts, mean and longest duration across up to 20 new attempts. |
| Combat meter | `/nsmeter` | `damage` `heal` `interrupt` `overall` | Append me to a metric to isolate your own row. Select it after combat for spell details. |
| Nameplates | `/nsplates` | `status` `on` `off` `style` | Adjust the health percentage font size and its position above or below nameplates. |
| Spell range | `/nsrange` | `check` `party` `raid` `outside` | Use a learned spell ID to check party or raid range. Unknown results stay separate. |

### Group and raid

| Tool | Command | Modes | Use |
| --- | --- | --- | --- |
| Group finder | `/nsfind` | `all` `friends` `recent` `score` | Sort loaded groups by leader score, filter at 1500 or 2500 and inspect requirements. |
| Mythic+ | `/nskeys` | `active` `key` `week` `best` | Review weekly best completed runs per dungeon and live time left or overtime. |
| Lockouts | `/nslocks` | `raid` `dungeon` `boss` `remaining` | Filter by instance, unfinished progress or a reset within 24 hours. See remaining bosses. |
| Raid markers | `/nsmark` | `target` `pull` `focus` `player` | See and change target, focus and self markers. Raid permissions apply. |

### Daily tools

| Tool | Command | Modes | Use |
| --- | --- | --- | --- |
| Gear comparison | `/nscompare` | `higher` `all` `lower` `equal` | Find equal-level alternatives and narrow by rings and trinkets or weapons and off-hands. |
| Currency caps | `/nscurrency` | `all` `week` `near` `bag` | Show remaining capacity or capped currencies, including weekly caps. |
| Bag browser | `/nsbag` | `all` `gear` `junk` `reagent` | Search by name, item ID or a gear level floor such as `>=250` in bags or open bank tabs. |
| Gold ledger | `/nsgold` | `balance` `history` `session` `today` | Compare current session and local day totals, including signed net change. |
| Mail manager | `/nsmail` | `inbox` `urgent` `items` `cod` | Search by sender or subject, filter unread or money mail and count attachments. |
| Auction tracker | `/nsah` | `owned` `unit` `bids` `expires` | Sort by unit price, inspect totals and filter stacks or listings ending within two hours. |
| Mission tables | `/nsmissions` | `active` `ready` `offers` `summary` | Compare active, completed and offered missions by expansion. |
| Crafting orders | `/nsorders` | `tips` `npc` `ready` `expires` | Rank loaded orders by tip or expiry and total tips and fulfillable orders. |
| Pet collection | `/nspets` | `all` `star` `train` `trade` | Search species, custom names or IDs and filter duplicate or wild pets. |
| Trade review | `/nstrade` | `both` `mine` `theirs` `review` | Review stack and item counts on both sides plus net gold before accepting. |
| Vendor helper | `/nsvendor` | `review` `service` `value` `damaged` | Rank junk stacks by value, review totals and check equipped gear needing repairs. |

### Maps and quests

| Tool | Command | Modes | Use |
| --- | --- | --- | --- |
| NPC dialogue | `/nsdialog` | `active` `offers` `options` `turnin` | Find turn-ins, repeatable offers and non-trivial quests at the current NPC. |
| Map notes | `/nspin` | `zone` `all` `save` `remove` | Filter a saved route by name, for example `/nspin zone Ore`. Save with `/nspin 45 32 Ore`. |
| Quest journal | `/nsquest` | `all` `watch` `done` `route` | Search quest titles, inspect individual objectives, toggle tracking or navigate. |
| Rare radar | `/nsrare` | `near` `zone` `alive` `closest` | Sort visible markers by normalized map distance, then narrow to rares or treasures. |
| World quests | `/nsworld` | `zone` `soon` `watched` | Sort world quests by expiry, navigate or toggle tracking in the current zone. |

### Interface

| Tool | Command | Modes | Use |
| --- | --- | --- | --- |
| Action bars | `/nsslots` | `diff` `layout` `save` `gaps` | Check empty or missing actions against a snapshot and see occupied and repeated slot counts. |
| Equipment stats | `/nsstats` | `level` `wear` `stats` `weak` | Find equipment below the equipped average, lowest item level and durability percentages. |
| Item tooltip | `/nstip` | `status` `on` `off` `details` | Choose owned and bag counts, vendor price and stack size after enabling item details. |
| Whisper inbox | `/nswhisper` | `inbox` `on` `off` `senders` | Opt in with on, group by sender or search message text. Off clears all messages. |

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

The VM supports a subset of Go. The separate adapter compiler in internal/lower checks Go types and accepts a dot import of packages/native, simple variables, functions, conditionals and condition-only loops. Use Cat to concatenate text, Nth for a single indexed return or ResultsN(Call(...)) in a short declaration to capture several results with one API read and Has for client truthiness.

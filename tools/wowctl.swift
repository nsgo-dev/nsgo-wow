#!/usr/bin/env swift
// One local UI command at a time. Run from the character's normal game view
// with no active edit box, modal dialog, combat or loading screen.
import Cocoa
import ApplicationServices

func fail(_ message: String) -> Never {
    FileHandle.standardError.write(Data((message + "\n").utf8))
    exit(1)
}

let commands = [
    "reload": "/reload",
    "stock": "/nsbag stock",
    "snapshot": "/nsslots save",
    "cast": "/nscast history",
    "close-cast": "/nscast hide",
    "combat": "/nscombat live",
    "close-combat": "/nscombat hide",
    "compare": "/nscompare all",
    "close-compare": "/nscompare hide",
    "dialogue": "/nsdialog offers",
    "turn-ins": "/nsdialog return",
    "defense": "/nsmeter defense",
    "checklist": "/nstrade plan",
    "order-overview": "/nsorders catalog",
    "close-dialogue": "/nsdialog hide",
    "finder": "/nsfind all",
    "random-dungeons": "/nsfind random",
    "close-finder": "/nsfind hide",
    "ledger": "/nsgold session",
    "close-ledger": "/nsgold hide",
    "locks": "/nslocks raid",
    "resets": "/nslocks reset",
    "records": "/nsupgrade records",
    "close-locks": "/nslocks hide",
    "marks": "/nsmark player",
    "close-marks": "/nsmark hide",
    "missions": "/nsmissions summary",
    "close-missions": "/nsmissions hide",
    "orders": "/nsorders npc",
    "close-orders": "/nsorders hide",
    "pets": "/nspets all",
    "close-pets": "/nspets hide",
    "pins": "/nspin save",
    "close-pins": "/nspin hide",
    "plates": "/nsplates style",
    "close-plates": "/nsplates hide",
    "tooltip": "/nstip details",
    "close-tooltip": "/nstip hide",
    "trade": "/nstrade review",
    "close-trade": "/nstrade hide",
    "upgrade": "/nsupgrade worn",
    "close-upgrade": "/nsupgrade hide",
    "vault": "/nsvault all",
    "close-vault": "/nsvault hide",
    "whisper": "/nswhisper inbox",
    "close-whisper": "/nswhisper hide",
    "bag-detail": "/nsbags detail",
    "gear-detail": "/nsgear detail",
    "rep-near": "/nsrep near",
    "pet-training": "/nspets train",
    "vault-next": "/nsvault next",
    "quests-done": "/nsquest done",
    "vendor-damaged": "/nsvendor damaged",
    "stats-level": "/nsstats level",
    "chat-font": "/nschat font",
    "group-countdown": "/nsmark pull",
    "favorite-mounts": "/nsmounts usable",
    "mission-ready": "/nsmissions ready",
    "gear-filter": "/nsbag gear",
    "slot-gaps": "/nsslots gaps",
    "bar-cds": "/nscd bars",
    "chat-fade": "/nschat fade",
    "stats-values": "/nsstats stats",
    "vendor-review": "/nsvendor review",
    "meter-log": "/nsmeter overall",
    "marks-target": "/nsmark target",
    "rare-near": "/nsrare near",
    "known-pets": "/nspets star",
    "renown": "/nsrep renown",
    "weekly": "/nsvault earned",
    "rankings": "/nsfind score",
    "attempts": "/nsboss attempts",
    "boss-timeline": "/nsboss timeline",
    "stats-low": "/nsstats weak",
    "range": "/nsrange check",
    "close-range": "/nsrange hide",
    "spellbook": "/nscd watch",
    "close-spellbook": "/nscd hide",
    "market": "/nsah owned",
    "browse": "/nsah browse",
    "market-unit": "/nsah unit",
    "market-bids": "/nsah bids",
    "market-expires": "/nsah expires",
    "close-market": "/nsah hide",
    "mail": "/nsmail inbox",
    "mail-items": "/nsmail items",
    "mail-cod": "/nsmail cod",
    "mail-urgent": "/nsmail urgent",
    "close-mail": "/nsmail hide",
    "vendor-service": "/nsvendor service",
    "vendor": "/nsvendor value",
    "close-vendor": "/nsvendor hide",
    "balances": "/nsgold balance",
    "held": "/nscurrency all",
    "tracked-coins": "/nscurrency bag",
    "weekly-coins": "/nscurrency week",
    "this-week": "/nskeys week",
    "zone": "/nsworld zone",
    "saved-coords": "/nscoords saved",
    "currency": "/nscurrency 1792",
    "coins": "/nscurrency common",
    "keys": "/nskeys key",
    "close-keys": "/nskeys hide",
    "regions": "/nsworld regions",
    "close-regions": "/nsworld hide",
    "close-currency": "/nscurrency hide",
    "space": "/nsbags",
    "durability": "/nsgear",
    "roles": "/nsready",
    "show-performance": "/nspulse on",
    "hide-performance": "/nspulse off",
    "performance": "/nspulse stats",
    "quests": "/nsquest all",
    "close-quests": "/nsquest hide",
    "map": "/nsmap",
    "sets": "/nssets save",
    "close-sets": "/nssets hide",
    "quests-route": "/nsquest route",
    "guide": "/nsboss guide",
    "plan": "/nsboss plan",
    "close-guide": "/nsboss hide",
    "atlas": "/nsstory atlas",
    "quest-detail": "/nsstory atlas 11",
    "close-atlas": "/nsstory hide",
    "rares": "/nsrare atlas",
    "rare-zone": "/nsrare atlas 2395",
    "close-rares": "/nsrare hide",
    "audit": "/nswow audit",
    "grid": "/nsslots layout grid",
    "bar": "/nsslots bar",
    "bags": "/nsbag grid",
    "items": "/nsbag",
    "archive": "/nsbag archive",
    "close-bags": "/nsbag hide",
    "auras": "/nsaura buffs",
    "close-auras": "/nsaura hide",
    "chat": "/nschat windows",
    "close-chat": "/nschat hide",
    "coords": "/nscoords player",
    "close-coords": "/nscoords hide",
    "mounts": "/nsmounts owned",
    "close-mounts": "/nsmounts hide",
    "rep": "/nsrep all",
    "close-rep": "/nsrep hide",
    "meter": "/nsmeter damage",
    "close-meter": "/nsmeter hide",
    "stats": "/nsstats wear",
    "close-stats": "/nsstats hide",
    "check": "/nswow check",
    "hub": "/nswow",
    "classic": "/nswow classic",
    "dark": "/nswow dark",
    "catalog": "/nsbridge catalog",
    "close-catalog": "/nsbridge hide",
    "slots": "/nsslots layout",
    "close-slots": "/nsslots hide",
    "preview": "/nscell 40",
    "live": "/nscell live",
]
let args = CommandLine.arguments
guard args.count == 2, ["authorize", "status"].contains(args[1]) || commands[args[1]] != nil else {
    fail("Usage: wowctl.swift authorize|status|" + commands.keys.sorted().joined(separator: "|"))
}
if args[1] == "authorize" {
    if !CGPreflightPostEventAccess() {
        let prompt = kAXTrustedCheckOptionPrompt.takeUnretainedValue() as String
        _ = AXIsProcessTrustedWithOptions([prompt: true] as CFDictionary)
        if !CGPreflightPostEventAccess() {
            let settings = URL(string: "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility")!
            guard NSWorkspace.shared.open(settings) else { fail("Open Accessibility in System Settings.") }
            print("Allow the terminal host under Accessibility, then run status.")
            exit(0)
        }
    }
    print("Keyboard control already available.")
    exit(0)
}
let clients = NSRunningApplication.runningApplications(withBundleIdentifier: "com.blizzard.worldofwarcraft")
    .filter { $0.executableURL?.path.contains("/_retail_/World of Warcraft.app/Contents/MacOS/") == true }
guard clients.count == 1, let game = clients.first else {
    fail("Expected one running WoW Retail client, found \(clients.count).")
}
let pid = game.processIdentifier
func gameWindow() -> Int? {
    let windows = CGWindowListCopyWindowInfo(.optionAll, kCGNullWindowID) as? [[String: Any]] ?? []
    for window in windows {
        guard window["kCGWindowOwnerPID"] as? Int32 == pid,
              let bounds = window["kCGWindowBounds"] as? [String: Any],
              let width = bounds["Width"] as? Double, width >= 640,
              let height = bounds["Height"] as? Double, height >= 400 else { continue }
        return window["kCGWindowNumber"] as? Int
    }
    return nil
}
guard let window = gameWindow() else { fail("No Retail game window.") }
let systemPrompt = NSWorkspace.shared.frontmostApplication?.bundleIdentifier == "com.apple.SecurityAgent"
if args[1] == "status" {
    print("retail pid=\(pid) window=\(window) active=\(game.isActive) keyboard=\(CGPreflightPostEventAccess()) screen=\(CGPreflightScreenCaptureAccess()) systemPrompt=\(systemPrompt)")
    exit(0)
}
guard CGPreflightPostEventAccess() else {
    fail("Keyboard control unavailable. Check macOS Privacy & Security > Accessibility for the terminal host.")
}
guard !systemPrompt else {
    fail("macOS is waiting for a response to a system prompt. Review it before returning to WoW. No input sent.")
}
guard !game.isHidden else { fail("Show the game window first.") }
func focused() -> Bool {
    !game.isTerminated && NSWorkspace.shared.frontmostApplication?.processIdentifier == pid
}
if !focused() {
    guard game.activate(options: []) else { fail("Could not activate WoW.") }
    for _ in 0..<30 {
        if focused() { break }
        RunLoop.current.run(until: Date(timeIntervalSinceNow: 0.1))
    }
    RunLoop.current.run(until: Date(timeIntervalSinceNow: 0.4))
}
guard focused(), gameWindow() == window else { fail("Game focus changed. No input sent.") }
let modifiers: CGEventFlags = [.maskShift, .maskControl, .maskAlternate, .maskCommand]
func key(_ code: CGKeyCode, text: String? = nil) {
    guard focused(), CGEventSource.flagsState(.combinedSessionState).intersection(modifiers).isEmpty else {
        fail("Focus changed or modifier held. Stopped before submitting.")
    }
    for down in [true, false] {
        guard let event = CGEvent(keyboardEventSource: nil, virtualKey: code, keyDown: down) else {
            fail("Failed to create keyboard event.")
        }
        event.flags = []
        if let text, down {
            let units = Array(text.utf16)
            event.keyboardSetUnicodeString(stringLength: units.count, unicodeString: units)
        }
        event.postToPid(pid)
        RunLoop.current.run(until: Date(timeIntervalSinceNow: 0.06))
    }
}
let command = commands[args[1]]!
// Use the default slash binding so the editor starts with a command.
// Send individual ANSI key codes for clients that ignore multi-character events.
let keyCodes: [Character: CGKeyCode] = [
    "a": 0, "s": 1, "d": 2, "f": 3, "h": 4, "g": 5, "z": 6, "x": 7, "c": 8,
    "v": 9, "b": 11, "q": 12, "w": 13, "e": 14, "r": 15, "y": 16, "t": 17,
    "3": 20, "5": 23, "1": 18, "7": 26, "9": 25, "4": 21, "2": 19, "0": 29, "o": 31, "u": 32, "i": 34, "p": 35, "l": 37, "j": 38,
    "k": 40, "n": 45, "m": 46, " ": 49, "/": 44
]
guard command.allSatisfy({ keyCodes[$0] != nil }) else { fail("Unsupported command.") }
for ch in command {
    key(keyCodes[ch]!, text: String(ch))
    if ch == "/" { Thread.sleep(forTimeInterval: 0.26) }
}
Thread.sleep(forTimeInterval: 0.12)
key(36)
print("Dispatched \(command) to Retail pid \(pid). Verify the result in-game.")
